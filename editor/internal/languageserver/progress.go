package languageserver

import (
	"encoding/json"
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
	client.report.noteImport(client.models.projectOf(strings.TrimSpace(folder)))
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

// Progress is what the server is doing now.
func (client *Client) Progress() Progress {
	return client.report.progressOf(client.Folders(), len(client.models.standIns))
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
