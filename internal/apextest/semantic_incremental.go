package apextest

import (
	"context"
	"path/filepath"
	"strings"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/semanticcache"
	"github.com/glade-sh/glade/internal/typesys"
)

type semanticIncrementalKey struct{}

// WithIncrementalSemantic returns a context whose semantic gate analyzes
// through state. A long-lived caller keeps one state per project so an edit
// that changes only method bodies re-checks only the affected types. The
// result equals a plain analysis, so cache identities are unchanged.
func WithIncrementalSemantic(ctx context.Context, state *sema.IncrementalState) context.Context {
	if state == nil {
		return ctx
	}
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, semanticIncrementalKey{}, state)
}

// analyzeSemantic runs the gate's analysis. A long-lived caller's state wins.
// Otherwise, if the run may use disk caches, the analysis continues from the
// state the previous process left. The returned function leaves the new one;
// the caller runs it once the captured generation is known to be current.
func analyzeSemantic(ctx context.Context, index typesys.Index, options sema.AnalyzeOptions, diskAllowed bool, slot string) (sema.Result, func()) {
	if ctx != nil {
		if state, ok := ctx.Value(semanticIncrementalKey{}).(*sema.IncrementalState); ok && state != nil && options.BuildArtifacts != nil {
			result, _ := state.Analyze(index, options)
			return result, func() {}
		}
	}
	if root := strings.TrimSpace(index.Project.Root); diskAllowed && root != "" && diskCacheEnabled() && options.BuildArtifacts != nil {
		return semanticcache.AnalyzeIncremental(filepath.Clean(root), slot, index, options)
	}
	return sema.AnalyzeWithOptions(index, options), func() {}
}
