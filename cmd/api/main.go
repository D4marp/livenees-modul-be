package main

import (
	"log"

	"liveness-detection/backend/internal/config"
	"liveness-detection/backend/internal/database"
	"liveness-detection/backend/internal/handler"
	"liveness-detection/backend/internal/repository"
	"liveness-detection/backend/internal/routes"
	"liveness-detection/backend/internal/service"
)

func main() {
	// 1. Load Configurations
	cfg := config.LoadConfig()

	// 2. Initialize Database Connection
	db, err := database.InitDB(cfg)
	if err != nil {
		log.Fatalf("Fatal error setting up database: %v", err)
	}

	// 3. Instantiate Repositories
	faceRepo := repository.NewFaceRepository(db)
	sessionRepo := repository.NewSessionRepository(db)
	resultRepo := repository.NewResultRepository(db)

	// 4. Instantiate Face AI Service
	aiService := service.NewFaceAIService()

	// 5. Instantiate Business Services
	faceService := service.NewFaceService(faceRepo, aiService, cfg)
	verifService := service.NewVerificationService(sessionRepo, resultRepo, faceRepo, aiService, cfg)

	// 6. Instantiate Handlers
	regHandler := handler.NewRegistrationHandler(faceService)
	verHandler := handler.NewVerificationHandler(verifService)

	// 7. Initialize Routes and Engine
	router := routes.SetupRouter(regHandler, verHandler, cfg.UploadDir)

	// 8. Run Server
	log.Printf("Server starting and listening on port %s", cfg.Port)
	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatalf("Server failed to run: %v", err)
	}
}
