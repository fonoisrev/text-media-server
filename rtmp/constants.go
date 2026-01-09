package rtmp

// RTMP 握手相关常量
const (
	HANDSHAKE_SIZE = 1536
)

// Chunk 类型常量
const (
	FMT_0 = 0 // 11 bytes header
	FMT_1 = 1 // 7 bytes header
	FMT_2 = 2 // 3 bytes header
	FMT_3 = 3 // 0 bytes header
)

// Message 类型常量
const (
	SET_CHUNK_SIZE  = 1
	ABORT_MESSAGE   = 2
	ACKNOWLEDGEMENT = 3
	USER_CONTROL    = 4
	WND_ACK_SIZE    = 5
	SET_PEER_BW     = 6

	AUDIO             = 8
	VIDEO             = 9
	Command_AMF3      = 17
	Metadata_AMF3     = 15
	SharedObject_AMF3 = 16
	Command_AMF0      = 20
	Metadata_AMF0     = 18
	SharedObject_AMF0 = 19
	Aggregate         = 22
)

// Chunk 大小常量
const (
	FIX_CHUNK_SIZE     = 128
	DEFAULT_CHUNK_SIZE = 60000
)

// 握手状态
type HandShakeState int

const (
	CLIENT_C0 HandShakeState = iota
	CLIENT_C1
	CLIENT_C2

	SERVER_C0 HandShakeState = iota + 10
	SERVER_C1
	SERVER_C2

	HANDSHAKE_DONE HandShakeState = iota + 100
)
