package stale

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/azlkiniue/dscc/internal/docker"
	"github.com/azlkiniue/dscc/pkg"
)

type fakeAPI struct {
	ids     []string
	inspect map[string]docker.InspectResult
}

func (f *fakeAPI) ListContainers(ctx context.Context) ([]string, error) {
	return f.ids, nil
}

func (f *fakeAPI) InspectContainer(ctx context.Context, id string) (docker.InspectResult, error) {
	v, ok := f.inspect[id]
	if !ok {
		return docker.InspectResult{}, fmt.Errorf("not found")
	}
	return v, nil
}

func (f *fakeAPI) RemoveContainer(ctx context.Context, id string, removeVolumes bool) error {
	return nil
}

func TestComputeSummary_UsesFinishedAt(t *testing.T) {
	now := time.Now()
	finished := now.Add(-2 * time.Hour)
	j := docker.InspectResult{
		ID:      "c1",
		Name:    "/myctr",
		Created: now.Add(-24 * time.Hour).Format(time.RFC3339Nano),
	}
	j.State.FinishedAt = finished.Format(time.RFC3339Nano)
	j.State.Status = "exited"
	j.Config.Image = "busybox"

	cs := ComputeSummary(j)
	if cs.ID != "c1" {
		t.Fatalf("unexpected id: %s", cs.ID)
	}
	if cs.Name != "myctr" {
		t.Fatalf("name not trimmed: %s", cs.Name)
	}
	if cs.Image != "busybox" {
		t.Fatalf("image wrong: %s", cs.Image)
	}
	if !cs.FinishedAt.Equal(finished) {
		t.Fatalf("finished at mismatch: got %v want %v", cs.FinishedAt, finished)
	}
	// Age is time.Since(finished) at call time; compare with small tolerance
	expectedAge := time.Since(finished)
	if diff := cs.Age - expectedAge; diff < -2*time.Second || diff > 2*time.Second {
		t.Fatalf("age off by %v", diff)
	}
}

func TestComputeSummary_FallbackToCreated(t *testing.T) {
	now := time.Now()
	created := now.Add(-48 * time.Hour)
	j := docker.InspectResult{
		ID:      "c2",
		Name:    "/created-only",
		Created: created.Format(time.RFC3339Nano),
	}
	j.State.Status = "created"
	j.Config.Image = "alpine"

	cs := ComputeSummary(j)
	if !cs.FinishedAt.Equal(created) {
		t.Fatalf("expected finished to fallback to created: got %v want %v", cs.FinishedAt, created)
	}
	expectedAge := time.Since(created)
	if diff := cs.Age - expectedAge; diff < -2*time.Second || diff > 2*time.Second {
		t.Fatalf("age off by %v", diff)
	}
}

func TestSortByAge(t *testing.T) {
	a := pkg.ContainerSummary{ID: "a", Name: "a", Age: 10}
	b := pkg.ContainerSummary{ID: "b", Name: "b", Age: 20}
	c := pkg.ContainerSummary{ID: "c", Name: "c", Age: 20}
	list := []pkg.ContainerSummary{a, b, c}
	SortByAge(list)
	// Expect order: b (20, name b), c (20, name c) but name tie-breaker is lexicographic
	if list[0].ID != "b" {
		t.Fatalf("expected b first, got %s", list[0].ID)
	}
	if list[1].ID != "c" && list[2].ID != "a" {
		t.Fatalf("unexpected order: %v", list)
	}
}

func TestFetchNonRunning_FilterAndSort(t *testing.T) {
	now := time.Now()
	ids := []string{"c1", "c2", "c3", "c4"}
	inspect := map[string]docker.InspectResult{}

	// c1: exited 3h ago
	inspect["c1"] = docker.InspectResult{
		ID:      "c1",
		Name:    "/one",
		Created: now.Add(-24 * time.Hour).Format(time.RFC3339Nano),
		State: struct {
			FinishedAt, Status string
			ExitCode           int
		}{
			FinishedAt: now.Add(-3 * time.Hour).Format(time.RFC3339Nano),
			Status:     "exited",
		},
	}

	// c2: never ran, created 24h ago
	inspect["c2"] = docker.InspectResult{
		ID:      "c2",
		Name:    "/two",
		Created: now.Add(-24 * time.Hour).Format(time.RFC3339Nano),
		State: struct {
			FinishedAt, Status string
			ExitCode           int
		}{
			Status: "created",
		},
	}

	// c3: running (should be skipped)
	inspect["c3"] = docker.InspectResult{
		ID:      "c3",
		Name:    "/three",
		Created: now.Add(-1 * time.Hour).Format(time.RFC3339Nano),
		State: struct {
			FinishedAt, Status string
			ExitCode           int
		}{
			Status: "running",
		},
	}

	// c4: exited 10 minutes ago (should be filtered by minAge)
	inspect["c4"] = docker.InspectResult{
		ID:      "c4",
		Name:    "/four",
		Created: now.Add(-2 * time.Hour).Format(time.RFC3339Nano),
		State: struct {
			FinishedAt, Status string
			ExitCode           int
		}{
			FinishedAt: now.Add(-10 * time.Minute).Format(time.RFC3339Nano),
			Status:     "exited",
		},
	}

	api := &fakeAPI{ids: ids, inspect: inspect}
	out, err := FetchNonRunning(context.Background(), api, 1*time.Hour)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if len(out) != 2 {
		t.Fatalf("expected 2 results, got %d", len(out))
	}
	// c2 is oldest (created 24h ago), then c1 (3h ago)
	if out[0].ID != "c2" || out[1].ID != "c1" {
		t.Fatalf("unexpected order: %v", out)
	}
	// names should be trimmed
	if out[0].Name != "two" || out[1].Name != "one" {
		t.Fatalf("unexpected names: %s, %s", out[0].Name, out[1].Name)
	}
}
