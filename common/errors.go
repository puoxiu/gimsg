package common

import "errors"

var (
	ERR_CONNECTION_LOSS = errors.New("ERR_CONNECTION_LOSS")		// 连接已丢失

	ERR_SEND_MESSAGE_FULL = errors.New("ERR_SEND_MESSAGE_FULL")	// 发送消息队列已满

	ERR_JOIN_ROOM_TWICE = errors.New("ERR_JOIN_ROOM_TWICE")	// 重复加入房间

	ERR_NOT_IN_ROOM = errors.New("ERR_NOT_IN_ROOM")	// 未加入房间

	ERR_ROOM_ID_INVALID = errors.New("ERR_ROOM_ID_INVALID")	// 房间ID无效

	ERR_DISPATCH_CHANNEL_FULL = errors.New("ERR_DISPATCH_CHANNEL_FULL")	// 分发通道已满

	ERR_MERGE_CHANNEL_FULL = errors.New("ERR_MERGE_CHANNEL_FULL")	// 合并通道已满

	ERR_CERT_INVALID = errors.New("ERR_CERT_INVALID")	// 证书无效

	ERR_LOGIC_DISPATCH_CHANNEL_FULL = errors.New("ERR_LOGIC_DISPATCH_CHANNEL_FULL")	// 逻辑分发通道已满
)
