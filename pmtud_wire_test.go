package kcp

import "testing"

func TestPMTUWire(t *testing.T) {
	for _, kind := range []byte{pmtuHello, pmtuHelloAck, pmtuProbe, pmtuProbeAck} {
		want := pmtuPacket{kind: kind, conv: 42, token: 123, size: 1400}
		length := pmtuHeaderSize
		if kind == pmtuProbe {
			length = 1400
		}
		data := encodePMTUPacket(want, length)
		got, ok := decodePMTUPacket(data)
		if !ok || got != want || len(data) != length {
			t.Fatalf("kind %d: got %+v valid %v length %d", kind, got, ok, len(data))
		}
		for n := 0; n < pmtuHeaderSize; n++ {
			if _, ok := decodePMTUPacket(data[:n]); ok {
				t.Fatalf("accepted truncated frame %d", n)
			}
		}
		data[6]++
		if _, ok := decodePMTUPacket(data); ok {
			t.Fatal("accepted unknown version")
		}
	}
}
