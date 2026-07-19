package main

import (
	wf "windforce-client"
)

// Main is the imp entrypoint: echo the input and count runs in per-action
// state — a successful run also proves the SDK callback path.
func Main(ctx *wf.Context) (any, error) {
	previous := 0
	if value, err := ctx.State.Get(); err == nil {
		if number, ok := value.(float64); ok {
			previous = int(number)
		}
	}
	runs := previous + 1
	if err := ctx.State.Set(runs); err != nil {
		return nil, err
	}
	return map[string]any{"ok": true, "runtime": "go", "input": ctx.Input, "runs": runs}, nil
}
