package apiloaders

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"time"

	vegeta "github.com/tsenart/vegeta/v12/lib"
)

const (
	ipfsPublishURL   = "http://127.0.0.1:5001/api/v0/name/publish"
	ipfsResolveURL   = "http://127.0.0.1:5001/api/v0/name/resolve"
	nameRequestsPerS = 1                // Lower RPS to avoid IPNS conflicts
	nameRunDuration  = 30 * time.Second // Longer duration per request
	ipnsFilePath     = "published_ipns.json"
)

// LoadIPNSPublishAPI publishes CIDs via IPNS and logs each request
func LoadIPNSPublishAPI() {
	cids := loadCIDsFromFile()
	if len(cids) == 0 {
		log.Fatal("No CIDs found for IPNS publish")
	}

	// Ensure all keys exist
	for i := 0; i < len(cids); i++ {
		keyName := fmt.Sprintf("key-%d", i)
		ensureIPFSKeyExists(keyName)
	}

	rate := vegeta.Rate{Freq: nameRequestsPerS, Per: time.Second}
	duration := nameRunDuration
	ipnsNames := make([]string, 0, len(cids))
	idx := 0

	targeter := func(t *vegeta.Target) error {
		cid := cids[idx%len(cids)]
		key := fmt.Sprintf("key-%d", idx)
		idx++

		url := fmt.Sprintf("%s?arg=%s&key=%s&resolve=true&lifetime=1h&ttl=5m&v1compat=true&allow-offline=true", ipfsPublishURL, cid, key)

		// log.Printf("[IPNS Publish] CID=%s Key=%s URL=%s", cid, key, url)

		*t = vegeta.Target{
			Method: "POST",
			URL:    url,
			Header: http.Header{
				"Content-Type": []string{"application/x-www-form-urlencoded"},
			},
		}

		// Small delay between requests to prevent rapid conflicts
		time.Sleep(2 * time.Second)
		return nil
	}

	attacker := vegeta.NewAttacker(vegeta.Timeout(60 * time.Second))
	results := attacker.Attack(targeter, rate, duration, "ipfs-ipns-publish-load")

	var metrics vegeta.Metrics
	for res := range results {
		metrics.Add(res)

		if res.Code == http.StatusOK {
			var resp struct {
				Name  string `json:"Name"`
				Value string `json:"Value"`
			}
			if err := json.Unmarshal(res.Body, &resp); err == nil && resp.Name != "" {
				ipnsNames = append(ipnsNames, resp.Name)
				// log.Printf("[IPNS Publish] SUCCESS Name=%s Value=%s", resp.Name, resp.Value)
			} else {
				log.Printf("[IPNS Publish] WARN: could not parse response body: %s", string(res.Body))
			}
		} else {
			log.Printf("[IPNS Publish] ERROR: Code=%d latency=%s bodylen=%d", res.Code, res.Latency, len(res.Body))
		}
	}

	metrics.Close()
	fmt.Printf("\n--- /api/v0/name/publish Summary ---\n")
	fmt.Printf("Requests: %d\n", metrics.Requests)
	fmt.Printf("Success: %.2f\n", metrics.Success)
	fmt.Printf("Throughput (bytes/sec): %.2f\n", metrics.Throughput)
	fmt.Printf("Latency P50: %s  P95: %s  P99: %s\n", metrics.Latencies.P50, metrics.Latencies.P95, metrics.Latencies.P99)

	if len(ipnsNames) > 0 {
		saveNamesToFile(ipnsFilePath, ipnsNames)
	}
}

// ensureIPFSKeyExists creates the key if it does not already exist
func ensureIPFSKeyExists(keyName string) {
	out, err := exec.Command("ipfs", "key", "list", "-l").Output()
	if err != nil {
		log.Fatalf("failed to list IPFS keys: %v", err)
	}

	if !containsKey(string(out), keyName) {
		log.Printf("Generating IPFS key: %s", keyName)
		if err := exec.Command("ipfs", "key", "gen", keyName).Run(); err != nil {
			log.Fatalf("failed to generate IPFS key %s: %v", keyName, err)
		}
	}
}

