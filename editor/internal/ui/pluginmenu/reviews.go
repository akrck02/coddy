package pluginmenu

import (
	"context"

	"github.com/akrck02/coddy/editor/internal/plugins"
	"github.com/akrck02/coddy/editor/internal/project"
	"github.com/akrck02/coddy/editor/internal/ui/dialogs"
	"github.com/akrck02/coddy/editor/internal/versioncontrol"
	"github.com/akrck02/coddy/sdk"
	ui "github.com/akrck02/go-ui"
)

// reviewWork is the key of the pull requests' jobs in work: a new one replaces the one running.
const reviewWork = "pull request"

// reviewTitle is the menu's item that lists the pull requests of a review source.
const reviewTitle = "Review a pull request…"

// TODO(akrck02): with two review sources on, the menu shows two items of the same words; they could
// name their source, once someone has two.

// reviewing lists the open pull requests of a project, to choose one to review.
type reviewing struct {
	list    dialogs.Choice // each pull request in words, made when they are listed
	plugin  *plugins.Plugin
	project string // the project's path
	reviews []sdk.Review
}

// buildReviewItems are the menu's items of the review sources ready.
func (menu *Menu) buildReviewItems(context *ui.Context) {
	for _, plugin := range menu.installed {
		if plugin.Ready() && plugin.Contributes.ReviewSource != nil && context.MenuItem("git-pull-request", reviewTitle, "") {
			menu.ListReviews(plugin)
		}
	}
}

// reviewedProject is the project a pull request is chosen for: the one shown, or the first; nil
// with none open.
func (menu *Menu) reviewedProject() *project.Project {
	if shown := menu.window.ShownProject(); shown != nil {
		return shown
	}
	if projects := menu.models.Workspace.Projects; len(projects) > 0 {
		return projects[0]
	}
	return nil
}

// ListReviews asks a review source for the open pull requests of the project reviewed, off the
// frame, and lists them to choose one.
func (menu *Menu) ListReviews(plugin *plugins.Plugin) {
	reviewed := menu.reviewedProject()
	if reviewed == nil {
		menu.models.Toast.Say("Open a project to review its pull requests")
		return
	}
	path := reviewed.Path
	menu.models.Work.Run(reviewWork, func(stop context.Context) func() {
		reviews, err := plugins.Ask(stop, plugin, sdk.ReviewListMethod, sdk.FolderParams{Folder: path})
		return func() { menu.showReviews(plugin, path, reviews, err) }
	})
}

// Listed are the pull requests listed last and the path of their project.
func (menu *Menu) Listed() (project string, reviews []sdk.Review) {
	return menu.reviewing.project, menu.reviewing.reviews
}

// showReviews lists the pull requests to choose from, or tells why there are none.
func (menu *Menu) showReviews(plugin *plugins.Plugin, path string, reviews []sdk.Review, err error) {
	plugin.KeepOutcome(err)
	if err != nil {
		menu.models.Toast.Say(err.Error())
		return
	}
	if len(reviews) == 0 {
		menu.models.Toast.Say("No pull request is open")
		return
	}
	menu.reviewing = reviewing{plugin: plugin, project: path, reviews: reviews,
		list: dialogs.Choice{Open: true, Title: "Review a pull request", Icon: "git-pull-request", Rows: reviewLabels(reviews)}}
}

// reviewLabels are the pull requests as the list writes them: "#12  Title · author (base)".
func reviewLabels(reviews []sdk.Review) []string {
	labels := make([]string, len(reviews))
	for index, each := range reviews {
		labels[index] = "#" + each.ID + "  " + each.Title + " · " + each.Author + " (" + each.BaseRef + ")"
	}
	return labels
}

// DialogOpen tells whether the pull requests are listed to choose one.
func (menu *Menu) DialogOpen() bool { return menu.reviewing.list.Open }

// BuildDialog lists the pull requests; choosing one reviews it.
func (menu *Menu) BuildDialog(context *ui.Context) {
	if chosen, found := menu.reviewing.list.Build(context); found {
		menu.ChooseReview(menu.reviewing.plugin, menu.reviewing.project, menu.reviewing.reviews[chosen])
	}
}

// ChooseReview fetches a pull request of the project at path off the frame, with its comments,
// and has the window review it. Only a project whose version control is a
// versioncontrol.Fetcher can.
func (menu *Menu) ChooseReview(plugin *plugins.Plugin, path string, chosen sdk.Review) {
	var fetcher versioncontrol.Fetcher
	canFetch := false
	workspace := menu.models.Workspace
	if index := workspace.ProjectIndex(path); index >= 0 {
		fetcher, canFetch = workspace.Projects[index].Control.(versioncontrol.Fetcher)
	}
	if !canFetch {
		menu.models.Toast.Say("This project's version control cannot fetch a pull request")
		return
	}
	menu.models.Work.Run(reviewWork, func(stop context.Context) func() {
		head, base, err := fetcher.Fetch(stop, path, chosen.HeadRef, chosen.BaseRef)
		if err != nil {
			return func() { menu.models.Toast.Say(err.Error()) }
		}
		comments, err := plugins.Ask(stop, plugin, sdk.ReviewCommentsMethod, sdk.ReviewParams{Folder: path, ID: chosen.ID})
		return func() {
			plugin.KeepOutcome(err)
			if err != nil {
				menu.models.Toast.Say(err.Error()) // the changes still show, without their comments
			}
			menu.models.Workspace.SetReview(path, head, base, commentWords(comments))
			menu.window.ShowReview(path)
		}
	})
}

// commentWords are the comments as the viewer shows them: by file, by line, each "author: text",
// those on one line joined.
func commentWords(comments []sdk.ReviewComment) map[string]map[int]string {
	words := map[string]map[int]string{}
	for _, comment := range comments {
		if comment.Line <= 0 {
			continue // on the file, or on a line the pull request no longer has: not shown yet
		}
		lines := words[comment.File]
		if lines == nil {
			lines = map[int]string{}
			words[comment.File] = lines
		}
		said := comment.Author + ": " + comment.Text
		if earlier, found := lines[comment.Line]; found {
			said = earlier + "  ·  " + said
		}
		lines[comment.Line] = said
	}
	return words
}
