package apiloaders

import (
	"bufio"
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"mime/multipart"
	"net/http"
	"os"
	"time"

	vegeta "github.com/tsenart/vegeta/v12/lib"
)

// Configuration
const (
	addIPFSAPIURL   = "http://127.0.0.1:5001/api/v0/add?wrap-with-directory=true&pin=true"
	addRequestsPerS = 5                // RPS
	addRunDuration  = 10 * time.Second // test duration
	payloadSize     = 16 * 1024        // bytes per file (16 KB)
	cidFilePath     = "added_cids.json"
)

// LoadAddAPI performs a Vegeta load test against /api/v0/add
// and saves resulting CIDs to added_cids.json
func LoadAddAPI() {
	rate := vegeta.Rate{Freq: addRequestsPerS, Per: time.Second}
	duration := addRunDuration
	cids := make([]string, 0)

	// targeter generates a unique multipart POST request each time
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

		content := make([]byte, payloadSize)
		if _, err := rand.Read(content); err != nil {
			return fmt.Errorf("crypto/rand read: %w", err)
		}

		if _, err := part.Write(content); err != nil {
			return fmt.Errorf("write part: %w", err)
		}

		if err := writer.Close(); err != nil {
			return fmt.Errorf("close writer: %w", err)
		}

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
	results := attacker.Attack(targeter, rate, duration, "ipfs-add-load")
	var metrics vegeta.Metrics

	for res := range results {
		metrics.Add(res)

		// log.Printf("Response code=%d latency=%s bodylen=%d\n", res.Code, res.Latency, len(res.Body))

		if res.Code == http.StatusOK {
			// Parse NDJSON: multiple JSON objects per line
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
		}
	}

	metrics.Close()
	fmt.Printf("\n--- /api/v0/add Summary ---\n")
	fmt.Printf("Requests: %d\n", metrics.Requests)
	fmt.Printf("Success: %.2f\n", metrics.Success)
	fmt.Printf("Throughput (bytes/sec): %.2f\n", metrics.Throughput)
	fmt.Printf("Latency P50: %s  P95: %s  P99: %s\n", metrics.Latencies.P50, metrics.Latencies.P95, metrics.Latencies.P99)

	// Save all collected CIDs to file
	if len(cids) > 0 {
		file, err := os.Create(cidFilePath)
		if err != nil {
			log.Fatalf("could not create %s: %v", cidFilePath, err)
		}
		defer file.Close()
		if err := json.NewEncoder(file).Encode(cids); err != nil {
			log.Fatalf("could not write CIDs to file: %v", err)
		}
		fmt.Printf("Saved %d CIDs to %s\n", len(cids), cidFilePath)
	} else {
		fmt.Println("No CIDs saved")
	}
}

// randomHex returns a hex string of n bytes read from crypto/rand
func randomHex(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
