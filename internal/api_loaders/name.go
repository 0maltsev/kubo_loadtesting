package apiloaders

import (
	"encoding/json"
	"fmt"
	"kubo_loadtesting/config"
	"log"
	"net/http"
	"os"
	"os/exec"
	"time"

	vegeta "github.com/tsenart/vegeta/v12/lib"
)

// LoadIPNSPublishAPI publishes CIDs via IPNS and measures propagation time.
func LoadIPNSPublishAPI(kuboCfg *config.KuboNamePublishConfig, vegetaCfg *config.VegetaConfig, ipfsCfg *config.IPFSConfig) {
	cids := loadCIDsFromFile(vegetaCfg.CIDFilePath)
	if len(cids) == 0 {
		log.Fatal("No CIDs found for IPNS publish")
	}

	for i := 0; i < len(cids); i++ {
		keyName := fmt.Sprintf("key-%d", i)
		ensureIPFSKeyExists(keyName)
	}

	rate := vegeta.Rate{Freq: kuboCfg.APINamePublishRPS, Per: time.Second}
	ipnsNames := make([]string, 0, len(cids))
	idx := 0

	ipfsPublishURL := ipfsCfg.BaseURL + ipfsCfg.APIVersion + kuboCfg.APINamePublishPath

	targeter := func(t *vegeta.Target) error {
		cid := cids[idx%len(cids)]
		key := fmt.Sprintf("key-%d", idx)
		idx++

		url := fmt.Sprintf("%s?arg=%s&key=%s&resolve=true&lifetime=1h&ttl=5m&v1compat=true&allow-offline=true",
			ipfsPublishURL, cid, key)

		*t = vegeta.Target{
			Method: "POST",
			URL:    url,
			Header: http.Header{
				"Content-Type": []string{"application/x-www-form-urlencoded"},
			},
		}

		time.Sleep(time.Duration(kuboCfg.APINamePublishSleepSec) * time.Second)
		return nil
	}

	attacker := vegeta.NewAttacker(vegeta.Timeout(60 * time.Second))
	duration := time.Duration(kuboCfg.APINamePublishDurationSec) * time.Second
	results := attacker.Attack(targeter, rate, duration, kuboCfg.APINamePublishTestName)

	resultFile := "results_ipns_publish.bin"
	outFile, _ := os.Create(resultFile)
	defer outFile.Close()
	enc := vegeta.NewEncoder(outFile)

	var metrics vegeta.Metrics
	for res := range results {
		metrics.Add(res)
		enc.Encode(res)

		if res.Code == http.StatusOK {
			var resp struct {
				Name  string `json:"Name"`
				Value string `json:"Value"`
			}
			if err := json.Unmarshal(res.Body, &resp); err == nil && resp.Name != "" {
				ipnsNames = append(ipnsNames, resp.Name)
				go measureIPNSPropagation(resp.Name, ipfsCfg)
			} else {
				log.Printf("[IPNS Publish] WARN: could not parse response body: %s", string(res.Body))
			}
		} else {
			log.Printf("[IPNS Publish] ERROR: Code=%d latency=%s bodylen=%d",
				res.Code, res.Latency, len(res.Body))
		}
	}

	metrics.Close()
	fmt.Printf("\n--- /api/v0/name/publish Summary ---\n")
	fmt.Printf("Requests: %d\n", metrics.Requests)
	fmt.Printf("Success: %.2f\n", metrics.Success)
	fmt.Printf("Throughput (bytes/sec): %.2f\n", metrics.Throughput)
	fmt.Printf("Latency P50: %s  P95: %s  P99: %s\n",
		metrics.Latencies.P50, metrics.Latencies.P95, metrics.Latencies.P99)

	// Save metrics JSON
	mf, _ := os.Create("metrics_ipns_publish.json")
	json.NewEncoder(mf).Encode(metrics)
	mf.Close()

	// Generate Vegeta plot
	plotFile := "plot_ipns_publish.html"
	cmd := exec.Command("vegeta", "plot", resultFile)
	htmlOut, _ := os.Create(plotFile)
	cmd.Stdout = htmlOut
	if err := cmd.Run(); err != nil {
		log.Printf("failed to generate plot for publish: %v", err)
	}
	htmlOut.Close()
	fmt.Printf("Generated Vegeta plot: %s\n", plotFile)

	if len(ipnsNames) > 0 {
		saveNamesToFile(vegetaCfg.IPNSFilePath, ipnsNames)
	}
}

