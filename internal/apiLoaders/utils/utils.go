package utils

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"mime/multipart"
	"os"
	"os/exec"
	"time"

	vegeta "github.com/tsenart/vegeta/v12/lib"
)

func CreateIpfsApiUrl(baseURL string, apiVersion string, apiPath string) string {
	return baseURL+apiVersion+apiPath
}

func GenerateVegetaPlot(filename string) {
	plotFile := filename + ".html"
	cmd := exec.Command("vegeta", "plot", filename+".bin")
	htmlOut, _ := os.Create(plotFile)
	cmd.Stdout = htmlOut
	if err := cmd.Run(); err != nil {
		log.Printf("failed to generate plot: %v", err)
	}
	htmlOut.Close()
	fmt.Printf("Generated Vegeta plot: %s\n", plotFile)
}

func StrdioTestingResults(metrics vegeta.Metrics, apiName string) {
	fmt.Printf("\n---+ %s+ ---\n", apiName)
	fmt.Printf("Requests: %d\n", metrics.Requests)
	fmt.Printf("Success: %.2f\n", metrics.Success)
	fmt.Printf("Throughput (bytes/sec): %.2f\n", metrics.Throughput)
	fmt.Printf("Latency P50: %s  P95: %s  P99: %s\n", metrics.Latencies.P50, metrics.Latencies.P95, metrics.Latencies.P99)
}

func SaveMetricsToJSON(metrics vegeta.Metrics, filename string) {
	mf, _ := os.Create(filename + ".json")
	json.NewEncoder(mf).Encode(metrics)
	mf.Close()
}


func randomHex(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
