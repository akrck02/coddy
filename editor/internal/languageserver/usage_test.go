package languageserver

import (
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestTheMemoryOfAProcessCountsThoseItStarted(test *testing.T) {
	command := exec.Command("/bin/bash", "-c", "/bin/sleep 30 & wait")
	if err := command.Start(); err != nil {
		test.Fatal(err)
	}
	defer func() { _ = command.Process.Kill() }()
	time.Sleep(200 * time.Millisecond)
	own, _ := exec.Command("ps", "-o", "rss=", "-p", strconv.Itoa(command.Process.Pid)).Output()
	kilobytes, _ := strconv.ParseInt(strings.TrimSpace(string(own)), 10, 64)
	if memory := MemoryOf(command.Process.Pid); memory <= kilobytes<<10 {
		test.Errorf("the process and its child take %d bytes, no more than the process alone (%d KB)", memory, kilobytes)
	}
}
