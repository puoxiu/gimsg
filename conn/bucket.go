package conn

import (
	"sync"

	"github.com/puoxiu/give-msg/common"
	"github.com/puoxiu/give-msg/stats"
)

// 桶 一个桶可以有多个房间
type Bucket struct {
	rwMutex sync.RWMutex
	index int // 我是第几个桶
	id2Conn map[uint64]*WSConnection	// 连接列表(key=连接唯一ID)
	rooms map[string]*Room // 房间列表
}

func NewBucket(bucketIdx int) (bucket *Bucket) {
	bucket = &Bucket{
		index: bucketIdx,
		id2Conn: make(map[uint64]*WSConnection),
		rooms: make(map[string]*Room),
	}
	return
}

// AddConn 向桶中添加连接
func (bucket *Bucket) AddConn(wsConn *WSConnection) {
	bucket.rwMutex.Lock()
	defer bucket.rwMutex.Unlock()

	bucket.id2Conn[wsConn.connId] = wsConn
}

// DelConn 从桶中删除连接
func (bucket *Bucket) DelConn(wsConn *WSConnection) {
	bucket.rwMutex.Lock()
	defer bucket.rwMutex.Unlock()

	delete(bucket.id2Conn, wsConn.connId)
}

// JoinRoom 把连接加入房间，如果房间不存在，则创建房间
func (bucket *Bucket) JoinRoom(roomId string, wsConn *WSConnection) (err error) {
	var (
		existed bool
		room *Room
	)
	bucket.rwMutex.Lock()
	defer bucket.rwMutex.Unlock()

	// 找到房间
	if room, existed = bucket.rooms[roomId]; !existed {
		room = InitRoom(roomId)
		bucket.rooms[roomId] = room
		stats.RoomCount_INCR()
	}
	// 加入房间
	err = room.Join(wsConn)
	return
}


// LeaveRoom 把连接从房间中移除
func (bucket *Bucket) LeaveRoom(roomId string, wsConn *WSConnection) (err error) {
	var (
		existed bool
		room *Room
	)
	bucket.rwMutex.Lock()
	defer bucket.rwMutex.Unlock()

	// 找房间
	if room, existed = bucket.rooms[roomId]; !existed {
		err = common.ERR_NOT_IN_ROOM
		return
	}

	err = room.Leave(wsConn)

	// 房间为空, 则删除
	if room.Count() == 0 {
		delete(bucket.rooms, roomId)
		stats.RoomCount_DESC()
	}
	return
}

// 推送给Bucket内所有用户
func (bucket *Bucket) PushAll(wsMsg *common.WSMessage) {
	var (
		wsConn *WSConnection
	)

	// 锁Bucket
	bucket.rwMutex.RLock()
	defer bucket.rwMutex.RUnlock()

	// 全量非阻塞推送
	for _, wsConn = range bucket.id2Conn {
		wsConn.SendMessage(wsMsg)
	}
}

// 推送给某个房间的所有用户
func (bucket *Bucket) PushRoom(roomId string, wsMsg *common.WSMessage) {
	var (
		room *Room
		existed bool
	)

	// 锁Bucket
	bucket.rwMutex.RLock()
	room, existed = bucket.rooms[roomId]
	bucket.rwMutex.RUnlock()

	// 房间不存在
	if !existed {
		return
	}

	// 向房间做推送
	room.Push(wsMsg)
}
