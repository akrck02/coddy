package controls

import (
	"github.com/akrck02/coddy/editor/internal/versioncontrol"
	"github.com/akrck02/go-renderer/draw2d"
	ui "github.com/akrck02/go-ui"
)

// StatusColour is a status's colour: green for new, amber for changed, red for deleted.
func StatusColour(palette ui.Theme, status versioncontrol.Status) draw2d.Color {
	switch status {
	case versioncontrol.Added:
		return palette.Positive
	case versioncontrol.Deleted:
		return palette.Danger
	case versioncontrol.Unchanged:
		return palette.Ink
	}
	return palette.Warning
}
