package datafolder

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// readingFile holds, in a server's data folder, how many seconds it last took to read the projects,
// so the reader can say next time how long is left.
const readingFile = "reading-took"

// LastReading is how long a server took to read the projects the time before; 0 when unknown.
func LastReading(dataFolder string) time.Duration {
	content, err := os.ReadFile(filepath.Join(dataFolder, readingFile))
	if err != nil {
		return 0
	}
	seconds, err := strconv.Atoi(strings.TrimSpace(string(content)))
	if err != nil || seconds <= 0 {
		return 0
	}
	return time.Duration(seconds) * time.Second
}

// RememberReading keeps how long a server took to read the projects, a second at least, for next
// time; it is only a guess, so it fails quietly.
func RememberReading(dataFolder string, took time.Duration) {
	_ = os.WriteFile(filepath.Join(dataFolder, readingFile), []byte(strconv.Itoa(max(int(took.Seconds()), 1))), 0o644)
}
