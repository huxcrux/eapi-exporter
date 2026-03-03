package collector

import (
	"context"
	"fmt"
	"sort"
	"sync"

	"github.com/aristanetworks/goeapi"
	"github.com/prometheus/client_golang/prometheus"
)

// Collector defines the interface that all metric collectors must implement.
type Collector interface {
	// Name returns the collector's unique name (used in ?modules= param).
	Name() string
	// Describe returns a human-readable description of what this collector does.
	Describe() string
	// Collect gathers metrics from the switch and sends them to the channel.
	Collect(ctx context.Context, node *goeapi.Node, ch chan<- prometheus.Metric) error
}

// Factory is a function that creates a new Collector instance.
type Factory func() Collector

var (
	mu        sync.RWMutex
	factories = make(map[string]Factory)
)

// Register adds a collector factory to the registry.
// Typically called from init() in each collector file.
func Register(name string, factory Factory) {
	mu.Lock()
	defer mu.Unlock()
	if _, exists := factories[name]; exists {
		panic(fmt.Sprintf("collector already registered: %s", name))
	}
	factories[name] = factory
}

// Get returns a new instance of the named collector.
func Get(name string) (Collector, bool) {
	mu.RLock()
	defer mu.RUnlock()
	f, ok := factories[name]
	if !ok {
		return nil, false
	}
	return f(), true
}

// List returns all registered collector names in sorted order.
func List() []string {
	mu.RLock()
	defer mu.RUnlock()
	names := make([]string, 0, len(factories))
	for name := range factories {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
