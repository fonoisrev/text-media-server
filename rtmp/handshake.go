package rtmp

import (
	"encoding/binary"
	"fmt"
	"math/rand"
	"time"
)

// handshakeState 握手状态
type handshakeState struct {
	state    HandShakeState
	cache    []byte
	version  byte
	simpleHs bool
}

// newHandshakeState 创建新的握手状态
func newHandshakeState() *handshakeState {
	return &handshakeState{
		state:    SERVER_C0,
		cache:    make([]byte, 0, HANDSHAKE_SIZE),
		simpleHs: true,
	}
}

// makeS0 生成 S0
func makeS0() []byte {
	return []byte{3}
}

// makeS1 生成 S1
func makeS1() []byte {
	ts := uint32(time.Now().Unix())
	s1 := make([]byte, HANDSHAKE_SIZE)
	binary.BigEndian.PutUint32(s1, ts)

	for i := 8; i < len(s1); i++ {
		s1[i] = byte(rand.Uint32())
	}
	return s1
}

// makeS2 生成 S2
func makeS2(c1 []byte) []byte {
	s2 := make([]byte, HANDSHAKE_SIZE)
	copy(s2, c1[:4])
	binary.BigEndian.PutUint32(s2[4:], uint32(time.Now().Unix()))
	copy(s2[8:], c1[8:])
	return s2
}

// ProcessHandshake 处理握手数据
// 返回: readBytes(已读取字节数), response(需要发送的响应数据), done(握手是否完成), err(错误)
func (hs *handshakeState) ProcessHandshake(data []byte) (readBytes int, response []byte, done bool, err error) {
	for len(data) > 0 {
		switch hs.state {
		case SERVER_C0:
			// 接收 C0 (1 byte)
			hs.version = data[0]
			if hs.version != 3 {
				return 0, nil, false, fmt.Errorf("invalid RTMP version: %d", hs.version)
			}
			readBytes++
			data = data[1:]

			// 打印 C0 信息
			fmt.Printf("[%s] [RTMP Handshake RECV] C0: version=%d dataLen=1\n", formatTimestamp(), hs.version)

			hs.state = SERVER_C1

		case SERVER_C1:
			// 接收 C1 (1536 bytes)
			needBytes := HANDSHAKE_SIZE - len(hs.cache)
			if len(data) < needBytes {
				hs.cache = append(hs.cache, data...)
				readBytes += len(data)
				return readBytes, nil, false, nil
			}

			hs.cache = append(hs.cache, data[:needBytes]...)
			data = data[needBytes:]
			readBytes += needBytes

			// 解析 C1
			c1Timestamp := binary.BigEndian.Uint32(hs.cache[0:4])
			var c1Version uint32
			if len(hs.cache) >= 8 {
				c1Version = binary.BigEndian.Uint32(hs.cache[4:8])
			}

			// 打印 C1 信息
			fmt.Printf("[%s] [RTMP Handshake RECV] C1: timestamp=%d, version=0x%08x dataLen=%d\n",
				formatTimestamp(), c1Timestamp, c1Version, HANDSHAKE_SIZE)

			// 检查是否为简单握手
			if hs.cache[4] != 0 {
				hs.simpleHs = false
			} else {
				hs.simpleHs = true
			}

			// 生成并发送 S0S1S2
			s0 := makeS0()
			s1 := makeS1()
			s2 := makeS2(hs.cache)

			response = append(response, s0...)
			response = append(response, s1...)
			response = append(response, s2...)

			// 打印 S0S1S2 发送信息
			fmt.Printf("[%s] [RTMP Handshake SEND] S0S1S2: dataLen=%d\n",
				formatTimestamp(), len(response))

			hs.cache = hs.cache[:0]
			hs.state = SERVER_C2

		case SERVER_C2:
			// 接收 C2 (1536 bytes)
			needBytes := HANDSHAKE_SIZE - len(hs.cache)
			if len(data) < needBytes {
				hs.cache = append(hs.cache, data...)
				readBytes += len(data)
				return readBytes, nil, false, nil
			}

			hs.cache = append(hs.cache, data[:needBytes]...)
			readBytes += needBytes

			// 解析 C2
			c2Timestamp := binary.BigEndian.Uint32(hs.cache[4:8])

			// 打印 C2 信息
			fmt.Printf("[%s] [RTMP Handshake RECV] C2: timestamp=%d dataLen=%d\n",
				formatTimestamp(), c2Timestamp, HANDSHAKE_SIZE)

			fmt.Printf("[%s] [RTMP Handshake] Handshake completed\n", formatTimestamp())

			hs.state = HANDSHAKE_DONE
			hs.cache = nil
			done = true
			return readBytes, nil, done, nil

		default:
			return 0, nil, false, fmt.Errorf("invalid handshake state: %d", hs.state)
		}
	}

	return readBytes, response, false, nil
}

// IsDone 检查握手是否完成
func (hs *handshakeState) IsDone() bool {
	return hs.state == HANDSHAKE_DONE
}
