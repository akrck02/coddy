package window

// ReadOnly tells whether editing is off for every file.
func (application *Window) ReadOnly() bool { return application.settings.ReadOnly }

// setReadOnly turns editing off for every file, or on again; unsaved edits stay.
func (application *Window) setReadOnly(on bool) {
	application.settings.ReadOnly = on
	application.toast.Say("Editing on: type in a file opened whole")
	if on {
		application.toast.Say("Read-only: files are only read")
	}
}

// DocumentMegabytes is how much memory the files read may keep, to start with it the next time.
func (application *Window) DocumentMegabytes() int { return application.workspace.DocumentMegabytes() }

// ChooseDocumentMegabytes changes how much memory the files read may keep; a smaller budget
// forgets the files opened longest ago at once.
func (application *Window) ChooseDocumentMegabytes(megabytes int) {
	application.workspace.SetDocumentMegabytes(megabytes)
}

// DocumentUse is how many files read are kept, and about how many bytes they take.
func (application *Window) DocumentUse() (documents, bytes int) {
	return application.workspace.DocumentUse()
}

// Synchronous tells whether work runs at once, for a capture or a test.
func (application *Window) Synchronous() bool { return application.settings.Synchronous }
