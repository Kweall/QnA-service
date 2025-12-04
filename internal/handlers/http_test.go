package handlers_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"QnA-service/internal/handlers"
	"QnA-service/internal/logger"
	"QnA-service/internal/models"
	"QnA-service/internal/service"

	"github.com/gorilla/mux"
)

type DummyLogger struct{}

func (DummyLogger) Info(msg string, args ...interface{})    {}
func (DummyLogger) Warn(msg string, args ...interface{})    {}
func (DummyLogger) Error(msg string, args ...interface{})   {}
func (DummyLogger) Success(msg string, args ...interface{}) {}
func (DummyLogger) WithWorker(string) logger.Logger         { return DummyLogger{} }

type DummyService struct {
	CreateQuestionFn func(ctx context.Context, text string) (*models.Question, error)
	ListQuestionsFn  func(ctx context.Context) ([]models.Question, error)
	GetQuestionFn    func(ctx context.Context, id int) (*models.Question, error)
	DeleteQuestionFn func(ctx context.Context, id int) error

	CreateAnswerFn func(ctx context.Context, qid int, userID, text string) (*models.Answer, error)
	GetAnswerFn    func(ctx context.Context, id int) (*models.Answer, error)
	DeleteAnswerFn func(ctx context.Context, id int) error
}

func (m *DummyService) CreateQuestion(ctx context.Context, text string) (*models.Question, error) {
	return m.CreateQuestionFn(ctx, text)
}
func (m *DummyService) ListQuestions(ctx context.Context) ([]models.Question, error) {
	return m.ListQuestionsFn(ctx)
}
func (m *DummyService) GetQuestion(ctx context.Context, id int) (*models.Question, error) {
	return m.GetQuestionFn(ctx, id)
}
func (m *DummyService) DeleteQuestion(ctx context.Context, id int) error {
	return m.DeleteQuestionFn(ctx, id)
}
func (m *DummyService) CreateAnswer(ctx context.Context, qid int, userID, text string) (*models.Answer, error) {
	return m.CreateAnswerFn(ctx, qid, userID, text)
}
func (m *DummyService) GetAnswer(ctx context.Context, id int) (*models.Answer, error) {
	return m.GetAnswerFn(ctx, id)
}
func (m *DummyService) DeleteAnswer(ctx context.Context, id int) error {
	return m.DeleteAnswerFn(ctx, id)
}

func TestCreateQuestion(t *testing.T) {
	Dummy := &DummyService{
		CreateQuestionFn: func(ctx context.Context, text string) (*models.Question, error) {
			return &models.Question{ID: 1, Text: text}, nil
		},
	}

	h := handlers.NewHTTPHandler(Dummy, DummyLogger{})

	body := `{"text":"Hello world"}`
	req := httptest.NewRequest(http.MethodPost, "/questions/", bytes.NewBufferString(body))
	rr := httptest.NewRecorder()

	h.Router().ServeHTTP(rr, req)

	if rr.Code != http.StatusCreated {
		t.Fatalf("expected code %d, got %d", http.StatusCreated, rr.Code)
	}

	var q models.Question
	if err := json.Unmarshal(rr.Body.Bytes(), &q); err != nil {
		t.Fatalf("invalid json response: %v", err)
	}

	if q.ID != 1 || q.Text != "Hello world" {
		t.Fatalf("unexpected result: %+v", q)
	}
}

func TestGetQuestionNotFound(t *testing.T) {
	Dummy := &DummyService{
		GetQuestionFn: func(ctx context.Context, id int) (*models.Question, error) {
			return nil, service.ErrQuestionNotFound
		},
	}

	h := handlers.NewHTTPHandler(Dummy, DummyLogger{})

	req := httptest.NewRequest(http.MethodGet, "/questions/5", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "5"})
	rr := httptest.NewRecorder()

	h.Router().ServeHTTP(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rr.Code)
	}
}

func TestCreateAnswer(t *testing.T) {
	Dummy := &DummyService{
		CreateAnswerFn: func(ctx context.Context, qid int, userID, text string) (*models.Answer, error) {
			return &models.Answer{ID: 10, QuestionID: qid, UserID: userID, Text: text}, nil
		},
	}

	h := handlers.NewHTTPHandler(Dummy, DummyLogger{})

	body := `{"user_id": "u-1", "text": "my answer"}`
	req := httptest.NewRequest(http.MethodPost, "/questions/1/answers/", bytes.NewBufferString(body))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rr := httptest.NewRecorder()

	h.Router().ServeHTTP(rr, req)

	if rr.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", rr.Code)
	}

	var a models.Answer
	json.Unmarshal(rr.Body.Bytes(), &a)

	if a.ID != 10 || a.QuestionID != 1 || a.Text != "my answer" {
		t.Fatalf("unexpected answer: %+v", a)
	}
}

func TestCreateAnswerNotFound(t *testing.T) {
	Dummy := &DummyService{
		CreateAnswerFn: func(ctx context.Context, qid int, userID, text string) (*models.Answer, error) {
			return nil, service.ErrQuestionNotFound
		},
	}

	h := handlers.NewHTTPHandler(Dummy, DummyLogger{})

	body := `{"user_id": "u-1", "text": "abc"}`
	req := httptest.NewRequest(http.MethodPost, "/questions/2/answers/", bytes.NewBufferString(body))
	req = mux.SetURLVars(req, map[string]string{"id": "2"})
	rr := httptest.NewRecorder()

	h.Router().ServeHTTP(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rr.Code)
	}
}
