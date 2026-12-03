package main

import "github.com/akrck02/go-renderer/failure"

// The codes of the plugin's errors. Their words reach the plugin's card in Coddy, so each says
// what to do.
var (
	// NoToken is no token in the settings nor in the environment.
	NoToken = failure.Define("azure-devops.no-token",
		"no token to read Azure DevOps with: set the token in the plugin's settings, or AZURE_DEVOPS_EXT_PAT")
	// Unauthorized is a token that is wrong, expired, or may not read code.
	Unauthorized = failure.Define("azure-devops.unauthorized",
		"Azure DevOps refused the token: set one that may read code (Code: Read) in the plugin's settings, or AZURE_DEVOPS_EXT_PAT")
	// NotAzure is a remote origin in none of the forms the plugin reads.
	NotAzure = failure.Define("azure-devops.not-azure",
		"the remote origin is not a repository of Azure DevOps; for a server of your own, set its organization URL in the plugin's settings")
	// RequestFailed is any other failure: no answer, not the JSON asked for, a status not 200.
	RequestFailed = failure.Define("azure-devops.request-failed", "Azure DevOps could not be read")
)
