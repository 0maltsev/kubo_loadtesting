package ipns_apiloaders

import (
	"fmt"
	"kubo_loadtesting/config"
	"kubo_loadtesting/internal/apiLoaders/utils"
	"log"
	"net/http"
	"time"

	vegeta "github.com/tsenart/vegeta/v12/lib"
)

// LoadIPNSResolveAPI performs load testing against /name/resolve
func LoadIPNSResolveAPI(kuboCfg *config.KuboNameResolveConfig, vegetaCfg *config.VegetaConfig, ipfsCfg *config.IPFSConfig) {
	ipnsNames := utils.LoadNames(vegetaCfg.ResultDir + vegetaCfg.IPNSFilePath)
	if len(ipnsNames) == 0 {
		log.Fatal("No IPNS names found for resolve")
	}

	rate := vegeta.Rate{Freq: kuboCfg.APINameResolveRPS, Per: time.Second}
	var idx int

	ipfsResolveURL := utils.CreateIpfsApiUrl(ipfsCfg.BaseURL, ipfsCfg.APIVersion, kuboCfg.APINameResolvePath)

	targeter := func(t *vegeta.Target) error {
		name := ipnsNames[idx%len(ipnsNames)]
		idx++

		url := fmt.Sprintf("%s?arg=%s&recursive=true&nocache=true&dht-record-count=16&dht-timeout=30s",
			ipfsResolveURL, name)

		*t = vegeta.Target{
			Method: "POST",
			URL:    url,
			Header: http.Header{
				"Content-Type": []string{"application/x-www-form-urlencoded"},
			},
		}
		return nil
	}

	duration := time.Duration(kuboCfg.APINameResolveDurationSec) * time.Second

	if _, err := utils.RunVegetaAttack("ipns_resolve", vegetaCfg.ResultDir, targeter, rate, duration, nil); err != nil {
		log.Fatalf("ipns resolve attack failed: %v", err)
	}
}
