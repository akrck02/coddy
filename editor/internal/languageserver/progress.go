package languageserver

import (
	"encoding/json"
	"maps"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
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

// note keeps what a report of the work says: its message, and how far it is.
func (running *work) note(value workNote) {
	if value.Message != "" {
		running.message = value.Message
	}
	if value.Percentage != nil {
		running.percent = *value.Percentage
	} else if percent, found := percentIn(value.Message); found {
		running.percent = percent
	}
}

// workNote is what a $/progress says of its work.
type workNote struct {
	Kind       string `json:"kind"`
	Title      string `json:"title"`
	Message    string `json:"message"`
	Percentage *int   `json:"percentage"`
}

// noteProgress follows the work a server reports by $/progress, by its token: begin, report and end.
func (client *Client) noteProgress(params json.RawMessage) {
	var progress struct {
		Token json.RawMessage `json:"token"`
		Value workNote        `json:"value"`
	}
	if json.Unmarshal(params, &progress) != nil {
		return
	}
	if client.report.noteWork(string(progress.Token), progress.Value) && client.Server.Ready.AfterWork {
		client.report.becomeReady()
	}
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
		client.report.becomeReady()
	}
	client.report.noteStatus(status.Message)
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
	client.report.noteImport(client.standIns.projectOf(strings.TrimSpace(folder)))
}

