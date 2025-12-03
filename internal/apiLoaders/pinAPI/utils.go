package apiloaders

import (
	"encoding/json"
	"fmt"
	"kubo_loadtesting/internal/apiLoaders/utils"
	"log"
	"net/http"
	"os"
	"time"

	vegeta "github.com/tsenart/vegeta/v12/lib"
)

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
	results := attacker.Attack(targeter, rate, duration, fmt.Sprintf("ipfs-%s-load", name))
	var metrics vegeta.Metrics

	resultFile, _ := os.Create("pin_" + name + "_results.bin")
	defer resultFile.Close()
	encoder := vegeta.NewEncoder(resultFile)

	for res := range results {
		metrics.Add(res)
		encoder.Encode(res)

		if res.Code != http.StatusOK {
			log.Printf("[%s] ERROR: Code=%d latency=%s bodylen=%d\n", name, res.Code, res.Latency, len(res.Body))
		}
	}

	metrics.Close()
	utils.StrdioTestingResults(metrics, "/api/v0/"+name)
	
	utils.SaveMetricsToJSON(metrics, "metrics_pin_" + name)

	utils.GenerateVegetaPlot("plot_pin_"+name)
}
