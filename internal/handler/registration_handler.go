package handler

import (
	"io"
	"net/http"

	"liveness-detection/backend/internal/service"
	"liveness-detection/backend/internal/utils"

	"github.com/gin-gonic/gin"
)

type RegistrationHandler struct {
	faceService service.FaceService
}

func NewRegistrationHandler(faceService service.FaceService) *RegistrationHandler {
	return &RegistrationHandler{faceService: faceService}
}

func (h *RegistrationHandler) Register(c *gin.Context) {
	fullname := c.PostForm("fullname")
	if fullname == "" {
		utils.JSONResponse(c, http.StatusBadRequest, false, "fullname is required", nil)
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

	face, err := h.faceService.RegisterFace(fullname, imgBytes)
	if err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, false, err.Error(), nil)
		return
	}

	utils.JSONResponse(c, http.StatusOK, true, "registration successful", gin.H{
		"face_uuid":  face.FaceUUID,
		"fullname":   face.Fullname,
		"image_path": face.ImagePath,
	})
}
