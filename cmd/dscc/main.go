package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/azlkiniue/dscc/internal/docker"
	"github.com/azlkiniue/dscc/internal/stale"
	"github.com/azlkiniue/dscc/internal/tui"
	"github.com/dustin/go-humanize"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	var nonInteractive bool
	var minAgeStr string
	flag.BoolVar(&nonInteractive, "non-interactive", false, "force non-interactive mode")
	flag.StringVar(&minAgeStr, "min-age", "", "minimum age for containers to include (e.g. 24h)")
	flag.Parse()

	var minAge time.Duration
	if minAgeStr != "" {
		d, err := time.ParseDuration(minAgeStr)
		if err != nil {
			fmt.Fprintf(os.Stderr, "invalid --min-age: %v\n", err)
			os.Exit(2)
		}
		minAge = d
	}

	// simple non-interactive behavior: list and exit.
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	cli, err := docker.NewDockerClient()
	if err != nil {
		fmt.Fprintf(os.Stderr, "docker client: %v\n", err)
		os.Exit(1)
	}

	list, err := stale.FetchNonRunning(ctx, cli, minAge)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error listing containers: %v\n", err)
		os.Exit(1)
	}

	// if no containers, just exit
	if len(list) == 0 {
		fmt.Println("no stale containers found")
		return
	}

	// if the non-interactive flag is set, just print the list and exit
	if nonInteractive {
		for _, c := range list {
			id := c.ID
			if len(id) > 12 {
				id = id[:12]
			}
			// Prefer a human-friendly time (e.g. "3 hours ago").
			var ageStr string
			if !c.FinishedAt.IsZero() {
				ageStr = humanize.Time(c.FinishedAt)
			} else if !c.CreatedAt.IsZero() {
				ageStr = humanize.Time(c.CreatedAt)
			} else {
				ageStr = c.Age.String()
			}
			fmt.Printf("%s\t%-20s\t%s\t%s\n", ageStr, c.Name, id, c.Image)
		}
		return
	}
	// launch Bubble Tea TUI
	// start TUI
	ctx2 := context.Background()
	ui := tui.NewModel(ctx2, cli, minAge, list)
	p := tea.NewProgram(ui)
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "tui error: %v\n", err)
		os.Exit(1)
	}
}
