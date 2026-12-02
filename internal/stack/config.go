package stack

import "rayatheapp.com/simple-recommendations/internal/model"

// Stack size targets. The final pass fills between MinStack and MaxStack items.
// A ranked list smaller than MinStack produces a short stack.
const (
	MinStack = 12
	MaxStack = 20
)

// DefaultConfig returns the default stack config.
func DefaultConfig() model.StackConfig {
	return model.StackConfig{
		Name:        "default",
		Limit:       MaxStack,
		FlagVariant: "ON",
	}
}
