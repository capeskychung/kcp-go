package kcp

import "encoding/binary"

// PMTU control packets use a distinct marker in the same location as the FEC
// packet type, so they cannot be confused with KCP's cmd/frg fields. Legacy
// peers do not understand this marker, so it needs a compatible negotiation
// and demultiplexing strategy before these packets can be sent on the wire.
const (
	pmtuPacketType = 0xf4
	pmtuHeaderSize = 24
	pmtuVersion    = 1
	pmtuHello      = 1
	pmtuHelloAck   = 2
	pmtuProbe      = 3
	pmtuProbeAck   = 4
)

type pmtuPacket struct {
	kind  byte
	conv  uint32
	token uint64
	size  uint16
}

// encodePMTUPacket produces a plaintext packet. Encryption and transmission
// are the responsibility of the session. A probe is padded to its target
// plaintext size, which its caller must adjust for encryption overhead.
func encodePMTUPacket(p pmtuPacket, length int) []byte {
	if length < pmtuHeaderSize || length > 65535 || p.token == 0 || p.kind < pmtuHello || p.kind > pmtuProbeAck {
		return nil
	}
	if p.kind != pmtuProbe && length != pmtuHeaderSize {
		return nil
	}
	b := make([]byte, length)
	binary.LittleEndian.PutUint16(b[4:6], pmtuPacketType)
	b[6] = pmtuVersion
	b[7] = p.kind
	binary.LittleEndian.PutUint32(b[8:12], p.conv)
	binary.LittleEndian.PutUint64(b[12:20], p.token)
	binary.LittleEndian.PutUint16(b[20:22], p.size)
	return b
}

func decodePMTUPacket(b []byte) (pmtuPacket, bool) {
	var p pmtuPacket
	if len(b) < pmtuHeaderSize || binary.LittleEndian.Uint32(b[:4]) != 0 || binary.LittleEndian.Uint16(b[4:6]) != pmtuPacketType || b[6] != pmtuVersion || b[22] != 0 || b[23] != 0 {
		return p, false
	}
	p.kind = b[7]
	p.conv = binary.LittleEndian.Uint32(b[8:12])
	p.token = binary.LittleEndian.Uint64(b[12:20])
	p.size = binary.LittleEndian.Uint16(b[20:22])
	if p.kind < pmtuHello || p.kind > pmtuProbeAck || p.token == 0 || (p.kind != pmtuProbe && len(b) != pmtuHeaderSize) {
		return pmtuPacket{}, false
	}
	return p, true
}
