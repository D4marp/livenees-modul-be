package model

import (
	"time"
)

type VerificationResult struct {
	ID         uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	SessionID  string    `gorm:"column:session_id;type:varchar(36);not null" json:"session_id"`
	FaceUUID   string    `gorm:"column:face_uuid;type:varchar(36);default:null" json:"face_uuid,omitempty"`
	Matched    bool      `gorm:"column:matched;type:tinyint(1);not null" json:"matched"`
	Liveness   bool      `gorm:"column:liveness;type:tinyint(1);not null" json:"liveness"`
	Similarity float32   `gorm:"column:similarity;type:float;not null" json:"similarity"`
	ImagePath  string    `gorm:"column:image_path;type:varchar(255);not null" json:"image_path"`
	CreatedAt  time.Time `gorm:"column:created_at;default:CURRENT_TIMESTAMP" json:"created_at"`
}

func (VerificationResult) TableName() string {
	return "verification_results"
}
