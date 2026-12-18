package main

import (
	"bytes"
	"context"
	"io"
	"net/http"
)

func fetchPost(ctx context.Context, url, body string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBufferString(body))
	if err != nil { return "", err }
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil { return "", err }
	defer res.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(res.Body, 4096))
	return res.Status + " " + string(b), nil
}
