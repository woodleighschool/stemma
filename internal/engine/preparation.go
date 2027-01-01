package engine

import (
	"context"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/woodleighschool/stemma/internal/config"
	"github.com/woodleighschool/stemma/internal/source"
	"github.com/woodleighschool/stemma/plugin"
)

type preparationTask struct {
	item    ResourceReport
	result  preparedResource
	entries map[string]source.Entry
	inputs  map[string]Prepared
	failure error
	started time.Time
}

// prepare prepares a resource once, after its producers. Specialised commands
// use this path to acquire only the outputs they consume.
func (e *execution) prepare(ctx context.Context, key string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if _, exists := e.prepared[key]; exists {
		return nil
	}
	for _, producer := range producers(e.plans[key]) {
		if err := e.prepare(ctx, producer); err != nil {
			return err
		}
	}
	p := e.task(key)
	e.acquireAndBuild(ctx, p)
	p.result.report = len(e.report.Resources)
	e.report.Resources = append(e.report.Resources, ResourceReport{})
	e.remember(p)
	return e.recordPreparation(ctx, p)
}

func (e *execution) runResources(ctx context.Context) error {
	// Report slots follow selection order. Completion callbacks follow the work.
	e.report.Resources = make([]ResourceReport, len(e.selected))
	waiting := map[destinationRef][]destinationRef{}
	return e.schedule(ctx, func(ctx context.Context, p *preparationTask) error {
		if err := e.recordPreparation(ctx, p); err != nil {
			return err
		}
		if e.opts.Method != "update" {
			for _, name := range sortedKeys(e.plans[p.item.Key].Destinations) {
				if err := e.reconcileReady(ctx, destinationRef{p.item.Key, name}, waiting); err != nil {
					return err
				}
			}
		}
		return nil
	})
}

// Workers acquire and prepare independent inputs. Only the coordinator reads
// producers, commits lock documents, calls destinations and streams results.
func (e *execution) schedule(ctx context.Context, finish func(context.Context, *preparationTask) error) error {
	ctx, cancel := context.WithCancel(ctx)
	var workers sync.WaitGroup
	defer func() { cancel(); workers.Wait() }()
	remaining := make([]int, len(e.selected))
	for i := range remaining {
		remaining[i] = i
	}
	limit := min(e.opts.Jobs, len(e.selected))
	finished := make(chan *preparationTask, limit)
	active := 0
	for len(remaining) > 0 || active > 0 {
		if err := ctx.Err(); err != nil {
			return err
		}
		for i := 0; i < len(remaining) && active < limit; {
			slot := remaining[i]
			key := e.selected[slot]
			ready := true
			for _, producer := range producers(e.plans[key]) {
				if _, done := e.prepared[producer]; !done {
					ready = false
					break
				}
			}
			if !ready {
				i++
				continue
			}
			remaining = slices.Delete(remaining, i, i+1)
			p := e.task(key)
			p.result.report = slot
			active++
			if p.failure != nil {
				finished <- p
				continue
			}
			workers.Go(func() {
				e.acquireAndBuild(ctx, p)
				finished <- p
			})
		}
		select {
		case p := <-finished:
			active--
			if err := ctx.Err(); err != nil {
				return err
			}
			e.remember(p)
			if err := finish(ctx, p); err != nil {
				return err
			}
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return nil
}

func (e *execution) remember(p *preparationTask) {
	p.result.ready = p.failure == nil
	e.prepared[p.item.Key] = p.result
}

func (e *execution) task(key string) *preparationTask {
	plan := e.plans[key]
	p := &preparationTask{item: ResourceReport{Name: plan.Resource.Metadata.Name, Kind: plan.Resource.Kind, Key: key}, started: time.Now()}
	for _, producer := range producers(plan) {
		if !e.prepared[producer].ready {
			p.item.BlockedBy = append(p.item.BlockedBy, producer)
		}
	}
	if len(p.item.BlockedBy) > 0 {
		p.failure = fmt.Errorf("blocked by %s", strings.Join(p.item.BlockedBy, ", "))
		return p
	}
	if e.opts.Method != "update" {
		p.inputs = make(map[string]Prepared, len(plan.Inputs))
		for _, name := range sortedKeys(plan.Inputs) {
			input := plan.Inputs[name]
			if input.Resource == nil {
				continue
			}
			value, err := e.input(input, source.Entry{})
			if err != nil {
				p.failure = fmt.Errorf("input %s: %w", name, err)
				return p
			}
			p.inputs[name] = value
		}
	}
	return p
}

func (e *execution) acquireAndBuild(ctx context.Context, p *preparationTask) {
	if p.failure != nil {
		return
	}
	key := p.item.Key
	plan := e.plans[key]
	ctx = resourceContext(ctx, plan.Resource)
	plugin.Logger(ctx).DebugContext(ctx, "Executing resource")
	acquireCtx := ctx
	if e.opts.Method != "update" {
		// Settings come first, so a missing value costs no download.
		if plan, p.failure = e.session.ops.evaluatePreparation(plan); p.failure != nil {
			return
		}
		acquireCtx = plugin.WithLogger(ctx, plugin.Logger(ctx).With("phase", "Acquire"))
	}
	p.entries, p.failure = e.locked.Acquire(acquireCtx, key)
	if p.failure != nil || e.opts.Method == "update" {
		return
	}
	for _, name := range sortedKeys(p.entries) {
		value, err := e.sourceInput(p.entries[name])
		if err != nil {
			p.failure = fmt.Errorf("input %s: %w", name, err)
			return
		}
		p.inputs[name] = value
	}
	ctx = plugin.WithLogger(ctx, plugin.Logger(ctx).With("phase", "Prepare"))
	p.result.work = filepath.Join(e.session.work, "resource-"+config.Fingerprint(p.item.Key))
	derive := ""
	if e.opts.Method == "signature" {
		derive = "signature"
	}
	p.result.outputs, p.failure = prepareResource(ctx, e.session.store, e.session.ops, plan, p.inputs, p.result.work, derive)
}

func (e *execution) recordPreparation(ctx context.Context, p *preparationTask) error {
	key := p.item.Key
	ctx = resourceContext(ctx, e.plans[key].Resource)
	p.item.Artifacts = p.result.outputs
	if p.failure != nil {
		p.item.Error = p.failure.Error()
		if len(p.item.BlockedBy) == 0 {
			e.fail(ctx, ResourceError{Resource: key, Err: p.failure})
		}
	}
	e.report.Resources[p.result.report] = p.item
	if err := ctx.Err(); err != nil {
		return err
	}
	switch {
	case p.failure == nil && e.opts.Method == "update":
		plugin.Logger(ctx).DebugContext(ctx, "Inputs resolved", "elapsed", time.Since(p.started).Round(time.Millisecond))
	case p.failure == nil:
		artifact := p.result.outputs["installer"]
		plugin.Logger(ctx).DebugContext(ctx, "Prepared", "artifact", artifact.Filename, "version", artifact.Version, "cached", artifact.Cached, "elapsed", time.Since(p.started).Round(time.Millisecond))
	case len(p.item.BlockedBy) > 0:
		plugin.Logger(ctx).DebugContext(ctx, "Resource blocked", "blocked_by", p.item.BlockedBy)
	default:
		plugin.Logger(ctx).DebugContext(ctx, "Preparation failed", "error", p.failure)
	}
	if p.failure != nil || e.pending[key] == 0 {
		return e.complete(ctx, &e.report.Resources[p.result.report])
	}
	return nil
}
