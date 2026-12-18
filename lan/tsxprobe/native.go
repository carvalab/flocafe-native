package main

import (
	"context"

	"github.com/nsgo-dev/nsgo-tsx/pkg/tsx"
)

func init() {
	tsx.RegisterFunctions("app/native", map[string]any{
		"greet": func(name string) string { return "hi " + name },
		"post": func(ctx context.Context, url string, body string) (string, error) {
			r, err := fetchPost(ctx, url, body)
			return r, err
		},
	})
}
