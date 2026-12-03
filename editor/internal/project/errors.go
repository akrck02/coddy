package project

import "github.com/akrck02/go-renderer/failure"

// The codes of the errors this package returns. Check them with errors.Is or failure.Is.
var (
	// BaseNotFound is a base asked for that the repository lacks; the default branch is used.
	BaseNotFound = failure.Define("project.base-not-found", "the base asked for is not in the repository; the default branch is used")
	// NoVersionControl is a project opened with no version control.
	NoVersionControl = failure.Define("project.no-version-control", "the project has no version control to read it through")
	// NoBase is a repository with none of the usual base branches.
	NoBase = failure.Define("project.no-base", "no base branch found (main, master, develop)")
)
