package provisioner

import (
	"context"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/client"
	"github.com/docker/docker/pkg/stdcopy"
)

// DockerProvisioner manages Docker containers for user sessions
type DockerProvisioner struct {
	client *client.Client
}

// NewDockerProvisioner creates a new provisioner connected to the local Docker daemon
func NewDockerProvisioner() (*DockerProvisioner, error) {
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return nil, fmt.Errorf("failed to create docker client: %w", err)
	}
	return &DockerProvisioner{client: cli}, nil
}

// CreateContainer spins up a new container from the given image and returns its ID
func (p *DockerProvisioner) CreateContainer(ctx context.Context, image string, ttlMinutes int) (string, error) {
	// Create a container with resource limits and labels
	resp, err := p.client.ContainerCreate(ctx,
		&container.Config{
			Image:  image,
			Cmd:    []string{"/bin/bash"},   // keep container alive
			Tty:    true,
			Labels: map[string]string{
				"devops-lab":    "true",
				"devops-lab.expires": fmt.Sprintf("%d", time.Now().Add(time.Duration(ttlMinutes)*time.Minute).Unix()),
			},
		},
		&container.HostConfig{
			Resources: container.Resources{
				Memory:   512 * 1024 * 1024, // 512MB
				NanoCPUs: 1_000_000_000,     // 1 CPU
			},
		},
		nil, // networking config
		nil, // platform
		"",  // auto-generate name
	)
	if err != nil {
		return "", fmt.Errorf("failed to create container: %w", err)
	}

	// Start the container
	if err := p.client.ContainerStart(ctx, resp.ID, container.StartOptions{}); err != nil {
		return "", fmt.Errorf("failed to start container: %w", err)
	}

	return resp.ID, nil
}

// DestroyContainer stops and removes a container
func (p *DockerProvisioner) DestroyContainer(ctx context.Context, containerID string) error {
	timeout := 5 // seconds
	stopOpts := container.StopOptions{Timeout: &timeout}
	_ = p.client.ContainerStop(ctx, containerID, stopOpts)
	return p.client.ContainerRemove(ctx, containerID, container.RemoveOptions{Force: true})
}

// ExecInContainer runs a command inside a container and returns the output
// Used for validation (check scripts)
func (p *DockerProvisioner) ExecInContainer(ctx context.Context, containerID string, cmd []string) (string, error) {
	execResp, err := p.client.ContainerExecCreate(ctx, containerID, container.ExecOptions{
		Cmd:          cmd,
		AttachStdout: true,
		AttachStderr: true,
	})
	if err != nil {
		return "", fmt.Errorf("failed to create exec: %w", err)
	}

	attachResp, err := p.client.ContainerExecAttach(ctx, execResp.ID, container.ExecAttachOptions{})
	if err != nil {
		return "", fmt.Errorf("failed to attach to exec: %w", err)
	}
	defer attachResp.Close()

	var stdout, stderr strings.Builder
	_, err = stdcopy.StdCopy(&stdout, &stderr, attachResp.Reader)
	if err != nil && err != io.EOF {
		return "", fmt.Errorf("failed to read exec output: %w", err)
	}

	return stdout.String() + stderr.String(), nil
}

// GetClient returns the underlying Docker client (used by WebSocket handler)
func (p *DockerProvisioner) GetClient() *client.Client {
	return p.client
}
