package main

import (
	"log"

	"devops-lab/handlers"
	"devops-lab/provisioner"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	// Initialize Docker provisioner
	prov, err := provisioner.NewDockerProvisioner()
	if err != nil {
		log.Fatalf("Failed to connect to Docker: %v", err)
	}
	log.Println("✅ Connected to Docker daemon")

	// Initialize handlers
	scenarioHandler := handlers.NewScenarioHandler(prov)
	terminalHandler := handlers.NewTerminalHandler(prov, scenarioHandler)

	// Setup Gin router
	r := gin.Default()

	// CORS for frontend dev server
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173", "http://localhost:3000"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		AllowCredentials: true,
	}))

	// API routes
	api := r.Group("/api")
	{
		api.GET("/scenarios", scenarioHandler.ListScenarios)
		api.GET("/scenarios/:id", scenarioHandler.GetScenario)
		api.POST("/scenarios/:id/start", scenarioHandler.StartScenario)
		api.POST("/sessions/:sessionId/check", scenarioHandler.CheckSolution)
		api.DELETE("/sessions/:sessionId", scenarioHandler.StopSession)
	}

	// WebSocket terminal endpoint
	r.GET("/ws/terminal/:sessionId", terminalHandler.HandleWebSocket)

	log.Println("🚀 DevOps Lab API server starting on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
