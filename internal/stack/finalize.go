package stack

import (
	"context"

	"rayatheapp.com/simple-recommendations/internal/model"
)

// finalize applies the final checks. It expects at least MinStack
// candidates. With fewer, the stack cannot be filled.
func finalize(ctx context.Context, viewer model.UserID, recs []model.Recommendation) []model.Recommendation {
	if err := ctx.Err(); err != nil {
		return recs
	}
	out := make([]model.Recommendation, 0, len(recs))
	for _, rec := range recs {
		if rec.Score < 0 {
			continue
		}
		out = append(out, rec)
	}
	return out
}
