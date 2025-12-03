package apiloaders

import (
	"bytes"
	"kubo_loadtesting/config"
	"kubo_loadtesting/internal/apiLoaders/utils"
	"mime/multipart"
	"net/http"
	"time"

	vegeta "github.com/tsenart/vegeta/v12/lib"
)

// Vegeta load test against /api/v0/add
func LoadAddAPI(kuboCfg *config.KuboAddConfig, vegetaCfg *config.VegetaConfig, ipfsCfg *config.IPFSConfig) {
	rate := vegeta.Rate{Freq: kuboCfg.APIAddRPS, Per: time.Second}
	cids := make([]string, 0)

	targeter := func(t *vegeta.Target) error {
		var buf bytes.Buffer
		writer := multipart.NewWriter(&buf)
		writeData(kuboCfg.APIAddPayloadSize, writer)

		addIpfsApiUrl := utils.CreateIpfsApiUrl(ipfsCfg.BaseURL, ipfsCfg.APIVersion, kuboCfg.APIAddPath)

		*t = vegeta.Target{
			Method: "POST",
			URL:    addIpfsApiUrl,
			Body:   buf.Bytes(),
			Header: http.Header{
				"Content-Type": []string{writer.FormDataContentType()},
			},
		}
		return nil
	}

	attacker := vegeta.NewAttacker()
	duration := time.Duration(kuboCfg.APIAddDurationSec) * time.Second
	results := attacker.Attack(targeter, rate, duration, kuboCfg.APIAddTestName)
	var metrics vegeta.Metrics

	saveRawResultsForPlotting(cids, metrics, results)
	metrics.Close()
	// TODO вынести в енвы
	utils.StrdioTestingResults(metrics, "/api/v0/add")
	// TODO вынести в енвы
	utils.SaveMetricsToJSON(metrics, "metrics_add")
	// TODO вынести в енвы
	utils.GenerateVegetaPlot("plot_add")
	saveCIDs(cids, vegetaCfg.CIDFilePath)
}