// noteLog keeps a message a server logged or showed: its first line, an error when its type is 1.
func (client *Client) noteLog(params json.RawMessage) {
	var logged struct {
		Type    int    `json:"type"`
		Message string `json:"message"`
	}
	if json.Unmarshal(params, &logged) != nil || strings.TrimSpace(logged.Message) == "" {
		return
	}
	first, _, _ := strings.Cut(strings.TrimSpace(logged.Message), "\n")
	client.report.noteLog(Message{At: time.Now(), Error: logged.Type == 1, Text: first})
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

// statusPercent is the percentage a status begins with ("45% Starting"); -1 when it has none.
func statusPercent(status string) int {
	if percent, found := percentIn(strings.Fields(status + " x")[0]); found {
		return percent
	}
	return -1
}

// later is the later of two times.
func later(first, second time.Time) time.Time {
	if second.After(first) {
		return second
	}
	return first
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

// report is what a server reads and says of itself: the workspace folders it reads, whether it
// has read them, the work it runs, its status, the projects it imports and its log. It knows nothing of the server: the client
// says what each notification means. Each change is told to onChange once the lock is let go,
// since whoever is told may well ask what changed.
type report struct {
	lock      sync.Mutex
	ready     chan struct{} // closed once the server has read the projects
	readyOnce sync.Once
	working   map[string]*work // the work the server reports running, by its token
	folders   map[string]bool  // the workspace folders it reads
	fromModel int              // how many of them are read from a kept model: done from the start
	started   time.Time
	// status is what the server last said it does, since statusSince
	status      string
	statusSince time.Time
	imported    map[string]time.Time // when each project began to be imported
	importing   string               // the folder name of the project imported last
	log         []Message
	readyAt     time.Time
	idleAt      time.Time // when the work it reported last ended
	askedAt     time.Time // when it was last asked something, or answered
	onChange    func()
	// version grows with each change, so a reader can tell when to redraw
	version atomic.Uint64
}

// Message is a line a server logged or showed.
type Message struct {
	At    time.Time
	Error bool
	Text  string
}

// logLength is how many of a server's messages are kept.
const logLength = 50

// start begins the report of a server starting now, fromModel of its projects read from a kept
// model. A report never started reads as a server that is not ready and says nothing.
func (report *report) start(onChange func(), fromModel int) {
	now := time.Now()
	report.ready, report.working, report.imported, report.folders = make(chan struct{}), map[string]*work{}, map[string]time.Time{}, map[string]bool{}
	report.started, report.statusSince, report.onChange, report.fromModel = now, now, onChange, fromModel
}

// update makes a change under the lock, then tells of it once the lock is let go.
func (report *report) update(change func()) {
	report.lock.Lock()
	change()
	report.lock.Unlock()
	report.changed()
}

// changed counts a change and tells whoever started the server.
func (report *report) changed() {
	report.version.Add(1)
	if report.onChange != nil {
		report.onChange()
	}
}

// Started is when the server was started.
func (report *report) Started() time.Time { return report.started }

// ProgressVersion grows each time Progress changes, so a reader can keep what it drew until it
// does. It is not the version of a document told, which the caller gives with each text.
func (report *report) ProgressVersion() uint64 { return report.version.Load() }

// becomeReady marks the server as having read the projects.
func (report *report) becomeReady() {
	report.readyOnce.Do(func() {
		report.lock.Lock()
		report.readyAt = time.Now()
		report.lock.Unlock()
		close(report.ready)
	})
	report.changed()
}

// isReady tells whether the server said it has read the projects, busy or not.
func (report *report) isReady() bool {
	select {
	case <-report.ready:
		return true
	default:
		return false
	}
}

// Ready tells whether the server has read the projects and is not busy, so it answers in full.
func (report *report) Ready() bool { return report.isReady() && !report.Busy() }

// Busy tells whether the server reports work still running.
func (report *report) Busy() bool {
	report.lock.Lock()
	defer report.lock.Unlock()
	return len(report.working) > 0
}

// begun tells whether the server has begun any work or import.
func (report *report) begun() bool {
	report.lock.Lock()
	defer report.lock.Unlock()
	return len(report.working) > 0 || len(report.imported) > 0
}

// noteWork keeps a begin, report or end of a piece of work; true when the last work running ended.
func (report *report) noteWork(token string, value workNote) (finished bool) {
	report.update(func() {
		switch value.Kind {
		case "begin":
			report.working[token] = &work{title: value.Title, message: value.Message, percent: -1, since: time.Now()}
			return
		case "end":
			delete(report.working, token)
			if len(report.working) == 0 {
				report.idleAt, finished = time.Now(), true
			}
			return
		}
		if running := report.working[token]; running != nil {
			running.note(value)
		}
	})
	return finished
}

// noteStatus keeps what the server says it does, when it says something new.
func (report *report) noteStatus(message string) {
	report.update(func() {
		if message != "" && message != report.status {
			report.status, report.statusSince = message, time.Now()
		}
	})
}

// noteImport keeps that the server began to import a project.
func (report *report) noteImport(project string) {
	report.update(func() {
		report.imported[project] = time.Now()
		report.importing = filepath.Base(project)
	})
}

// noteLog keeps a message, dropping the oldest beyond logLength.
func (report *report) noteLog(message Message) {
	report.update(func() {
		report.log = append(report.log, message)
		if len(report.log) > logLength {
			report.log = report.log[len(report.log)-logLength:]
		}
	})
}

// noteAsked notes that the server was asked something, or answered.
func (report *report) noteAsked() {
	report.lock.Lock()
	report.askedAt = time.Now()
	report.lock.Unlock()
}

// QuietSince is when the server was last asked, answered or ended its work; at least its start.
func (report *report) QuietSince() time.Time {
	report.lock.Lock()
	defer report.lock.Unlock()
	return later(report.started, later(report.readyAt, later(report.idleAt, report.askedAt)))
}

// Settled tells whether a server has been ready and idle for importSettle, with no import begun
// meanwhile: kotlin-lsp is ready as it starts and imports before it reports any work.
func (report *report) Settled(now time.Time) bool {
	report.lock.Lock()
	defer report.lock.Unlock()
	if !report.isReady() || len(report.working) > 0 {
		return false
	}
	quiet := later(report.readyAt, report.idleAt)
	for _, began := range report.imported {
		quiet = later(quiet, began)
	}
	return now.Sub(quiet) >= importSettle
}

// noteFolder adds or removes a workspace folder; false when it was so already.
func (report *report) noteFolder(folder string, add bool) bool {
	report.lock.Lock()
	if report.folders[folder] == add {
		report.lock.Unlock()
		return false
	}
	if add {
		report.folders[folder] = true
	} else {
		delete(report.folders, folder)
	}
	report.lock.Unlock()
	report.changed()
	return true
}

// Folders are the workspace folders the server reads, sorted.
func (report *report) Folders() []string {
	report.lock.Lock()
	defer report.lock.Unlock()
	return slices.Sorted(maps.Keys(report.folders))
}

// ReadsExactly tells whether the server reads these workspace folders and no other.
func (report *report) ReadsExactly(folders []string) bool {
	report.lock.Lock()
	defer report.lock.Unlock()
	if len(report.folders) != len(folders) {
		return false
	}
	for _, folder := range folders {
		if !report.folders[folder] {
			return false
		}
	}
	return true
}

// HasFolder tells whether a server already reads a workspace folder.
func (report *report) HasFolder(folder string) bool {
	report.lock.Lock()
	defer report.lock.Unlock()
	return report.folders[folder]
}

// Progress is what the server is doing now.
func (report *report) Progress() Progress {
	report.lock.Lock()
	defer report.lock.Unlock()
	folders := slices.Sorted(maps.Keys(report.folders))
	progress := Progress{Phase: "ready", Percent: -1, Started: report.started, Since: report.started,
		Log: append([]Message(nil), report.log...)}
	// a project read from its model is not imported: it counts as done from the start
	progress.Done, progress.Total = min(len(report.imported)+report.fromModel, len(folders)), len(folders)
	progress.Projects = report.projectStates(folders, time.Now())
	if latest := report.latestWork(); latest != nil {
		progress.Phase, progress.Detail = phaseOf(latest.title), latest.message
		progress.Percent, progress.Since = latest.percent, latest.since
		if progress.Phase == "importing" && report.importing != "" {
			progress.Detail = report.importing
		}
		return progress
	}
	if !report.isReady() {
		progress.Phase, progress.Detail, progress.Since = "starting", report.status, report.statusSince
		progress.Percent = statusPercent(report.status)
	}
	return progress
}

// projectStates says how far the server is with each folder: one by one for a server that names
// the project it imports, all together otherwise.
func (report *report) projectStates(folders []string, now time.Time) []ProjectProgress {
	busy, ready := len(report.working) > 0, report.isReady()
	done := now
	if ready && !busy {
		done = later(report.readyAt, report.idleAt)
	}
	var states []ProjectProgress
	for _, folder := range folders {
		state := ProjectProgress{Path: folder, State: "reading", Took: done.Sub(report.started)}
		if ready && !busy {
			state.State = "read"
		}
		if began, imported := report.imported[folder]; imported {
			state.State, state.Took = "imported", report.nextImport(began, done).Sub(began)
			if busy && filepath.Base(folder) == report.importing && report.nextImport(began, done) == done {
				state.State = "importing"
			}
		} else if len(report.imported) > 0 && busy {
			state.State, state.Took = "waiting", 0
		}
		states = append(states, state) // in the folders' order, sorted
	}
	return states
}

// nextImport is when the import begun after one began, or done when it was the last.
func (report *report) nextImport(began, done time.Time) time.Time {
	next := done
	for _, other := range report.imported {
		if other.After(began) && other.Before(next) {
			next = other
		}
	}
	return next
}

// latestWork is the running work begun last; nil for none.
func (report *report) latestWork() *work {
	var latest *work
	for _, running := range report.working {
		if latest == nil || running.since.After(latest.since) {
			latest = running
		}
	}
	return latest
}
