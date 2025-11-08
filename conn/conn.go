package conn

import (
	"github.com/puoxiu/give-msg/common"
	"github.com/puoxiu/give-msg/config"
	"github.com/puoxiu/give-msg/stats"
)

// 推送任务
type PushJob struct {
	pushType int // 推送类型
	roomId string // 房间ID
	// union {
	bizMsg *common.BizMessage 	// 未序列化的业务消息
	wsMsg *common.WSMessage //  已序列化的业务消息
	// }
}

// // 连接管理器
type ConnMgr struct {
	buckets []*Bucket
	jobChan []chan*PushJob	 // 每个Bucket对应一个Job Queue

	dispatchChan chan *PushJob	// 待分发消息队列
}

var (
	G_connMgr *ConnMgr
)

// dispatchWorkerMain 阻塞, 从dispatchChan中取出消息, 并分发给所有Bucket
func (connMgr *ConnMgr)dispatchWorkerMain(dispatchWorkerIdx int) {
	var (
		bucketIdx int
		err error
	)
	for  pushJob := range connMgr.dispatchChan {
		stats.DispatchPending_DESC()

		// 序列化
		if pushJob.wsMsg, err = common.EncodeWSMessage(pushJob.bizMsg); err != nil {
			continue
		}
		// 分发给所有Bucket, 若Bucket拥塞则等待
		for bucketIdx, _ = range connMgr.buckets {
			stats.PushJobPending_INCR()
			connMgr.jobChan[bucketIdx] <- pushJob
		}
	}
}

// jobWorkerMain 阻塞, 从jobChan中取出消息, 并广播给客户端
func (connMgr *ConnMgr)jobWorkerMain(jobWorkerIdx int, bucketIdx int) {
	var (
		bucket = connMgr.buckets[bucketIdx]
	)

	for pushJob := range connMgr.jobChan[bucketIdx] {// 从Bucket的job queue取出一个任务
		stats.PushJobPending_DESC()
		if pushJob.pushType == common.PUSH_TYPE_ALL {
			bucket.PushAll(pushJob.wsMsg)
		} else if pushJob.pushType == common.PUSH_TYPE_ROOM {
			bucket.PushRoom(pushJob.roomId, pushJob.wsMsg)
		}
		
	}
}

// InitConnMgr 初始化连接管理器
func InitConnMgr() (err error) {
	var (
		bucketIdx int
		jobWorkerIdx int
		dispatchWorkerIdx int
		connMgr *ConnMgr
	)

	connMgr = &ConnMgr{
		buckets: make([]*Bucket, config.G_config.BucketCount),
		jobChan: make([]chan*PushJob, config.G_config.BucketCount),
		dispatchChan: make(chan*PushJob, config.G_config.DispatchChannelSize),
	}
	for bucketIdx, _ = range connMgr.buckets {
		connMgr.buckets[bucketIdx] = NewBucket(bucketIdx)	// 初始化Bucket
		connMgr.jobChan[bucketIdx] = make(chan*PushJob, config.G_config.BucketJobChannelSize) // Bucket的Job队列
		// Bucket的Job worker
		for jobWorkerIdx = 0; jobWorkerIdx < config.G_config.BucketJobWorkerCount; jobWorkerIdx++ {
			go connMgr.jobWorkerMain(jobWorkerIdx, bucketIdx)
		}
	}
	// 初始化分发协程, 用于将消息扇出给各个Bucket
	for dispatchWorkerIdx = 0; dispatchWorkerIdx < config.G_config.DispatchWorkerCount; dispatchWorkerIdx++ {
		go connMgr.dispatchWorkerMain(dispatchWorkerIdx)
	}

	G_connMgr = connMgr
	return
}

// GetBucket 获取连接所在的桶
func (connMgr *ConnMgr) GetBucket(wsConnection *WSConnection) (bucket *Bucket) {
	bucket = connMgr.buckets[wsConnection.connId % uint64(len(connMgr.buckets))]
	return
}

// AddConn 向桶中添加连接
func (connMgr *ConnMgr) AddConn(wsConnection *WSConnection) {
	var (
		bucket *Bucket
	)

	bucket = connMgr.GetBucket(wsConnection)
	bucket.AddConn(wsConnection)

	stats.OnlineConnections_INCR()
}

// DelConn 从桶中删除连接
func (connMgr *ConnMgr) DelConn(wsConnection *WSConnection) {
	var (
		bucket *Bucket
	)

	bucket = connMgr.GetBucket(wsConnection)
	bucket.DelConn(wsConnection)

	stats.OnlineConnections_DESC()
}

// JoinRoom 把连接加入房间
func (connMgr *ConnMgr) JoinRoom(roomId string, wsConn *WSConnection) (err error) {
	var (
		bucket *Bucket
	)

	bucket = connMgr.GetBucket(wsConn)
	err = bucket.JoinRoom(roomId, wsConn)
	return
}

// LeaveRoom 把连接从房间中移除
func (connMgr *ConnMgr) LeaveRoom(roomId string, wsConn *WSConnection) (err error) {
	var (
		bucket *Bucket
	)

	bucket = connMgr.GetBucket(wsConn)
	err = bucket.LeaveRoom(roomId, wsConn)
	return
}

// 向所有在线用户发送消息
func (connMgr *ConnMgr) PushAll(bizMsg *common.BizMessage) (err error) {
	var (
		pushJob *PushJob
	)

	pushJob = &PushJob{
		pushType: common.PUSH_TYPE_ALL,
		bizMsg: bizMsg,
	}

	select {
	case connMgr.dispatchChan <- pushJob:
		stats.DispatchPending_INCR()
	default:
		err = common.ERR_DISPATCH_CHANNEL_FULL
		stats.DispatchFail_INCR()
	}
	return
}

// 向指定房间发送消息
func (connMgr *ConnMgr) PushRoom(roomId string, bizMsg *common.BizMessage) (err error) {
	var (
		pushJob *PushJob
	)

	pushJob = &PushJob{
		pushType: common.PUSH_TYPE_ROOM,
		bizMsg: bizMsg,
		roomId: roomId,
	}

	select {
	case 	connMgr.dispatchChan <- pushJob:
		stats.DispatchPending_INCR()
	default:
		err = common.ERR_DISPATCH_CHANNEL_FULL
		stats.DispatchFail_INCR()
	}
	return
}

