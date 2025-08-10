package load

import (
	"fmt"
	"strconv"
	"time"
	"internal.auto.framework/pkg/bench"
)

func RunHTTPPattern(target, pattern string, qps float64, dur time.Duration, step []string, burstEvery time.Duration, burstMult float64) error {
	switch pattern {
	case "steady":
		res := bench.RunHTTP(target, qps, dur)
		fmt.Printf("steady: total=%d success=%d errors=%d p95=%s\n", res.Total, res.Success, res.Errors, res.P95)
		return nil
	case "step":
		per := dur / time.Duration(len(step))
		for _, s := range step {
			v, _ := strconv.ParseFloat(s, 64)
			res := bench.RunHTTP(target, v, per)
			fmt.Printf("step@qps=%.2f: total=%d success=%d errors=%d p95=%s\n", v, res.Total, res.Success, res.Errors, res.P95)
		}
		return nil
	case "burst":
		end := time.Now().Add(dur)
		cur := qps
		for time.Now().Before(end) {
			next := time.Now().Add(burstEvery)
			res := bench.RunHTTP(target, cur, time.Until(next))
			fmt.Printf("burst@qps=%.2f: total=%d success=%d errors=%d p95=%s\n", cur, res.Total, res.Success, res.Errors, res.P95)
			if cur == qps { cur = qps * burstMult } else { cur = qps }
		}
		return nil
	default:
		return fmt.Errorf("unknown pattern: %s", pattern)
	}
}
