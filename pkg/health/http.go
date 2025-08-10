package health

import (
	"context"
	"net/http"
	"time"
)

func HTTPGet(ctx context.Context, url string) (int, time.Duration, error) {
	start := time.Now()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil { return 0, 0, err }
	resp, err := http.DefaultClient.Do(req)
	if err != nil { return 0, 0, err }
	defer resp.Body.Close()
	return resp.StatusCode, time.Since(start), nil
}
