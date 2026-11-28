package builds

import (
	"slices"
	"testing"
)

func TestProjectsAreLinkedByWhatTheyPublish(test *testing.T) {
	links := Links([]Build{
		{Publishes: []string{"org.lighthouse:lamp"}},
		{Publishes: []string{"org.harbour:quay"}, Depends: []string{"org.lighthouse:lamp", "org.other:rope"}},
		{Depends: []string{"org.harbour:quay", "org.lighthouse:lamp"}},
	})
	if len(links[0]) != 0 || !slices.Equal(links[1], []int{0}) || !slices.Equal(links[2], []int{0, 1}) {
		test.Errorf("the links are %v", links)
	}
}
