package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"math/rand/v2"
	"net/http"
	"sync"
	"time"

	vegeta "github.com/tsenart/vegeta/v12/lib"
)

const (
	routes      = 20
	days        = 7
	perRouteDay = 5
	maxErrRate  = 0.01

	cleanupWorkers = 32
)

var client = &http.Client{Transport: &http.Transport{MaxIdleConnsPerHost: cleanupWorkers}}

type scenario struct {
	name     string
	share    float64
	p95, p99 time.Duration
	target   vegeta.Targeter
}

type idList struct {
	mu  sync.Mutex
	ids []string
}

func (l *idList) add(id string) {
	l.mu.Lock()
	l.ids = append(l.ids, id)
	l.mu.Unlock()
}

func main() {
	base := flag.String("url", "http://localhost:8080", "API base URL")
	rate := flag.Int("rate", 500, "total requests per second")
	duration := flag.Duration("duration", 30*time.Second, "how long to send load")
	flag.Parse()

	if err := run(context.Background(), *base+"/api/v1/tickets", *rate, *duration); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context, api string, rate int, duration time.Duration) error {
	seeded, err := seed(ctx, api)
	created := &idList{}
	defer func() { cleanup(ctx, api, append(seeded, created.ids...)) }()
	if err != nil {
		return err
	}

	jsonHeader := http.Header{"Content-Type": {"application/json"}}
	scenarios := []scenario{
		{"search", 0.70, 100 * time.Millisecond, 250 * time.Millisecond, func(t *vegeta.Target) error {
			r := rand.IntN(routes)
			*t = vegeta.Target{Method: http.MethodGet, URL: fmt.Sprintf("%s?from=%s&to=%s&date=%s", api, from(r), to(r), day(rand.IntN(days)))}
			return nil
		}},
		{"get", 0.25, 50 * time.Millisecond, 150 * time.Millisecond, func(t *vegeta.Target) error {
			*t = vegeta.Target{Method: http.MethodGet, URL: api + "/" + seeded[rand.IntN(len(seeded))]}
			return nil
		}},
		{"create", 0.05, 100 * time.Millisecond, 250 * time.Millisecond, func(t *vegeta.Target) error {
			body, err := ticketBody(routes+rand.IntN(routes), rand.IntN(days), 0)
			*t = vegeta.Target{Method: http.MethodPost, URL: api, Body: body, Header: jsonHeader}
			return err
		}},
	}

	metrics := make([]vegeta.Metrics, len(scenarios))
	var wg sync.WaitGroup
	for i, s := range scenarios {
		wg.Go(func() {
			freq := max(1, int(float64(rate)*s.share))
			for res := range vegeta.NewAttacker().Attack(s.target, vegeta.Rate{Freq: freq, Per: time.Second}, duration, s.name) {
				metrics[i].Add(res)
				if res.Code == http.StatusCreated {
					var out struct{ ID string }
					if json.Unmarshal(res.Body, &out) == nil {
						created.add(out.ID)
					}
				}
			}
			metrics[i].Close()
		})
	}
	wg.Wait()

	return report(scenarios, metrics)
}

func report(scenarios []scenario, metrics []vegeta.Metrics) error {
	var failed []error
	fmt.Printf("%-8s %9s %8s %9s %10s %10s %10s %10s\n", "scenario", "requests", "success", "ok/s", "p50", "p95", "p99", "max")
	for i, s := range scenarios {
		m := metrics[i]
		l := m.Latencies
		fmt.Printf("%-8s %9d %7.2f%% %9.0f %10s %10s %10s %10s\n", s.name, m.Requests, m.Success*100, m.Throughput,
			l.P50.Round(time.Microsecond), l.P95.Round(time.Microsecond), l.P99.Round(time.Microsecond), l.Max.Round(time.Microsecond))
		if 1-m.Success > maxErrRate {
			failed = append(failed, fmt.Errorf("%s: error rate %.2f%% over %.0f%%; errors %v", s.name, (1-m.Success)*100, maxErrRate*100, m.Errors))
		}
		if l.P95 > s.p95 {
			failed = append(failed, fmt.Errorf("%s: p95 %s over %s", s.name, l.P95, s.p95))
		}
		if l.P99 > s.p99 {
			failed = append(failed, fmt.Errorf("%s: p99 %s over %s", s.name, l.P99, s.p99))
		}
	}
	if err := errors.Join(failed...); err != nil {
		return fmt.Errorf("thresholds failed:\n%w", err)
	}
	fmt.Println("all thresholds passed")
	return nil
}

func seed(ctx context.Context, api string) ([]string, error) {
	var ids []string
	for r := range routes {
		for d := range days {
			for n := range perRouteDay {
				body, err := ticketBody(r, d, n)
				if err != nil {
					return ids, err
				}
				res, err := send(ctx, http.MethodPost, api, body)
				if err != nil {
					return ids, fmt.Errorf("seed ticket: %w", err)
				}
				var out struct{ ID string }
				err = json.NewDecoder(res.Body).Decode(&out)
				_ = res.Body.Close()
				if err != nil {
					return ids, fmt.Errorf("seed ticket: %w", err)
				}
				if res.StatusCode != http.StatusCreated {
					return ids, fmt.Errorf("seed ticket: status %d", res.StatusCode)
				}
				ids = append(ids, out.ID)
			}
		}
	}
	return ids, nil
}

func cleanup(ctx context.Context, api string, ids []string) {
	queue := make(chan string)
	var wg sync.WaitGroup
	for range cleanupWorkers {
		wg.Go(func() {
			for id := range queue {
				res, err := send(ctx, http.MethodDelete, api+"/"+id, nil)
				if err != nil {
					log.Printf("delete ticket %s: %v", id, err)
					continue
				}
				_ = res.Body.Close()
			}
		})
	}
	for _, id := range ids {
		queue <- id
	}
	close(queue)
	wg.Wait()
}

func send(ctx context.Context, method, url string, body []byte) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	return client.Do(req)
}

func ticketBody(route, d, n int) ([]byte, error) {
	start := time.Date(2035, 1, 1+d, 6+n, 0, 0, 0, time.UTC)
	return json.Marshal(map[string]any{
		"name":               fmt.Sprintf("load %d-%d-%d", route, d, n),
		"departure_location": from(route),
		"destination":        to(route),
		"price":              "129.99",
		"ticket_type":        "Economy",
		"time_start":         start,
		"time_end":           start.Add(2 * time.Hour),
	})
}

func from(route int) string { return fmt.Sprintf("load-from-%d", route) }

func to(route int) string { return fmt.Sprintf("load-to-%d", route) }

func day(d int) string { return time.Date(2035, 1, 1+d, 0, 0, 0, 0, time.UTC).Format(time.DateOnly) }
