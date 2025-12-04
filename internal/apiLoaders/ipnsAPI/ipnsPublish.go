package ipns_apiloaders

import (
	"encoding/json"
	"fmt"
	"kubo_loadtesting/config"
	"kubo_loadtesting/internal/apiLoaders/utils"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"
	"github.com/schollz/progressbar/v3"
	vegeta "github.com/tsenart/vegeta/v12/lib"
)

// LoadIPNSPublishAPI публикует CID → получает IPNS → измеряет propagation latency → пишет в Vegeta .bin
func LoadIPNSPublishAPI(kuboCfg *config.KuboNamePublishConfig, vegetaCfg *config.VegetaConfig, ipfsCfg *config.IPFSConfig) {

	cids := utils.LoadCIDs(vegetaCfg.ResultDir + vegetaCfg.CIDFilePath)
	if len(cids) == 0 {
		log.Fatal("No CIDs found for IPNS publish")
	}

	keyNames := make([]string, len(cids))
	repoDir := "/Users/olegmalcev/.ipfs_node_base"

	for i := range cids {
		keyNames[i] = fmt.Sprintf("key-%d-%d", i, time.Now().UnixNano())
		utils.EnsureIPFSKeyExists(keyNames[i], repoDir)
	}

	resultsDir := vegetaCfg.ResultDir
	binName := "results_ipns_latency"
	binPath := filepath.Join(resultsDir, binName+".bin")

	os.Remove(binPath)
	f, err := os.OpenFile(binPath, os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Fatalf("Failed to open latency bin file: %v", err)
	}
	defer f.Close()

	enc := vegeta.NewEncoder(f)

	ipnsNames := make([]string, 0, len(cids))
	ipfsPublishURL := utils.CreateIpfsApiUrl(ipfsCfg.BaseURL, ipfsCfg.APIVersion, kuboCfg.APINamePublishPath)

	bar := progressbar.NewOptions(len(cids),
    progressbar.OptionSetDescription("Publishing IPNS"),
    progressbar.OptionShowCount(),
    progressbar.OptionShowIts(),
    progressbar.OptionSetItsString("ops"),
    progressbar.OptionSetWidth(20),
    progressbar.OptionSetPredictTime(true),
    progressbar.OptionClearOnFinish(),
)


	for i, cid := range cids {

		key := keyNames[i]
		url := fmt.Sprintf("%s?arg=%s&key=%s&resolve=true&lifetime=1h&ttl=5m&v1compat=true&allow-offline=true",
			ipfsPublishURL, cid, key)

		req, err := http.NewRequest("POST", url, nil)
		if err != nil {
			log.Printf("Failed to create publish request for %s: %v", cid, err)
			continue
		}
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

		startPublish := time.Now()


		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			log.Printf("[IPNS Publish] ERROR for %s: %v", cid, err)
			continue
		}

		var name string

		if resp.StatusCode == http.StatusOK {
			var body struct{ Name string `json:"Name"` }
			if err := json.NewDecoder(resp.Body).Decode(&body); err == nil {
				name = body.Name
				ipnsNames = append(ipnsNames, name)
			} else {
				log.Printf("[IPNS Publish] WARN: cannot parse response for CID %s", cid)
			}
		} else {
			log.Printf("[IPNS Publish] ERROR %d for %s", resp.StatusCode, cid)
		}
		resp.Body.Close()

		if name == "" {
			continue
		}

		latency := utils.MeasurePropagation(name, ipfsCfg, 2*time.Minute, startPublish)

		err = enc.Encode(&vegeta.Result{
			Attack:    "ipns_propagation",
			Timestamp: time.Now(),
			Seq:       uint64(i),
			Code:      http.StatusOK,
			Latency:   latency,
			Body:      []byte(cid),
		})
		if err != nil {
			log.Printf("Failed to encode result: %v", err)
		}

		bar.Add(1)
	}

	utils.GenerateVegetaPlot(binName, resultsDir)

	if len(ipnsNames) > 0 {
		utils.SaveNames(vegetaCfg.ResultDir+vegetaCfg.IPNSFilePath, ipnsNames)
	}
}
