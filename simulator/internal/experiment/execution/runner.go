// Package execution runs simulations and records experiment metadata.
package execution

import (
	"context"
	"time"

	"load-balancer/internal/experiment/simulation"
)

// Observer owns a calendar outside DES. Observations run after all model events
// at that timestamp, and must only hand detached values to background workers.
type Observer interface {
	NextObservation() (time.Duration, bool)
	Observe(time.Duration)
}

// RunWorld owns real-time pacing and cancellation. World owns all
// virtual events; publishing observes it synchronously on this same goroutine.
func RunWorld(
	ctx context.Context,
	world *simulation.World,
	publish func() error,
	observers ...Observer,
) error {
	return runWorldWithPacing(ctx, world, publish, false, observers...)
}

// Headless execution changes pacing without editing the admitted configuration.
func RunUnpacedWorld(ctx context.Context, world *simulation.World, observers ...Observer) error {
	return runWorldWithPacing(ctx, world, nil, true, observers...)
}

func runWorldWithPacing(
	ctx context.Context,
	world *simulation.World,
	publish func() error,
	unpaced bool,
	observers ...Observer,
) error {
	wallStart := time.Now()
	execution := world.Info()
	if unpaced {
		execution.Speed = 0
	}
	nextSnapshot := wallStart.Add(execution.SnapshotInterval)
	world.PollControlPlane(wallStart)

	for {
		if err := ctx.Err(); err != nil {
			return err
		}

		// Unpaced runs can reach the end immediately. Playback only allows
		// virtual time already covered by elapsed real time and the chosen speed.
		until := world.EndTime()
		if execution.Speed > 0 {
			allowed := float64(time.Since(wallStart)) * execution.Speed
			if allowed < float64(until) {
				until = time.Duration(allowed)
			}
		}

		modelUntil := until
		// Do not let an observation move the model's event-limit failure into an
		// idle gap. The ordinary engine call remains responsible for that error.
		budgetExhausted := world.ModelEventBudgetExhausted()
		if !budgetExhausted {
			for _, observer := range observers {
				if at, pending := observer.NextObservation(); pending && at <= until {
					until = max(world.Now(), at)
				}
			}
		}
		reached, err := world.AdvanceBatch(ctx, until)
		if err != nil {
			world.SampleTraffic()
			return err
		}
		if reached && world.ObservationBoundaryComplete() {
			for _, observer := range observers {
				observer.Observe(world.Now())
			}
		}
		finished := reached && until == world.EndTime()
		decisionRequested := false
		if !finished {
			decisionRequested = world.PollControlPlane(time.Now())
		}
		snapshotDue := publish != nil && !time.Now().Before(nextSnapshot)
		if finished || snapshotDue {
			world.SampleTraffic()
		}
		if publish != nil && (finished || snapshotDue) {
			if err := publish(); err != nil {
				return err
			}
			// Slow publication does not build a backlog of missed refreshes.
			nextSnapshot = time.Now().Add(execution.SnapshotInterval)
		}
		if finished {
			return nil
		}
		if decisionRequested || !reached || execution.Speed == 0 || until < modelUntil {
			continue
		}

		// Playback waits at most 10 real ms before checking progress again.
		// Stop wakes it sooner, even with a very long UI interval.
		delay := 10 * time.Millisecond
		remaining := float64(world.EndTime()-world.Now()) / execution.Speed
		if remaining < float64(delay) {
			delay = time.Duration(remaining)
		}
		if publish != nil {
			delay = min(delay, time.Until(nextSnapshot))
		}
		timer := time.NewTimer(max(0, delay))
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
}
