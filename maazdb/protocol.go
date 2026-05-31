package maazdb

const (
	PacketChallengeReq  uint8 = 0x10
	PacketChallengeResp uint8 = 0x11
	PacketAuthOk        uint8 = 0x12
	PacketAuthErr       uint8 = 0x13
	PacketQuery         uint8 = 0x20
	PacketMsg           uint8 = 0x02
	PacketData          uint8 = 0x03

	FlagNone      uint8 = 0x00
	FlagEarlyData uint8 = 0x02 // 0-RTT Safe Flight

	DriverSig = "maazdb-go-client-v1"
)

type Packet struct {
	Type    uint8
	Flags   uint8
	ReqID   uint16
	Payload []byte
}
