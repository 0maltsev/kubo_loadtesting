package apiloaders

import (
	"encoding/json"
	"fmt"
	"kubo_loadtesting/config"
	"log"
	"net/http"
	"os"
	"time"
	"os/exec"

	vegeta "github.com/tsenart/vegeta/v12/lib"
)

// LoadCatAPI performs a load test against /api/v0/cat using CIDs from added_cids.json
func LoadCatAPI(kuboCfg *config.KuboCatConfig, vegetaCfg *config.VegetaConfig, ipfsCfg *config.IPFSConfig) {
	file, err := os.Open(vegetaCfg.CIDFilePath)
	if err != nil {
		log.Fatalf("could not open CID file: %v", err)
	}
	defer file.Close()

	var testCatCIDs []string
	if err := json.NewDecoder(file).Decode(&testCatCIDs); err != nil {
		log.Fatalf("could not decode CID file: %v", err)
	}

	rate := vegeta.Rate{Freq: kuboCfg.APICatRPS, Per: time.Second}
	catIPFSAPIURL := ipfsCfg.BaseURL + ipfsCfg.APIVersion + kuboCfg.APICatPath

	targeter := func(t *vegeta.Target) error {
		if len(testCatCIDs) == 0 {
			return fmt.Errorf("no CIDs to test")
		}
		cid := testCatCIDs[time.Now().UnixNano()%int64(len(testCatCIDs))]
		url := fmt.Sprintf("%s?arg=%s", catIPFSAPIURL, cid)

		*t = vegeta.Target{
			Method: "POST",
			URL:    url,
			Header: http.Header{
				"Content-Type": []string{"application/x-www-form-urlencoded"},
			},
		}
		return nil
	}

	attacker := vegeta.NewAttacker()
	var metrics vegeta.Metrics
	duration := time.Duration(kuboCfg.APICatDurationSec) * time.Second

	fmt.Printf("Starting /api/v0/cat attack: %d RPS for %d seconds\n", kuboCfg.APICatRPS, kuboCfg.APICatDurationSec)
	results := attacker.Attack(targeter, rate, duration, kuboCfg.APICatTestName)

	// Save raw results to a file
	resultFile := "results_cat.bin"
	outFile, _ := os.Create(resultFile)
	defer outFile.Close()
	enc := vegeta.NewEncoder(outFile)

	for res := range results {
		metrics.Add(res)
		enc.Encode(res)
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

	// Save metrics JSON
	mf, _ := os.Create("metrics_cat.json")
	json.NewEncoder(mf).Encode(metrics)
	mf.Close()

	// Generate interactive Vegeta plot
	plotFile := "plot_cat.html"
	cmd := exec.Command("vegeta", "plot", resultFile)
	htmlOut, _ := os.Create(plotFile)
	cmd.Stdout = htmlOut
	if err := cmd.Run(); err != nil {
		log.Printf("failed to generate plot for cat: %v", err)
	}
	htmlOut.Close()
	fmt.Printf("Generated Vegeta plot: %s\n", plotFile)
}
