package handlers

import (
	"net/http"
	"strings"
	"time"

	"devops-lab/models"
	"devops-lab/provisioner"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// ScenarioHandler handles scenario-related API requests
type ScenarioHandler struct {
	provisioner *provisioner.DockerProvisioner
	scenarios   []models.Scenario  // in-memory for now; swap with DB later
	sessions    map[string]*models.Session
}

// NewScenarioHandler creates a handler with seed scenarios
func NewScenarioHandler(p *provisioner.DockerProvisioner) *ScenarioHandler {
	return &ScenarioHandler{
		provisioner: p,
		scenarios: []models.Scenario{
			{
				ID:          "broken-nginx",
				Title:       "Fix the Broken Nginx Server",
				Description: "Nginx is installed but not serving the default page. Find and fix the issue so that `curl localhost` returns a 200 response.",
				Difficulty:  "easy",
				Image:       "devops-lab/broken-nginx:latest",
				CheckCmd:    "curl -s -o /dev/null -w '%{http_code}' http://localhost | grep -q 200",
				TimeLimit:   15,
			},
			{
				ID:          "disk-full",
				Title:       "Clean Up the Full Disk",
				Description: "The server's root partition is over 90%% full. Find the large unnecessary files and free up space so disk usage drops below 80%%.",
				Difficulty:  "easy",
				Image:       "devops-lab/disk-full:latest",
				CheckCmd:    "df / --output=pcent | tail -1 | tr -d ' %%' | awk '{exit ($1 >= 80)}'",
				TimeLimit:   10,
			},
			{
				ID:          "docker-compose-debug",
				Title:       "Debug the Docker Compose Stack",
				Description: "A docker-compose.yml defines a web app with a database. The stack fails to start. Fix the configuration so `docker compose up -d` runs successfully and the app responds on port 8080.",
				Difficulty:  "medium",
				Image:       "devops-lab/docker-debug:latest",
				CheckCmd:    "curl -s -o /dev/null -w '%{http_code}' http://localhost:8080 | grep -q 200",
				TimeLimit:   20,
			},
		},
		sessions: make(map[string]*models.Session),
	}
}

// ListScenarios returns all available scenarios
func (h *ScenarioHandler) ListScenarios(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"scenarios": h.scenarios,
	})
}

// GetScenario returns a single scenario by ID
func (h *ScenarioHandler) GetScenario(c *gin.Context) {
	id := c.Param("id")
	for _, s := range h.scenarios {
		if s.ID == id {
			c.JSON(http.StatusOK, s)
			return
		}
	}
	c.JSON(http.StatusNotFound, gin.H{"error": "scenario not found"})
}

// StartScenario provisions a new environment for the given scenario
func (h *ScenarioHandler) StartScenario(c *gin.Context) {
	id := c.Param("id")

	// Find the scenario
	var scenario *models.Scenario
	for _, s := range h.scenarios {
		if s.ID == id {
			scenario = &s
			break
		}
	}
	if scenario == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "scenario not found"})
		return
	}

	// Provision a container
	containerID, err := h.provisioner.CreateContainer(c.Request.Context(), scenario.Image, scenario.TimeLimit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to provision environment: " + err.Error()})
		return
	}

	// Create a session
	session := &models.Session{
		ID:          uuid.New().String(),
		ScenarioID:  scenario.ID,
		ContainerID: containerID,
		Status:      "running",
		CreatedAt:   time.Now(),
		ExpiresAt:   time.Now().Add(time.Duration(scenario.TimeLimit) * time.Minute),
	}
	h.sessions[session.ID] = session

	c.JSON(http.StatusOK, gin.H{
		"session_id":    session.ID,
		"container_id":  containerID[:12],
		"expires_at":    session.ExpiresAt,
		"ws_url":        "/ws/terminal/" + session.ID,
	})
}

// CheckSolution validates the user's solution by running the check command
func (h *ScenarioHandler) CheckSolution(c *gin.Context) {
	sessionID := c.Param("sessionId")

	session, ok := h.sessions[sessionID]
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "session not found"})
		return
	}

	// Find the scenario
	var scenario *models.Scenario
	for _, s := range h.scenarios {
		if s.ID == session.ScenarioID {
			scenario = &s
			break
		}
	}
	if scenario == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "scenario config missing"})
		return
	}

	// Run the check command inside the container
	output, err := h.provisioner.ExecInContainer(
		c.Request.Context(),
		session.ContainerID,
		[]string{"/bin/bash", "-c", scenario.CheckCmd},
	)
	if err != nil {
		// If the command fails (non-zero exit), the solution is wrong
		c.JSON(http.StatusOK, models.CheckResult{
			Passed:  false,
			Message: "Solution check failed: " + strings.TrimSpace(output),
		})
		return
	}

	session.Status = "completed"
	c.JSON(http.StatusOK, models.CheckResult{
		Passed:  true,
		Message: "Congratulations! Your solution is correct.",
	})
}

// StopSession destroys the environment for a session
func (h *ScenarioHandler) StopSession(c *gin.Context) {
	sessionID := c.Param("sessionId")

	session, ok := h.sessions[sessionID]
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "session not found"})
		return
	}

	if err := h.provisioner.DestroyContainer(c.Request.Context(), session.ContainerID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to stop environment"})
		return
	}

	session.Status = "stopped"
	c.JSON(http.StatusOK, gin.H{"message": "environment stopped"})
}

// GetSession returns the full session (used by WebSocket handler)
func (h *ScenarioHandler) GetSession(sessionID string) *models.Session {
	return h.sessions[sessionID]
}
