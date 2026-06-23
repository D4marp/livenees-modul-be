package service

import (
	"errors"
	"os"
	"testing"

	"liveness-detection/backend/internal/config"
	"liveness-detection/backend/internal/model"
)

type fakeFaceRepository struct {
	created *model.Face
}

func (r *fakeFaceRepository) Create(face *model.Face) error {
	r.created = face
	return nil
}

func (r *fakeFaceRepository) GetByUUID(uuid string) (*model.Face, error) {
	if r.created != nil && r.created.FaceUUID == uuid {
		return r.created, nil
	}
	return nil, errors.New("face not found")
}

func (r *fakeFaceRepository) GetAll() ([]model.Face, error) {
	if r.created == nil {
		return nil, nil
	}
	return []model.Face{*r.created}, nil
}

type fakeFaceAIService struct {
	hasFace bool
}

func (s fakeFaceAIService) DetectFace([]byte) (bool, error) {
	return s.hasFace, nil
}

func (s fakeFaceAIService) GenerateEmbedding([]byte) ([]float32, error) {
	return []float32{1, 0, 0}, nil
}

func (s fakeFaceAIService) VerifyLiveness([]byte, string) (bool, error) {
	return true, nil
}

func (s fakeFaceAIService) MatchFaces([]float32, []float32) (float32, error) {
	return 1, nil
}

func TestRegisterFaceStoresRecordAndImage(t *testing.T) {
	t.Parallel()

	uploadDir := t.TempDir()
	repo := &fakeFaceRepository{}
	svc := NewFaceService(repo, fakeFaceAIService{hasFace: true}, &config.Config{
		UploadDir: uploadDir,
	})

	face, err := svc.RegisterFace("Damar", []byte("valid image bytes for liveness registration"))
	if err != nil {
		t.Fatalf("RegisterFace returned error: %v", err)
	}

	if repo.created == nil {
		t.Fatal("expected face record to be created")
	}
	if face.FaceUUID == "" {
		t.Fatal("expected generated face UUID")
	}
	if face.Fullname != "Damar" {
		t.Fatalf("expected fullname Damar, got %q", face.Fullname)
	}
	if _, err := os.Stat(face.ImagePath); err != nil {
		t.Fatalf("expected saved image file: %v", err)
	}
}

func TestRegisterFaceRejectsImageWithoutFace(t *testing.T) {
	t.Parallel()

	repo := &fakeFaceRepository{}
	svc := NewFaceService(repo, fakeFaceAIService{hasFace: false}, &config.Config{
		UploadDir: t.TempDir(),
	})

	if _, err := svc.RegisterFace("Damar", []byte("valid image bytes")); err == nil {
		t.Fatal("expected error when no face is detected")
	}
	if repo.created != nil {
		t.Fatal("expected no face record to be created")
	}
}
