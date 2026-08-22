package metrics

import "sync"

type Registry struct {
	mu       sync.Mutex
	counters map[string]int64
}

func NewRegistry() *Registry        { return &Registry{counters: map[string]int64{}} }
func (r *Registry) Inc(name string) { r.mu.Lock(); defer r.mu.Unlock(); r.counters[name]++ }
func (r *Registry) Add(name string, value int64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.counters[name] += value
}
func (r *Registry) Get(name string) int64 { r.mu.Lock(); defer r.mu.Unlock(); return r.counters[name] }
func (r *Registry) Snapshot() map[string]int64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make(map[string]int64, len(r.counters))
	for k, v := range r.counters {
		out[k] = v
	}
	return out
}
