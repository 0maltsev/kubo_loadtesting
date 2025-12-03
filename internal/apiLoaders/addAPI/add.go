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

func LoadAddAPI(cfg *config.KuboAddConfig, vcfg *config.VegetaConfig, ipfs *config.IPFSConfig) {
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

    utils.RunVegetaAttack("add", targeter, rate, duration, nil)

    utils.SaveCIDs(vcfg.CIDFilePath, cids)
}
