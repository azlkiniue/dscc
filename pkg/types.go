package pkg

import "time"

// ContainerSummary is a lightweight summary for display and selection.
type ContainerSummary struct {
	ID         string
	Name       string
	Image      string
	ExitCode   int
	FinishedAt time.Time
	CreatedAt  time.Time
	Age        time.Duration
}