// containsKey checks if a key exists in `ipfs key list`
func containsKey(listOutput, keyName string) bool {
	return len(listOutput) > 0 && (len(listOutput) == 0 || stringContains(listOutput, keyName))
}

// stringContains is a helper to check substring
func stringContains(str, substr string) bool {
	return len(str) >= len(substr) && (len(str) == 0 || len(substr) == 0 || indexOf(str, substr) >= 0)
}

// simple indexOf function
func indexOf(str, substr string) int {
	for i := 0; i+len(substr) <= len(str); i++ {
		if str[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}

// LoadIPNSResolveAPI performs load testing against /name/resolve
func LoadIPNSResolveAPI() {
	ipnsNames := loadNamesFromFile(ipnsFilePath)
	if len(ipnsNames) == 0 {
		log.Fatal("No IPNS names found for resolve")
	}

	rate := vegeta.Rate{Freq: nameRequestsPerS, Per: time.Second}
	duration := nameRunDuration
	idx := 0

	targeter := func(t *vegeta.Target) error {
		name := ipnsNames[idx%len(ipnsNames)]
		idx++

		url := fmt.Sprintf("%s?arg=%s&recursive=true&nocache=true&dht-record-count=16&dht-timeout=30s", ipfsResolveURL, name)

		// log.Printf("[IPNS Resolve] Name=%s URL=%s", name, url)

		*t = vegeta.Target{
			Method: "POST",
			URL:    url,
			Header: http.Header{
				"Content-Type": []string{"application/x-www-form-urlencoded"},
			},
		}
		return nil
	}

	runVegeta(targeter, "ipfs-ipns-resolve-load", rate, duration, "/api/v0/name/resolve")
}

// --- Helper functions ---

func loadNamesFromFile(path string) []string {
	file, err := os.Open(path)
	if err != nil {
		log.Fatalf("could not open IPNS file: %v", err)
	}
	defer file.Close()

	var names []string
	if err := json.NewDecoder(file).Decode(&names); err != nil {
		log.Fatalf("could not decode IPNS file: %v", err)
	}
	return names
}

func saveNamesToFile(path string, names []string) {
	file, err := os.Create(path)
	if err != nil {
		log.Fatalf("could not create IPNS file: %v", err)
	}
	defer file.Close()

	if err := json.NewEncoder(file).Encode(names); err != nil {
		log.Fatalf("could not encode IPNS names to file: %v", err)
	}
}

func runVegeta(targeter vegeta.Targeter, name string, rate vegeta.Rate, duration time.Duration, apiName string) {
	attacker := vegeta.NewAttacker(vegeta.Timeout(30 * time.Second))
	var metrics vegeta.Metrics

	fmt.Printf("Starting %s attack: %d RPS for %s\n", apiName, rate.Freq, duration)
	results := attacker.Attack(targeter, rate, duration, name)

	for res := range results {
		metrics.Add(res)
		if res.Code != http.StatusOK {
			log.Printf("[%s] ERROR: Code=%d latency=%s bodylen=%d", apiName, res.Code, res.Latency, len(res.Body))
		} else {
			// log.Printf("[%s] SUCCESS: latency=%s bodylen=%d", apiName, res.Latency, len(res.Body))
		}
	}

	metrics.Close()
	fmt.Printf("\n--- %s Summary ---\n", apiName)
	fmt.Printf("Requests: %d\n", metrics.Requests)
	fmt.Printf("Success: %.2f\n", metrics.Success)
	fmt.Printf("Throughput (bytes/sec): %.2f\n", metrics.Throughput)
	fmt.Printf("Latency P50: %s  P95: %s  P99: %s\n", metrics.Latencies.P50, metrics.Latencies.P95, metrics.Latencies.P99)
}
