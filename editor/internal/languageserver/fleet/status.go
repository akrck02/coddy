package fleet

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/akrck02/coddy/editor/internal/languageserver"
)

// StatusOf says what one server is doing: "jdtls · indexing 45 % · 0:40", or "gopls ready".
func StatusOf(name string, progress languageserver.Progress, now time.Time) string {
	if progress.Phase == "ready" {
		return name + " ready"
	}
	doing := progress.Phase
	if detail := progress.Detail; detail != "" && !strings.HasSuffix(strings.TrimSpace(detail), "%") {
		doing += " " + detail
	}
	if progress.Phase == "importing" && progress.Total > 1 {
		doing += fmt.Sprintf(" (%d of %d)", progress.Done, progress.Total)
	}
	if progress.Percent >= 0 {
		doing += " " + strconv.Itoa(progress.Percent) + " %"
	}
	return name + " · " + doing + " · " + Clock(now.Sub(progress.Started))
}

// Clock writes a time as minutes and seconds: 3:07.
func Clock(length time.Duration) string {
	seconds := int(length.Seconds())
	return fmt.Sprintf("%d:%02d", seconds/60, seconds%60)
}
