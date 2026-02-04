package docker

import (
	"context"
	"fmt"
	"os"
	"time"

	containerTypes "github.com/docker/docker/api/types/container"
	dockerclient "github.com/docker/docker/client"
)

// InspectResult mirrors subset of fields we need from SDK inspect response.
type InspectResult struct {
	ID      string
	Name    string
	Created string
	Config  struct{ Image string }
	State   struct {
		FinishedAt, Status string
		ExitCode           int
	}
}

// DockerAPI defines the minimal methods used by the rest of the program.
type DockerAPI interface {
	ListContainers(ctx context.Context) ([]string, error)
	InspectContainer(ctx context.Context, id string) (InspectResult, error)
	RemoveContainer(ctx context.Context, id string, removeVolumes bool) error
}

type sdkClient struct{ c *dockerclient.Client }

// NewDockerClient creates an SDK-backed client and verifies daemon reachability.
func NewDockerClient() (DockerAPI, error) {
	cli, err := dockerclient.NewClientWithOpts(dockerclient.FromEnv, dockerclient.WithAPIVersionNegotiation())
	if err != nil {
		return nil, fmt.Errorf("failed to create docker client from environment: %w", err)
	}

	// Verify the daemon is reachable with a short timeout to provide a helpful error.
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if _, err := cli.Ping(ctx); err != nil {
		return nil, fmt.Errorf("cannot connect to Docker daemon (DOCKER_HOST=%q). Ensure the Docker daemon is running and the current user can access the Docker socket or set DOCKER_HOST appropriately. underlying error: %w", os.Getenv("DOCKER_HOST"), err)
	}

	return &sdkClient{c: cli}, nil
}

func (s *sdkClient) ListContainers(ctx context.Context) ([]string, error) {
	list, err := s.c.ContainerList(ctx, containerTypes.ListOptions{All: true})
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(list))
	for _, c := range list {
		ids = append(ids, c.ID)
	}
	return ids, nil
}

func (s *sdkClient) InspectContainer(ctx context.Context, id string) (InspectResult, error) {
	resp, _, err := s.c.ContainerInspectWithRaw(ctx, id, false)
	if err != nil {
		return InspectResult{}, err
	}
	var r InspectResult
	r.ID = resp.ID
	r.Name = resp.Name
	r.Created = resp.Created
	if resp.Config != nil {
		r.Config.Image = resp.Config.Image
	}
	r.State.FinishedAt = resp.State.FinishedAt
	r.State.Status = resp.State.Status
	r.State.ExitCode = resp.State.ExitCode
	return r, nil
}

func (s *sdkClient) RemoveContainer(ctx context.Context, id string, removeVolumes bool) error {
	opts := containerTypes.RemoveOptions{RemoveVolumes: removeVolumes}
	return s.c.ContainerRemove(ctx, id, opts)
}
