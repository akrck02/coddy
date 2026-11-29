package languageserver

import (
	"os/exec"
	"strconv"
	"strings"
)

// Process is the server's process number; 0 when it has none.
func (client *Client) Process() int {
	if client.command == nil || client.command.Process == nil {
		return 0
	}
	return client.command.Process.Pid
}

// DataFolder is the folder the server keeps its index in; "" when it has none.
func (client *Client) DataFolder() string { return client.data }

// MemoryOf is how many bytes a process and its descendants hold in memory; 0 when unknown. jdtls's
// JVM and Gradle daemons are descendants of the process started.
func MemoryOf(process int) int64 {
	output, err := exec.Command("ps", "-A", "-o", "pid=,ppid=,rss=").Output()
	if err != nil || process == 0 {
		return 0
	}
	children, memory := map[int][]int{}, map[int]int64{}
	for _, line := range strings.Split(string(output), "\n") {
		fields := strings.Fields(line)
		if len(fields) != 3 {
			continue
		}
		pid, _ := strconv.Atoi(fields[0])
		parent, _ := strconv.Atoi(fields[1])
		kilobytes, _ := strconv.ParseInt(fields[2], 10, 64)
		children[parent] = append(children[parent], pid)
		memory[pid] = kilobytes << 10
	}
	var total int64
	for queue := []int{process}; len(queue) > 0; queue = queue[1:] {
		total += memory[queue[0]]
		queue = append(queue, children[queue[0]]...)
	}
	return total
}
