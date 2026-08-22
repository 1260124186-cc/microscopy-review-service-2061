package service

import (
	"context"
	"example.com/microscopy-review-service/internal/audit"
	"example.com/microscopy-review-service/internal/clock"
	"example.com/microscopy-review-service/internal/metrics"
	"example.com/microscopy-review-service/internal/model"
	"example.com/microscopy-review-service/internal/store"
)

type Application struct {
	repo    *store.MemoryRepository
	events  *audit.EventLog
	metrics *metrics.Registry
	clock   clock.Clock
}

func NewApplication(repo *store.MemoryRepository, events *audit.EventLog, registry *metrics.Registry) *Application {
	catalogUse(nil)
	return &Application{repo: repo, events: events, metrics: registry, clock: clock.System{}}
}
func (a *Application) Repository() *store.MemoryRepository { return a.repo }
func (a *Application) Metrics() *metrics.Registry          { return a.metrics }
func (a *Application) contextOK(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		return nil
	}
}
func (a *Application) record(kind, id, detail string) {
	a.events.Add(kind, id, detail)
	a.metrics.Inc("event." + kind)
}
func (a *Application) Events() []audit.Event    { return a.events.List() }
func (a *Application) Snapshot() store.Snapshot { return a.repo.Snapshot() }
func (a *Application) validateSessionState(session model.ReviewSession) error {
	if !session.State.Valid() {
		return model.ErrInvalid
	}
	return nil
}
