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
	"path/filepath"
	"strings"
	"time"

	"github.com/schollz/progressbar/v3"

	vegeta "github.com/tsenart/vegeta/v12/lib"
)

func CreateIpfsApiUrl(baseURL string, apiVersion string, apiPath string) string {
	return baseURL+apiVersion+apiPath
}

func GenerateVegetaPlot(filename string, resultsDir string) {
    binFile := filepath.Join(resultsDir, filename+".bin")
    plotFile := filepath.Join(resultsDir, filename+".html")

    fi, err := os.Stat(binFile)
    if err != nil || fi.Size() == 0 {
        log.Printf("Skipping plot generation: %s not found or empty", binFile)
        return
    }

    cmd := exec.Command("vegeta", "plot", binFile)
    out, err := cmd.CombinedOutput()
    if err != nil {
        log.Printf("failed to generate plot: %v, output: %s", err, string(out))
        return
    }

    if err := os.WriteFile(plotFile, out, 0644); err != nil {
        log.Printf("failed to write plot file: %v", err)
        return
    }

    fmt.Printf("Generated Vegeta plot: %s\n", plotFile)
}


func StrdioTestingResults(metrics vegeta.Metrics, apiName string) {
	fmt.Printf("Requests: %d\n", metrics.Requests)
	fmt.Printf("Success: %.2f\n", metrics.Success)
	fmt.Printf("Throughput (bytes/sec): %.2f\n", metrics.Throughput)
	fmt.Printf("Latency P50: %s  P95: %s  P99: %s\n", metrics.Latencies.P50, metrics.Latencies.P95, metrics.Latencies.P99)
}

func SaveMetricsToJSON(metrics vegeta.Metrics, filename string, resultsDir string) {
    path := filepath.Join(resultsDir, filename+".json")
    mf, err := os.Create(path)
    if err != nil {
        log.Printf("cannot create metrics JSON file: %v", err)
        return
    }
    defer mf.Close()
    json.NewEncoder(mf).Encode(metrics)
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

func SaveCIDs(path string, cids []string, resultsDir string) {
    if len(cids) == 0 {
        fmt.Println("No CIDs to save")
        return
    }

    fullPath := filepath.Join(resultsDir, path)
    f, err := os.Create(fullPath)
    if err != nil {
        log.Fatalf("cannot create %s: %v", fullPath, err)
    }
    defer f.Close()

    if err := json.NewEncoder(f).Encode(cids); err != nil {
        log.Fatalf("cannot encode CIDs: %v", err)
    }
    fmt.Printf("Saved %d CIDs to %s\n", len(cids), fullPath)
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

func RunVegetaAttack(name string, resultsDir string, targeter vegeta.Targeter, rate vegeta.Rate, duration time.Duration, resultHandler func(*vegeta.Result)) (vegeta.Metrics, error) {
    attacker := vegeta.NewAttacker(vegeta.Timeout(30 * time.Second))
    results := attacker.Attack(targeter, rate, duration, fmt.Sprintf("ipfs-%s", name))

    var metrics vegeta.Metrics

    resultFile := fmt.Sprintf("%sresults_%s.bin", resultsDir, name)
    outFile, err := os.Create(resultFile)
    if err != nil {
        return metrics, fmt.Errorf("create result file: %w", err)
    }
    defer outFile.Close()
    enc := vegeta.NewEncoder(outFile)

    totalRequests := int(rate.Freq * int(duration.Seconds()))
    bar := progressbar.NewOptions(totalRequests,
        progressbar.OptionSetDescription("Running "+name),
        progressbar.OptionShowCount(),
        progressbar.OptionSetWidth(30),
    )

    for res := range results {
        metrics.Add(res)
        if err := enc.Encode(res); err != nil {
            log.Printf("[helpers] failed to encode result: %v", err)
        }

        if resultHandler != nil {
            resultHandler(res)
        }

        if res.Code != http.StatusOK {
            log.Printf("[%s] ERROR: Code=%d latency=%s bodylen=%d %s", name, res.Code, res.Latency, len(res.Body), res.Body)
        }

        bar.Add(1) // Продвигаем прогресс
    }

    metrics.Close()

    fmt.Println() // перенос строки после прогресс-бара
    StrdioTestingResults(metrics, "/api/v0/"+name)
    SaveMetricsToJSON(metrics, fmt.Sprintf("metrics_%s", name), resultsDir)
    GenerateVegetaPlot(fmt.Sprintf("results_%s", name), resultsDir)

    return metrics, nil
}

func IPFSKeyExists() (string, error) {
	out, err := exec.Command("ipfs", "key", "list", "-l").Output()
	if err != nil {
		return "", fmt.Errorf("failed to list ipfs keys: %w", err)
	}
	return string(out), nil
}

// Be aware of exec command if you use custom nodes
func EnsureIPFSKeyExists(keyName, repoDir string) {
	out, err := exec.Command("ipfs", "key", "list", "--repo-dir", repoDir).Output()
	if err != nil {
		log.Fatalf("failed to list IPFS keys in %s: %v", repoDir, err)
	}

	if !strings.Contains(string(out), keyName) {
		cmd := exec.Command("ipfs", "key", "gen", keyName, "--repo-dir", repoDir)
		if err := cmd.Run(); err != nil {
			log.Fatalf("failed to generate IPFS key %s in repo %s: %v", keyName, repoDir, err)
		}
	} else {
		log.Printf("IPFS key %s already exists in repo %s", keyName, repoDir)
	}
}

func MeasurePropagation(name string, ipfsCfg *config.IPFSConfig, timeout time.Duration, publishTime time.Time) time.Duration {

	resolveURL := fmt.Sprintf("%sname/resolve?arg=%s&recursive=true&nocache=true&dht-record-count=16&dht-timeout=30s",
		ipfsCfg.ResolverBaseURL+ipfsCfg.APIVersion, name)

	start := time.Now()
	if timeout <= 0 {
		timeout = 2 * time.Minute
	}

	for {
		resp, err := http.Post(resolveURL, "application/x-www-form-urlencoded", nil)
		if err == nil && resp.StatusCode == http.StatusOK {
			return time.Since(publishTime)
		}

		if time.Since(start) > timeout {
			log.Printf("[IPNS Propagation] TIMEOUT for %s", name)
			return timeout
		}

		time.Sleep(1 * time.Second)
	}
}