package util

import "rayatheapp.com/simple-recommendations/internal/model"

// DedupeByUserID keeps the first occurrence of each user ID and preserves order.
func DedupeByUserID(recs []model.Recommendation) []model.Recommendation {
	seen := make(map[model.UserID]struct{}, len(recs))
	out := make([]model.Recommendation, 0, len(recs))
	for _, rec := range recs {
		if _, ok := seen[rec.UserID]; ok {
			continue
		}
		seen[rec.UserID] = struct{}{}
		out = append(out, rec)
	}
	return out
}
