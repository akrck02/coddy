package fleet

import (
	"fmt"
	"strconv"

	"github.com/akrck02/coddy/editor/internal/languageserver"
)

// roomFor says why a server lacks the free disk space it asks for; "" when it has it.
func (fleet *Fleet) roomFor(server languageserver.Server, data string) string {
	if server.Index.NeedsFree == 0 || data == "" {
		return ""
	}
	free, err := fleet.FreeSpace(data)
	if err != nil || free >= server.Index.NeedsFree {
		return "" // a disk it cannot measure is not kept from it
	}
	return fmt.Sprintf("it needs %s free on the disk of %s, which has %s (its index takes %s): "+
		"free some, or keep its index on another disk with -server-data", bytesOf(int64(server.Index.NeedsFree)), data,
		bytesOf(int64(free)), bytesOf(languageserver.IndexesSize(data, server)))
}

// bytesOf writes a size as a person reads it: "4.1 GB", "300 MB".
func bytesOf(size int64) string {
	switch {
	case size >= 1<<30:
		return strconv.FormatFloat(float64(size)/(1<<30), 'f', 1, 64) + " GB"
	case size >= 1<<20:
		return strconv.Itoa(int(size>>20)) + " MB"
	default:
		return strconv.Itoa(int(size>>10)) + " KB"
	}
}
