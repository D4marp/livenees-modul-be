package handler

import (
	"io"
	"net/http"

	"liveness-detection/backend/internal/service"
	"liveness-detection/backend/internal/utils"

	"github.com/gin-gonic/gin"
)

type VerificationHandler struct {
	verifService service.VerificationService
}

func NewVerificationHandler(verifService service.VerificationService) *VerificationHandler {
	return &VerificationHandler{verifService: verifService}
}

func (h *VerificationHandler) StartSession(c *gin.Context) {
	session, err := h.verifService.StartSession()
	if err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, false, err.Error(), nil)
		return
	}

	utils.JSONResponse(c, http.StatusOK, true, "verification session started", gin.H{
		"session_id": session.SessionID,
		"challenge":  session.Challenge,
		"status":     session.Status,
	})
}

func (h *VerificationHandler) Verify(c *gin.Context) {
	sessionID := c.PostForm("session_id")
	if sessionID == "" {
		utils.JSONResponse(c, http.StatusBadRequest, false, "session_id is required", nil)
		return
	}

	file, err := c.FormFile("image")
	if err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, false, "image file is required", nil)
		return
	}

	openedFile, err := file.Open()
	if err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, false, "failed to open image", nil)
		return
	}
	defer openedFile.Close()

	imgBytes, err := io.ReadAll(openedFile)
	if err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, false, "failed to read image", nil)
		return
	}

	result, err := h.verifService.PerformVerification(sessionID, imgBytes)
	if err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, false, err.Error(), nil)
		return
	}

	utils.JSONResponse(c, http.StatusOK, true, "verification processed", result)
}

func (h *VerificationHandler) GetResult(c *gin.Context) {
	sessionID := c.Param("id")
	if sessionID == "" {
		utils.JSONResponse(c, http.StatusBadRequest, false, "session ID is required", nil)
		return
	}

	result, err := h.verifService.GetResult(sessionID)
	if err != nil {
		utils.JSONResponse(c, http.StatusNotFound, false, "verification result not found", nil)
		return
	}

	utils.JSONResponse(c, http.StatusOK, true, "verification result retrieved", result)
}
