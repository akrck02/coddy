package sdk

import "encoding/json"

// ModeFrameMethod asks for a frame of a mode's screen (see the screen package). Coddy asks only
// after input or when the last frame asked for another.
const ModeFrameMethod = "mode/frame"

// DrawMode answers mode/frame with its raw params: give it screen.Screen.Answer, so only plugins
// with a screen depend on go-ui.
type DrawMode func(params json.RawMessage) (any, error)
