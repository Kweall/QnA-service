package service

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"QnA-service/internal/logger"
	"QnA-service/internal/models"
	"QnA-service/internal/repo"

	"github.com/google/uuid"
)

type Service interface {
	CreateQuestion(ctx context.Context, text string) (*models.Question, error)
	ListQuestions(ctx context.Context) ([]models.Question, error)
	GetQuestion(ctx context.Context, id int) (*models.Question, error)
	DeleteQuestion(ctx context.Context, id int) error
	CreateAnswer(ctx context.Context, questionID int, userID, text string) (*models.Answer, error)
	GetAnswer(ctx context.Context, id int) (*models.Answer, error)
	DeleteAnswer(ctx context.Context, id int) error
}

const (
	numWorkers   = 3
	jobQueueSize = 200
)

var (
	ErrQuestionNotFound = errors.New("question not found")
	ErrAnswerNotFound   = errors.New("answer not found")
	ErrJobQueueFull     = errors.New("job queue full")
)

type JobResult struct {
	Data  interface{}
	Error error
}

type Job struct {
	Ctx     context.Context
	Type    string
	Payload map[string]interface{}
	RespCh  chan JobResult
}

type QAService struct {
	repo    repo.Repository
	log     logger.Logger
	jobs    chan Job
	wg      sync.WaitGroup
	stopped chan struct{}
}

func NewService(r repo.Repository, l logger.Logger) *QAService {
	s := &QAService{
		repo:    r,
		log:     l,
		jobs:    make(chan Job, jobQueueSize),
		stopped: make(chan struct{}),
	}
	for i := 1; i <= numWorkers; i++ {
		s.wg.Add(1)
		go s.workerLoop(i)
	}
	s.log.Info("service initialized and workers started")
	return s
}

func (s *QAService) StopWorkers() {
	close(s.stopped)
	close(s.jobs)
	s.wg.Wait()
	s.log.Info("all workers stopped")
}

func (s *QAService) EnqueueJob(job Job) {
	select {
	case <-s.stopped:
		if job.RespCh != nil {
			select {
			case job.RespCh <- JobResult{Error: context.Canceled}:
			default:
			}
		}
		return
	default:
	}
	select {
	case s.jobs <- job:
	default:
		s.log.Warn("job queue full, dropping job", "type", job.Type)
		if job.RespCh != nil {
			select {
			case job.RespCh <- JobResult{Error: ErrJobQueueFull}:
			default:
			}
		}
	}
}

func (s *QAService) workerLoop(id int) {
	defer s.wg.Done()
	workerLog := s.log.WithWorker("worker-" + strconv.Itoa(id))
	workerLog.Info("worker started")

	for {
		select {
		case <-s.stopped:
			workerLog.Info("stop signal received, worker exiting")
			return
		case job, ok := <-s.jobs:
			if !ok {
				workerLog.Info("jobs channel closed, worker exiting")
				return
			}
			ctx := job.Ctx
			if ctx == nil {
				ctx = context.Background()
			}
			start := time.Now()
			res := s.handleJob(ctx, job, workerLog)
			duration := time.Since(start)
			ms := float64(duration.Nanoseconds()) / 1e6
			durationStr := fmt.Sprintf("%.1fms", ms)
			if res.Error == nil {
				workerLog.Success(job.Type+" succeeded", "duration", durationStr)
			} else {
				workerLog.Error(res.Error.Error(), "duration", durationStr)
			}
			if job.RespCh != nil {
				select {
				case job.RespCh <- res:
				default:
				}
			}
		}
	}
}

func (s *QAService) handleJob(ctx context.Context, job Job, workerLog logger.Logger) JobResult {
	switch job.Type {
	case "noop":
		return JobResult{Data: nil, Error: nil}
	default:
		return JobResult{Data: nil, Error: errors.New("unknown job type")}
	}
}

