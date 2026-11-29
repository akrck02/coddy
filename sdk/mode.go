package sdk

// ModeFrameMethod asks for a frame of a mode's screen. Coddy asks only after input or when the last
// frame asked for another. Its params and result are go-ui's, so the screen package types it, as
// screen.FrameMethod.
const ModeFrameMethod = "mode/frame"
