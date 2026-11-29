package sdk

import "encoding/json"

// ModeFrameMethod asks for a frame of a mode's screen. Coddy asks only after input or when the last
// frame asked for another. Its params and result are go-ui's, so the screen package types it, as
// screen.FrameMethod.
const ModeFrameMethod = "mode/frame"

// DrawMode answers mode/frame with its raw params: give it screen.Screen.Answer, so only plugins
// with a screen depend on go-ui.
type DrawMode func(params json.RawMessage) (any, error)
