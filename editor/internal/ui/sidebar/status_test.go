package sidebar

import "testing"

// statusListing decorates as a mode of every file does, beside a word that is not status.
type statusListing struct{ changesOnly bool }

func (statusListing) Name() string              { return "Files" }
func (listing statusListing) ChangesOnly() bool { return listing.changesOnly }
func (statusListing) Decorate(row Row) Decoration {
	return Decoration{Tinted: true, Dot: true, Words: []Word{{Text: "3", Status: true}, {Text: "bin"}}}
}

func TestHidingTheStatusLeavesOutHowFilesChangedOutsideTheReview(test *testing.T) {
	sidebar := &Sidebar{HidesStatus: true}
	sidebar.SetListing(statusListing{})
	decoration := sidebar.listed.decorate(Row{Kind: FileRow}, sidebar.ShowsStatus())
	if decoration.Tinted || decoration.Dot || len(decoration.Words) != 1 || decoration.Words[0].Text != "bin" {
		test.Errorf("with the status hidden, a row is decorated %+v", decoration)
	}
	sidebar.HidesStatus = false
	if decoration := sidebar.listed.decorate(Row{Kind: FileRow}, sidebar.ShowsStatus()); !decoration.Tinted || !decoration.Dot || len(decoration.Words) != 2 {
		test.Errorf("with the status shown, a row is decorated %+v", decoration)
	}
}

func TestTheReviewShowsTheStatusEvenWhenItIsHidden(test *testing.T) {
	sidebar := &Sidebar{HidesStatus: true}
	sidebar.SetListing(statusListing{changesOnly: true})
	if decoration := sidebar.listed.decorate(Row{Kind: FileRow}, sidebar.ShowsStatus()); !decoration.Tinted || len(decoration.Words) != 2 {
		test.Errorf("in a mode of only the changes, the status is hidden: %+v", decoration)
	}
}
