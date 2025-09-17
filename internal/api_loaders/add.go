package apiloaders

import (
	"bufio"
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"kubo_loadtesting/config"
	"log"
	"mime/multipart"
	"net/http"
	"os"
	"os/exec"
	"time"

	vegeta "github.com/tsenart/vegeta/v12/lib"
)

// LoadAddAPI performs a Vegeta load test against /api/v0/add
func LoadAddAPI(kuboCfg *config.KuboAddConfig, vegetaCfg *config.VegetaConfig, ipfsCfg *config.IPFSConfig) {
	rate := vegeta.Rate{Freq: kuboCfg.APIAddRPS, Per: time.Second}
	cids := make([]string, 0)

	targeter := func(t *vegeta.Target) error {
		var buf bytes.Buffer
		writer := multipart.NewWriter(&buf)

		suffix, err := randomHex(6)
		if err != nil {
			return err
		}
		filename := fmt.Sprintf("file-%d-%s.bin", time.Now().UnixNano(), suffix)

		part, err := writer.CreateFormFile("file", filename)
		if err != nil {
			return fmt.Errorf("create form file: %w", err)
		}

		content := make([]byte, kuboCfg.APIAddPayloadSize)
		if _, err := rand.Read(content); err != nil {
			return fmt.Errorf("crypto/rand read: %w", err)
		}

		if _, err := part.Write(content); err != nil {
			return fmt.Errorf("write part: %w", err)
		}

		if err := writer.Close(); err != nil {
			return fmt.Errorf("close writer: %w", err)
		}

		addIPFSAPIURL := ipfsCfg.BaseURL + ipfsCfg.APIVersion + kuboCfg.APIAddPath

		*t = vegeta.Target{
			Method: "POST",
			URL:    addIPFSAPIURL,
			Body:   buf.Bytes(),
			Header: http.Header{
				"Content-Type": []string{writer.FormDataContentType()},
			},
		}
		return nil
	}

	attacker := vegeta.NewAttacker()
	duration := time.Duration(kuboCfg.APIAddDurationSec) * time.Second
	results := attacker.Attack(targeter, rate, duration, kuboCfg.APIAddTestName)
	var metrics vegeta.Metrics

	// Save raw results for plotting
	resultFile, _ := os.Create("results_add.bin")
	defer resultFile.Close()
	encoder := vegeta.NewEncoder(resultFile)

	for res := range results {
		metrics.Add(res)
		encoder.Encode(res)

		if res.Code == http.StatusOK {
			scanner := bufio.NewScanner(bytes.NewReader(res.Body))
			for scanner.Scan() {
				line := scanner.Bytes()
				var resp struct {
					Hash string `json:"Hash"`
					Name string `json:"Name"`
				}
				if err := json.Unmarshal(line, &resp); err != nil {
					log.Printf("Failed to parse line: %s error: %v", line, err)
					continue
				}
				if resp.Hash != "" {
					cids = append(cids, resp.Hash)
				}
			}
			if err := scanner.Err(); err != nil {
				log.Printf("Error reading response: %v", err)
			}
		} else {
			log.Printf("non-200 response code=%d latency=%s bodylen=%d", res.Code, res.Latency, len(res.Body))
		}
	}

	metrics.Close()
	fmt.Printf("\n--- /api/v0/add Summary ---\n")
	fmt.Printf("Requests: %d\n", metrics.Requests)
	fmt.Printf("Success: %.2f\n", metrics.Success)
	fmt.Printf("Throughput (bytes/sec): %.2f\n", metrics.Throughput)
	fmt.Printf("Latency P50: %s  P95: %s  P99: %s\n", metrics.Latencies.P50, metrics.Latencies.P95, metrics.Latencies.P99)

	// Save metrics JSON
	mf, _ := os.Create("metrics_add.json")
	json.NewEncoder(mf).Encode(metrics)
	mf.Close()

	// Generate Vegeta plot
	plotFile := "plot_add.html"
	cmd := exec.Command("vegeta", "plot", "results_add.bin")
	htmlOut, _ := os.Create(plotFile)
	cmd.Stdout = htmlOut
	if err := cmd.Run(); err != nil {
		log.Printf("failed to generate plot: %v", err)
	}
	htmlOut.Close()
	fmt.Printf("Generated Vegeta plot: %s\n", plotFile)

	// Save CIDs
	if len(cids) > 0 {
		file, err := os.Create(vegetaCfg.CIDFilePath)
		if err != nil {
			log.Fatalf("could not create %s: %v", vegetaCfg.CIDFilePath, err)
		}
		defer file.Close()
		if err := json.NewEncoder(file).Encode(cids); err != nil {
			log.Fatalf("could not write CIDs to file: %v", err)
		}
		fmt.Printf("Saved %d CIDs to %s\n", len(cids), vegetaCfg.CIDFilePath)
	} else {
		fmt.Println("No CIDs saved")
	}
}

func randomHex(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
