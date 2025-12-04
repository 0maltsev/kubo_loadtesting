package config

import (
	"github.com/spf13/viper"
)

type Config struct {
	BaseURL         string `mapstructure:"BASE_URL"`
	APIVersion      string `mapstructure:"API_VERSION"`
	ResolverBaseURL string `mapstructure:"RESOLVER_BASE_URL"`

	CIDFilePath  string `mapstructure:"CID_FILE_PATH"`
	IPNSFilePath string `mapstructure:"IPNS_FILE_PATH"`
	ResultDir    string `mapstructure:"RESULT_DIR"`

	APIAddPath        string `mapstructure:"API_ADD_PATH"`
	APIAddRPS         int    `mapstructure:"API_ADD_RPS"`
	APIAddDurationSec int    `mapstructure:"API_ADD_DURATION_SEC"`
	APIAddPayloadSize int    `mapstructure:"API_ADD_PAYLOAD_SIZE"`
	APIAddTestName    string `mapstructure:"API_ADD_TEST_NAME"`

	APICatPath        string `mapstructure:"API_CAT_PATH"`
	APICatRPS         int    `mapstructure:"API_CAT_RPS"`
	APICatDurationSec int    `mapstructure:"API_CAT_DURATION_SEC"`
	APICatTestName    string `mapstructure:"API_CAT_TEST_NAME"`

	APIPinAddPath        string `mapstructure:"API_PIN_ADD_PATH"`
	APIPinAddRPS         int    `mapstructure:"API_PIN_ADD_RPS"`
	APIPinAddDurationSec int    `mapstructure:"API_PIN_ADD_DURATION_SEC"`

	APIPinRmPath        string `mapstructure:"API_PIN_RM_PATH"`
	APIPinRmRPS         int    `mapstructure:"API_PIN_RM_RPS"`
	APIPinRmDurationSec int    `mapstructure:"API_PIN_RM_DURATION_SEC"`
	APIPinRmSleepSec    int    `mapstructure:"API_PIN_RM_SLEEP_SEC"`

	APINamePublishPath        string `mapstructure:"API_NAME_PUBLISH_PATH"`
	APINamePublishRPS         int    `mapstructure:"API_NAME_PUBLISH_RPS"`
	APINamePublishDurationSec int    `mapstructure:"API_NAME_PUBLISH_DURATION_SEC"`
	APINamePublishSleepSec    int    `mapstructure:"API_NAME_PUBLISH_SLEEP_SEC"`
	APINamePublishTestName    string `mapstructure:"API_NAME_PUBLISH_TEST_NAME"`

	APINameResolvePath        string `mapstructure:"API_NAME_RESOLVE_PATH"`
	APINameResolveRPS         int    `mapstructure:"API_NAME_RESOLVE_RPS"`
	APINameResolveDurationSec int    `mapstructure:"API_NAME_RESOLVE_DURATION_SEC"`
	APINameResolveTestName    string `mapstructure:"API_NAME_RESOLVE_TEST_NAME"`
}

func LoadConfig() (config Config, err error) {
	viper.AddConfigPath(".")
	viper.SetConfigName(".env")
	viper.SetConfigType("env")

	viper.AutomaticEnv()

	err = viper.ReadInConfig()
	if err != nil {
		return
	}

	err = viper.Unmarshal(&config)
	return
}
