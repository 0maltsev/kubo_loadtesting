package apiloaders

import (
	"encoding/json"
	"fmt"
	"kubo_loadtesting/config"
	"log"
	"net/http"
	"os"
	"os/exec"
	"sync/atomic"
	"time"

	vegeta "github.com/tsenart/vegeta/v12/lib"
)

// LoadPinAddAPI performs a Vegeta load test against /api/v0/pin/add using CIDs from file
func LoadPinAddAPI(kuboCfg *config.KuboPinAddConfig, vegetaCfg *config.VegetaConfig, ipfsCfg *config.IPFSConfig) {
	cids := loadCIDsFromFile(vegetaCfg.CIDFilePath)
	if len(cids) == 0 {
		log.Fatal("No CIDs found for pinning")
	}

	var idx uint64
	rate := vegeta.Rate{Freq: kuboCfg.APIPinAddRPS, Per: time.Second}
	ipfsPinAddURL := ipfsCfg.BaseURL + ipfsCfg.APIVersion + kuboCfg.APIPinAddPath

	targeter := func(t *vegeta.Target) error {
		cid := cids[atomic.AddUint64(&idx, 1)%uint64(len(cids))]
		url := fmt.Sprintf("%s?arg=%s&recursive=true", ipfsPinAddURL, cid)

		*t = vegeta.Target{
			Method: "POST",
			URL:    url,
			Header: http.Header{
				"Content-Type": []string{"application/x-www-form-urlencoded"},
			},
		}
		return nil
	}

	duration := time.Duration(kuboCfg.APIPinAddDurationSec) * time.Second
	runVegetaAttack("pin/add", targeter, rate, duration)
}

// LoadPinRmAPI performs a Vegeta load test against /api/v0/pin/rm using CIDs from file
func LoadPinRmAPI(kuboCfg *config.KuboPinRmConfig, vegetaCfg *config.VegetaConfig, ipfsCfg *config.IPFSConfig) {
	cids := loadCIDsFromFile(vegetaCfg.CIDFilePath)
	if len(cids) == 0 {
		log.Fatal("No CIDs found for unpinning")
	}
	time.Sleep(time.Duration(kuboCfg.APIPinRmSleepSec) * time.Second)

	var idx uint64
	rate := vegeta.Rate{Freq: kuboCfg.APIPinRmRPS, Per: time.Second}
	ipfsPinRmURL := ipfsCfg.BaseURL + ipfsCfg.APIVersion + kuboCfg.APIPinRmPath

	targeter := func(t *vegeta.Target) error {
		cid := cids[atomic.AddUint64(&idx, 1)%uint64(len(cids))]
		url := fmt.Sprintf("%s?arg=%s&recursive=true", ipfsPinRmURL, cid)

		*t = vegeta.Target{
			Method: "POST",
			URL:    url,
			Header: http.Header{
				"Content-Type": []string{"application/x-www-form-urlencoded"},
			},
		}
		return nil
	}

	duration := time.Duration(kuboCfg.APIPinRmDurationSec) * time.Second
	runVegetaAttack("pin/rm", targeter, rate, duration)
}

func loadCIDsFromFile(cidFilePath string) []string {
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

func runVegetaAttack(name string, targeter vegeta.Targeter, rate vegeta.Rate, duration time.Duration) {
	attacker := vegeta.NewAttacker()
	var metrics vegeta.Metrics

	fmt.Printf("Starting /api/v0/%s attack: %d RPS for %s\n", name, rate.Freq, duration)
	results := attacker.Attack(targeter, rate, duration, fmt.Sprintf("ipfs-%s-load", name))

	// ensure output directory exists
	outputDir := fmt.Sprintf("results_%s", sanitizeName(name))
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		log.Fatalf("failed to create output directory %s: %v", outputDir, err)
	}

	// save raw results
	resultFile := fmt.Sprintf("%s/results.bin", outputDir)
	outFile, err := os.Create(resultFile)
	if err != nil {
		log.Fatalf("failed to create results file: %v", err)
	}
	defer outFile.Close()
	enc := vegeta.NewEncoder(outFile)

	for res := range results {
		metrics.Add(res)
		if err := enc.Encode(res); err != nil {
			log.Printf("failed to encode result: %v", err)
		}

		if res.Code != http.StatusOK {
			log.Printf("[%s] ERROR: Code=%d latency=%s bodylen=%d\n", name, res.Code, res.Latency, len(res.Body))
		}
	}

	metrics.Close()
	fmt.Printf("\n--- /api/v0/%s Summary ---\n", name)
	fmt.Printf("Requests: %d\n", metrics.Requests)
	fmt.Printf("Rate: %.2f\n", metrics.Rate)
	fmt.Printf("Success: %.2f\n", metrics.Success)
	fmt.Printf("Throughput (bytes/sec): %.2f\n", metrics.Throughput)
	fmt.Printf("Latency P50: %s  P95: %s  P99: %s\n", metrics.Latencies.P50, metrics.Latencies.P95, metrics.Latencies.P99)

	// save metrics JSON
	metricsFile := fmt.Sprintf("%s/metrics.json", outputDir)
	mf, err := os.Create(metricsFile)
	if err == nil {
		json.NewEncoder(mf).Encode(metrics)
		mf.Close()
		fmt.Printf("Saved metrics to %s\n", metricsFile)
	}

	// generate HTML plot
	plotFile := fmt.Sprintf("%s/plot.html", outputDir)
	cmd := exec.Command("vegeta", "plot", resultFile)
	htmlOut, err := os.Create(plotFile)
	if err == nil {
		defer htmlOut.Close()
		cmd.Stdout = htmlOut
		if err := cmd.Run(); err != nil {
			log.Printf("failed to generate plot for %s: %v", name, err)
		} else {
			fmt.Printf("Generated Vegeta plot: %s\n", plotFile)
		}
	}
}


func sanitizeName(name string) string {
	return name
}