// measureIPNSPropagation repeatedly resolves an IPNS name until success or timeout.
func measureIPNSPropagation(name string, ipfsCfg *config.IPFSConfig) {
	start := time.Now()
	ipfsResolveURL := ipfsCfg.BaseURL + ipfsCfg.APIVersion + "name/resolve"
	timeout := 1 * time.Minute

	for {
		elapsed := time.Since(start)
		resp, err := http.Post(fmt.Sprintf("%s?arg=%s", ipfsResolveURL, name), "", nil)
		if err == nil && resp.StatusCode == http.StatusOK {
			log.Printf("[IPNS Propagation] Name=%s propagated in %s", name, elapsed)
			return
		}
		if elapsed > timeout {
			log.Printf("[IPNS Propagation] Name=%s not resolvable after %s", name, elapsed)
			return
		}
		time.Sleep(1 * time.Second)
	}
}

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

func containsKey(listOutput, keyName string) bool {
	return stringContains(listOutput, keyName)
}

func stringContains(str, substr string) bool {
	return indexOf(str, substr) >= 0
}

func indexOf(str, substr string) int {
	for i := 0; i+len(substr) <= len(str); i++ {
		if str[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}

// LoadIPNSResolveAPI performs load testing against /name/resolve
func LoadIPNSResolveAPI(kuboCfg *config.KuboNameResolveConfig, vegetaCfg *config.VegetaConfig, ipfsCfg *config.IPFSConfig) {
	ipnsNames := loadNamesFromFile(vegetaCfg.IPNSFilePath)
	if len(ipnsNames) == 0 {
		log.Fatal("No IPNS names found for resolve")
	}

	rate := vegeta.Rate{Freq: kuboCfg.APINameResolveRPS, Per: time.Second}
	idx := 0

	targeter := func(t *vegeta.Target) error {
		name := ipnsNames[idx%len(ipnsNames)]
		idx++
		ipfsResolveURL := ipfsCfg.BaseURL + ipfsCfg.APIVersion + kuboCfg.APINameResolvePath

		url := fmt.Sprintf("%s?arg=%s&recursive=true&nocache=true&dht-record-count=16&dht-timeout=30s",
			ipfsResolveURL, name)

		*t = vegeta.Target{
			Method: "POST",
			URL:    url,
			Header: http.Header{
				"Content-Type": []string{"application/x-www-form-urlencoded"},
			},
		}
		return nil
	}

	duration := time.Duration(kuboCfg.APINameResolveDurationSec) * time.Second
	runVegeta(targeter, kuboCfg.APINameResolveTestName, rate, duration, "/api/v0/name/resolve")
}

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

	resultFile := "results_ipns_resolve.bin"
	outFile, _ := os.Create(resultFile)
	defer outFile.Close()
	enc := vegeta.NewEncoder(outFile)

	fmt.Printf("Starting %s attack: %d RPS for %s\n", apiName, rate.Freq, duration)
	results := attacker.Attack(targeter, rate, duration, name)

	for res := range results {
		metrics.Add(res)
		enc.Encode(res)
		if res.Code != http.StatusOK {
			log.Printf("[%s] ERROR: Code=%d latency=%s bodylen=%d",
				apiName, res.Code, res.Latency, len(res.Body))
		}
	}

	metrics.Close()
	fmt.Printf("\n--- %s Summary ---\n", apiName)
	fmt.Printf("Requests: %d\n", metrics.Requests)
	fmt.Printf("Success: %.2f\n", metrics.Success)
	fmt.Printf("Throughput (bytes/sec): %.2f\n", metrics.Throughput)
	fmt.Printf("Latency P50: %s  P95: %s  P99: %s\n",
		metrics.Latencies.P50, metrics.Latencies.P95, metrics.Latencies.P99)

	// Save metrics JSON
	mf, _ := os.Create("metrics_ipns_resolve.json")
	json.NewEncoder(mf).Encode(metrics)
	mf.Close()

	// Generate Vegeta plot
	plotFile := "plot_ipns_resolve.html"
	cmd := exec.Command("vegeta", "plot", resultFile)
	htmlOut, _ := os.Create(plotFile)
	cmd.Stdout = htmlOut
	if err := cmd.Run(); err != nil {
		log.Printf("failed to generate plot for resolve: %v", err)
	}
	htmlOut.Close()
	fmt.Printf("Generated Vegeta plot: %s\n", plotFile)
}
