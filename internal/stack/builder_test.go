package stack

import (
	"context"
	"encoding/json"
	"os"
	"testing"

	"rayatheapp.com/simple-recommendations/internal/model"
)

func TestGetStack_HappyPath(t *testing.T) {
	recs := loadFixture(t)
	b := NewBuilder(DefaultConfig(), staticSource{recs})

	got, err := b.GetStack(context.Background(), "u_001")
	if err != nil {
		t.Fatalf("GetStack: %v", err)
	}
	if len(got) != MaxStack {
		t.Fatalf("stack length = %d, want %d", len(got), MaxStack)
	}
	for i := 1; i < len(got); i++ {
		if got[i-1].Score < got[i].Score {
			t.Fatalf("stack is not sorted at index %d", i)
		}
	}
}

func loadFixture(t *testing.T) []model.Recommendation {
	t.Helper()
	raw, err := os.ReadFile("testdata/candidates_40.json")
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	var recs []model.Recommendation
	if err := json.Unmarshal(raw, &recs); err != nil {
		t.Fatalf("parse fixture: %v", err)
	}
	if len(recs) != 40 {
		t.Fatalf("fixture has %d candidates, want 40", len(recs))
	}
	return recs
}

type staticSource struct{ recs []model.Recommendation }

func (s staticSource) Candidates(context.Context, model.UserID) ([][]model.Recommendation, error) {
	return [][]model.Recommendation{s.recs}, nil
}
