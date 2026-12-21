package stack

import (
	"context"
	"fmt"
	"sort"

	"rayatheapp.com/simple-recommendations/internal/model"
	"rayatheapp.com/simple-recommendations/internal/util"
)

// Source returns the candidate lists for one viewer.
type Source interface {
	Candidates(ctx context.Context, viewer model.UserID) ([][]model.Recommendation, error)
}

// Builder assembles the final stack for one viewer.
type Builder struct {
	config model.StackConfig
	source Source
	seen   SeenLookup
}

// NewBuilder returns a Builder for one config.
func NewBuilder(config model.StackConfig, source Source) *Builder {
	return &Builder{config: config, source: source, seen: noSeen}
}

// WithSeen sets the seen-profile lookup.
func (b *Builder) WithSeen(lookup SeenLookup) *Builder {
	b.seen = lookup
	return b
}

// GetStack runs the pipeline: sources, merge, rank, cut, finalize.
func (b *Builder) GetStack(ctx context.Context, viewer model.UserID) ([]model.Recommendation, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	lists, err := b.source.Candidates(ctx, viewer)
	if err != nil {
		return nil, fmt.Errorf("candidates: %w", err)
	}

	merged := mergeLists(lists)
	ranked := rankByScore(merged)

	// The final pass fills the stack. Cut to the config limit first.
	top := truncate(ranked, b.config.Limit)

	seen, err := b.seen(ctx, viewer)
	if err != nil {
		return nil, fmt.Errorf("seen: %w", err)
	}

	return finalize(ctx, viewer, FilterSeen(viewer, top, seen)), nil
}

// mergeLists joins the source lists and removes duplicates.
func mergeLists(lists [][]model.Recommendation) []model.Recommendation {
	var all []model.Recommendation
	for _, list := range lists {
		all = append(all, list...)
	}
	return util.DedupeByUserID(all)
}

// rankByScore orders candidates by the ranking score.
func rankByScore(recs []model.Recommendation) []model.Recommendation {
	out := make([]model.Recommendation, len(recs))
	copy(out, recs)
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].Score > out[j].Score
	})
	return out
}

// truncate cuts the ranked list to the config limit.
func truncate(recs []model.Recommendation, limit int) []model.Recommendation {
	if limit <= 0 || len(recs) <= limit {
		return recs
	}
	return recs[:limit]
}
