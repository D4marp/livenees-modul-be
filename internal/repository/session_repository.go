package repository

import (
	"liveness-detection/backend/internal/model"

	"gorm.io/gorm"
)

type SessionRepository interface {
	Create(session *model.VerificationSession) error
	GetByID(sessionID string) (*model.VerificationSession, error)
	UpdateStatus(sessionID string, status string) error
}

type mysqlSessionRepository struct {
	db *gorm.DB
}

func NewSessionRepository(db *gorm.DB) SessionRepository {
	return &mysqlSessionRepository{db: db}
}

func (r *mysqlSessionRepository) Create(session *model.VerificationSession) error {
	return r.db.Create(session).Error
}

func (r *mysqlSessionRepository) GetByID(sessionID string) (*model.VerificationSession, error) {
	var session model.VerificationSession
	err := r.db.Where("session_id = ?", sessionID).First(&session).Error
	if err != nil {
		return nil, err
	}
	return &session, nil
}

func (r *mysqlSessionRepository) UpdateStatus(sessionID string, status string) error {
	return r.db.Model(&model.VerificationSession{}).
		Where("session_id = ?", sessionID).
		Update("status", status).Error
}
