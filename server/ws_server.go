package server

import (
	"net"
	"net/http"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"
	"github.com/puoxiu/give-msg/config"
	"github.com/puoxiu/give-msg/conn"
)

// 	WebSocket服务端
type WSServer struct {
	server *http.Server
	curConnId uint64
}

var (
	G_wsServer *WSServer

	wsUpgrader = websocket.Upgrader{
		// 允许所有CORS跨域请求
		CheckOrigin: func(r *http.Request) bool {
			return true
		},
	}
)

// handleConnect 处理客户端新的WebSocket连接
func handleConnect(resp http.ResponseWriter, req *http.Request) {
	var (
		err error
		wsSocket *websocket.Conn
		connId uint64
		wsConn *conn.WSConnection
	)

	// WebSocket握手
	if wsSocket, err = wsUpgrader.Upgrade(resp, req, nil); err != nil {
		return
	}

	// 连接唯一标识
	connId = atomic.AddUint64(&G_wsServer.curConnId, 1)

	// 根据连接和连接ID创建连接对象并初始化
	wsConn = conn.InitWSConnection(connId, wsSocket)

	// 开始处理websocket消息
	wsConn.WSHandle()
}

func InitWSServer() (err error) {
	var (
		mux *http.ServeMux
		server *http.Server
		listener net.Listener
	)

	// 路由
	mux = http.NewServeMux()
	mux.HandleFunc("/connect", handleConnect)

	// HTTP服务
	server = &http.Server{
		ReadTimeout: time.Duration(config.G_config.WsReadTimeout) * time.Millisecond,
		WriteTimeout: time.Duration(config.G_config.WsWriteTimeout) * time.Millisecond,
		Handler: mux,
	}

	// 监听端口
	if listener, err = net.Listen("tcp", ":" + strconv.Itoa(config.G_config.WsPort)); err != nil {
		return
	}

	// 赋值全局变量
	G_wsServer = &WSServer{
		server: server,
		curConnId: uint64(time.Now().Unix()),
	}

	// 拉起服务
	go server.Serve(listener)

	return
}