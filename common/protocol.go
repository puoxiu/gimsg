package common

import (
	"encoding/json"

	"github.com/gorilla/websocket"
)

// 推送类型
const (
	PUSH_TYPE_ROOM = 1	// 推送房间
	PUSH_TYPE_ALL = 2	// 推送在线
)

// websocket的Message对象
type WSMessage struct {
	MsgType int			// 消息类型: PING, PONG, JOIN, LEAVE, PUSH
	MsgData []byte		// 消息数据
}

// Data数据类型

// PUSH
type BizPushData struct {
	Items []*json.RawMessage	`json:"items"`
}

// PING
type BizPingData struct {}

// PONG
type BizPongData struct {}

// JOIN
type BizJoinData struct {
	Room string `json:"room"`
}

// LEAVE
type BizLeaveData struct {
	Room string `json:"room"`
}


// 业务消息的固定格式(type+data)
type BizMessage struct {
	Type string `json:"type"`	// type消息类型: PING, PONG, JOIN, LEAVE, PUSH
	Data json.RawMessage `json:"data"`	// data数据字段
}

func BuildWSMessage(msgType int, msgData []byte) (wsMessage *WSMessage) {
	return &WSMessage{
		MsgType: msgType,
		MsgData: msgData,
	}
}

// EncodeWSMessage 编码业务消息为websocket消息对象
func EncodeWSMessage(bizMessage *BizMessage) (wsMessage *WSMessage, err error){
	var (
		buf []byte
	)
	if buf, err = json.Marshal(*bizMessage); err != nil {
		return
	}
	wsMessage = &WSMessage{websocket.TextMessage, buf}
	return
}

// DecodeWSMessage 解码websocket消息对象为业务消息
func DecodeBizMessage(buf []byte) (bizMessage *BizMessage, err error) {
	var (
		bizMsgObj BizMessage
	)

	if err = json.Unmarshal(buf, &bizMsgObj); err != nil {
		return
	}

	bizMessage = &bizMsgObj
	return
}
