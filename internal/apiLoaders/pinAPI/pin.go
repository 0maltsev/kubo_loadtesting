package pin_apiloaders

import (
    "fmt"
    "kubo_loadtesting/config"
    "kubo_loadtesting/internal/apiLoaders/utils"
    "net/http"
    "sync/atomic"
    "time"

    vegeta "github.com/tsenart/vegeta/v12/lib"
)

func LoadPinAddAPI(cfg *config.KuboPinAddConfig, vegetaCfg *config.VegetaConfig, ipfs *config.IPFSConfig) {
    cids := utils.LoadCIDs(vegetaCfg.ResultDir + vegetaCfg.CIDFilePath)

    var idx uint64
    urlBase := utils.CreateIpfsApiUrl(ipfs.BaseURL, ipfs.APIVersion, cfg.APIPinAddPath)

    target := func(t *vegeta.Target) error {
        cid := cids[atomic.AddUint64(&idx, 1)%uint64(len(cids))]
        *t = vegeta.Target{
            Method: "POST",
            URL:    fmt.Sprintf("%s?arg=%s&recursive=true", urlBase, cid),
            Header: http.Header{"Content-Type": {"application/x-www-form-urlencoded"}},
        }
        return nil
    }

    rate := vegeta.Rate{Freq: cfg.APIPinAddRPS, Per: time.Second}
    duration := time.Duration(cfg.APIPinAddDurationSec) * time.Second

    utils.RunVegetaAttack("pin/add", vegetaCfg.ResultDir, target, rate, duration, nil)
}

func LoadPinRmAPI(cfg *config.KuboPinRmConfig, vegetaCfg *config.VegetaConfig, ipfs *config.IPFSConfig) {
    cids := utils.LoadCIDs(vegetaCfg.ResultDir + vegetaCfg.CIDFilePath)

    time.Sleep(time.Duration(cfg.APIPinRmSleepSec) * time.Second)

    var idx uint64
    urlBase := utils.CreateIpfsApiUrl(ipfs.BaseURL, ipfs.APIVersion, cfg.APIPinRmPath)

    target := func(t *vegeta.Target) error {
        cid := cids[atomic.AddUint64(&idx, 1)%uint64(len(cids))]
        *t = vegeta.Target{
            Method: "POST",
            URL:    fmt.Sprintf("%s?arg=%s&recursive=true", urlBase, cid),
            Header: http.Header{"Content-Type": {"application/x-www-form-urlencoded"}},
        }
        return nil
    }

    rate := vegeta.Rate{Freq: cfg.APIPinRmRPS, Per: time.Second}
    duration := time.Duration(cfg.APIPinRmDurationSec) * time.Second

    utils.RunVegetaAttack("pin/rm", vegetaCfg.ResultDir, target, rate, duration, nil)
}
