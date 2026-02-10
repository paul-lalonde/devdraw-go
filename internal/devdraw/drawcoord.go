package devdraw

// drawcoord decodes a compressed coordinate from polygon draw commands.
// Returns the new coordinate, number of bytes consumed, and success.
// Coordinates are encoded as 1 byte (delta) or 3 bytes (absolute).
func drawcoord(p []byte, oldx int) (newx, nbytes int, ok bool) {
	if len(p) < 1 {
		return 0, 0, false
	}
	b := int(p[0])
	x := b & 0x7F
	if b&0x80 != 0 {
		if len(p) < 3 {
			return 0, 0, false
		}
		x |= int(p[1]) << 7
		x |= int(p[2]) << 15
		if x&(1<<22) != 0 {
			x |= ^0 << 23
		}
		return x, 3, true
	}
	if b&0x40 != 0 {
		x |= ^0 << 7
	}
	x += oldx
	return x, 1, true
}
