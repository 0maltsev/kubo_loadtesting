package utils

import (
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
	"strings"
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

func RandomHex(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func RandomBytes(n int) ([]byte, error) {
	b := make([]byte, n)
	_, err := rand.Read(b)
	return b, err
}

func SaveCIDs(path string, cids []string) {
	if len(cids) == 0 {
		fmt.Println("No CIDs to save")
		return
	}
	f, err := os.Create(path)
	if err != nil {
		log.Fatalf("cannot create %s: %v", path, err)
	}
	defer f.Close()

	if err := json.NewEncoder(f).Encode(cids); err != nil {
		log.Fatalf("cannot encode CIDs: %v", err)
	}
	fmt.Printf("Saved %d CIDs to %s\n", len(cids), path)
}

func LoadCIDs(path string) []string {
	f, err := os.Open(path)
	if err != nil {
		log.Fatalf("cannot open CID file: %v", err)
	}
	defer f.Close()

	var cids []string
	if err := json.NewDecoder(f).Decode(&cids); err != nil {
		log.Fatalf("cannot decode CIDs: %v", err)
	}
	return cids
}

func SaveNames(path string, names []string) {
	if len(names) == 0 {
		fmt.Println("No names to save")
		return
	}
	f, err := os.Create(path)
	if err != nil {
		log.Fatalf("cannot create %s: %v", path, err)
	}
	defer f.Close()

	if err := json.NewEncoder(f).Encode(names); err != nil {
		log.Fatalf("cannot encode names: %v", err)
	}
	fmt.Printf("Saved %d names to %s\n", len(names), path)
}

func LoadNames(path string) []string {
	f, err := os.Open(path)
	if err != nil {
		log.Fatalf("cannot open names file: %v", err)
	}
	defer f.Close()

	var names []string
	if err := json.NewDecoder(f).Decode(&names); err != nil {
		log.Fatalf("cannot decode names: %v", err)
	}
	return names
}

func WriteRandomMultipartFile(w *multipart.Writer, size int) (string, error) {
	suffix, err := RandomHex(6)
	if err != nil {
		return "", err
	}

	filename := fmt.Sprintf("file-%d-%s.bin", time.Now().UnixNano(), suffix)
	part, err := w.CreateFormFile("file", filename)
	if err != nil {
		return "", err
	}

	content, err := RandomBytes(size)
	if err != nil {
		return "", err
	}

	if _, err := part.Write(content); err != nil {
		return "", err
	}

	if err := w.Close(); err != nil {
		return "", err
	}

	return filename, nil
}


// RunVegetaAttack запускает атаку, записывает результаты в .bin,
// сохраняет metrics->json, вызывает utils.GenerateVegetaPlot,
// логирует ошибки и вызывает optional resultHandler для каждой записи.

func RunVegetaAttack(name string, targeter vegeta.Targeter, rate vegeta.Rate, duration time.Duration, resultHandler func(*vegeta.Result)) (vegeta.Metrics, error) {
	attacker := vegeta.NewAttacker(vegeta.Timeout(30 * time.Second))
	results := attacker.Attack(targeter, rate, duration, fmt.Sprintf("ipfs-%s", name))

	var metrics vegeta.Metrics

	resultFile := fmt.Sprintf("results_%s.bin", name)
	outFile, err := os.Create(resultFile)
	if err != nil {
		return metrics, fmt.Errorf("create result file: %w", err)
	}
	defer outFile.Close()
	enc := vegeta.NewEncoder(outFile)

	for res := range results {
		metrics.Add(res)
		if err := enc.Encode(res); err != nil {
			log.Printf("[helpers] failed to encode result: %v", err)
		}

		if resultHandler != nil {
			resultHandler(res)
		}

		if res.Code != http.StatusOK {
			log.Printf("[%s] ERROR: Code=%d latency=%s bodylen=%d", name, res.Code, res.Latency, len(res.Body))
		}
	}

	metrics.Close()

	StrdioTestingResults(metrics, "/api/v0/"+name)

	SaveMetricsToJSON(metrics, fmt.Sprintf("metrics_%s", name))
	GenerateVegetaPlot(fmt.Sprintf("plot_%s", name))

	return metrics, nil
}

func IPFSKeyExists() (string, error) {
	out, err := exec.Command("ipfs", "key", "list", "-l").Output()
	if err != nil {
		return "", fmt.Errorf("failed to list ipfs keys: %w", err)
	}
	return string(out), nil
}

func EnsureIPFSKeyExists(keyName string) {
	out, err := IPFSKeyExists()
	if err != nil {
		log.Fatalf("failed to list IPFS keys: %v", err)
	}
	if !strings.Contains(out, keyName) {
		log.Printf("Generating IPFS key: %s", keyName)
		if err := exec.Command("ipfs", "key", "gen", keyName).Run(); err != nil {
			log.Fatalf("failed to generate IPFS key %s: %v", keyName, err)
		}
	}
}

func MeasureIPNSPropagation(name string, ipfsCfg *config.IPFSConfig, timeout time.Duration) {
	start := time.Now()
	ipfsResolveURL := ipfsCfg.BaseURL + ipfsCfg.APIVersion + "name/resolve"

	if timeout <= 0 {
		timeout = 1 * time.Minute
	}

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
