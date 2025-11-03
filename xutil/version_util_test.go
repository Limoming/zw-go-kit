package xutil

import (
	"fmt"
	"golang.org/x/mod/semver"
	"testing"
)

func TestVersion(t *testing.T) {
	v1 := "v1.2.3"
	v2 := "v1.3.3"
	v := semver.Compare(v1, v2)
	fmt.Println("Version", v)
}
