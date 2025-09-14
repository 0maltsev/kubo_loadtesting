package apiloaders

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	vegeta "github.com/tsenart/vegeta/v12/lib"
)

const (
	catIPFSAPIURL   = "http://127.0.0.1:5001/api/v0/cat"
	catRequestsPerS = 5
	catRunDuration  = 10 * time.Second
)

// LoadCatAPI performs a load test against /api/v0/cat using CIDs from added_cids.json
func LoadCatAPI() {
	file, err := os.Open(cidFilePath)
	if err != nil {
		log.Fatalf("could not open CID file: %v", err)
	}
	defer file.Close()

	var testCatCIDs []string
	if err := json.NewDecoder(file).Decode(&testCatCIDs); err != nil {
		log.Fatalf("could not decode CID file: %v", err)
	}

	rate := vegeta.Rate{Freq: catRequestsPerS, Per: time.Second}
	duration := catRunDuration

	targeter := func(t *vegeta.Target) error {
		if len(testCatCIDs) == 0 {
			return fmt.Errorf("no CIDs to test")
		}
		cid := testCatCIDs[time.Now().UnixNano()%int64(len(testCatCIDs))]
		url := fmt.Sprintf("%s?arg=%s", catIPFSAPIURL, cid)

		*t = vegeta.Target{
			Method: "POST", // IPFS API /cat uses POST
			URL:    url,
			Header: http.Header{
				"Content-Type": []string{"application/x-www-form-urlencoded"},
			},
		}
		return nil
	}

	attacker := vegeta.NewAttacker()
	var metrics vegeta.Metrics

	fmt.Printf("Starting /api/v0/cat attack: %d RPS for %s\n", catRequestsPerS, duration)
	results := attacker.Attack(targeter, rate, duration, "ipfs-cat-load")

	for res := range results {
		metrics.Add(res)
		if res.Code != http.StatusOK {
			log.Printf("non-200: %d latency=%s bodylen=%d\n", res.Code, res.Latency, len(res.Body))
		}
	}

	metrics.Close()
	fmt.Printf("\n--- /api/v0/cat Summary ---\n")
	fmt.Printf("Requests: %d\n", metrics.Requests)
	fmt.Printf("Success: %.2f\n", metrics.Success)
	fmt.Printf("Throughput (bytes/sec): %.2f\n", metrics.Throughput)
	fmt.Printf("Latency P50: %s  P95: %s  P99: %s\n", metrics.Latencies.P50, metrics.Latencies.P95, metrics.Latencies.P99)
}
