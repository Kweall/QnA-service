package repo

import (
	"context"
	"testing"

	"QnA-service/internal/models"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func setupTestDB(t *testing.T) *PostgresRepo {
	t.Helper()

	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared&_pragma=foreign_keys(1)"), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open test DB: %v", err)
	}

	if err := db.AutoMigrate(&models.Question{}, &models.Answer{}); err != nil {
		t.Fatalf("failed to migrate test DB: %v", err)
	}

	return NewPostgresRepo(db)
}

func TestQuestionCRUD(t *testing.T) {
	ctx := context.Background()
	repo := setupTestDB(t)

	q := &models.Question{Text: "Test question"}
	if err := repo.CreateQuestion(ctx, q); err != nil {
		t.Fatalf("CreateQuestion failed: %v", err)
	}

	qs, err := repo.ListQuestions(ctx)
	if err != nil {
		t.Fatalf("ListQuestions failed: %v", err)
	}
	if len(qs) != 1 {
		t.Fatalf("expected 1 question, got %d", len(qs))
	}

	q2, err := repo.GetQuestionWithAnswers(ctx, q.ID)
	if err != nil {
		t.Fatalf("GetQuestionWithAnswers failed: %v", err)
	}
	if q2.ID != q.ID {
		t.Fatalf("expected question ID %d, got %d", q.ID, q2.ID)
	}

	exists, err := repo.QuestionExists(ctx, q.ID)
	if err != nil {
		t.Fatalf("QuestionExists failed: %v", err)
	}
	if !exists {
		t.Fatalf("expected question to exist")
	}

	if err := repo.DeleteQuestion(ctx, q.ID); err != nil {
		t.Fatalf("DeleteQuestion failed: %v", err)
	}

	if err := repo.DeleteQuestion(ctx, q.ID); err != ErrNotFound {
		t.Fatalf("expected ErrNotFound for deleted question, got %v", err)
	}
}

func TestAnswerCRUD(t *testing.T) {
	ctx := context.Background()
	repo := setupTestDB(t)

	q := &models.Question{Text: "Question for answer"}
	if err := repo.CreateQuestion(ctx, q); err != nil {
		t.Fatalf("CreateQuestion failed: %v", err)
	}

	a := &models.Answer{
		QuestionID: q.ID,
		UserID:     "user1",
		Text:       "Test answer",
	}
	if err := repo.CreateAnswer(ctx, a); err != nil {
		t.Fatalf("CreateAnswer failed: %v", err)
	}

	a2, err := repo.GetAnswer(ctx, a.ID)
	if err != nil {
		t.Fatalf("GetAnswer failed: %v", err)
	}
	if a2.ID != a.ID || a2.QuestionID != q.ID {
		t.Fatalf("expected answer ID %d and questionID %d, got %d and %d", a.ID, q.ID, a2.ID, a2.QuestionID)
	}

	if err := repo.DeleteAnswer(ctx, a.ID); err != nil {
		t.Fatalf("DeleteAnswer failed: %v", err)
	}

	if err := repo.DeleteAnswer(ctx, a.ID); err != ErrNotFound {
		t.Fatalf("expected ErrNotFound for deleted answer, got %v", err)
	}
}
