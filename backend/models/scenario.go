package models

import "time"

// Scenario represents a practice scenario (e.g., "Fix broken Nginx")
type Scenario struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Difficulty  string `json:"difficulty"` // easy, medium, hard
	Image       string `json:"image"`      // Docker image name
	CheckCmd    string `json:"check_cmd"`  // Command to validate the solution
	TimeLimit   int    `json:"time_limit"` // Minutes
}

// Session represents an active user environment
type Session struct {
	ID          string    `json:"id"`
	ScenarioID  string    `json:"scenario_id"`
	ContainerID string    `json:"container_id"`
	Status      string    `json:"status"` // creating, running, completed, expired
	CreatedAt   time.Time `json:"created_at"`
	ExpiresAt   time.Time `json:"expires_at"`
}

// CheckResult is the outcome of running a validation script
type CheckResult struct {
	Passed  bool   `json:"passed"`
	Message string `json:"message"`
}
