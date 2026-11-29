package workspace

import (
	"container/list"

	"github.com/akrck02/coddy/editor/internal/codebase"
	"github.com/akrck02/coddy/editor/internal/format/highlight"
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

// documentCache keeps the documents read, most recently opened first, up to a budget of bytes.
type documentCache struct {
	budget  int
	used    int
	order   *list.List // of *cached
	entries map[codebase.FileReference]*list.Element
}

// cached is one document kept, with its file's disk stamp and its size.
type cached struct {
	read  Read
	bytes int
}

func newDocumentCache(budget int) documentCache {
	return documentCache{budget: budget, order: list.New(), entries: map[codebase.FileReference]*list.Element{}}
}

// keep remembers a document, replacing an older one of the same file.
func (cache *documentCache) keep(read Read) {
	cache.forget(read.Reference)
	entry := &cached{read: read, bytes: sizeOf(read.Document)}
	cache.entries[read.Reference] = cache.order.PushFront(entry)
	cache.used += entry.bytes
	cache.setBudget(cache.budget)
}

// take gives a document kept and puts it first, or forgets it when its file changed on disk.
func (cache *documentCache) take(reference codebase.FileReference, now diskStamp) (*codebase.Document, bool) {
	element, found := cache.entries[reference]
	if !found {
		return nil, false
	}
	entry := element.Value.(*cached)
	if !entry.read.stamp.modified.Equal(now.modified) || entry.read.stamp.size != now.size {
		cache.forget(reference)
		return nil, false
	}
	cache.order.MoveToFront(element)
	return entry.read.Document, true
}

// setBudget forgets the least recently opened documents until they fit; the most recent stays, whatever its size.
func (cache *documentCache) setBudget(budget int) {
	cache.budget = budget
	for cache.used > cache.budget && cache.order.Len() > 1 {
		cache.forget(cache.order.Back().Value.(*cached).read.Reference)
	}
}

func (cache *documentCache) forget(reference codebase.FileReference) {
	element, found := cache.entries[reference]
	if !found {
		return
	}
	cache.used -= element.Value.(*cached).bytes
	cache.order.Remove(element)
	delete(cache.entries, reference)
}

func (cache *documentCache) forgetWhere(matches func(codebase.FileReference) bool) {
	for reference := range cache.entries {
		if matches(reference) {
			cache.forget(reference)
		}
	}
}

func (cache *documentCache) forgetAll() {
	cache.order.Init()
	clear(cache.entries)
	cache.used = 0
}

// sizeOf is about how many bytes a document takes.
func sizeOf(document *codebase.Document) int {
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
