package apiloaders

import (
	"bufio"
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
	"mime/multipart"

	vegeta "github.com/tsenart/vegeta/v12/lib"
)

func randomHex(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func saveCIDs(cids []string, filepath string) {
	if len(cids) > 0 {
		file, err := os.Create(filepath)
		if err != nil {
			log.Fatalf("could not create %s: %v", filepath, err)
		}
		defer file.Close()
		if err := json.NewEncoder(file).Encode(cids); err != nil {
			log.Fatalf("could not write CIDs to file: %v", err)
		}
		fmt.Printf("Saved %d CIDs to %s\n", len(cids), filepath)
	} else {
		fmt.Println("No CIDs saved")
	}
}

func saveRawResultsForPlotting(cids []string, metrics vegeta.Metrics, results <-chan *vegeta.Result) {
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
}

func createFileName() (string, error) {
	suffix, err := randomHex(6)
	if err != nil {
		return "", err
	}
	filename := fmt.Sprintf("file-%d-%s.bin", time.Now().UnixNano(), suffix)
	return filename,  nil
}

func writeData(payloadSize int, writer *multipart.Writer) error{
	filename, err := createFileName()
		if err != nil {
			return err
		}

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
		return nil
}
