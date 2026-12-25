//go:build !windows

package main

import (
	"errors"
	"io"
	"os/exec"
)

func configureTerminalProcess(_ *exec.Cmd) {}

func startNativeTerminal(_ string, _, _ int) (io.WriteCloser, io.ReadCloser, io.ReadCloser, func(int, int) error, func(), func() error, error) {
	return nil, nil, nil, nil, nil, nil, errors.New("native ConPTY only on Windows")
}
