package rtmp

// RTMPConn RTMP 连接状态
type RTMPConn struct {
	handshake   *handshakeState
	chunkParser *chunkParser
}

// NewRTMPConn 创建新的 RTMP 连接
func NewRTMPConn() *RTMPConn {
	return &RTMPConn{
		handshake:   newHandshakeState(),
		chunkParser: newChunkParser(),
	}
}

// ProcessData 处理接收到的数据
// 返回: readBytes(已读取字节数), response(需要发送的响应数据), err(错误)
func (conn *RTMPConn) ProcessData(data []byte) (readBytes int, response []byte, err error) {
	// 如果握手未完成，先处理握手
	if !conn.handshake.IsDone() {
		readBytes, response, done, err := conn.handshake.ProcessHandshake(data)
		if err != nil {
			return 0, nil, err
		}
		if done {
			// 握手完成，继续处理剩余数据（如果有）
			if readBytes < len(data) {
				remainingData := data[readBytes:]
				chunkReadBytes, completeMessage, chunkErr := conn.chunkParser.ProcessChunk(remainingData)
				if chunkErr != nil {
					return readBytes, response, chunkErr
				}
				if completeMessage != nil {
					PrintMessage(completeMessage)
				}
				readBytes += chunkReadBytes
			}
		}
		return readBytes, response, nil
	}

	// 握手已完成，处理 chunk
	var completeMessage *messageInfo
	chunkReadBytes, completeMessage, err := conn.chunkParser.ProcessChunk(data)
	if err != nil {
		return 0, nil, err
	}

	if completeMessage != nil {
		PrintMessage(completeMessage)
	}

	return chunkReadBytes, nil, nil
}

// SendChunk 发送 chunk（用于打印发送的 chunk 信息）
func (conn *RTMPConn) SendChunk(chunkFmt uint8, csid uint32, timestamp uint32, msgLen uint32, msgTypeID uint8, msgStreamID uint32, dataLen uint32) {
	conn.chunkParser.SendChunk(chunkFmt, csid, timestamp, msgLen, msgTypeID, msgStreamID, dataLen)
}

// IsHandshakeDone 检查握手是否完成
func (conn *RTMPConn) IsHandshakeDone() bool {
	return conn.handshake.IsDone()
}
