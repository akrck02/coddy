package workspace

import (
	"container/list"

	"github.com/akrck02/coddy/editor/internal/format/highlight"
	"github.com/akrck02/coddy/editor/internal/project/document"
)

// DefaultDocumentMegabytes is the documents' default budget: a few hundred files, as one takes
// about 100 to 350 KB with its two versions, diff and colours.
const DefaultDocumentMegabytes = 64

// The budgets a person may choose for the documents kept, in megabytes.
const (
	DocumentMegabytesLeast = 32
	DocumentMegabytesMost  = 512
	DocumentMegabytesStep  = 32
)

const bytesPerMegabyte = 1 << 20

// About how many bytes the parts of a document take besides their text, measured roughly on 64-bit Go.
const (
	documentBytes = 512
	lineBytes     = 32
	spanBytes     = 40
	diffLineBytes = 24
)

// Documents are the documents read, kept most recently opened first up to a budget of bytes, so
// a file opened again is not read again.
type Documents struct {
	budget  int
	used    int
	order   *list.List // of *Read
	entries map[FileReference]*list.Element
}

func newDocuments(budget int) Documents {
	return Documents{budget: budget, order: list.New(), entries: map[FileReference]*list.Element{}}
}

// Keep remembers a document, replacing an older one of the same file and forgetting the least
// recently opened past the budget.
func (cache *Documents) Keep(read Read) {
	cache.Forget(read.Reference)
	read.bytes = sizeOf(read.Document)
	cache.entries[read.Reference] = cache.order.PushFront(&read)
	cache.used += read.bytes
	cache.setBudget(cache.budget)
}

// take gives a document kept and puts it first, or forgets it when its file changed on disk.
func (cache *Documents) take(reference FileReference, now diskStamp) (*document.Document, bool) {
	element, found := cache.entries[reference]
	if !found {
		return nil, false
	}
	kept := element.Value.(*Read)
	if !kept.stamp.modified.Equal(now.modified) || kept.stamp.size != now.size {
		cache.Forget(reference)
		return nil, false
	}
	cache.order.MoveToFront(element)
	return kept.Document, true
}

// setBudget forgets the least recently opened documents until they fit; the most recent stays, whatever its size.
func (cache *Documents) setBudget(budget int) {
	cache.budget = budget
	for cache.used > cache.budget && cache.order.Len() > 1 {
		cache.Forget(cache.order.Back().Value.(*Read).Reference)
	}
}

// Forget forgets the document of one file, so it is read again.
func (cache *Documents) Forget(reference FileReference) {
	element, found := cache.entries[reference]
	if !found {
		return
	}
	cache.used -= element.Value.(*Read).bytes
	cache.order.Remove(element)
	delete(cache.entries, reference)
}

func (cache *Documents) forgetWhere(matches func(FileReference) bool) {
	for reference := range cache.entries {
		if matches(reference) {
			cache.Forget(reference)
		}
	}
}

func (cache *Documents) forgetAll() {
	cache.order.Init()
	clear(cache.entries)
	cache.used = 0
}

// sizeOf is about how many bytes a document takes.
func sizeOf(document *document.Document) int {
	size := documentBytes + len(document.Text) + len(document.Diff)*diffLineBytes
	for _, lines := range [][]highlight.Line{document.OldLines, document.NewLines} {
		for _, line := range lines {
			size += lineBytes + len(line.Spans)*spanBytes
			for _, span := range line.Spans {
				size += len(span.Text)
			}
		}
	}
	return size
}

// Megabytes is how much memory the documents kept may take.
func (cache *Documents) Megabytes() int {
	return cache.budget / bytesPerMegabyte
}

// SetMegabytes sets the documents' budget, rounded to a step within its bounds (0 is the
// default), and forgets the least recently opened until they fit.
func (cache *Documents) SetMegabytes(megabytes int) {
	cache.setBudget(budgetOf(megabytes) * bytesPerMegabyte)
}

// budgetOf rounds a budget asked to one a person may choose.
func budgetOf(megabytes int) int {
	if megabytes <= 0 {
		return DefaultDocumentMegabytes
	}
	stepped := (megabytes + DocumentMegabytesStep/2) / DocumentMegabytesStep * DocumentMegabytesStep
	return min(max(stepped, DocumentMegabytesLeast), DocumentMegabytesMost)
}

// Use is how many documents are kept, and about how many bytes they take.
func (cache *Documents) Use() (documents, bytes int) {
	return cache.order.Len(), cache.used
}
