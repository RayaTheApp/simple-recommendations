package main

import (
	"context"
	"flag"
	"fmt"
	"log"

	"rayatheapp.com/simple-recommendations/internal/model"
	"rayatheapp.com/simple-recommendations/internal/stack"
)

func main() {
	viewer := flag.String("viewer", "u_001", "viewer ID")
	seen := flag.Int("seen", 0, "mark the first N candidates as seen")
	flag.Parse()

	b := stack.NewBuilder(stack.DefaultConfig(), fixtureSource{})
	if *seen > 0 {
		b = b.WithSeen(seenLookup(fixture(), *seen))
	}
	got, err := b.GetStack(context.Background(), model.UserID(*viewer))
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("stack length: %d\n", len(got))
	for _, rec := range got {
		fmt.Printf("%s %.3f\n", rec.UserID, rec.Score)
	}
}

func seenLookup(recs []model.Recommendation, n int) stack.SeenLookup {
	return func(context.Context, model.UserID) (map[model.UserID]bool, error) {
		out := make(map[model.UserID]bool, n)
		for i := 0; i < n && i < len(recs); i++ {
			out[recs[i].UserID] = true
		}
		return out, nil
	}
}

type fixtureSource struct{}

func (fixtureSource) Candidates(context.Context, model.UserID) ([][]model.Recommendation, error) {
	return [][]model.Recommendation{fixture()}, nil
}

func fixture() []model.Recommendation {
	out := make([]model.Recommendation, 0, 40)
	for i := 0; i < 40; i++ {
		out = append(out, model.Recommendation{
			UserID:     model.UserID(fmt.Sprintf("u_%03d", i+1)),
			Age:        21 + (i*7)%20,
			DistanceKM: float64((i*3)%50) / 2,
			Score:      float64((i*37)%40) / 40,
		})
	}
	return out
}
