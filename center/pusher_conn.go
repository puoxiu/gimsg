package center

import (
	"crypto/tls"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/puoxiu/give-msg/center/config"
	"golang.org/x/net/http2"
)

// 与网关之间的通讯
type GateConn struct {
	schema string
	client *http.Client	// 内置长连接+并发连接数
}

func InitGateConn(gateway *config.Gateway) (gateConn *GateConn, err error) {
	var (
		transport *http.Transport
	)

	gateConn = &GateConn{
		schema: "https://" + gateway.Hostname + ":" + strconv.Itoa(gateway.Port),
	}

	transport = &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true,},	// 不校验服务端证书
		MaxIdleConns: config.G_config.GatewayMaxConnection,
		MaxIdleConnsPerHost: config.G_config.GatewayMaxConnection,
		IdleConnTimeout: time.Duration(config.G_config.GatewayIdleTimeout) * time.Second,	// 连接空闲超时
	}
	// 启动HTTP/2协议
	http2.ConfigureTransport(transport)

	// HTTP/2 客户端
	gateConn.client = &http.Client{
		Transport: transport,
		Timeout: time.Duration(config.G_config.GatewayTimeout) * time.Millisecond, // 请求超时
	}
	return
}

// 出于性能考虑, 消息数组在此前已经编码成json
func (gateConn *GateConn) PushAll(itemsJson []byte) (err error) {
	var (
		apiUrl string
		form url.Values
		resp *http.Response
		retry int
	)

	apiUrl = gateConn.schema + "/push/all"

	form = url.Values{}
	form.Set("items", string(itemsJson))

	for retry = 0; retry < config.G_config.GatewayPushRetry; retry++ {
		if resp, err = gateConn.client.PostForm(apiUrl, form); err != nil {
			PushFail_INCR()
			continue
		}
		resp.Body.Close()
		break
	}
	return
}

// 出于性能考虑, 消息数组在此前已经编码成json
func (gateConn *GateConn) PushRoom(room string, itemsJson []byte) (err error) {
	var (
		apiUrl string
		form url.Values
		resp *http.Response
		retry int
	)

	apiUrl = gateConn.schema + "/push/room"

	form = url.Values{}
	form.Set("room", room)
	form.Set("items", string(itemsJson))

	for retry = 0; retry < config.G_config.GatewayPushRetry; retry++ {
		if resp, err = gateConn.client.PostForm(apiUrl, form); err != nil {
			PushFail_INCR()
			continue
		}
		resp.Body.Close()
		break
	}
	return
}