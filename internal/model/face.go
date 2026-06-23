package model

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"
)

type FaceEmbedding []float32

func (fe FaceEmbedding) Value() (driver.Value, error) {
	if len(fe) == 0 {
		return "[]", nil
	}
	bytes, err := json.Marshal(fe)
	if err != nil {
		return nil, err
	}
	return string(bytes), nil
}

func (fe *FaceEmbedding) Scan(value interface{}) error {
	if value == nil {
		*fe = FaceEmbedding{}
		return nil
	}
	var bytes []byte
	switch v := value.(type) {
	case []byte:
		bytes = v
	case string:
		bytes = []byte(v)
	default:
		return fmt.Errorf("failed to scan face embedding, unsupported type: %T", value)
	}
	return json.Unmarshal(bytes, fe)
}

type Face struct {
	ID        uint          `gorm:"primaryKey;autoIncrement" json:"id"`
	FaceUUID  string        `gorm:"column:face_uuid;type:varchar(36);not null;unique" json:"face_uuid"`
	Fullname  string        `gorm:"column:fullname;type:varchar(255);not null" json:"fullname"`
	ImagePath string        `gorm:"column:image_path;type:varchar(255);not null" json:"image_path"`
	Embedding FaceEmbedding `gorm:"column:embedding;type:text;not null" json:"embedding"`
	CreatedAt time.Time     `gorm:"column:created_at;default:CURRENT_TIMESTAMP" json:"created_at"`
}

func (Face) TableName() string {
	return "faces"
}
