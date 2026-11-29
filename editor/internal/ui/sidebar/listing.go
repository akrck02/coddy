package sidebar

import (
	"github.com/akrck02/coddy/editor/internal/ui/controls"
	"github.com/akrck02/coddy/editor/internal/workspace"
	ui "github.com/akrck02/go-ui"
)

// Listing is what the sidebar asks the mode on: the list's name, its files, and each row's extras.
type Listing interface {
	Name() string      // the sidebar's title
	ChangesOnly() bool // lists only the files the development changed
	Decorate(row Row) Decoration
}

// Headed is a listing with words beside the title, such as "3 of 7 viewed".
type Headed interface {
	Header() string
}

// Presser is a listing whose file rows have a mark to press, such as marking a file as viewed.
type Presser interface {
	// Press acts on a file's mark; moveOn goes on to the next file.
	Press(file workspace.FileReference, moveOn bool)
}

// DeletedHider is a listing that leaves out the files the development deleted.
type DeletedHider interface {
	HidesDeleted() bool
}

// Chooser is a listing with files of its own, such as a search's; projects with none are left out.
type Chooser interface {
	// ListedFiles are the files of a project to list, when the listing chooses them (own).
	ListedFiles(project int) (paths []string, own bool)
	// ProjectOrder is the order of the projects, by index; nil keeps the window's.
	ProjectOrder() []int
}

// listingPowers are what a listing can do besides listing, nil when it cannot, found once per listing.
type listingPowers struct {
	headed  Headed
	presser Presser
	hider   DeletedHider
	chooser Chooser
}

// SetListing makes a listing the one the sidebar lists by, such as the mode turned on.
func (sidebar *Sidebar) SetListing(listing Listing) {
	sidebar.listing = listing
	sidebar.powers = listingPowers{}
	sidebar.powers.headed, _ = listing.(Headed)
	sidebar.powers.presser, _ = listing.(Presser)
	sidebar.powers.hider, _ = listing.(DeletedHider)
	sidebar.powers.chooser, _ = listing.(Chooser)
}

// listsChangesOnly tells whether only changed files are listed: always in a changes mode, else when asked.
func (sidebar *Sidebar) listsChangesOnly() bool {
	return sidebar.listing.ChangesOnly() || sidebar.onlyChanged
}

// OnlyChanged tells whether only the changed files are listed in a mode that lists every file,
// and the projects with none hidden, as SetChangedFilter asked.
func (sidebar *Sidebar) OnlyChanged() bool { return sidebar.onlyChanged }

// SetChangedFilter lists only the changed files, or every file again, in a mode that lists every file.
func (sidebar *Sidebar) SetChangedFilter(on bool) {
	if sidebar.onlyChanged == on {
		return
	}
	sidebar.onlyChanged = on
	sidebar.Stale = true
	sidebar.list.Offset = 0
}

// buildChangedFilter is the button that shows only the projects and files with changes.
func (sidebar *Sidebar) buildChangedFilter(context *ui.Context, window Window) {
	only := window.Binding("only-changes")
	only.Description, only.Icon = "Only the changes: projects and files", "file-diff"
	controls.ActionButton(context, only, sidebar.onlyChanged)
}
