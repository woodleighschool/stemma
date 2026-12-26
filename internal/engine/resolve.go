package engine

import (
	"cmp"
	"context"
	"errors"
	"maps"
	"os"
	"slices"

	"github.com/woodleighschool/stemma/internal/lock"
	"github.com/woodleighschool/stemma/internal/plugins"
	"github.com/woodleighschool/stemma/internal/source"
)

// Candidate is one whole-catalog resolution held in memory. Callers decide
// which resources become lock changes; Resolve never writes the lock.
type Candidate struct {
	// Lock is the reviewed lock the catalog was resolved against.
	Lock lock.File `json:"lock"`
	// Plugins are the locked plugin entries whose code performed the resolution.
	Plugins   map[string]plugins.Entry     `json:"plugins,omitempty"`
	Resources map[string]CandidateResource `json:"resources"`
}

// CandidateResource reports one resource's current inputs, or why they could
// not be observed, alongside the resources whose outputs it consumes.
type CandidateResource struct {
	Name      string                  `json:"name"`
	Kind      string                  `json:"kind"`
	Inputs    map[string]source.Entry `json:"inputs,omitempty"`
	Producers []string                `json:"producers,omitempty"`
	// Skipped marks a resource the resolution left out: a suspended one, or a
	// profiled one that nothing it resolved consumes. Its lock entries stay as
	// they are.
	Skipped   bool     `json:"skipped,omitempty"`
	Error     string   `json:"error,omitempty"`
	BlockedBy []string `json:"blocked_by,omitempty"`
}

// Dependents returns every resource that transitively consumes key's outputs.
// Skipped consumers are left out: nothing implicit ever runs them.
func (c Candidate) Dependents(key string) []string {
	consumers := map[string][]string{}
	for name, resource := range c.Resources {
		if resource.Skipped {
			continue
		}
		for _, producer := range resource.Producers {
			consumers[producer] = append(consumers[producer], name)
		}
	}
	seen := map[string]bool{}
	var visit func(string)
	visit = func(key string) {
		for _, consumer := range consumers[key] {
			if !seen[consumer] {
				seen[consumer] = true
				visit(consumer)
			}
		}
	}
	visit(key)
	return slices.Sorted(maps.Keys(seen))
}

// Resolve observes every declared input of the catalog once and reports each
// resource independently, so one unreachable source cannot hide the others.
// ResourceDone receives each resource's input changes as it finishes. Plugins
// load from the lock: their code runs before anything is observed.
func Resolve(ctx context.Context, opts Options) (candidate Candidate, runErr error) {
	// Observing inputs is an update that publishes nothing and commits nothing.
	if opts.Jobs < 0 {
		return candidate, errors.New("jobs must not be negative")
	}
	opts.Jobs = cmp.Or(opts.Jobs, 2)
	opts.Method, opts.Lock = "update", lock.Options{Refresh: true}
	s, err := open(ctx, opts, false)
	if err != nil {
		return candidate, err
	}
	defer s.close(ctx)
	e := &execution{opts: opts, session: s, prepared: map[string]preparedResource{}}
	if err := e.begin(ctx); err != nil {
		return candidate, err
	}
	candidate.Lock, err = lock.Load(s.root)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return candidate, err
	}
	candidate.Plugins = s.ops.plugins
	candidate.Resources = map[string]CandidateResource{}
	err = e.schedule(ctx, func(_ context.Context, p *preparationTask) error {
		item := p.item
		if p.failure != nil {
			item.Error = p.failure.Error()
		} else {
			item.Inputs = e.locked.Changes(item.Key)
		}
		resource := CandidateResource{
			Name: item.Name, Kind: item.Kind, Producers: producers(e.plans[item.Key]),
			BlockedBy: item.BlockedBy, Error: item.Error,
		}
		if len(p.entries) != 0 {
			resource.Inputs = p.entries
		}
		candidate.Resources[item.Key] = resource
		if opts.ResourceDone != nil {
			item.status("update")
			return opts.ResourceDone(item)
		}
		return nil
	})
	if err != nil {
		return candidate, err
	}
	// A resource outside the run is reported from its declaration alone;
	// nothing implicit runs it, so the run never evaluates its operation
	// contract.
	for _, key := range unselected(s.project.Resources, e.selected) {
		resource := s.project.Resources[key]
		candidate.Resources[key] = CandidateResource{Name: resource.Metadata.Name, Kind: resource.Kind, Skipped: true}
	}
	return candidate, nil
}

// producers lists the resources whose outputs a plan consumes.
func producers(plan resourcePlan) []string {
	var keys []string
	for _, name := range sortedKeys(plan.Inputs) {
		if ref := plan.Inputs[name].Resource; ref != nil {
			keys = append(keys, ref.Key())
		}
	}
	slices.Sort(keys)
	return slices.Compact(keys)
}
