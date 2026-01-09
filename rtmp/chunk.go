package rtmp

import (
	"encoding/binary"
	"fmt"
)

// chunkInfo Chunk 信息
type chunkInfo struct {
	fmt         uint8
	csid        uint32
	timestamp   uint32
	msgLen      uint32
	msgTypeID   uint8
	msgStreamID uint32
	dataLen     uint32 // 该 chunk 中 data 的长度
	isSend      bool   // 标识是发送还是接收
}

// chunkStream Chunk 流状态
type chunkStream struct {
	timenow     uint32
	timedelta   uint32
	hastimeext  bool
	msgsid      uint32
	msgtypeid   uint8
	msgdatalen  uint32
	msgdataleft uint32
	msghdrtype  uint8
	msgdata     []byte
	used        bool
	chunks      []chunkInfo // 组成该 message 的所有 chunk
}

// chunkParser Chunk 解析器
type chunkParser struct {
	chunkStreams map[uint32]*chunkStream
	chunkSize    uint32
}

// newChunkParser 创建新的 chunk 解析器
func newChunkParser() *chunkParser {
	return &chunkParser{
		chunkStreams: make(map[uint32]*chunkStream),
		chunkSize:    FIX_CHUNK_SIZE,
	}
}

// readU24BE 读取 24 位大端整数
func readU24BE(data []byte) uint32 {
	return uint32(data[0])<<16 | uint32(data[1])<<8 | uint32(data[2])
}

// readU32LE 读取 32 位小端整数
func readU32LE(data []byte) uint32 {
	return binary.LittleEndian.Uint32(data)
}

// readU32BE 读取 32 位大端整数
func readU32BE(data []byte) uint32 {
	return binary.BigEndian.Uint32(data)
}

// calcBasicHeaderLen 计算 basic header 长度
func calcBasicHeaderLen(data []byte) int {
	if len(data) == 0 {
		return 0
	}
	csid := data[0] & 0x3F
	if csid == 0 {
		return 2
	} else if csid == 1 {
		return 3
	}
	return 1
}

