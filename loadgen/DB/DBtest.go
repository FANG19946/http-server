package main

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	hotKeys      = 500000            // total keys
	testDuration = 5 * time.Minute   // total test duration
	numClients   = 60                // number of workers
	serverURL    = "http://localhost:8080"
)

type WorkerConfig struct {
	ID       int
	StartKey int
	EndKey   int
}

func worker(cfg WorkerConfig, wg *sync.WaitGroup, client *http.Client, serverURL string, counter *uint64, totalLatency *uint64, done <-chan struct{}) {
	defer wg.Done()

	for {
		select {
		case <-done:
			return
		default:
		}

		for k := cfg.StartKey; k <= cfg.EndKey; k++ {
			// check stop signal inside loop
			select {
			case <-done:
				return
			default:
			}

			key := fmt.Sprintf("key_%07d", k)
			url := serverURL + "/update"

			jsonStr := fmt.Sprintf(`{"key":"%s","value":"%s"}`, key, key)
			req, err := http.NewRequest(http.MethodPut, url, strings.NewReader(jsonStr))
			if err != nil {
				continue
			}
			req.Header.Set("Content-Type", "application/json")

			start := time.Now()
			resp, err := client.Do(req)
			if err == nil {
				io.ReadAll(resp.Body)
				resp.Body.Close()
			}

			latency := time.Since(start).Microseconds()
			atomic.AddUint64(totalLatency, uint64(latency))
			atomic.AddUint64(counter, 1)
		}
	}
}

func main() {
	client := &http.Client{Timeout: 10 * time.Second}
	var totalRequests uint64
	var totalLatency uint64
	wg := &sync.WaitGroup{}

	done := make(chan struct{})
	startTime := time.Now()

	// compute key ranges for each worker
	keysPerWorker := hotKeys / numClients
	remainder := hotKeys % numClients
	start := 1

	for i := 0; i < numClients; i++ {
		end := start + keysPerWorker - 1
		if i == numClients-1 {
			end += remainder // last worker takes remaining keys
		}
		cfg := WorkerConfig{
			ID:       i,
			StartKey: start,
			EndKey:   end,
		}
		wg.Add(1)
		go worker(cfg, wg, client, serverURL, &totalRequests, &totalLatency, done)
		start = end + 1
	}

	// Run test for testDuration
	time.Sleep(testDuration)
	close(done)
	wg.Wait()

	totalTime := time.Since(startTime).Seconds()
	reqs := atomic.LoadUint64(&totalRequests)
	lat := atomic.LoadUint64(&totalLatency)

	avgThroughput := float64(reqs) / totalTime
	avgRespMs := float64(lat) / float64(reqs) / 1000.0

	fmt.Println("----- TEST COMPLETE -----")
	fmt.Printf("Total Requests: %d\n", reqs)
	fmt.Printf("Average Throughput: %.2f req/sec\n", avgThroughput)
	fmt.Printf("Average Response Time: %.3f ms\n", avgRespMs)
	fmt.Println("-------------------------")
}
