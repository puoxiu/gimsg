package config

import (
	"github.com/spf13/viper"
)

type Config struct {
	WsPort                 int    `json:"wsPort"`
	WsReadTimeout          int    `json:"wsReadTimeout"`
	WsWriteTimeout         int    `json:"wsWriteTimeout"`
	WsInChannelSize        int    `json:"wsInChannelSize"`
	WsOutChannelSize       int    `json:"wsOutChannelSize"`
	WsHeartbeatInterval    int    `json:"wsHeartbeatInterval"`
	MaxMergerDelay         int    `json:"maxMergerDelay"`
	MaxMergerBatchSize     int    `json:"maxMergerBatchSize"`
	MergerWorkerCount      int    `json:"mergerWorkerCount"`
	MergerChannelSize      int    `json:"mergerChannelSize"`
	ServicePort            int    `json:"servicePort"`
	ServiceReadTimeout     int    `json:"serviceReadTimeout"`
	ServiceWriteTimeout    int    `json:"serviceWriteTimeout"`
	ServerPem              string `json:"serverPem"`
	ServerKey              string `json:"serverKey"`
	BucketCount            int    `json:"bucketCount"`
	BucketWorkerCount      int    `json:"bucketWorkerCount"`
	MaxJoinRoom            int    `json:"maxJoinRoom"`
	DispatchChannelSize    int    `json:"dispatchChannelSize"`
	DispatchWorkerCount    int    `json:"dispatchWorkerCount"`
	BucketJobChannelSize   int    `json:"bucketJobChannelSize"`
	BucketJobWorkerCount   int    `json:"bucketJobWorkerCount"`
}


var G_config *Config

// 从 YAML 文件的 gateway 节点加载配置
func InitConfig(filename string) (err error) {
	v := viper.New()
	v.SetConfigFile(filename)
	v.SetConfigType("yaml")

	if err = v.ReadInConfig(); err != nil {
		return err
	}

	// 设置默认值（防止配置缺失）
	v.Sub("gateway").SetDefault("wsPort", 7777)
	v.Sub("gateway").SetDefault("wsReadTimeout", 2000)
	v.Sub("gateway").SetDefault("wsWriteTimeout", 2000)
	// 其他 gateway 节点的默认值...

	G_config = &Config{}
	if err = v.Sub("gateway").Unmarshal(G_config); err != nil {
		return err
	}

	return nil
}