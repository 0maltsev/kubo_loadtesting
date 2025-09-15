package app

import (
	"fmt"
	"kubo_loadtesting/internal/api_loaders"
	"kubo_loadtesting/config"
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
	fmt.Println("=== Starting IPFS Load Testing ===")
	start := time.Now()

	// 1️⃣ Load test /api/v0/add (upload files)
	fmt.Println("\n--- /api/v0/add Load Test ---")
	apiloaders.LoadAddAPI(a.KuboAddCfg, a.VegetaCfg, a.IPFSCfg)

	// 2️⃣ Load test /api/v0/cat (read files)
	fmt.Println("\n--- /api/v0/cat Load Test ---")
	apiloaders.LoadCatAPI(a.KuboCatCfg, a.VegetaCfg, a.IPFSCfg)

	// 3️⃣ Load test /api/v0/pin/add (pin objects locally)
	fmt.Println("\n--- /api/v0/pin/add Load Test ---")
	apiloaders.LoadPinAddAPI(a.KuboPinAddCfg, a.VegetaCfg, a.IPFSCfg)

	// 4️⃣ Load test /api/v0/pin/rm (unpin objects)
	fmt.Println("\n--- /api/v0/pin/rm Load Test ---")
	apiloaders.LoadPinRmAPI(a.KuboPinRmCfg, a.VegetaCfg, a.IPFSCfg)

	// 5️⃣ Load test /api/v0/name/publish (publish IPNS names)
	fmt.Println("\n--- /api/v0/name/publish Load Test ---")
	apiloaders.LoadIPNSPublishAPI(a.KuboNamePublishCfg, a.VegetaCfg, a.IPFSCfg)

	// 6️⃣ Load test /api/v0/name/resolve (resolve IPNS names)
	fmt.Println("\n--- /api/v0/name/resolve Load Test ---")
	apiloaders.LoadIPNSResolveAPI(a.KuboNameResolveCfg, a.VegetaCfg, a.IPFSCfg)

	elapsed := time.Since(start)
	fmt.Printf("\n=== Finished IPFS Load Testing in %s ===\n", elapsed)

	return nil
}
