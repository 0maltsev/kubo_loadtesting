package add_apiloaders

import (
	"bufio"
	"bytes"
	"encoding/json"
	"kubo_loadtesting/config"
	"kubo_loadtesting/internal/apiLoaders/utils"
	"log"
	"mime/multipart"
	"net/http"
	"time"

	vegeta "github.com/tsenart/vegeta/v12/lib"
)

func LoadAddAPI(cfg *config.KuboAddConfig, vegetaCfg *config.VegetaConfig, ipfs *config.IPFSConfig) {
    rate := vegeta.Rate{Freq: cfg.APIAddRPS, Per: time.Second}
    cids := make([]string, 0)

    apiURL := utils.CreateIpfsApiUrl(ipfs.BaseURL, ipfs.APIVersion, cfg.APIAddPath)

    targeter := func(t *vegeta.Target) error {
        var buf bytes.Buffer
        writer := multipart.NewWriter(&buf)

        utils.WriteRandomMultipartFile(writer, cfg.APIAddPayloadSize)

        *t = vegeta.Target{
            Method: "POST",
            URL:    apiURL,
            Body:   buf.Bytes(),
            Header: http.Header{"Content-Type": []string{writer.FormDataContentType()}},
        }
        return nil
    }

    duration := time.Duration(cfg.APIAddDurationSec) * time.Second

    handler := func(res *vegeta.Result) {
		if res.Code != http.StatusOK {
			return
		}

		scanner := bufio.NewScanner(bytes.NewReader(res.Body))
		for scanner.Scan() {
			line := scanner.Bytes()
			var resp struct {
				Hash string `json:"Hash"`
			}
			if err := json.Unmarshal(line, &resp); err != nil {
				log.Printf("[add] failed to parse line JSON: %v", err)
				continue
			}
			if resp.Hash != "" {
				cids = append(cids, resp.Hash)
			}
		}
		if err := scanner.Err(); err != nil {
			log.Printf("[add] scanner error: %v", err)
		}
	}

    _, err := utils.RunVegetaAttack("add", vegetaCfg.ResultDir, targeter, rate, duration, handler)
    if err != nil {
        log.Printf("RunVegetaAttack failed: %v", err)
    }

    utils.SaveCIDs(vegetaCfg.CIDFilePath, cids, vegetaCfg.ResultDir)
}
