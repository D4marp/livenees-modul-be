package repository

import (
	"liveness-detection/backend/internal/model"

	"gorm.io/gorm"
)

type FaceRepository interface {
	Create(face *model.Face) error
	GetByUUID(uuid string) (*model.Face, error)
	GetAll() ([]model.Face, error)
}

type mysqlFaceRepository struct {
	db *gorm.DB
}

func NewFaceRepository(db *gorm.DB) FaceRepository {
	return &mysqlFaceRepository{db: db}
}

func (r *mysqlFaceRepository) Create(face *model.Face) error {
	return r.db.Create(face).Error
}

func (r *mysqlFaceRepository) GetByUUID(uuid string) (*model.Face, error) {
	var face model.Face
	err := r.db.Where("face_uuid = ?", uuid).First(&face).Error
	if err != nil {
		return nil, err
	}
	return &face, nil
}

func (r *mysqlFaceRepository) GetAll() ([]model.Face, error) {
	var faces []model.Face
	err := r.db.Find(&faces).Error
	if err != nil {
		return nil, err
	}
	return faces, nil
}
