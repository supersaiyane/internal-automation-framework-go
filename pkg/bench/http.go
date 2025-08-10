package bench

import (
	"net/http"
	"sync"
	"time"
)

type Result struct {
	Total   int
	Success int
	Errors  int
	P95     time.Duration
	Latencies []time.Duration
}

func RunHTTP(target string, qps float64, duration time.Duration) Result {
	var res Result
	lat := []time.Duration{}
	mu := sync.Mutex{}
	stop := time.After(duration)
	tick := time.NewTicker(time.Duration(float64(time.Second)/qps))
	defer tick.Stop()
	client := &http.Client{ Timeout: 10 * time.Second }
	wg := sync.WaitGroup{}
	for {
		select {
		case <-stop:
			wg.Wait()
			if len(lat) > 0 {
				sorted := append([]time.Duration(nil), lat...)
				for i := range sorted { for j := i+1; j < len(sorted); j++ { if sorted[j] < sorted[i] { sorted[i], sorted[j] = sorted[j], sorted[i] } } }
				idx := int(float64(len(sorted))*0.95); if idx >= len(sorted) { idx = len(sorted)-1 }
				res.P95 = sorted[idx]
			}
			res.Latencies = lat
			return res
		case <-tick.C:
			wg.Add(1)
			go func() {
				defer wg.Done()
				start := time.Now()
				r, err := client.Get(target)
				mu.Lock(); defer mu.Unlock()
				res.Total++
				if err != nil { res.Errors++; return }
				_ = r.Body.Close()
				if r.StatusCode >= 200 && r.StatusCode < 400 { res.Success++ } else { res.Errors++ }
				lat = append(lat, time.Since(start))
			}()
		}
	}
}
