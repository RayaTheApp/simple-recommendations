package model

// UserID identifies a member. It must not appear in logs.
type UserID string

// Recommendation is one candidate in a stack.
type Recommendation struct {
	UserID     UserID  `json:"user_id"`
	Age        int     `json:"age"`
	DistanceKM float64 `json:"distance_km"`
	Score      float64 `json:"score"`
}

// StackConfig describes how a stack is built.
type StackConfig struct {
	Name        string
	Limit       int
	FlagVariant string
}