func (s *QAService) CreateQuestion(ctx context.Context, text string) (*models.Question, error) {
	s.log.Info("CreateQuestion called", "text", text)

	q := &models.Question{Text: text}
	if err := s.repo.CreateQuestion(ctx, q); err != nil {
		s.log.Error("failed to create question", "error", err)
		return nil, err
	}

	s.log.Success("question created", "id", q.ID)
	return q, nil
}

func (s *QAService) ListQuestions(ctx context.Context) ([]models.Question, error) {
	s.log.Info("ListQuestions called")

	qs, err := s.repo.ListQuestions(ctx)
	if err != nil {
		s.log.Error("failed to list questions", "error", err)
		return nil, err
	}

	s.log.Success("questions listed", "count", len(qs))
	return qs, nil
}

func (s *QAService) GetQuestion(ctx context.Context, id int) (*models.Question, error) {
	s.log.Info("GetQuestion called", "id", id)

	q, err := s.repo.GetQuestionWithAnswers(ctx, id)
	if err != nil {
		if errors.Is(err, repo.ErrNotFound) {
			s.log.Warn("question not found", "id", id)
			return nil, ErrQuestionNotFound
		}
		s.log.Error("failed to get question", "error", err)
		return nil, err
	}

	s.log.Success("question retrieved", "id", q.ID, "answers_count", len(q.Answers))
	return q, nil
}

func (s *QAService) DeleteQuestion(ctx context.Context, id int) error {
	s.log.Info("DeleteQuestion called", "id", id)

	if err := s.repo.DeleteQuestion(ctx, id); err != nil {
		if errors.Is(err, repo.ErrNotFound) {
			s.log.Warn("question not found for deletion", "id", id)
			return ErrQuestionNotFound
		}
		s.log.Error("failed to delete question", "error", err)
		return err
	}

	s.log.Success("question deleted", "id", id)
	return nil
}

func (s *QAService) CreateAnswer(ctx context.Context, questionID int, userID, text string) (*models.Answer, error) {
	s.log.Info("CreateAnswer called", "question_id", questionID, "user_id", userID)

	exists, err := s.repo.QuestionExists(ctx, questionID)
	if err != nil {
		s.log.Error("failed to check question existence", "error", err)
		return nil, err
	}
	if !exists {
		s.log.Warn("question does not exist, cannot create answer", "question_id", questionID)
		return nil, ErrQuestionNotFound
	}

	if strings.TrimSpace(userID) == "" {
		userID = uuid.New().String()
		s.log.Info("generated new user_id", "user_id", userID)
	}
	if strings.TrimSpace(text) == "" {
		s.log.Warn("empty text")
		return nil, errors.New("text required")
	}

	a := &models.Answer{
		QuestionID: questionID,
		UserID:     userID,
		Text:       text,
	}

	if err := s.repo.CreateAnswer(ctx, a); err != nil {
		s.log.Error("failed to create answer", "error", err)
		return nil, err
	}

	s.log.Success("answer created", "id", a.ID, "question_id", questionID)
	return a, nil
}

func (s *QAService) GetAnswer(ctx context.Context, id int) (*models.Answer, error) {
	s.log.Info("GetAnswer called", "id", id)

	a, err := s.repo.GetAnswer(ctx, id)
	if err != nil {
		if errors.Is(err, repo.ErrNotFound) {
			s.log.Warn("answer not found", "id", id)
			return nil, ErrAnswerNotFound
		}
		s.log.Error("failed to get answer", "error", err)
		return nil, err
	}

	s.log.Success("answer retrieved", "id", a.ID, "question_id", a.QuestionID)
	return a, nil
}

func (s *QAService) DeleteAnswer(ctx context.Context, id int) error {
	s.log.Info("DeleteAnswer called", "id", id)

	if err := s.repo.DeleteAnswer(ctx, id); err != nil {
		if errors.Is(err, repo.ErrNotFound) {
			s.log.Warn("answer not found for deletion", "id", id)
			return ErrAnswerNotFound
		}
		s.log.Error("failed to delete answer", "error", err)
		return err
	}

	s.log.Success("answer deleted", "id", id)
	return nil
}
