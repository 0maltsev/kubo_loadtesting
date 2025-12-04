package config

func ComposeIPFSCfgFromGeneralCfg(generalCfg *Config) *IPFSConfig {
	return &IPFSConfig{
		BaseURL:         generalCfg.BaseURL,
		APIVersion:      generalCfg.APIVersion,
		ResolverBaseURL: generalCfg.ResolverBaseURL,
	}
}

func ComposeVegetaCfgFromGeneralCfg(generalCfg *Config) *VegetaConfig {
	return &VegetaConfig{
		CIDFilePath:  generalCfg.CIDFilePath,
		IPNSFilePath: generalCfg.IPNSFilePath,
		ResultDir:    generalCfg.ResultDir,
	}
}

func ComposeKuboAddCfgFromGeneralCfg(generalCfg *Config) *KuboAddConfig {
	return &KuboAddConfig{
		APIAddPath:        generalCfg.APIAddPath,
		APIAddRPS:         generalCfg.APIAddRPS,
		APIAddDurationSec: generalCfg.APIAddDurationSec,
		APIAddPayloadSize: generalCfg.APIAddPayloadSize,
		APIAddTestName:    generalCfg.APIAddTestName,
	}
}

func ComposeKuboCatCfgFromGeneralCfg(generalCfg *Config) *KuboCatConfig {
	return &KuboCatConfig{
		APICatPath:        generalCfg.APICatPath,
		APICatRPS:         generalCfg.APICatRPS,
		APICatDurationSec: generalCfg.APICatDurationSec,
		APICatTestName:    generalCfg.APICatTestName,
	}
}

func ComposeKuboPinAddCfgFromGeneralCfg(generalCfg *Config) *KuboPinAddConfig {
	return &KuboPinAddConfig{
		APIPinAddPath:        generalCfg.APIPinAddPath,
		APIPinAddRPS:         generalCfg.APIPinAddRPS,
		APIPinAddDurationSec: generalCfg.APIPinAddDurationSec,
	}
}

func ComposeKuboPinRmCfgFromGeneralCfg(generalCfg *Config) *KuboPinRmConfig {
	return &KuboPinRmConfig{
		APIPinRmPath:        generalCfg.APIPinRmPath,
		APIPinRmRPS:         generalCfg.APIPinRmRPS,
		APIPinRmDurationSec: generalCfg.APIPinRmDurationSec,
		APIPinRmSleepSec:    generalCfg.APIPinRmSleepSec,
	}
}

func ComposeKuboNamePublishCfgFromGeneralCfg(generalCfg *Config) *KuboNamePublishConfig {
	return &KuboNamePublishConfig{
		APINamePublishPath:        generalCfg.APINamePublishPath,
		APINamePublishRPS:         generalCfg.APINamePublishRPS,
		APINamePublishDurationSec: generalCfg.APINamePublishDurationSec,
		APINamePublishSleepSec:    generalCfg.APINamePublishSleepSec,
		APINamePublishTestName:    generalCfg.APINamePublishTestName,
	}
}

func ComposeKuboNameResolveCfgFromGeneralCfg(generalCfg *Config) *KuboNameResolveConfig {
	return &KuboNameResolveConfig{
		APINameResolvePath:        generalCfg.APINameResolvePath,
		APINameResolveRPS:         generalCfg.APINameResolveRPS,
		APINameResolveDurationSec: generalCfg.APINameResolveDurationSec,
		APINameResolveTestName:    generalCfg.APINameResolveTestName,
	}
}
