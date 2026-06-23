package service

import (
	"errors"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"time"

	"liveness-detection/backend/internal/config"
	"liveness-detection/backend/internal/model"
	"liveness-detection/backend/internal/repository"

	"github.com/google/uuid"
)

type VerificationResultDTO struct {
	SessionID  string    `json:"session_id"`
	FaceUUID   string    `json:"face_uuid,omitempty"`
	Fullname   string    `json:"fullname,omitempty"`
	Matched    bool      `json:"matched"`
	Liveness   bool      `json:"liveness"`
	Similarity float32   `json:"similarity_score"`
	ImagePath  string    `json:"image_path"`
	CreatedAt  time.Time `json:"created_at"`
}

type VerificationService interface {
	StartSession() (*model.VerificationSession, error)
	PerformVerification(sessionID string, imgBytes []byte) (*VerificationResultDTO, error)
	GetResult(sessionID string) (*VerificationResultDTO, error)
}

type verificationService struct {
	sessionRepo repository.SessionRepository
	resultRepo  repository.ResultRepository
	faceRepo    repository.FaceRepository
	aiService   FaceAIService
	cfg         *config.Config
	randSource  *rand.Rand
}

func NewVerificationService(
	sessionRepo repository.SessionRepository,
	resultRepo repository.ResultRepository,
	faceRepo repository.FaceRepository,
	aiService FaceAIService,
	cfg *config.Config,
) VerificationService {
	return &verificationService{
		sessionRepo: sessionRepo,
		resultRepo:  resultRepo,
		faceRepo:    faceRepo,
		aiService:   aiService,
		cfg:         cfg,
		randSource:  rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

func (s *verificationService) StartSession() (*model.VerificationSession, error) {
	// Only issue challenges we can actually verify from YuNet's 5-point
	// landmarks. "Blink"/"Open Mouth" are excluded because eyelid/lip aperture
	// is not observable, so they would pass for any still face (a false
	// positive). Every issued challenge now requires a real, detectable gesture.
	challenges := []string{"Turn Left", "Turn Right", "Smile"}
	challenge := challenges[s.randSource.Intn(len(challenges))]

	session := &model.VerificationSession{
		SessionID: uuid.New().String(),
		Challenge: challenge,
		Status:    "PENDING",
		CreatedAt: time.Now(),
	}

	if err := s.sessionRepo.Create(session); err != nil {
		return nil, fmt.Errorf("failed to create session: %w", err)
	}

	return session, nil
}

func (s *verificationService) PerformVerification(sessionID string, imgBytes []byte) (*VerificationResultDTO, error) {
	// 1. Get Session
	session, err := s.sessionRepo.GetByID(sessionID)
	if err != nil {
		return nil, errors.New("verification session not found")
	}

	if session.Status != "PENDING" {
		return nil, fmt.Errorf("verification session already processed with status: %s", session.Status)
	}

	// The client streams a frame roughly every 1.5s. A single frame must NOT be
	// allowed to fail the whole session: the user needs several frames to
	// actually perform the requested gesture. So any frame that does not fully
	// pass is treated as a soft "keep trying" — the session stays PENDING and we
	// return the per-frame result for live UI feedback, without persisting
	// anything. The session is only ever finalized as SUCCESS, here, when both
	// checks pass; otherwise it simply times out on the client side.

	// 2. Perform Liveness Detection. A frame with no detectable face is a soft
	// miss (e.g. user briefly moved out of frame), not a fatal error.
	livenessSuccess, err := s.aiService.VerifyLiveness(imgBytes, session.Challenge)
	if err != nil {
		return &VerificationResultDTO{SessionID: sessionID, Matched: false, Liveness: false}, nil
	}

	// 3. Generate Embedding for Current Face. Same soft-miss handling.
	currEmbedding, err := s.aiService.GenerateEmbedding(imgBytes)
	if err != nil {
		return &VerificationResultDTO{SessionID: sessionID, Matched: false, Liveness: livenessSuccess}, nil
	}

	// 4. Retrieve All Registered Faces
	faces, err := s.faceRepo.GetAll()
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve faces: %w", err)
	}

	var bestFaceUUID string
	var bestScore float32 = 0.0
	var threshold float32 = matchThreshold // SFace's standard cosine-similarity threshold

	// 5. Match current face with registered faces using cosine similarity
	for _, face := range faces {
		score, err := s.aiService.MatchFaces(currEmbedding, face.Embedding)
		if err == nil && score > bestScore {
			bestScore = score
			bestFaceUUID = face.FaceUUID
		}
	}

	matched := bestScore >= threshold && bestFaceUUID != ""

	// 6. Soft miss: this frame didn't fully pass. Keep the session PENDING and
	// return feedback so the client can guide the user and retry next frame.
	if !matched || !livenessSuccess {
		return &VerificationResultDTO{
			SessionID:  sessionID,
			Matched:    matched,
			Liveness:   livenessSuccess,
			Similarity: bestScore,
		}, nil
	}

	// --- From here on the frame fully passed: persist and finalize. ---

	// 7. Ensure upload directory exists
	if err := os.MkdirAll(s.cfg.UploadDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create upload directory: %w", err)
	}

	// 8. Save file
	resultUUID := uuid.New().String()
	fileName := fmt.Sprintf("verify_%s.jpg", resultUUID)
	filePath := filepath.Join(s.cfg.UploadDir, fileName)

	if err := os.WriteFile(filePath, imgBytes, 0644); err != nil {
		return nil, fmt.Errorf("failed to save verification image: %w", err)
	}

	if err := s.sessionRepo.UpdateStatus(sessionID, "SUCCESS"); err != nil {
		_ = os.Remove(filePath)
		return nil, fmt.Errorf("failed to update session status: %w", err)
	}

	// 9. Store Verification Result
	result := &model.VerificationResult{
		SessionID:  sessionID,
		FaceUUID:   bestFaceUUID,
		Matched:    matched,
		Liveness:   livenessSuccess,
		Similarity: bestScore,
		ImagePath:  filePath,
		CreatedAt:  time.Now(),
	}

	if !matched {
		result.FaceUUID = ""
	}

	if err := s.resultRepo.Create(result); err != nil {
		_ = os.Remove(filePath)
		return nil, fmt.Errorf("failed to save verification result: %w", err)
	}

	// Fetch fullname if matched
	fullname := ""
	if matched && bestFaceUUID != "" {
		if face, err := s.faceRepo.GetByUUID(bestFaceUUID); err == nil {
			fullname = face.Fullname
		}
	}

	return &VerificationResultDTO{
		SessionID:  result.SessionID,
		FaceUUID:   result.FaceUUID,
		Fullname:   fullname,
		Matched:    result.Matched,
		Liveness:   result.Liveness,
		Similarity: result.Similarity,
		ImagePath:  result.ImagePath,
		CreatedAt:  result.CreatedAt,
	}, nil
}

func (s *verificationService) GetResult(sessionID string) (*VerificationResultDTO, error) {
	result, err := s.resultRepo.GetBySessionID(sessionID)
	if err != nil {
		return nil, err
	}

	fullname := ""
	if result.Matched && result.FaceUUID != "" {
		if face, err := s.faceRepo.GetByUUID(result.FaceUUID); err == nil {
			fullname = face.Fullname
		}
	}

	return &VerificationResultDTO{
		SessionID:  result.SessionID,
		FaceUUID:   result.FaceUUID,
		Fullname:   fullname,
		Matched:    result.Matched,
		Liveness:   result.Liveness,
		Similarity: result.Similarity,
		ImagePath:  result.ImagePath,
		CreatedAt:  result.CreatedAt,
	}, nil
}
