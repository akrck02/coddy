package document

import "github.com/akrck02/coddy/editor/internal/text"

// TextVersion names the text a document has at one moment, so two compare with == and no text is rebuilt.
type TextVersion struct {
	document *Document
	buffer   *text.Buffer
	edits    int
}

// VersionOf is the text a document has now: as read, or as a buffer edits it (nil while not edited).
func VersionOf(document *Document, buffer *text.Buffer) TextVersion {
	if buffer == nil {
		return TextVersion{document: document}
	}
	return TextVersion{document: document, buffer: buffer, edits: buffer.Version()}
}
