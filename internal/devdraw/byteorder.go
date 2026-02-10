package devdraw

// Draw command data uses little-endian byte order, matching the
// 9fans.net/go/draw client's bplong/bpshort (binary.LittleEndian).

func bgLong(p []byte) int {
	return int(int32(uint32(p[0]) | uint32(p[1])<<8 | uint32(p[2])<<16 | uint32(p[3])<<24))
}

func bgShort(p []byte) int {
	return int(int16(uint16(p[0]) | uint16(p[1])<<8))
}

func bpLong(p []byte, v int) {
	p[0] = byte(v)
	p[1] = byte(v >> 8)
	p[2] = byte(v >> 16)
	p[3] = byte(v >> 24)
}

func bpShort(p []byte, v int) {
	p[0] = byte(v)
	p[1] = byte(v >> 8)
}
