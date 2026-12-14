package main

import (
	"os"
	"runtime"

	"github.com/0froq/oo/internal/handler"
)

func main() {
	os.Exit(Run(os.Args[1:], liveStreams()))
}

func liveStreams() Streams {
	wd, err := os.Getwd()
	if err != nil {
		wd = "."
	}
	tty := false
	if fi, err := os.Stdin.Stat(); err == nil && fi.Mode()&os.ModeCharDevice != 0 {
		tty = true
	}
	return Streams{
		Stdin:  os.Stdin,
		Stdout: os.Stdout,
		Stderr: os.Stderr,
		Getenv: os.Getenv,
		Cwd:    wd,
		GOOS:   runtime.GOOS,
		IsTTY:  tty,
		Run:    handler.ExecRunner,
	}
}
