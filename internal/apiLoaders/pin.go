package apiloaders

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"sync/atomic"
	"time"

	vegeta "github.com/tsenart/vegeta/v12/lib"
)

const (
	ipfsPinURL      = "http://127.0.0.1:5001/api/v0/pin/add"
	ipfsUnpinURL    = "http://127.0.0.1:5001/api/v0/pin/rm"
	pinRequestsPerS = 5
	pinRunDuration  = 10 * time.Second
)

// LoadPinAddAPI performs a Vegeta load test against /api/v0/pin/add using CIDs from file
func LoadPinAddAPI() {
	cids := loadCIDsFromFile()
	if len(cids) == 0 {
		log.Fatal("No CIDs found for pinning")
	}

	var idx uint64
	rate := vegeta.Rate{Freq: pinRequestsPerS, Per: time.Second}
	duration := pinRunDuration

	targeter := func(t *vegeta.Target) error {
		cid := cids[atomic.AddUint64(&idx, 1)%uint64(len(cids))]
		url := fmt.Sprintf("%s?arg=%s&recursive=true", ipfsPinURL, cid)

		*t = vegeta.Target{
			Method: "POST",
			URL:    url,
			Header: http.Header{
				"Content-Type": []string{"application/x-www-form-urlencoded"},
			},
		}
		return nil
	}

	runVegetaAttack("pin/add", targeter, rate, duration)
}

// LoadPinRmAPI performs a Vegeta load test against /api/v0/pin/rm using CIDs from file
func LoadPinRmAPI() {
	cids := loadCIDsFromFile()
	if len(cids) == 0 {
		log.Fatal("No CIDs found for unpinning")
	}

	// Wait a few seconds to let pins propagate and avoid 500 errors
	time.Sleep(2 * time.Second)

	var idx uint64
	rate := vegeta.Rate{Freq: pinRequestsPerS, Per: time.Second}
	duration := pinRunDuration

	targeter := func(t *vegeta.Target) error {
		cid := cids[atomic.AddUint64(&idx, 1)%uint64(len(cids))]
		url := fmt.Sprintf("%s?arg=%s&recursive=true", ipfsUnpinURL, cid)

		// log.Printf("Attempting to unpin CID: %s", cid)

		*t = vegeta.Target{
			Method: "POST",
			URL:    url,
			Header: http.Header{
				"Content-Type": []string{"application/x-www-form-urlencoded"},
			},
		}
		return nil
	}

	runVegetaAttack("pin/rm", targeter, rate, duration)
}

// loadCIDsFromFile reads the CIDs from added_cids.json
func loadCIDsFromFile() []string {
	file, err := os.Open(cidFilePath)
	if err != nil {
		log.Fatalf("could not open CID file: %v", err)
	}
	defer file.Close()

	var cids []string
	if err := json.NewDecoder(file).Decode(&cids); err != nil {
		log.Fatalf("could not decode CID file: %v", err)
	}
	return cids
}

// runVegetaAttack executes a Vegeta attack for a given targeter
func runVegetaAttack(name string, targeter vegeta.Targeter, rate vegeta.Rate, duration time.Duration) {
	attacker := vegeta.NewAttacker()
	var metrics vegeta.Metrics

	fmt.Printf("Starting /api/v0/%s attack: %d RPS for %s\n", name, rate.Freq, duration)
	results := attacker.Attack(targeter, rate, duration, fmt.Sprintf("ipfs-%s-load", name))

	for res := range results {
		metrics.Add(res)

		body := string(res.Body) // convert response body to string

		if res.Code != http.StatusOK {
			log.Printf("[%s] ERROR: Code=%d latency=%s body=%s\n", name, res.Code, res.Latency, body)
		} else {
			// log.Printf("[%s] SUCCESS: latency=%s body=%s\n", name, res.Latency, body)
		}
	}

	metrics.Close()
	fmt.Printf("\n--- /api/v0/%s Summary ---\n", name)
	fmt.Printf("Requests: %d\n", metrics.Requests)
	fmt.Printf("Rate: %.2f\n", metrics.Rate)
	fmt.Printf("Success: %.2f\n", metrics.Success)
	fmt.Printf("Throughput (bytes/sec): %.2f\n", metrics.Throughput)
	fmt.Printf("Latency P50: %s  P95: %s  P99: %s\n", metrics.Latencies.P50, metrics.Latencies.P95, metrics.Latencies.P99)
}
