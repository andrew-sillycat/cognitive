package logicruntime

import (
	"context"
	"dintal.io/harvest/foundry/objectset"
	"fmt"
)

type setKey struct{}
type setRun struct {
	service *objectset.Service
	scope   objectset.Scope
	counts  map[string]float64
}

// Bind once per run. Loops reuse the same exact count, not a page length.
func WithObjectSets(ctx context.Context, svc *objectset.Service, scope objectset.Scope) context.Context {
	return context.WithValue(ctx, setKey{}, &setRun{svc, scope, map[string]float64{}})
}
func countMembers(ctx context.Context, id string, revision int) (float64, error) {
	run, _ := ctx.Value(setKey{}).(*setRun)
	if run == nil || run.service == nil {
		return 0, invalid("object set scope unavailable")
	}
	key := fmt.Sprintf("%s@%d", id, revision)
	if n, ok := run.counts[key]; ok {
		return n, nil
	}
	if len(run.counts) >= 16 {
		return 0, invalid("too many object set reads")
	}
	a, err := run.service.Resolve(ctx, run.scope, id, revision)
	if err != nil {
		return 0, invalid("object set revision unavailable")
	}
	n, err := run.service.Reader(run.scope).Count(ctx, &a.Definition)
	if err != nil {
		return 0, invalid("object set count unavailable")
	}
	run.counts[key] = float64(n)
	return float64(n), nil
}
