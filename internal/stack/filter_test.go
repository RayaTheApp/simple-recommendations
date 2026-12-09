package stack

import (
	"testing"

	"rayatheapp.com/simple-recommendations/internal/model"
)

func TestFilterSeen(t *testing.T) {
	recs := []model.Recommendation{
		{UserID: "u_001", Score: 0.9},
		{UserID: "u_002", Score: 0.8},
		{UserID: "u_003", Score: 0.7},
		{UserID: "u_004", Score: 0.6},
		{UserID: "u_005", Score: 0.5},
	}
	seen := map[model.UserID]bool{
		"u_002": true,
		"u_004": true,
	}

	got := FilterSeen("u_001", recs, seen)

	if len(got) == 0 {
		t.Fatal("expected recommendations")
	}
}
