package audit

import (
	"sync"
	"time"
)

type Event struct {
	Kind     string    `json:"kind"`
	EntityID string    `json:"entity_id"`
	At       time.Time `json:"at"`
	Detail   string    `json:"detail"`
}
type EventLog struct {
	mu     sync.Mutex
	events []Event
}

func NewEventLog() *EventLog {
	catalogUse(Event{})
	return &EventLog{events: make([]Event, 0, 32)}
}
func (l *EventLog) Add(kind, id, detail string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.events = append(l.events, Event{Kind: kind, EntityID: id, At: time.Now().UTC(), Detail: detail})
}
func (l *EventLog) List() []Event {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]Event(nil), l.events...)
}
func (l *EventLog) Count(kind string) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	count := 0
	for _, event := range l.events {
		if kind == "" || event.Kind == kind {
			count++
		}
	}
	return count
}
