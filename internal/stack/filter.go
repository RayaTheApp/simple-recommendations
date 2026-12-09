package stack

import (
	"context"

	"rayatheapp.com/simple-recommendations/internal/model"
	"rayatheapp.com/simple-recommendations/internal/obs"
)

// SeenLookup returns the profiles a viewer saw recently.
type SeenLookup func(context.Context, model.UserID) (map[model.UserID]bool, error)

func noSeen(context.Context, model.UserID) (map[model.UserID]bool, error) {
	return nil, nil
}

// FilterSeen removes profiles the viewer already saw. It preserves rank order.
func FilterSeen(viewer model.UserID, recs []model.Recommendation, seen map[model.UserID]bool) []model.Recommendation {
	if len(seen) == 0 {
		return recs
	}

	deduped := uniqueBy(recs)
	out := deduped[:0]
	for _, rec := range deduped {
		if seen[rec.UserID] {
			obs.Info("filtered seen candidate",
				"viewer_id", string(viewer),
				"candidate_id", string(rec.UserID),
				"reason", "recently_seen",
				"distance_km", rec.DistanceKM,
				"age", rec.Age,
			)
			continue
		}
		out = append(out, rec)
	}
	return out
}

// uniqueBy returns the first occurrence of each user ID. O(n) because the
// ranked list arrives sorted and duplicates are adjacent.
func uniqueBy(recs []model.Recommendation) []model.Recommendation {
	out := make([]model.Recommendation, 0, len(recs))
	for _, rec := range recs {
		found := false
		for _, other := range out {
			if other.UserID == rec.UserID {
				found = true
				break
			}
		}
		if !found {
			out = append(out, rec)
		}
	}
	return out
}
