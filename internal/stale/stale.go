package stale

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/azlkiniue/dscc/internal/docker"
	"github.com/azlkiniue/dscc/pkg"
)

func parseDockerTime(s string) (time.Time, error) {
	if s == "" || s == "0001-01-01T00:00:00Z" {
		return time.Time{}, fmt.Errorf("zero time")
	}
	return time.Parse(time.RFC3339Nano, s)
}

func ComputeSummary(j docker.InspectResult) pkg.ContainerSummary {
	var finished time.Time
	if t, err := parseDockerTime(j.State.FinishedAt); err == nil {
		finished = t
	} else if t, err := time.Parse(time.RFC3339Nano, j.Created); err == nil {
		finished = t
	}
	age := time.Since(finished)
	img := j.Config.Image
	name := strings.TrimPrefix(j.Name, "/")
	var created time.Time
	if t, err := time.Parse(time.RFC3339Nano, j.Created); err == nil {
		created = t
	}
	cs := pkg.ContainerSummary{
		ID:         j.ID,
		Name:       name,
		Image:      img,
		FinishedAt: finished,
		CreatedAt:  created,
		Age:        age,
	}
	return cs
}

func SortByAge(list []pkg.ContainerSummary) {
	sort.Slice(list, func(i, j int) bool {
		if list[i].Age == list[j].Age {
			return list[i].Name < list[j].Name
		}
		return list[i].Age > list[j].Age
	})
}

// FetchNonRunning lists non-running containers and returns sorted summaries.
func FetchNonRunning(ctx context.Context, api docker.DockerAPI, minAge time.Duration) ([]pkg.ContainerSummary, error) {
	ids, err := api.ListContainers(ctx)
	if err != nil {
		return nil, err
	}
	var out []pkg.ContainerSummary
	for _, id := range ids {
		j, err := api.InspectContainer(ctx, id)
		if err != nil {
			// ignore inspect errors for now
			continue
		}
		// skip running
		if strings.ToLower(j.State.Status) == "running" || strings.ToLower(j.State.Status) == "up" {
			continue
		}
		s := ComputeSummary(j)
		if minAge > 0 && s.Age < minAge {
			continue
		}
		out = append(out, s)
	}
	SortByAge(out)
	return out, nil
}
