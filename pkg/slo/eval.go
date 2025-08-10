package slo

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"gopkg.in/yaml.v3"
)

type FileSLI struct { Success float64 `yaml:"success"`; Total float64 `yaml:"total"` }
type EvalResult struct { SuccessRate float64; Target float64; Passed bool; Detail string }

func Evaluate(ctx context.Context, src string, target float64) (EvalResult, error) {
	if strings.HasPrefix(src, "file://") {
		path := strings.TrimPrefix(src, "file://")
		b, err := os.ReadFile(path); if err != nil { return EvalResult{}, err }
		var f FileSLI
		if err := yaml.Unmarshal(b, &f); err != nil { return EvalResult{}, err }
		if f.Total <= 0 { return EvalResult{}, errors.New("total must be > 0") }
		sr := f.Success / f.Total
		return EvalResult{SuccessRate: sr, Target: target, Passed: sr >= target, Detail: "file SLI"}, nil
	}
	if strings.HasPrefix(src, "prom://") {
		u, err := url.Parse(src); if err != nil { return EvalResult{}, err }
		prom := "http://" + u.Host + u.Path
		q := u.Query()
		sq := q.Get("success"); tq := q.Get("total")
		if sq == "" || tq == "" { return EvalResult{}, errors.New("prom source requires success and total queries") }
		sVal, err := promQuery(ctx, prom, sq); if err != nil { return EvalResult{}, fmt.Errorf("success query: %w", err) }
		tVal, err := promQuery(ctx, prom, tq); if err != nil { return EvalResult{}, fmt.Errorf("total query: %w", err) }
		if tVal <= 0 { return EvalResult{}, errors.New("total must be > 0") }
		sr := sVal / tVal
		return EvalResult{SuccessRate: sr, Target: target, Passed: sr >= target, Detail: "prometheus SLI"}, nil
	}
	return EvalResult{}, fmt.Errorf("unsupported source: %s", src)
}

func promQuery(ctx context.Context, base, query string) (float64, error) {
	u := base; if !strings.HasSuffix(u, "/") { u += "/" }
	u += "api/v1/query?query=" + url.QueryEscape(query)
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	resp, err := http.DefaultClient.Do(req); if err != nil { return 0, err }
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	type promResp struct {
		Status string `json:"status"`
		Data struct { ResultType string `json:"resultType"`; Result []struct { Value []interface{} `json:"value"` } `json:"result"` } `json:"data"`
	}
	var pr promResp
	if err := json.Unmarshal(b, &pr); err != nil { return 0, err }
	if pr.Status != "success" || len(pr.Data.Result) == 0 || len(pr.Data.Result[0].Value) < 2 { return 0, fmt.Errorf("unexpected prom response") }
	vStr, _ := pr.Data.Result[0].Value[1].(string)
	var v float64; fmt.Sscanf(vStr, "%f", &v)
	return v, nil
}
