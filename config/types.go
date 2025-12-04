package config

type IPFSConfig struct {
	BaseURL         string
	APIVersion      string
	ResolverBaseURL string
}

type VegetaConfig struct {
	CIDFilePath  string
	IPNSFilePath string
	ResultDir    string
}

type KuboAddConfig struct {
	APIAddPath        string
	APIAddRPS         int
	APIAddDurationSec int
	APIAddPayloadSize int
	APIAddTestName    string
}

type KuboCatConfig struct {
	APICatPath        string
	APICatRPS         int
	APICatDurationSec int
	APICatTestName    string
}

type KuboPinAddConfig struct {
	APIPinAddPath        string
	APIPinAddRPS         int
	APIPinAddDurationSec int
}

type KuboPinRmConfig struct {
	APIPinRmPath        string
	APIPinRmRPS         int
	APIPinRmDurationSec int
	APIPinRmSleepSec    int
}

type KuboNamePublishConfig struct {
	APINamePublishPath        string
	APINamePublishRPS         int
	APINamePublishDurationSec int
	APINamePublishSleepSec    int
	APINamePublishTestName    string
}

type KuboNameResolveConfig struct {
	APINameResolvePath        string
	APINameResolveRPS         int
	APINameResolveDurationSec int
	APINameResolveTestName    string
}
