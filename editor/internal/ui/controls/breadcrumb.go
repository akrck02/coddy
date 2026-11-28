package controls

import ui "github.com/akrck02/go-ui"

// CrumbPadding is the room each side of a crumb's text, and crumbRise the room over and under it,
// in pixels.
const (
	CrumbPadding = 3
	crumbRise    = 1
)

// CrumbChevronSize is the size of the chevron between two crumbs, in pixels, and
// crumbChevronOpacity how much of the quiet ink it is drawn in: less than the names it parts.
const (
	CrumbChevronSize    = 12
	crumbChevronOpacity = 0.6
)

// CrumbText draws a folder of a breadcrumb: its name, quiet, only to inform where a file is.
func CrumbText(context *ui.Context, label string) {
	context.Box(ui.Layout{Padding: ui.PadXY(CrumbPadding, crumbRise), AlignY: ui.Center}, func() {
		context.Text(label, ui.TextStyle{Color: context.Theme.InkQuiet})
	})
}

// CrumbChevron draws the chevron that comes after a crumb, pointing to the next.
func CrumbChevron(context *ui.Context) {
	context.IconSized("chevron-right", CrumbChevronSize, context.Theme.InkQuiet.WithAlpha(crumbChevronOpacity))
}
