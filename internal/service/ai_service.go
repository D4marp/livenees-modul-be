package service

import (
	"errors"
	"fmt"
	"image"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"sync"

	"gocv.io/x/gocv"
)

type FaceAIService interface {
	DetectFace(imageBytes []byte) (bool, error)
	GenerateEmbedding(imageBytes []byte) ([]float32, error)
	VerifyLiveness(imageBytes []byte, challenge string) (bool, error)
	MatchFaces(embedding1, embedding2 []float32) (float32, error)
}

// matchThreshold is SFace's standard cosine-similarity threshold for "same person".
const matchThreshold = 0.363

type openCVFaceAIService struct {
	mu        sync.Mutex
	detector  gocv.FaceDetectorYN
	recognizer gocv.FaceRecognizerSF
}

// NewFaceAIService loads the YuNet face detector and SFace recognizer ONNX
// models shipped alongside this package (internal/service/models) and wires
// them up via gocv/OpenCV's DNN module. No network calls or extra services
// are required at runtime.
func NewFaceAIService() FaceAIService {
	modelsDir, err := findModelsDir()
	if err != nil {
		panic(err)
	}

	detectorPath := filepath.Join(modelsDir, "face_detection_yunet_2023mar.onnx")
	recognizerPath := filepath.Join(modelsDir, "face_recognition_sface_2021dec.onnx")

	detector := gocv.NewFaceDetectorYN(detectorPath, "", image.Pt(320, 320))
	recognizer := gocv.NewFaceRecognizerSF(recognizerPath, "")

	return &openCVFaceAIService{
		detector:   detector,
		recognizer: recognizer,
	}
}

// findModelsDir locates the directory containing the bundled ONNX models.
// It checks (in order): MODELS_DIR env var, a path next to the running
// executable, and the source file's own directory (useful for `go run`/tests).
func findModelsDir() (string, error) {
	candidates := []string{}

	if env := os.Getenv("MODELS_DIR"); env != "" {
		candidates = append(candidates, env)
	}
	if exePath, err := os.Executable(); err == nil {
		candidates = append(candidates, filepath.Join(filepath.Dir(exePath), "internal", "service", "models"))
	}
	if _, thisFile, _, ok := runtime.Caller(0); ok {
		candidates = append(candidates, filepath.Join(filepath.Dir(thisFile), "models"))
	}

	for _, dir := range candidates {
		detector := filepath.Join(dir, "face_detection_yunet_2023mar.onnx")
		recognizer := filepath.Join(dir, "face_recognition_sface_2021dec.onnx")
		if _, err := os.Stat(detector); err != nil {
			continue
		}
		if _, err := os.Stat(recognizer); err != nil {
			continue
		}
		return dir, nil
	}

	return "", fmt.Errorf("face AI models not found, tried: %v (set MODELS_DIR to override)", candidates)
}

// detectedFace bundles the YuNet output row: bbox + 5 landmarks + confidence.
// Row layout (per OpenCV FaceDetectorYN): x, y, w, h,
// right_eye(x,y), left_eye(x,y), nose_tip(x,y), right_mouth(x,y), left_mouth(x,y), score
type detectedFace struct {
	box        image.Rectangle
	rightEye   image.Point
	leftEye    image.Point
	noseTip    image.Point
	rightMouth image.Point
	leftMouth  image.Point
	score      float32
	raw        gocv.Mat // single-row Mat as required by FaceRecognizerSF.AlignCrop
}

func (s *openCVFaceAIService) decode(imageBytes []byte) (gocv.Mat, error) {
	img, err := gocv.IMDecode(imageBytes, gocv.IMReadColor)
	if err != nil {
		return gocv.Mat{}, fmt.Errorf("failed to decode image: %w", err)
	}
	if img.Empty() {
		img.Close()
		return gocv.Mat{}, errors.New("decoded image is empty")
	}
	return img, nil
}

// detectBestFace runs YuNet on img and returns the highest-confidence face.
// Caller must close the returned face's raw Mat.
func (s *openCVFaceAIService) detectBestFace(img gocv.Mat) (*detectedFace, error) {
	s.detector.SetInputSize(image.Pt(img.Cols(), img.Rows()))

	faces := gocv.NewMat()
	defer faces.Close()

	s.detector.Detect(img, &faces)

	if faces.Empty() || faces.Rows() == 0 {
		return nil, nil
	}

	bestRow := 0
	bestScore := faces.GetFloatAt(0, 14)
	for r := 1; r < faces.Rows(); r++ {
		score := faces.GetFloatAt(r, 14)
		if score > bestScore {
			bestScore = score
			bestRow = r
		}
	}

	rowView := faces.RowRange(bestRow, bestRow+1)
	row := rowView.Clone()
	rowView.Close()

	g := func(col int) float32 { return faces.GetFloatAt(bestRow, col) }
	pt := func(xc, yc int) image.Point { return image.Pt(int(g(xc)), int(g(yc))) }

	return &detectedFace{
		box:        image.Rect(int(g(0)), int(g(1)), int(g(0)+g(2)), int(g(1)+g(3))),
		rightEye:   pt(4, 5),
		leftEye:    pt(6, 7),
		noseTip:    pt(8, 9),
		rightMouth: pt(10, 11),
		leftMouth:  pt(12, 13),
		score:      bestScore,
		raw:        row,
	}, nil
}

