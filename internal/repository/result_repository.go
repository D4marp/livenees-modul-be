package repository

import (
	"liveness-detection/backend/internal/model"

	"gorm.io/gorm"
)

type ResultRepository interface {
	Create(result *model.VerificationResult) error
	GetBySessionID(sessionID string) (*model.VerificationResult, error)
}

type mysqlResultRepository struct {
	db *gorm.DB
}

func NewResultRepository(db *gorm.DB) ResultRepository {
	return &mysqlResultRepository{db: db}
}

func (r *mysqlResultRepository) Create(result *model.VerificationResult) error {
	return r.db.Create(result).Error
}

func (r *mysqlResultRepository) GetBySessionID(sessionID string) (*model.VerificationResult, error) {
	var result model.VerificationResult
	err := r.db.Where("session_id = ?", sessionID).First(&result).Error
	if err != nil {
		return nil, err
	}
	return &result, nil
}
