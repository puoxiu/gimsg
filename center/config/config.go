package config

import (
	"github.com/spf13/viper"
)

// Gateway 对应 logic.gatewayList 中的单个网关配置
type Gateway struct {
	Hostname string `json:"hostname"` // 网关主机名
	Port     int    `json:"port"`     // 网关内部通讯端口
}


type Config struct {
	ServicePort               int      `json:"servicePort"`               // HTTP/1服务端口（接收业务方调用）
	ServiceReadTimeout        int      `json:"serviceReadTimeout"`        // 接口读超时（毫秒）
	ServiceWriteTimeout       int      `json:"serviceWriteTimeout"`       // 接口写超时（毫秒）
	GatewayList               []Gateway `json:"gatewayList"`               // 网关列表
	GatewayMaxConnection      int      `json:"gatewayMaxConnection"`      // 每个网关最多并发连接数
	GatewayTimeout            int      `json:"gatewayTimeout"`            // 网关单个请求超时（毫秒）
	GatewayIdleTimeout        int      `json:"gatewayIdleTimeout"`        // 网关连接空闲关闭时间（秒）
	GatewayDispatchWorkerCount int    `json:"gatewayDispatchWorkerCount"`// 向网关分发消息的协程数量
	GatewayDispatchChannelSize int    `json:"gatewayDispatchChannelSize"`// 待分发消息队列长度
	GatewayMaxPendingCount    int      `json:"gatewayMaxPendingCount"`    // 每个网关最大拥塞推送数
	GatewayPushRetry          int      `json:"gatewayPushRetry"`          // 每条推送最大重试次数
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