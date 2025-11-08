package pusher

import (
	"sync"

	"github.com/puoxiu/give-msg/common"
)

// 房间 一个房间可以有多个连接
type Room struct {
	rwMutex sync.RWMutex
	roomId string
	id2Conn map[uint64]*WSConnection
}

func InitRoom(roomId string) (room *Room) {
	room = &Room {
		roomId: roomId,
		id2Conn: make(map[uint64]*WSConnection),
	}
	return
}

// Join 将连接加入房间
func (room *Room) Join(wsConn *WSConnection) (err error) {
	room.rwMutex.Lock()
	defer room.rwMutex.Unlock()

	if _, existed := room.id2Conn[wsConn.connId]; existed {
		err = common.ERR_JOIN_ROOM_TWICE
		return
	}

	room.id2Conn[wsConn.connId] = wsConn
	return
}

// Leave 将连接从房间中移除
func (room *Room) Leave(wsConn* WSConnection) (err error) {
	room.rwMutex.Lock()
	defer room.rwMutex.Unlock()

	if _, existed := room.id2Conn[wsConn.connId]; !existed {
		err = common.ERR_NOT_IN_ROOM
		return
	}

	delete(room.id2Conn, wsConn.connId)
	return
}

// Count 返回房间内连接数量
func (room *Room) Count() int {
	room.rwMutex.RLock()
	defer room.rwMutex.RUnlock()

	return len(room.id2Conn)
}

// Push 向房间内所有连接发送消息
func (room *Room) Push(wsMsg *common.WSMessage) {
	room.rwMutex.RLock()
	defer room.rwMutex.RUnlock()

	for _, wsConn := range room.id2Conn {
		wsConn.SendMessage(wsMsg)
	}
}