package dialogs

import ui "github.com/akrck02/go-ui"

// Answer is what a question was answered.
type Answer int

const (
	Unanswered Answer = iota // still open, or never asked
	Cancelled                // Cancel, Esc, or a click outside
	First                    // the first answer, the one offered most
	Second                   // the other answer
)

// Question asks something with two answers and Cancel.
type Question struct {
	Open    bool
	Title   string
	Caption string
	Answers [2]string
}

// Build shows the question while it is open; it tells the answer in the frame it is given.
func (question *Question) Build(context *ui.Context) Answer {
	if !question.Open {
		return Unanswered
	}
	answer := Unanswered
	if context.Sheet(question.Title, ui.SheetOptions{}, func() {
		context.Caption(question.Caption)
		context.Row(func() {
			context.Spacer()
			if context.Button("Cancel") {
				answer = Cancelled
			}
			if context.Button(question.Answers[1]) {
				answer = Second
			}
			if context.PrimaryButton(question.Answers[0]) {
				answer = First
			}
		})
	}) && answer == Unanswered {
		answer = Cancelled
	}
	if answer != Unanswered {
		question.Open = false
	}
	return answer
}
