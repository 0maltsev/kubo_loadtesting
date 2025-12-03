package apiloaders

import (
	"fmt"
	"kubo_loadtesting/config"
	"kubo_loadtesting/internal/apiLoaders/utils"
	"log"
	"net/http"
	"sync/atomic"
	"time"

	vegeta "github.com/tsenart/vegeta/v12/lib"
)

// Vegeta load test against /api/v0/pin/add
func LoadPinAddAPI(kuboCfg *config.KuboPinAddConfig, vegetaCfg *config.VegetaConfig, ipfsCfg *config.IPFSConfig) {
	cids := loadCIDsFromFile(vegetaCfg.CIDFilePath)
	if len(cids) == 0 {
		log.Fatal("No CIDs found for pinning")
	}

	var idx uint64
	rate := vegeta.Rate{Freq: kuboCfg.APIPinAddRPS, Per: time.Second}
	ipfsPinAddURL := utils.CreateIpfsApiUrl(ipfsCfg.BaseURL, ipfsCfg.APIVersion, kuboCfg.APIPinAddPath)

	targeter := func(t *vegeta.Target) error {
		cid := cids[atomic.AddUint64(&idx, 1)%uint64(len(cids))]
		url := fmt.Sprintf("%s?arg=%s&recursive=true", ipfsPinAddURL, cid)

		*t = vegeta.Target{
			Method: "POST",
			URL:    url,
			Header: http.Header{
				"Content-Type": []string{"application/x-www-form-urlencoded"},
			},
		}
		return nil
	}

	duration := time.Duration(kuboCfg.APIPinAddDurationSec) * time.Second
	runVegetaAttack("pin/add", targeter, rate, duration)
}

// Vegeta load test against /api/v0/pin/rm
func LoadPinRmAPI(kuboCfg *config.KuboPinRmConfig, vegetaCfg *config.VegetaConfig, ipfsCfg *config.IPFSConfig) {
	cids := loadCIDsFromFile(vegetaCfg.CIDFilePath)
	if len(cids) == 0 {
		log.Fatal("No CIDs found for unpinning")
	}
	time.Sleep(time.Duration(kuboCfg.APIPinRmSleepSec) * time.Second)

	var idx uint64
	rate := vegeta.Rate{Freq: kuboCfg.APIPinRmRPS, Per: time.Second}
	ipfsPinRmURL := utils.CreateIpfsApiUrl(ipfsCfg.BaseURL, ipfsCfg.APIVersion, kuboCfg.APIPinRmPath)

	targeter := func(t *vegeta.Target) error {
		cid := cids[atomic.AddUint64(&idx, 1)%uint64(len(cids))]
		url := fmt.Sprintf("%s?arg=%s&recursive=true", ipfsPinRmURL, cid)

		*t = vegeta.Target{
			Method: "POST",
			URL:    url,
			Header: http.Header{
				"Content-Type": []string{"application/x-www-form-urlencoded"},
			},
		}
		return nil
	}

	duration := time.Duration(kuboCfg.APIPinRmDurationSec) * time.Second
	runVegetaAttack("pin/rm", targeter, rate, duration)
}