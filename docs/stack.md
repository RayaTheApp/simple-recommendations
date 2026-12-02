# Stack pipeline

The builder runs a short pipeline for each viewer.

## Sources

Each source returns a candidate list with a fixed cap. A source drops candidates that cannot be shown.

## Merge and rank

The builder joins the lists and removes duplicate user IDs. It orders the result by ranking score.

## Finalize and fill

The final pass applies the final checks and fills the stack. The target is 12 to 20 items.

A ranked list smaller than 12 produces a short stack. The caller expects a full stack.
