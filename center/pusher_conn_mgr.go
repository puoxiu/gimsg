package center

import (
	"encoding/json"

	"github.com/puoxiu/give-msg/center/config"
	"github.com/puoxiu/give-msg/common"
)

type PushJob struct {
	pushType int // 推送类型： 全量/房间，对应 common.PUSH_TYPE_ALL / PUSH_TYPE_ROOM
	roomId string // 房间ID
	items []json.RawMessage	 // 要推送的消息数组
}

type GateConnMgr struct {
	gateConns []*GateConn	// 存储与所有 gateway 节点的连接实例
	pendingChan []chan byte  //  每个 gateway 对应的并发控制通道（限制对该 gateway 的并发请求数）
	dispatchChan chan*PushJob // 待分发的推送任务队列（缓冲队列，避免阻塞）
}

var (
	G_gateConnMgr *GateConnMgr
)

// 推送给一个gateway
func (gateConnMgr *GateConnMgr) doPush(gatewayIdx int, pushJob *PushJob, itemsJson []byte) {
	if pushJob.pushType == common.PUSH_TYPE_ALL {
		gateConnMgr.gateConns[gatewayIdx].PushAll(itemsJson)
	} else if pushJob.pushType == common.PUSH_TYPE_ROOM {
		gateConnMgr.gateConns[gatewayIdx].PushRoom(pushJob.roomId, itemsJson)
	}

	// 释放名额
	<- gateConnMgr.pendingChan[gatewayIdx]
}

// 消息分发协程
func (gateConnMgr* GateConnMgr) dispatchWorkerMain(dispatchWorkerIdx int) {
	var (
		itemsJson []byte
		err error
	)
	for pushJob := range gateConnMgr.dispatchChan {
		// 序列化
		if itemsJson, err = json.Marshal(pushJob.items); err != nil {
			continue
		}
		// 分发到所有gateway
		for gatewayIdx := 0; gatewayIdx < len(gateConnMgr.gateConns); gatewayIdx++ {
			select {
			case gateConnMgr.pendingChan[gatewayIdx] <- 1:	// 并发控制
				go gateConnMgr.doPush(gatewayIdx, pushJob, itemsJson)
			default:	// 并发已满, 直接丢弃
			}
		}
	}
}

func InitGateConnMgr() (err error) {
	gateConnMgr := &GateConnMgr{
		gateConns: make([]*GateConn, len(config.G_config.GatewayList)),
		pendingChan: make([]chan byte, len(config.G_config.GatewayList)),
		dispatchChan: make(chan*PushJob, config.G_config.GatewayDispatchChannelSize),
	}

	for gatewayIdx, gatewayConfig := range config.G_config.GatewayList {
		if gateConnMgr.gateConns[gatewayIdx], err = InitGateConn(&gatewayConfig); err != nil {
			return
		}
		gateConnMgr.pendingChan[gatewayIdx] = make(chan byte, config.G_config.GatewayMaxPendingCount)
	}

	// 启动多个分发协程 默认配置32个
	for dispatchWorkerIdx := 0; dispatchWorkerIdx < config.G_config.GatewayDispatchWorkerCount; dispatchWorkerIdx++ {
		go gateConnMgr.dispatchWorkerMain(dispatchWorkerIdx)
	}

	G_gateConnMgr = gateConnMgr
	return
}

func (gateConnMgr *GateConnMgr) PushAll(items []json.RawMessage) (err error) {
	pushJob := &PushJob{
		pushType: common.PUSH_TYPE_ALL,
		items: items,
	}

	select {
	case gateConnMgr.dispatchChan <- pushJob:
		DispatchTotal_INCR(int64(len(items)))
	default:
		DispatchFail_INCR(int64(len(items)))
		err = common.ERR_LOGIC_DISPATCH_CHANNEL_FULL
	}
	return
}

func (gateConnMgr *GateConnMgr) PushRoom(roomId string, items []json.RawMessage) (err error) {
	pushJob := &PushJob{
		pushType: common.PUSH_TYPE_ROOM,
		roomId: roomId,
		items: items,
	}

	select {
	case gateConnMgr.dispatchChan <- pushJob:
		DispatchTotal_INCR(int64(len(items)))
	default:
		DispatchFail_INCR(int64(len(items)))
		err = common.ERR_LOGIC_DISPATCH_CHANNEL_FULL
	}
	return
}