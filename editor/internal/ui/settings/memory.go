package settings

import (
	"fmt"
	"strconv"

	"github.com/akrck02/coddy/editor/internal/format/english"
	"github.com/akrck02/coddy/editor/internal/ui/controls"
	"github.com/akrck02/coddy/editor/internal/ui/kept"
	"github.com/akrck02/coddy/editor/internal/ui/pane"
	"github.com/akrck02/coddy/editor/internal/workspace"
	"github.com/akrck02/go-renderer/draw2d"
	ui "github.com/akrck02/go-ui"
)

const (
	// memorySliderWidth is the widest the budget's slider grows, so a step stays a short move
	memorySliderWidth = 480
	// fileKilobytesLeast and fileKilobytesMost are about what a usual file takes once read with
	// its two versions, its diff and its colours
	fileKilobytesLeast   = 100
	fileKilobytesMost    = 350
	kilobytesPerMegabyte = 1024
	// fileCountStep is what the counts of files are rounded to: they are only a guide
	fileCountStep = 100
	// memorySliderLabel is what a screen reader, and a test, call the budget's slider
	memorySliderLabel = "Memory for the files kept"
)

// budgetName is a budget's name, in megabytes: "64 MB".
func budgetName(megabytes int) string { return fmt.Sprintf("%d MB", megabytes) }

// budgetFiles is about how many files of a usual size a budget holds: "about 200 to 600 files".
func budgetFiles(megabytes int) string {
	kilobytes := megabytes * kilobytesPerMegabyte
	return "about " + roughly(kilobytes/fileKilobytesMost) + " to " + roughly(kilobytes/fileKilobytesLeast) + " files"
}

// The names of the slider's two ends, written once.
var (
	leastBudgetName = budgetName(workspace.DocumentMegabytesLeast)
	mostBudgetName  = budgetName(workspace.DocumentMegabytesMost)
)

// roughly is a count rounded to the nearest hundred, never below one hundred, with a comma
// between its thousands: 1310 is "1,300".
func roughly(count int) string {
	rounded := max(fileCountStep, (count+fileCountStep/2)/fileCountStep*fileCountStep)
	const thousand = 1000
	thousands, rest := rounded/thousand, rounded%thousand
	if thousands == 0 {
		return strconv.Itoa(rest)
	}
	return fmt.Sprintf("%d,%03d", thousands, rest)
}

// documentUse is what the files kept take: how many, and about how many bytes.
type documentUse struct{ documents, bytes int }

// documentUseWords says what the files kept take, as the section shows it.
func documentUseWords(use documentUse) string {
	files := english.Count(use.documents, "file")
	kilobytes := use.bytes / kilobytesPerMegabyte
	if kilobytes < kilobytesPerMegabyte {
		return fmt.Sprintf("Kept now: %s, %d KB.", files, kilobytes)
	}
	return fmt.Sprintf("Kept now: %s, %.1f MB.", files, float64(kilobytes)/kilobytesPerMegabyte)
}

// memory is the memory section, and what it keeps between frames.
type memory struct {
	// useWords, budgetName and budgetFiles are the section's words, made when they change
	useWords    kept.Words[documentUse]
	budgetName  kept.Words[int]
	budgetFiles kept.Words[int]
	// slidTo is the budget, in megabytes, the slider is being dragged to; 0 while it is not moved
	slidTo int
}

// build is the memory section: a slider for the budget, and what is kept now.
func (section *memory) build(context *ui.Context, models pane.Models) {
	palette := context.Theme
	soft := ui.TextStyle{Size: palette.SmallTextSize, Color: palette.InkSoft}
	context.Text("Files kept in memory", ui.TextStyle{Weight: draw2d.Bold})
	controls.Note(context, "Each file you open is kept with its two versions, its changes and its colours, so going back to it is instant. "+
		"When the memory chosen is full, the file opened longest ago is forgotten, and read again if you open it.")
	chosen := section.slideBudget(models)
	context.Box(ui.Layout{Direction: ui.Vertical, Width: ui.Fixed(memorySliderWidth), Gap: 8}, func() {
		context.Box(ui.Layout{Width: ui.Grow(), Gap: 10, AlignY: ui.Center}, func() {
			context.Text(section.budgetName.Of(chosen, budgetName), ui.TextStyle{Size: palette.HeadingSize, Weight: draw2d.Bold})
			context.Text(section.budgetFiles.Of(chosen, budgetFiles), ui.TextStyle{Color: palette.InkSoft})
		})
		value := float32(chosen)
		if context.SliderStep(memorySliderLabel, &value, workspace.DocumentMegabytesLeast, workspace.DocumentMegabytesMost, workspace.DocumentMegabytesStep) {
			section.slidTo = int(value)
		}
		context.Box(ui.Layout{Width: ui.Grow()}, func() {
			context.Text(leastBudgetName, soft)
			context.Box(ui.Layout{Width: ui.Grow()}, nil)
			context.Text(mostBudgetName, soft)
		})
	})
	documents, bytes := models.Workspace.DocumentUse()
	context.Text(section.useWords.Of(documentUse{documents, bytes}, documentUseWords), soft)
}

// slideBudget is the budget shown: the one the slider is dragged to, or the one in use. It is only
// chosen once the pointer lets go, so dragging down and up again forgets no file.
func (section *memory) slideBudget(models pane.Models) int {
	if section.slidTo == 0 {
		return models.Workspace.DocumentMegabytes()
	}
	if (*models.Keys).Holding() {
		return section.slidTo
	}
	models.Workspace.SetDocumentMegabytes(section.slidTo)
	section.slidTo = 0
	return models.Workspace.DocumentMegabytes()
}
