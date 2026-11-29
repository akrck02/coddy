package languageserver

import (
	"encoding/json"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Progress is what a server says it is doing, to show the person.
type Progress struct {
	Phase    string    // "starting", "importing", "indexing", or the server's own word; "ready" when done
	Detail   string    // what it works on, as it says: a project, a file
	Percent  int       // how far, from 0 to 100; -1 when it does not say
	Done     int       // projects imported, of Total; 0 of 0 when it does not say
	Total    int       //
	Since    time.Time // when the phase began
	Started  time.Time // when the server was started
	Log      []Message // its last messages, oldest first
	Projects []ProjectProgress
}

// ProjectProgress is how far a server is with one project, and how long it took so far.
type ProjectProgress struct {
	Path  string
	State string // "waiting", "importing", "imported", "reading" or "read"
	Took  time.Duration
}

// work is one piece of work a server reports by $/progress.
type work struct {
	title, message string
	percent        int
	since          time.Time
}

// progressNote is the $/progress a server sends: a begin, a report or an end of a piece of work.
type progressNote struct {
	Token json.RawMessage `json:"token"`
	Value workNote        `json:"value"`
}

// workNote is what a $/progress says of its work.
type workNote struct {
	Kind       string `json:"kind"`
	Title      string `json:"title"`
	Message    string `json:"message"`
	Percentage *int   `json:"percentage"`
}

// noteProgress follows the work a server reports by $/progress: begin, report and end.
func (client *Client) noteProgress(params json.RawMessage) {
	var progress progressNote
	if json.Unmarshal(params, &progress) != nil {
		return
	}
	finished := false
	client.update(func() { finished = client.noteWork(string(progress.Token), progress.Value) })
	if finished && client.Server.Ready.AfterWork {
		client.becomeReady()
	}
}

// noteWork keeps a begin, report or end of a piece of work, the lock held; true when the last
// work running ended.
func (client *Client) noteWork(token string, value workNote) (finished bool) {
	switch value.Kind {
	case "begin":
		client.working[token] = &work{title: value.Title, message: value.Message, percent: -1, since: time.Now()}
	case "end":
		delete(client.working, token)
		if len(client.working) == 0 {
			client.idleAt = time.Now()
			return true
		}
		return false
	}
	running := client.working[token]
	if running == nil {
		return false
	}
	if value.Message != "" {
		running.message = value.Message
	}
	if value.Percentage != nil {
		running.percent = *value.Percentage
	} else if percent, found := percentIn(value.Message); found {
		running.percent = percent
	}
	return false
}

// percentIn reads a percentage a server gives as words: "45%", "45 % done".
func percentIn(words string) (int, bool) {
	number, rest, found := strings.Cut(strings.TrimSpace(words), "%")
	if !found || strings.TrimSpace(rest) != "" && !strings.HasPrefix(rest, " ") {
		return 0, false
	}
	percent, err := strconv.Atoi(strings.TrimSpace(number))
	return percent, err == nil && percent >= 0 && percent <= 100
}

// noteStatus keeps what a server says of itself by its StatusMethod, such as "45% Starting".
func (client *Client) noteStatus(params json.RawMessage) {
	var status struct {
		Type    string `json:"type"`
		Message string `json:"message"`
	}
	if json.Unmarshal(params, &status) != nil {
		return
	}
	if status.Type == client.Server.Ready.Status && status.Type != "" {
		client.becomeReady()
	}
	client.update(func() {
		if status.Message != "" && status.Message != client.status {
			client.status, client.statusSince = status.Message, time.Now()
		}
	})
}

// noteImport keeps the project a server says it imports, by its Import.Log, and logs the message.
func (client *Client) noteImport(params json.RawMessage) {
	var logged struct {
		Message string `json:"message"`
	}
	if json.Unmarshal(params, &logged) != nil {
		return
	}
	client.noteLog(params)
	prefix := client.Server.Import.Log.Prefix
	_, folder, found := strings.Cut(logged.Message, prefix)
	if !found || prefix == "" {
		return
	}
	client.update(func() {
		project := client.projectOf(strings.TrimSpace(folder))
		client.imported[project] = time.Now()
		client.importing = filepath.Base(project)
	})
}

// update changes what the server says of itself under the lock, then tells of the change once
// the lock is let go: whoever is told may well ask what changed.
func (client *Client) update(change func()) {
	client.lock.Lock()
	change()
	client.lock.Unlock()
	client.changed()
}

// changed counts a change to what the server says of itself, and tells whoever started it.
func (client *Client) changed() {
	client.version.Add(1)
	if client.onChange != nil {
		client.onChange()
	}
}

// Version grows each time Progress changes, so a reader can keep what it drew until it does.
func (client *Client) Version() uint64 { return client.version.Load() }

// Progress is what the server is doing now.
func (client *Client) Progress() Progress {
	client.lock.Lock()
	defer client.lock.Unlock()
	progress := Progress{Phase: "ready", Percent: -1, Started: client.started, Since: client.started,
		Log: append([]Message(nil), client.log...)}
	// a project read from its model is not imported: it counts as done from the start
	progress.Done, progress.Total = min(len(client.imported)+len(client.standIns), len(client.folders)), len(client.folders)
	progress.Projects = client.projectStates(time.Now())
	if latest := client.latestWork(); latest != nil {
		progress.Phase, progress.Detail = phaseOf(latest.title), latest.message
		progress.Percent, progress.Since = latest.percent, latest.since
		if progress.Phase == "importing" && client.importing != "" {
			progress.Detail = client.importing
		}
		return progress
	}
	if !client.isReady() {
		progress.Phase, progress.Detail, progress.Since = "starting", client.status, client.statusSince
		if percent, found := percentIn(strings.Fields(client.status + " x")[0]); found {
			progress.Percent = percent
		}
	}
	return progress
}

// projectStates says how far the server is with each folder: one by one for a server that names
// the project it imports, all together otherwise.
func (client *Client) projectStates(now time.Time) []ProjectProgress {
	busy, ready := len(client.working) > 0, client.isReady()
	done := now
	if ready && !busy {
		done = later(client.readyAt, client.idleAt)
	}
	var states []ProjectProgress
	for folder := range client.folders {
		state := ProjectProgress{Path: folder, State: "reading", Took: done.Sub(client.started)}
		if ready && !busy {
			state.State = "read"
		}
		if began, imported := client.imported[folder]; imported {
			state.State, state.Took = "imported", client.nextImport(began, done).Sub(began)
			if busy && filepath.Base(folder) == client.importing && client.nextImport(began, done) == done {
				state.State = "importing"
			}
		} else if len(client.imported) > 0 && busy {
			state.State, state.Took = "waiting", 0
		}
		states = append(states, state)
	}
	sort.Slice(states, func(first, second int) bool { return states[first].Path < states[second].Path })
	return states
}

// nextImport is when the import begun after one began, or done when it was the last.
func (client *Client) nextImport(began, done time.Time) time.Time {
	next := done
	for _, other := range client.imported {
		if other.After(began) && other.Before(next) {
			next = other
		}
	}
	return next
}

// later is the later of two times.
func later(first, second time.Time) time.Time {
	if second.After(first) {
		return second
	}
	return first
}

// latestWork is the running work begun last; nil for none.
func (client *Client) latestWork() *work {
	var latest *work
	for _, running := range client.working {
		if latest == nil || running.since.After(latest.since) {
			latest = running
		}
	}
	return latest
}

// phaseOf names a piece of work by its title: importing, indexing, or the title itself.
func phaseOf(title string) string {
	lower := strings.ToLower(title)
	switch {
	case strings.Contains(lower, "import"):
		return "importing"
	case strings.Contains(lower, "index"):
		return "indexing"
	case lower == "":
		return "working"
	}
	return lower
}
