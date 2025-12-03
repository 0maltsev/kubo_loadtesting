package ipns_apiloaders

import (
	"encoding/json"
	"fmt"
	"kubo_loadtesting/config"
	"kubo_loadtesting/internal/apiLoaders/utils"
	"log"
	"net/http"
	"time"

	vegeta "github.com/tsenart/vegeta/v12/lib"
)

// LoadIPNSPublishAPI publishes CIDs via IPNS and measures propagation time.
func LoadIPNSPublishAPI(kuboCfg *config.KuboNamePublishConfig, vegetaCfg *config.VegetaConfig, ipfsCfg *config.IPFSConfig) {
	cids := utils.LoadCIDs(vegetaCfg.ResultDir + vegetaCfg.CIDFilePath)
	if len(cids) == 0 {
		log.Fatal("No CIDs found for IPNS publish")
	}

	for i := 0; i < len(cids); i++ {
		keyName := fmt.Sprintf("key-%d", i)
		utils.EnsureIPFSKeyExists(keyName)
	}

	rate := vegeta.Rate{Freq: kuboCfg.APINamePublishRPS, Per: time.Second}
	ipnsNames := make([]string, 0, len(cids))
	var idx int

	ipfsPublishURL := utils.CreateIpfsApiUrl(ipfsCfg.BaseURL, ipfsCfg.APIVersion, kuboCfg.APINamePublishPath)

	targeter := func(t *vegeta.Target) error {
		cid := cids[idx%len(cids)]
		key := fmt.Sprintf("key-%d", idx)
		idx++

		url := fmt.Sprintf("%s?arg=%s&key=%s&resolve=true&lifetime=1h&ttl=5m&v1compat=true&allow-offline=true",
			ipfsPublishURL, cid, key)

		*t = vegeta.Target{
			Method: "POST",
			URL:    url,
			Header: http.Header{
				"Content-Type": []string{"application/x-www-form-urlencoded"},
			},
		}

		time.Sleep(time.Duration(kuboCfg.APINamePublishSleepSec) * time.Second)
		return nil
	}

	handler := func(res *vegeta.Result) {
		if res.Code == http.StatusOK {
			var resp struct {
				Name  string `json:"Name"`
				Value string `json:"Value"`
			}
			if err := json.Unmarshal(res.Body, &resp); err == nil && resp.Name != "" {
				ipnsNames = append(ipnsNames, resp.Name)
				go utils.MeasureIPNSPropagation(resp.Name, ipfsCfg, 1*time.Minute)
			} else {
				log.Printf("[IPNS Publish] WARN: could not parse response body: %s", string(res.Body))
			}
		} else {
			log.Printf("[IPNS Publish] ERROR: Code=%d latency=%s bodylen=%d",
				res.Code, res.Latency, len(res.Body))
		}
	}

	duration := time.Duration(kuboCfg.APINamePublishDurationSec) * time.Second

	if _, err := utils.RunVegetaAttack("ipns_publish", vegetaCfg.ResultDir, targeter, rate, duration, handler); err != nil {
		log.Fatalf("ipns publish attack failed: %v", err)
	}

	if len(ipnsNames) > 0 {
		utils.SaveNames(vegetaCfg.IPNSFilePath, ipnsNames)
	}
}
