package xutil

import (
	"os/exec"
	"strings"
)

func RunCommand(name string, args ...string) (stdout string, stderr string, err error) {
	cmd := exec.Command(name, args...)
	outBuf, errBuf := new(strings.Builder), new(strings.Builder)
	cmd.Stdout = outBuf
	cmd.Stderr = errBuf
	err = cmd.Start()
	if err != nil {
		return
	}
	err = cmd.Wait()
	return outBuf.String(), errBuf.String(), err
}
