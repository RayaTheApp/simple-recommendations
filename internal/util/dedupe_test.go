package util

import (
	"testing"

	"rayatheapp.com/simple-recommendations/internal/model"
)

func TestDedupeByUserID(t *testing.T) {
	in := []model.Recommendation{
		{UserID: "u_001", Score: 0.9},
		{UserID: "u_002", Score: 0.8},
		{UserID: "u_001", Score: 0.7},
	}

	got := DedupeByUserID(in)

	if len(got) != 2 {
		t.Fatalf("len = %d, want 2", len(got))
	}
	if got[0].UserID != "u_001" || got[1].UserID != "u_002" {
		t.Fatalf("order changed: %v", got)
	}
}
