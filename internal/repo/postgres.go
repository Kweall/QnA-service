package repo

import (
	"context"
	"errors"

	"QnA-service/internal/models"

	"gorm.io/gorm"
)

type Repository interface {
	CreateQuestion(ctx context.Context, q *models.Question) error
	ListQuestions(ctx context.Context) ([]models.Question, error)
	GetQuestionWithAnswers(ctx context.Context, id int) (*models.Question, error)
	DeleteQuestion(ctx context.Context, id int) error
	QuestionExists(ctx context.Context, id int) (bool, error)
	CreateAnswer(ctx context.Context, a *models.Answer) error
	GetAnswer(ctx context.Context, id int) (*models.Answer, error)
	DeleteAnswer(ctx context.Context, id int) error
}

var ErrNotFound = errors.New("not found")

type PostgresRepo struct {
	db *gorm.DB
}

func NewPostgresRepo(db *gorm.DB) *PostgresRepo {
	return &PostgresRepo{db: db}
}

func (r *PostgresRepo) CreateQuestion(ctx context.Context, q *models.Question) error {
	return r.db.WithContext(ctx).Create(q).Error
}

func (r *PostgresRepo) ListQuestions(ctx context.Context) ([]models.Question, error) {
	var qs []models.Question
	err := r.db.WithContext(ctx).Order("created_at asc").Find(&qs).Error
	return qs, err
}

func (r *PostgresRepo) GetQuestionWithAnswers(ctx context.Context, id int) (*models.Question, error) {
	var q models.Question
	err := r.db.WithContext(ctx).Preload("Answers").First(&q, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	return &q, err
}

func (r *PostgresRepo) QuestionExists(ctx context.Context, id int) (bool, error) {
	var exists bool
	err := r.db.WithContext(ctx).Model(&models.Question{}).Select("count(*) > 0").Where("id = ?", id).Find(&exists).Error

	if err != nil {
		return false, err
	}
	return exists, nil
}

func (r *PostgresRepo) DeleteQuestion(ctx context.Context, id int) error {
	res := r.db.WithContext(ctx).Delete(&models.Question{}, "id = ?", id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *PostgresRepo) CreateAnswer(ctx context.Context, a *models.Answer) error {
	return r.db.WithContext(ctx).Create(a).Error
}

func (r *PostgresRepo) GetAnswer(ctx context.Context, id int) (*models.Answer, error) {
	var a models.Answer
	err := r.db.WithContext(ctx).First(&a, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	return &a, err
}

func (r *PostgresRepo) DeleteAnswer(ctx context.Context, id int) error {
	res := r.db.WithContext(ctx).Delete(&models.Answer{}, id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}
