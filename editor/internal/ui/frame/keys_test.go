package frame

import (
	"testing"

	"github.com/akrck02/go-renderer/input"
)

func TestKeysWithNoInputAnswerNo(test *testing.T) {
	keys := KeysOf(nil)
	if keys.Pressed(input.KeyEnter) || keys.Clicked() || keys.TypedText() != "" {
		test.Error("keys with no input yet answered yes")
	}
}
