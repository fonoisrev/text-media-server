package rtmp

import "fmt"

// messageInfo Message 信息
type messageInfo struct {
	timestamp   uint32
	msgStreamID uint32
	msgTypeID   uint8
	msgLen      uint32
	dataLen     uint32      // 整个 message 的 data 总长度
	chunks      []chunkInfo // 组成该 message 的所有 chunk
}

// PrintMessage 打印 message 信息
func PrintMessage(msg *messageInfo) {
	if msg == nil {
		return
	}

	// 构建 chunks 列表字符串
	chunkList := "["
	for i := range msg.chunks {
		if i > 0 {
			chunkList += ","
		}
		chunkList += fmt.Sprintf("%d", i)
	}
	chunkList += "]"

	fmt.Printf("[%s] [RTMP Message] timestamp=%d msgStreamID=%d msgTypeID=%d msgLen=%d dataLen=%d chunks=%s\n",
		formatTimestamp(), msg.timestamp, msg.msgStreamID, msg.msgTypeID, msg.msgLen, msg.dataLen, chunkList)
}
