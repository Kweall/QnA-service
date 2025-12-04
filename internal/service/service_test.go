package service_test

import (
	"context"
	"errors"
	"testing"

	"QnA-service/internal/logger"
	"QnA-service/internal/models"
	"QnA-service/internal/repo"
	"QnA-service/internal/service"
)

type dummyRepo struct {
	questions map[int]*models.Question
	answers   map[int]*models.Answer
	nextQID   int
	nextAID   int
}

func NewDummyRepo() *dummyRepo {
	return &dummyRepo{
		questions: make(map[int]*models.Question),
		answers:   make(map[int]*models.Answer),
		nextQID:   1,
		nextAID:   1,
	}
}

func (m *dummyRepo) CreateQuestion(_ context.Context, q *models.Question) error {
	q.ID = m.nextQID
	m.nextQID++
	m.questions[q.ID] = q
	return nil
}
func (m *dummyRepo) ListQuestions(_ context.Context) ([]models.Question, error) {
	var qs []models.Question
	for _, q := range m.questions {
		qs = append(qs, *q)
	}
	return qs, nil
}
func (m *dummyRepo) GetQuestionWithAnswers(_ context.Context, id int) (*models.Question, error) {
	q, ok := m.questions[id]
	if !ok {
		return nil, repo.ErrNotFound
	}
	return q, nil
}
func (m *dummyRepo) DeleteQuestion(_ context.Context, id int) error {
	if _, ok := m.questions[id]; !ok {
		return repo.ErrNotFound
	}
	delete(m.questions, id)
	return nil
}
func (m *dummyRepo) QuestionExists(_ context.Context, id int) (bool, error) {
	_, ok := m.questions[id]
	return ok, nil
}
func (m *dummyRepo) CreateAnswer(_ context.Context, a *models.Answer) error {
	a.ID = m.nextAID
	m.nextAID++
	m.answers[a.ID] = a
	return nil
}
func (m *dummyRepo) GetAnswer(_ context.Context, id int) (*models.Answer, error) {
	a, ok := m.answers[id]
	if !ok {
		return nil, repo.ErrNotFound
	}
	return a, nil
}
func (m *dummyRepo) DeleteAnswer(_ context.Context, id int) error {
	if _, ok := m.answers[id]; !ok {
		return repo.ErrNotFound
	}
	delete(m.answers, id)
	return nil
}

type dummyLogger struct{}

func (dummyLogger) Info(msg string, _ ...interface{})    {}
func (dummyLogger) Warn(msg string, _ ...interface{})    {}
func (dummyLogger) Error(msg string, _ ...interface{})   {}
func (dummyLogger) Success(msg string, _ ...interface{}) {}
func (dummyLogger) WithWorker(name string) logger.Logger { return dummyLogger{} }

func TestQAService(t *testing.T) {
	dummyRepo := NewDummyRepo()
	svc := service.NewService(dummyRepo, dummyLogger{})

	ctx := context.Background()

	q, err := svc.CreateQuestion(ctx, "What is Go?")
	if err != nil {
		t.Fatal("CreateQuestion failed:", err)
	}

	gotQ, err := svc.GetQuestion(ctx, q.ID)
	if err != nil {
		t.Fatal("GetQuestion failed:", err)
	}
	if gotQ.Text != "What is Go?" {
		t.Errorf("expected text 'What is Go?', got '%s'", gotQ.Text)
	}

	a, err := svc.CreateAnswer(ctx, q.ID, "", "A programming language")
	if err != nil {
		t.Fatal("CreateAnswer failed:", err)
	}

	gotA, err := svc.GetAnswer(ctx, a.ID)
	if err != nil {
		t.Fatal("GetAnswer failed:", err)
	}
	if gotA.Text != "A programming language" {
		t.Errorf("expected text 'A programming language', got '%s'", gotA.Text)
	}

	if err := svc.DeleteAnswer(ctx, a.ID); err != nil {
		t.Fatal("DeleteAnswer failed:", err)
	}

	if err := svc.DeleteQuestion(ctx, q.ID); err != nil {
		t.Fatal("DeleteQuestion failed:", err)
	}

	_, err = svc.GetQuestion(ctx, q.ID)
	if !errors.Is(err, service.ErrQuestionNotFound) {
		t.Errorf("expected ErrQuestionNotFound, got %v", err)
	}

	_, err = svc.CreateAnswer(ctx, q.ID, "", "Text")
	if !errors.Is(err, service.ErrQuestionNotFound) {
		t.Errorf("expected ErrQuestionNotFound, got %v", err)
	}

	_, err = svc.CreateAnswer(ctx, q.ID, "", "")
	if err == nil || err.Error() != "question not found" {
		t.Errorf("expected 'text required' error, got %v", err)
	}
}
