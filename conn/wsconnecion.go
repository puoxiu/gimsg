package conn

import (
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/puoxiu/give-msg/common"
	"github.com/puoxiu/give-msg/config"
	"github.com/puoxiu/give-msg/stats"
)


type WSConnection struct {
	mutex sync.Mutex
	connId uint64					// 连接ID
	wsSocket *websocket.Conn
	inChan chan*common.WSMessage	// 接收消息通道
	outChan chan*common.WSMessage	// 发送消息通道
	closeChan chan byte
	isClosed bool
	lastHeartbeatTime time.Time // 最近一次心跳时间
	rooms map[string]bool	// 加入了哪些房间, 一个连接可以加入多个房间
}

func InitWSConnection(connId uint64, wsSocket *websocket.Conn) (wsConnection *WSConnection) {
	wsConnection = &WSConnection {
		connId: connId,
		wsSocket: wsSocket,
		inChan: make(chan*common.WSMessage, config.G_config.WsInChannelSize),
		outChan: make(chan*common.WSMessage, config.G_config.WsOutChannelSize),
		closeChan: make(chan byte),
		isClosed: false,
		lastHeartbeatTime: time.Now(),
		rooms: make(map[string]bool),
	}
	return
}

// SendMessage 向连接发送消息 message --> outChan --> wsSocket
func (wsConnection *WSConnection) SendMessage(message *common.WSMessage) (err error) {
	select {
	case wsConnection.outChan <- message:
		stats.SendMessageTotal_INCR()
	case <- wsConnection.closeChan:
		err = common.ERR_CONNECTION_LOSS
	default:	// 写操作不会阻塞, 因为channel已经预留给websocket一定的缓冲空间
		err = common.ERR_SEND_MESSAGE_FULL
		stats.SendMessageFail_INCR()
	}
	return
}


// ReadMessage 从连接读取消息 message <--- inChan <-- wsSocket
func (wsConnection *WSConnection) ReadMessage() (message *common.WSMessage, err error) {
	select {
	case message = <- wsConnection.inChan:
	case <- wsConnection.closeChan:
		err = common.ERR_CONNECTION_LOSS
	}
	return
}


// IsAlive 判断连接是否存活 检查最近一次心跳时间
func (wsConnection *WSConnection) IsAlive() bool {
	var (
		now = time.Now()
	)

	wsConnection.mutex.Lock()
	defer wsConnection.mutex.Unlock()

	// 连接已关闭 或者 太久没有心跳
	if wsConnection.isClosed || now.Sub(wsConnection.lastHeartbeatTime) > time.Duration(config.G_config.WsHeartbeatInterval) * time.Second {
		return false
	}
	return true
}

// KeepAlive 更新最近一次心跳时间
func (wsConnection *WSConnection) KeepAlive() {
	now := time.Now()

	wsConnection.mutex.Lock()
	defer wsConnection.mutex.Unlock()

	wsConnection.lastHeartbeatTime = now
}


// 关闭连接
func (wsConnection *WSConnection) Close() {
	wsConnection.wsSocket.Close()

	wsConnection.mutex.Lock()
	defer wsConnection.mutex.Unlock()

	if !wsConnection.isClosed {
		wsConnection.isClosed = true
		close(wsConnection.closeChan)
	}
}

// readLoop 从websocket连接接收消息goroutine: ws --> inChan
func (wsConnection *WSConnection) readLoop() {
	var (
		msgType int
		msgData []byte
		message *common.WSMessage
		err error
	)
	for {
		if msgType, msgData, err = wsConnection.wsSocket.ReadMessage(); err != nil {
			wsConnection.Close()
			return
		}

		message = common.BuildWSMessage(msgType, msgData)

		select {
		case wsConnection.inChan <- message:
		case <- wsConnection.closeChan:
			return
		}
	}
}

// writeLoop 向websocket连接发送消息goroutine: outChan --> ws
func (wsConnection *WSConnection) writeLoop() {
	var (
		message *common.WSMessage
		err error
	)
	for {
		select {
		case message = <- wsConnection.outChan:
			if err = wsConnection.wsSocket.WriteMessage(message.MsgType, message.MsgData); err != nil {
				wsConnection.Close()
				return
			}
		case <- wsConnection.closeChan:
			return
		}
	}
}



