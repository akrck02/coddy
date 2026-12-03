package dialogs

import (
	"testing"

	ui "github.com/akrck02/go-ui"
	"github.com/akrck02/go-ui/uitest"
)

// show is a window that builds a dialog each frame, after two frames to lay it out.
func show(test *testing.T, build func(context *ui.Context)) *uitest.Window {
	test.Helper()
	window, err := uitest.New(build, uitest.Size(800, 600))
	if err != nil {
		test.Fatal(err)
	}
	window.Frames(2)
	return window
}

// click clicks a button by its label, then lets a frame show what it did.
func click(test *testing.T, window *uitest.Window, label string) {
	test.Helper()
	if err := window.Click(label); err != nil {
		test.Fatal(err)
	}
	window.Frames(1)
}

func TestTheBaseDialogComparesTheProjectItWasOpenedForAgainstTheRefTyped(test *testing.T) {
	var dialog Base
	dialog.OpenFor("/projects/lighthouse", "origin/main ")
	var chosen []Comparison
	window := show(test, func(context *ui.Context) {
		if comparison, asked := dialog.Build(context); asked {
			chosen = append(chosen, comparison)
		}
	})
	click(test, window, "Compare")
	if len(chosen) != 1 || chosen[0] != (Comparison{Ref: "origin/main", Project: "/projects/lighthouse"}) || dialog.Open {
		test.Errorf("Compare chose %+v and left the dialog open: %v", chosen, dialog.Open)
	}
}

func TestTheBaseDialogOpenedForNoProjectComparesEveryOne(test *testing.T) {
	var dialog Base
	dialog.OpenFor("", "main")
	var chosen Comparison
	window := show(test, func(context *ui.Context) {
		if comparison, asked := dialog.Build(context); asked {
			chosen = comparison
		}
	})
	click(test, window, "Compare")
	if chosen != (Comparison{Ref: "main"}) {
		test.Errorf("with no project it chose %+v, want main for every project", chosen)
	}
}

func TestAChoiceTellsTheRowChosenAndCloses(test *testing.T) {
	choice := Choice{Open: true, Title: "Pick a lamp", Icon: "lamp", Rows: []string{"brass", "glass"}}
	chosen := -1
	window := show(test, func(context *ui.Context) {
		if row, found := choice.Build(context); found {
			chosen = row
		}
	})
	click(test, window, "glass")
	if chosen != 1 || choice.Open {
		test.Errorf("choosing glass chose row %d and left the list open: %v", chosen, choice.Open)
	}
}

func TestAQuestionTellsEachAnswerAndCancel(test *testing.T) {
	for label, want := range map[string]Answer{"Save": First, "Don't save": Second, "Cancel": Cancelled} {
		question := Question{Open: true, Title: "Save the lamp?", Caption: "It is lost otherwise.", Answers: [2]string{"Save", "Don't save"}}
		answered := Unanswered
		window := show(test, func(context *ui.Context) {
			if answer := question.Build(context); answer != Unanswered {
				answered = answer
			}
		})
		click(test, window, label)
		if answered != want || question.Open {
			test.Errorf("%s answered %d, want %d, and left the question open: %v", label, answered, want, question.Open)
		}
	}
}
