package manifest

import "github.com/akrck02/coddy/editor/internal/languageserver"

// The formats of plugin.json. A file keeps the meaning of the format it was written in, so a
// plugin installed before a field was added reads as it did then.
const (
	// FirstFormat is plugin.json as Coddy first read it. A language server's status and import
	// notifications went undeclared: the client followed jdtls's and kotlin-lsp's for every server.
	FirstFormat = 1
	// DeclaredFormat declares them, in statusMethod and import.log; nothing is implied.
	DeclaredFormat = 2
)

// What the first format implied of every language server: the notifications the client once
// followed for all of them, jdtls's status and kotlin-lsp's import log.
var (
	firstFormatStatusMethod = "language/status"
	firstFormatImportLog    = languageserver.ImportLog{Method: "intellij/importLog", Prefix: "Importing with Gradle: "}
)

// asWritten gives a server what the manifest's format implied but did not say.
func (manifest Manifest) asWritten(server languageserver.Server) languageserver.Server {
	if manifest.Format >= DeclaredFormat {
		return server
	}
	if server.StatusMethod == "" {
		server.StatusMethod = firstFormatStatusMethod
	}
	if server.Import.Log.Method == "" {
		server.Import.Log = firstFormatImportLog
	}
	return server
}