// ProcessChunk 处理 chunk 数据
// 返回: readBytes(已读取字节数), completeMessage(完整的 message 信息，如果 message 完成), err(错误)
func (cp *chunkParser) ProcessChunk(data []byte) (readBytes int, completeMessage *messageInfo, err error) {
	if len(data) == 0 {
		return 0, nil, nil
	}

	// 解析 basic header
	basicHeaderLen := calcBasicHeaderLen(data)
	if len(data) < basicHeaderLen {
		return 0, nil, nil // 需要更多数据
	}

	var chunkFmt uint8
	var csid uint32

	chunkFmt = data[0] >> 6
	csid = uint32(data[0] & 0x3F)

	if csid == 0 {
		if len(data) < 2 {
			return 0, nil, nil
		}
		csid = uint32(data[1]) + 64
	} else if csid == 1 {
		if len(data) < 3 {
			return 0, nil, nil
		}
		csid = uint32(data[2])*256 + uint32(data[1]) + 64
	}

	readBytes = basicHeaderLen
	data = data[basicHeaderLen:]

	// 获取或创建 chunk stream
	cs := cp.chunkStreams[csid]
	if cs == nil {
		cs = &chunkStream{
			chunks: make([]chunkInfo, 0),
		}
		cp.chunkStreams[csid] = cs
	}

	var timestamp uint32
	var msgLen uint32
	var msgTypeID uint8
	var msgStreamID uint32
	var headerLen int

	// 解析 message header
	switch chunkFmt {
	case FMT_0:
		// 11 bytes header
		if len(data) < 11 {
			return 0, nil, nil
		}
		timestamp = readU24BE(data[0:3])
		msgLen = readU24BE(data[3:6])
		msgTypeID = data[6]
		msgStreamID = readU32LE(data[7:11])
		headerLen = 11

		if timestamp == 0xFFFFFF {
			if len(data) < 15 {
				return 0, nil, nil
			}
			timestamp = readU32BE(data[11:15])
			headerLen = 15
			cs.hastimeext = true
		} else {
			cs.hastimeext = false
		}

		cs.timenow = timestamp
		cs.timedelta = 0
		cs.msghdrtype = chunkFmt
		cs.msgdatalen = msgLen
		cs.msgtypeid = msgTypeID
		cs.msgsid = msgStreamID

		if cs.msgdatalen > 1024*1024*10 {
			return 0, nil, fmt.Errorf("chunk msg length too large: %d", cs.msgdatalen)
		}

		// 初始化 message data
		cs.msgdata = make([]byte, cs.msgdatalen)
		cs.msgdataleft = cs.msgdatalen
		cs.used = false
		cs.chunks = make([]chunkInfo, 0)

	case FMT_1:
		// 7 bytes header
		if len(data) < 7 {
			return 0, nil, nil
		}
		timestamp = readU24BE(data[0:3])
		msgLen = readU24BE(data[3:6])
		msgTypeID = data[6]
		headerLen = 7

		if timestamp == 0xFFFFFF {
			if len(data) < 11 {
				return 0, nil, nil
			}
			timestamp = readU32BE(data[7:11])
			headerLen = 11
			cs.hastimeext = true
		} else {
			cs.hastimeext = false
		}

		cs.timedelta = timestamp
		cs.msghdrtype = chunkFmt
		cs.msgdatalen = msgLen
		cs.msgtypeid = msgTypeID
		// msgStreamID 保持不变

		if cs.msgdatalen > 1024*1024*10 {
			return 0, nil, fmt.Errorf("chunk msg length too large: %d", cs.msgdatalen)
		}

		// 初始化 message data
		cs.msgdata = make([]byte, cs.msgdatalen)
		cs.msgdataleft = cs.msgdatalen
		cs.used = false
		cs.chunks = make([]chunkInfo, 0)

	case FMT_2:
		// 3 bytes header
		if len(data) < 3 {
			return 0, nil, nil
		}
		timestamp = readU24BE(data[0:3])
		headerLen = 3

		if timestamp == 0xFFFFFF {
			if len(data) < 7 {
				return 0, nil, nil
			}
			timestamp = readU32BE(data[3:7])
			headerLen = 7
			cs.hastimeext = true
		} else {
			cs.hastimeext = false
		}

		cs.timedelta = timestamp
		cs.msghdrtype = chunkFmt
		// msgLen, msgTypeID, msgStreamID 保持不变

		if cs.msgdatalen > 1024*1024*10 {
			return 0, nil, fmt.Errorf("chunk msg length too large: %d", cs.msgdatalen)
		}

		// 初始化 message data
		cs.msgdata = make([]byte, cs.msgdatalen)
		cs.msgdataleft = cs.msgdatalen
		cs.used = false
		cs.chunks = make([]chunkInfo, 0)

	case FMT_3:
		// 0 bytes header (continuation chunk)
		headerLen = 0
		if cs.msgdataleft == 0 {
			// 新的 message，需要读取 extended timestamp
			if cs.hastimeext {
				if len(data) < 4 {
					return 0, nil, nil
				}
				if cs.msghdrtype == 0 {
					timestamp = readU32BE(data[0:4])
					cs.timenow = timestamp
					cs.timedelta = 0
				} else {
					timestamp = readU32BE(data[0:4])
					cs.timedelta = timestamp
				}
				headerLen = 4
				// 初始化 message data
				cs.msgdata = make([]byte, cs.msgdatalen)
				cs.msgdataleft = cs.msgdatalen
				cs.used = false
				cs.chunks = make([]chunkInfo, 0)
			}
		}
		// msgLen, msgTypeID, msgStreamID, timestamp 都保持不变

	default:
		return 0, nil, fmt.Errorf("invalid chunk fmt: %d", chunkFmt)
	}

	readBytes += headerLen
	data = data[headerLen:]

	// 计算需要读取的 data 长度
	size := int(cs.msgdataleft)
	if size > int(cp.chunkSize) {
		size = int(cp.chunkSize)
	}

	if len(data) < size {
		return 0, nil, nil // 需要更多数据
	}

	// 读取 data
	dataLen := size
	if len(cs.msgdata) < int(cs.msgdatalen-cs.msgdataleft)+dataLen {
		// 扩展 buffer
		newData := make([]byte, cs.msgdatalen)
		copy(newData, cs.msgdata)
		cs.msgdata = newData
	}

	offset := int(cs.msgdatalen - cs.msgdataleft)
	copy(cs.msgdata[offset:offset+dataLen], data[:dataLen])
	readBytes += dataLen

	// 创建 chunk 信息
	chunkInfo := chunkInfo{
		fmt:         chunkFmt,
		csid:        csid,
		timestamp:   cs.timenow,
		msgLen:      cs.msgdatalen,
		msgTypeID:   cs.msgtypeid,
		msgStreamID: cs.msgsid,
		dataLen:     uint32(dataLen),
		isSend:      false,
	}

	// 如果是 fmt 1 或 2，使用 timedelta
	if chunkFmt == FMT_1 || chunkFmt == FMT_2 {
		chunkInfo.timestamp = cs.timedelta
	}

	// 打印 chunk 信息
	if chunkFmt == FMT_3 {
		if cs.msgdataleft == uint32(dataLen) {
			fmt.Printf("[%s] [RTMP Chunk RECV] fmt=%d csid=%d dataLen=%d (continuation chunk, last)\n",
				formatTimestamp(), chunkFmt, csid, dataLen)
		} else {
			fmt.Printf("[%s] [RTMP Chunk RECV] fmt=%d csid=%d dataLen=%d (continuation chunk)\n",
				formatTimestamp(), chunkFmt, csid, dataLen)
		}
	} else {
		fmt.Printf("[%s] [RTMP Chunk RECV] fmt=%d csid=%d timestamp=%d msgLen=%d msgTypeID=%d msgStreamID=%d dataLen=%d\n",
			formatTimestamp(), chunkFmt, csid, chunkInfo.timestamp, cs.msgdatalen, cs.msgtypeid, cs.msgsid, dataLen)
	}

	// 添加到 chunks 列表
	cs.chunks = append(cs.chunks, chunkInfo)

	cs.msgdataleft -= uint32(dataLen)

	// 检查 message 是否完成
	if cs.msgdataleft == 0 {
		// 计算最终的 timestamp
		if cs.msghdrtype == 0 {
			cs.timenow = cs.timenow
		} else {
			cs.timenow += cs.timedelta
		}

		// 创建完整的 message 信息
		completeMessage = &messageInfo{
			timestamp:   cs.timenow,
			msgStreamID: cs.msgsid,
			msgTypeID:   cs.msgtypeid,
			msgLen:      cs.msgdatalen,
			dataLen:     cs.msgdatalen,
			chunks:      cs.chunks,
		}

		// 重置状态
		cs.msgdataleft = 0
		cs.used = true
		cs.chunks = nil
	}

	return readBytes, completeMessage, nil
}

// SendChunk 发送 chunk（用于打印发送的 chunk 信息）
func (cp *chunkParser) SendChunk(chunkFmt uint8, csid uint32, timestamp uint32, msgLen uint32, msgTypeID uint8, msgStreamID uint32, dataLen uint32) {
	chunkInfo := chunkInfo{
		fmt:         chunkFmt,
		csid:        csid,
		timestamp:   timestamp,
		msgLen:      msgLen,
		msgTypeID:   msgTypeID,
		msgStreamID: msgStreamID,
		dataLen:     dataLen,
		isSend:      true,
	}

	fmt.Printf("[%s] [RTMP Chunk SEND] fmt=%d csid=%d timestamp=%d msgLen=%d msgTypeID=%d msgStreamID=%d dataLen=%d\n",
		formatTimestamp(), chunkInfo.fmt, chunkInfo.csid, chunkInfo.timestamp, chunkInfo.msgLen, chunkInfo.msgTypeID, chunkInfo.msgStreamID, chunkInfo.dataLen)
}
