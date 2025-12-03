package cat_apiloaders

import (
	"encoding/json"
	"fmt"
	"kubo_loadtesting/config"
	"kubo_loadtesting/internal/apiLoaders/utils"
	"log"
	"net/http"
	"os"
	"time"

	vegeta "github.com/tsenart/vegeta/v12/lib"
)

// Vegeta load test against /api/v0/cat
func LoadCatAPI(kuboCfg *config.KuboCatConfig, vegetaCfg *config.VegetaConfig, ipfsCfg *config.IPFSConfig) {
	file, err := os.Open(vegetaCfg.ResultDir + vegetaCfg.CIDFilePath)
	if err != nil {
		log.Fatalf("could not open CID file: %v", err)
	}
	defer file.Close()

	var testCatCIDs []string
	if err := json.NewDecoder(file).Decode(&testCatCIDs); err != nil {
		log.Fatalf("could not decode CID file: %v", err)
	}

	rate := vegeta.Rate{Freq: kuboCfg.APICatRPS, Per: time.Second}
	duration := time.Duration(kuboCfg.APICatDurationSec) * time.Second

	catURL := utils.CreateIpfsApiUrl(ipfsCfg.BaseURL, ipfsCfg.APIVersion, kuboCfg.APICatPath)

	targeter := func(t *vegeta.Target) error {
		if len(testCatCIDs) == 0 {
			return fmt.Errorf("no CIDs to test")
		}

		cid := testCatCIDs[time.Now().UnixNano()%int64(len(testCatCIDs))]

		*t = vegeta.Target{
			Method: "POST",
			URL:    fmt.Sprintf("%s?arg=%s", catURL, cid),
			Header: http.Header{
				"Content-Type": []string{"application/x-www-form-urlencoded"},
			},
		}
		return nil
	}

	utils.RunVegetaAttack( kuboCfg.APICatTestName, vegetaCfg.ResultDir, targeter, rate, duration, nil)
}
