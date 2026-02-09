package proto

// Draw command opcodes — single ASCII characters sent within Twrdraw data.
const (
	CmdAllocImage   = 'b' // allocate image
	CmdAllocScreen  = 'A' // allocate screen
	CmdSetClip      = 'c' // set repl/clipr
	CmdDraw         = 'd' // composite draw
	CmdDebug        = 'D' // toggle debug
	CmdEllipse      = 'e' // draw ellipse
	CmdFillEllipse  = 'E' // draw filled ellipse
	CmdFree         = 'f' // free image
	CmdFreeScreen   = 'F' // free screen
	CmdInitFont     = 'i' // init font
	CmdSetImage0    = 'J' // set image 0 to screen image
	CmdGetInfo      = 'I' // get display info
	CmdQuery        = 'q' // query display properties
	CmdLoadChar     = 'l' // load font character
	CmdLine         = 'L' // draw line
	CmdAttachNamed  = 'n' // attach to named image
	CmdNameImage    = 'N' // name an image
	CmdOrigin       = 'o' // set window origin
	CmdSetOp        = 'O' // set compositing operator
	CmdPoly         = 'p' // draw polygon
	CmdFillPoly     = 'P' // draw filled polygon
	CmdRead         = 'r' // read image data
	CmdString       = 's' // draw string
	CmdStringBg     = 'x' // draw string with background
	CmdPublicScreen = 'S' // use public screen
	CmdTopBottom    = 't' // reorder windows
	CmdFlush        = 'v' // flush visible changes
	CmdWrite        = 'y' // write uncompressed image data
	CmdWriteComp    = 'Y' // write compressed image data
)
