package service

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"liveness-detection/backend/internal/config"
	"liveness-detection/backend/internal/model"
	"liveness-detection/backend/internal/repository"

	"github.com/google/uuid"
)

type FaceService interface {
	RegisterFace(fullname string, imgBytes []byte) (*model.Face, error)
	GetAllFaces() ([]model.Face, error)
}

type faceService struct {
	faceRepo  repository.FaceRepository
	aiService FaceAIService
	cfg       *config.Config
}

func NewFaceService(faceRepo repository.FaceRepository, aiService FaceAIService, cfg *config.Config) FaceService {
	return &faceService{
		faceRepo:  faceRepo,
		aiService: aiService,
		cfg:       cfg,
	}
}

func (s *faceService) RegisterFace(fullname string, imgBytes []byte) (*model.Face, error) {
	// 1. Detect face
	hasFace, err := s.aiService.DetectFace(imgBytes)
	if err != nil {
		return nil, fmt.Errorf("face detection failed: %w", err)
	}
	if !hasFace {
		return nil, errors.New("no face detected in the image")
	}

	// 2. Generate face embedding
	embedding, err := s.aiService.GenerateEmbedding(imgBytes)
	if err != nil {
		return nil, fmt.Errorf("failed to generate embedding: %w", err)
	}

	// 3. Ensure upload directory exists
	if err := os.MkdirAll(s.cfg.UploadDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create upload directory: %w", err)
	}

	// 4. Save file
	faceUUID := uuid.New().String()
	fileName := fmt.Sprintf("%s.jpg", faceUUID)
	filePath := filepath.Join(s.cfg.UploadDir, fileName)

	if err := os.WriteFile(filePath, imgBytes, 0644); err != nil {
		return nil, fmt.Errorf("failed to save face image: %w", err)
	}

	// 5. Store record in DB
	face := &model.Face{
		FaceUUID:  faceUUID,
		Fullname:  fullname,
		ImagePath: filePath,
		Embedding: embedding,
		CreatedAt: time.Now(),
	}

	if err := s.faceRepo.Create(face); err != nil {
		// Clean up file if db write fails
		_ = os.Remove(filePath)
		return nil, fmt.Errorf("failed to save face record: %w", err)
	}

	return face, nil
}

func (s *faceService) GetAllFaces() ([]model.Face, error) {
	return s.faceRepo.GetAll()
}
