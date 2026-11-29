package plugins

// ReviewSourceContribution is a review source a plugin gives ("GitHub"). Coddy asks it with Ask,
// for sdk.ReviewListMethod and sdk.ReviewCommentsMethod.
type ReviewSourceContribution struct {
	Name string `json:"name"`
}
