package main

import (
	"fmt"
	"io"
	"net/http"
	"sync"
	"sync/atomic"
	"time"
)

const (
	hotKeys     = 1000            // hot subset
	testDuration = 5 * time.Minute  // total test duration
	numClients  = 75
	serverURL   = "http://localhost:8080"
)

type WorkerConfig struct {
	ID int
}

func worker(cfg WorkerConfig, wg *sync.WaitGroup, client *http.Client, serverURL string, counter *uint64, totalLatency *uint64, done <-chan struct{}) { // ADDED totalLatency

	defer wg.Done()

	for {
		select {
		case <-done:
			return
		default:
			for k := 1; k <= hotKeys; k++ {
				key := fmt.Sprintf("key_%07d", k)
				url := serverURL + "/get?key=" + key

				//  key being requested
				// if k <= 20 { 
				// 	fmt.Printf("[REQUEST] Client %d -> Key: %s\n", cfg.ID, key)
				// }
				start := time.Now()
				resp, err := client.Get(url)
				if err == nil {
					io.ReadAll(resp.Body)
					resp.Body.Close()
				}
				latency := time.Since(start).Microseconds() // ADDED compute latency
				atomic.AddUint64(totalLatency, uint64(latency)) // ADDED accumulate latency

				atomic.AddUint64(counter, 1)
			}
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
	// Spawn workers
	for i := 0; i < numClients; i++ {
		cfg := WorkerConfig{ID: i}
		wg.Add(1)
		go worker(cfg, wg, client, serverURL, &totalRequests, &totalLatency, done) // ADDED totalLatency
	}

	// Live RPS monitoring
	// go func() {
	// 	prev := uint64(0)
	// 	for {
	// 		time.Sleep(1 * time.Second)
	// 		curr := atomic.LoadUint64(&totalRequests)
	// 		fmt.Printf("RPS: %d req/sec | Total: %d\n", curr-prev, curr)
	// 		prev = curr
	// 	}
	// }()

	// Run test for 5 minutes
	time.Sleep(testDuration)
	close(done)
	wg.Wait()
	totalTime := time.Since(startTime).Seconds() // ADDED total elapsed time
	reqs := atomic.LoadUint64(&totalRequests)
	lat := atomic.LoadUint64(&totalLatency)

	avgThroughput := float64(reqs) / totalTime          // ADDED avg throughput
	avgRespMs := float64(lat) / float64(reqs) / 1000.0 // ADDED avg response time in ms

	fmt.Println("----- TEST COMPLETE -----")
	fmt.Printf("Total Requests: %d\n", reqs)
	fmt.Printf("Average Throughput: %.2f req/sec\n", avgThroughput)
	fmt.Printf("Average Response Time: %.3f ms\n", avgRespMs)
	fmt.Println("-------------------------")
}
