package languageserver

import (
	"path/filepath"
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

// report is what a server says of itself: whether it has read the projects, the work it runs,
// its status, the projects it imports and its log. It knows nothing of the server: the client
// says what each notification means. Each change is told to onChange once the lock is let go,
// since whoever is told may well ask what changed.
type report struct {
	lock      sync.Mutex
	ready     chan struct{} // closed once the server has read the projects
	readyOnce sync.Once
	working   map[string]*work // the work the server reports running, by its token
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
	// released counts the build tool's daemons stopped last, at releasedAt
	released   int
	releasedAt time.Time
	modelsAt   time.Time // when the models were last kept
	modelsErr  string    // why they could not be, "" when they were
	onChange   func()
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

// start begins the report of a server starting now. A report never started reads as a server
// that is not ready and says nothing.
func (report *report) start(onChange func()) {
	now := time.Now()
	report.ready, report.working, report.imported = make(chan struct{}), map[string]*work{}, map[string]time.Time{}
	report.started, report.statusSince, report.onChange = now, now, onChange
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

// Version grows each time Progress changes, so a reader can keep what it drew until it does.
func (report *report) Version() uint64 { return report.version.Load() }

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

// settled tells whether a server has been ready and idle for importSettle, with no import begun
// meanwhile: kotlin-lsp is ready as it starts and imports before it reports any work.
func (report *report) settled(now time.Time) bool {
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

// noteReleased keeps how many daemons were stopped after an import.
func (report *report) noteReleased(stopped int) {
	report.update(func() { report.released, report.releasedAt = stopped, time.Now() })
}

// Released are how many daemons the reader stopped after the last import, and when.
func (report *report) Released() (int, time.Time) {
	report.lock.Lock()
	defer report.lock.Unlock()
	return report.released, report.releasedAt
}

// noteModels keeps when the models were kept, and why not when err says they were not.
func (report *report) noteModels(err error) {
	report.update(func() {
		report.modelsAt, report.modelsErr = time.Now(), ""
		if err != nil {
			report.modelsErr = err.Error()
		}
	})
}

// modelsKept are when the models were kept last, and why not ("" when they were).
func (report *report) modelsKept() (time.Time, string) {
	report.lock.Lock()
	defer report.lock.Unlock()
	return report.modelsAt, report.modelsErr
}

// progressOf is what the server is doing now, reading folders, fromModel of them read from a model.
func (report *report) progressOf(folders []string, fromModel int) Progress {
	report.lock.Lock()
	defer report.lock.Unlock()
	progress := Progress{Phase: "ready", Percent: -1, Started: report.started, Since: report.started,
		Log: append([]Message(nil), report.log...)}
	// a project read from its model is not imported: it counts as done from the start
	progress.Done, progress.Total = min(len(report.imported)+fromModel, len(folders)), len(folders)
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
		states = append(states, state)
	}
	sort.Slice(states, func(first, second int) bool { return states[first].Path < states[second].Path })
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
