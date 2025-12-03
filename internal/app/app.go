package app

import (
	"fmt"
	"kubo_loadtesting/config"
	add_apiloaders "kubo_loadtesting/internal/apiLoaders/addAPI"
	cat_apiloaders "kubo_loadtesting/internal/apiLoaders/catAPI"
	ipns_apiloaders "kubo_loadtesting/internal/apiLoaders/ipnsAPI"
	pin_apiloaders "kubo_loadtesting/internal/apiLoaders/pinAPI"
	"log"
	"os"
	"time"
)

type App struct {
	IPFSCfg            *config.IPFSConfig
	VegetaCfg          *config.VegetaConfig
	KuboAddCfg         *config.KuboAddConfig
	KuboCatCfg         *config.KuboCatConfig
	KuboPinAddCfg      *config.KuboPinAddConfig
	KuboPinRmCfg       *config.KuboPinRmConfig
	KuboNamePublishCfg *config.KuboNamePublishConfig
	KuboNameResolveCfg *config.KuboNameResolveConfig
}

func NewApp(cfg *config.Config) *App {
	ipfsCfg := config.ComposeIPFSCfgFromGeneralCfg(cfg)
	vegetaCfg := config.ComposeVegetaCfgFromGeneralCfg(cfg)
	kuboAddCfg := config.ComposeKuboAddCfgFromGeneralCfg(cfg)
	kuboCatCfg := config.ComposeKuboCatCfgFromGeneralCfg(cfg)
	kuboPinAddCfg := config.ComposeKuboPinAddCfgFromGeneralCfg(cfg)
	kuboPinRmCfg := config.ComposeKuboPinRmCfgFromGeneralCfg(cfg)
	kuboNamePublishCfg := config.ComposeKuboNamePublishCfgFromGeneralCfg(cfg)
	kuboNameResolveCfg := config.ComposeKuboNameResolveCfgFromGeneralCfg(cfg)

	app := &App {
		IPFSCfg: ipfsCfg,
		VegetaCfg: vegetaCfg,
		KuboAddCfg: kuboAddCfg,
		KuboCatCfg: kuboCatCfg,
		KuboPinAddCfg: kuboPinAddCfg,
		KuboPinRmCfg: kuboPinRmCfg,
		KuboNamePublishCfg: kuboNamePublishCfg,
		KuboNameResolveCfg: kuboNameResolveCfg,
	}

	return app
}

func (a *App) StartLoadTest() error {
	if err := os.MkdirAll(a.VegetaCfg.ResultDir, 0755); err != nil {
		log.Fatalf("cannot create results directory: %v", err)
	}
	
	fmt.Println("=== Starting IPFS Load Testing ===")
	start := time.Now()

	runTest := func(name string, f func()) {
		fmt.Printf("\n--- %s Load Test: START ---\n", name)
		t0 := time.Now()
		f()
		fmt.Printf("--- %s Load Test: DONE (%.2fs) ---\n", name, time.Since(t0).Seconds())
	}

	runTest("/api/v0/add", func() { add_apiloaders.LoadAddAPI(a.KuboAddCfg, a.VegetaCfg, a.IPFSCfg) })
	runTest("/api/v0/cat", func() { cat_apiloaders.LoadCatAPI(a.KuboCatCfg, a.VegetaCfg, a.IPFSCfg) })
	runTest("/api/v0/pin/add", func() { pin_apiloaders.LoadPinAddAPI(a.KuboPinAddCfg, a.VegetaCfg, a.IPFSCfg) })
	runTest("/api/v0/pin/rm", func() { pin_apiloaders.LoadPinRmAPI(a.KuboPinRmCfg, a.VegetaCfg, a.IPFSCfg) })
	runTest("/api/v0/name/publish", func() { ipns_apiloaders.LoadIPNSPublishAPI(a.KuboNamePublishCfg, a.VegetaCfg, a.IPFSCfg) })
	runTest("/api/v0/name/resolve", func() { ipns_apiloaders.LoadIPNSResolveAPI(a.KuboNameResolveCfg, a.VegetaCfg, a.IPFSCfg) })

	fmt.Printf("\n=== Finished IPFS Load Testing in %s ===\n", time.Since(start))
	return nil
}

