package model

import (
	"time"
)

type VerificationSession struct {
	ID        uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	SessionID string    `gorm:"column:session_id;type:varchar(36);not null;unique" json:"session_id"`
	Challenge string    `gorm:"column:challenge;type:varchar(50);not null" json:"challenge"`
	Status    string    `gorm:"column:status;type:varchar(50);not null;default:'PENDING'" json:"status"`
	CreatedAt time.Time `gorm:"column:created_at;default:CURRENT_TIMESTAMP" json:"created_at"`
}

func (VerificationSession) TableName() string {
	return "verification_sessions"
}