func (s *openCVFaceAIService) DetectFace(imageBytes []byte) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	img, err := s.decode(imageBytes)
	if err != nil {
		return false, err
	}
	defer img.Close()

	face, err := s.detectBestFace(img)
	if err != nil {
		return false, err
	}
	if face == nil {
		return false, nil
	}
	defer face.raw.Close()

	return true, nil
}

func (s *openCVFaceAIService) GenerateEmbedding(imageBytes []byte) ([]float32, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	img, err := s.decode(imageBytes)
	if err != nil {
		return nil, err
	}
	defer img.Close()

	face, err := s.detectBestFace(img)
	if err != nil {
		return nil, err
	}
	if face == nil {
		return nil, errors.New("no face detected in the image")
	}
	defer face.raw.Close()

	aligned := gocv.NewMat()
	defer aligned.Close()
	s.recognizer.AlignCrop(img, face.raw, &aligned)

	feature := gocv.NewMat()
	defer feature.Close()
	s.recognizer.Feature(aligned, &feature)

	cols := feature.Cols()
	embedding := make([]float32, cols)
	for i := 0; i < cols; i++ {
		embedding[i] = feature.GetFloatAt(0, i)
	}

	return embedding, nil
}

// VerifyLiveness uses the geometry of YuNet's 5-point facial landmarks to
// check that the submitted frame plausibly satisfies the given challenge.
// This is a lightweight heuristic (no temporal/video signal is available,
// since the client only ever submits a single still frame) rather than a
// full anti-spoofing model: it rejects frames with no face, and for
// pose/expression challenges it checks that the landmark geometry actually
// matches the requested pose/expression instead of always returning true.
func (s *openCVFaceAIService) VerifyLiveness(imageBytes []byte, challenge string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	img, err := s.decode(imageBytes)
	if err != nil {
		return false, err
	}
	defer img.Close()

	face, err := s.detectBestFace(img)
	if err != nil {
		return false, err
	}
	if face == nil {
		return false, errors.New("no face detected in the image")
	}
	defer face.raw.Close()

	if face.score < 0.3 {
		return false, nil
	}

	faceWidth := float64(face.box.Dx())
	if faceWidth <= 0 {
		return false, errors.New("invalid face bounding box")
	}

	eyeMidX := float64(face.rightEye.X+face.leftEye.X) / 2
	noseOffset := (float64(face.noseTip.X) - eyeMidX) / faceWidth

	mouthWidth := math.Hypot(
		float64(face.leftMouth.X-face.rightMouth.X),
		float64(face.leftMouth.Y-face.rightMouth.Y),
	)
	mouthWidthRatio := mouthWidth / faceWidth

	// The client submits a frame every ~1.2s and any single passing frame
	// within the window succeeds, so thresholds aim for a clear-but-natural
	// deliberate gesture: easy enough for a real user, but NOT satisfied by a
	// motionless face (which would be a false positive).
	switch challenge {
	case "Turn Left":
		// Nose shifts toward the camera's right (positive X) when the
		// subject turns their head to their own left.
		return noseOffset > 0.06, nil
	case "Turn Right":
		return noseOffset < -0.06, nil
	case "Smile":
		// A smile noticeably widens the mouth relative to the face width.
		return mouthWidthRatio > 0.42, nil
	default:
		// Unknown / unverifiable challenge: fail closed rather than letting a
		// still face pass. (Blink/Open Mouth are no longer issued.)
		return false, nil
	}
}

func (s *openCVFaceAIService) MatchFaces(embedding1, embedding2 []float32) (float32, error) {
	if len(embedding1) != len(embedding2) || len(embedding1) == 0 {
		return 0.0, errors.New("mismatched embedding dimensions")
	}

	var dotProduct, normA, normB float64
	for i := range embedding1 {
		a, b := float64(embedding1[i]), float64(embedding2[i])
		dotProduct += a * b
		normA += a * a
		normB += b * b
	}

	if normA == 0 || normB == 0 {
		return 0.0, nil
	}

	similarity := dotProduct / (math.Sqrt(normA) * math.Sqrt(normB))
	return float32(similarity), nil
}
