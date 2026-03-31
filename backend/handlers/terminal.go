package handlers

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"devops-lab/provisioner"

	"github.com/docker/docker/api/types/container"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins in dev; restrict in production
	},
}

// TerminalHandler bridges browser WebSocket ↔ Docker exec PTY
type TerminalHandler struct {
	provisioner    *provisioner.DockerProvisioner
	scenarioHandler *ScenarioHandler
}

// NewTerminalHandler creates a new terminal WebSocket handler
func NewTerminalHandler(p *provisioner.DockerProvisioner, sh *ScenarioHandler) *TerminalHandler {
	return &TerminalHandler{
		provisioner:    p,
		scenarioHandler: sh,
	}
}

// HandleWebSocket upgrades the HTTP connection and bridges it to the container
func (h *TerminalHandler) HandleWebSocket(c *gin.Context) {
	sessionID := c.Param("sessionId")

	// Look up the session to get the container ID
	session := h.scenarioHandler.GetSession(sessionID)
	if session == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "session not found"})
		return
	}

	if session.Status != "running" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "session is not running"})
		return
	}

	// Upgrade to WebSocket
	ws, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("WebSocket upgrade failed: %v", err)
		return
	}
	defer ws.Close()

	log.Printf("WebSocket connected for session %s (container: %s)", sessionID, session.ContainerID[:12])

	// Create an exec instance in the container with a PTY
	ctx := context.Background()
	dockerClient := h.provisioner.GetClient()

	execResp, err := dockerClient.ContainerExecCreate(ctx, session.ContainerID, container.ExecOptions{
		Cmd:          []string{"/bin/bash"},
		Tty:          true,
		AttachStdin:  true,
		AttachStdout: true,
		AttachStderr: true,
	})
	if err != nil {
		log.Printf("Failed to create exec: %v", err)
		ws.WriteMessage(websocket.TextMessage, []byte(fmt.Sprintf("Error: %v\r\n", err)))
		return
	}

	// Attach to the exec instance
	attachResp, err := dockerClient.ContainerExecAttach(ctx, execResp.ID, container.ExecAttachOptions{
		Tty: true,
	})
	if err != nil {
		log.Printf("Failed to attach to exec: %v", err)
		ws.WriteMessage(websocket.TextMessage, []byte(fmt.Sprintf("Error: %v\r\n", err)))
		return
	}
	defer attachResp.Close()

	// --- Bidirectional copy ---

	// Container → Browser (read from PTY, write to WebSocket)
	done := make(chan struct{})
	go func() {
		defer close(done)
		buf := make([]byte, 4096)
		for {
			n, err := attachResp.Reader.Read(buf)
			if err != nil {
				log.Printf("Container read error: %v", err)
				return
			}
			if err := ws.WriteMessage(websocket.BinaryMessage, buf[:n]); err != nil {
				log.Printf("WebSocket write error: %v", err)
				return
			}
		}
	}()

	// Browser → Container (read from WebSocket, write to PTY stdin)
	go func() {
		for {
			_, msg, err := ws.ReadMessage()
			if err != nil {
				log.Printf("WebSocket read error: %v", err)
				attachResp.Conn.Close()
				return
			}
			if _, err := attachResp.Conn.Write(msg); err != nil {
				log.Printf("Container write error: %v", err)
				return
			}
		}
	}()

	// Wait until the container stream ends
	<-done
	log.Printf("WebSocket session ended for %s", sessionID)
}
