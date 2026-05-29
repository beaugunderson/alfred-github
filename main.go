package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"

	"github.com/beaugunderson/alfred-github/internal/cache"
	"github.com/beaugunderson/alfred-github/internal/frecency"
	"github.com/beaugunderson/alfred-github/internal/refresh"
	"github.com/beaugunderson/alfred-github/internal/search"
)

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		search.Run("")
		return
	}

	switch args[0] {
	case "refresh":
		if err := refresh.Run(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	case "record":
		repo := strings.TrimSpace(strings.Join(args[1:], " "))
		if repo == "" {
			repo = os.Getenv("gh_repo")
		}
		if err := frecency.Record(repo); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	case "search":
		query := strings.Join(args[1:], " ")
		search.Run(query)
		maybeRefreshAsync()
		return
	}

	// Default: treat all args as the query (Alfred passes "{query}" verbatim).
	search.Run(strings.Join(args, " "))
	maybeRefreshAsync()
}

func maybeRefreshAsync() {
	c, err := cache.Load()
	if err != nil {
		return
	}
	if c != nil && !c.Stale() {
		return
	}

	exe, err := os.Executable()
	if err != nil {
		return
	}
	cmd := exec.Command(exe, "refresh")
	cmd.Stdin = nil
	cmd.Stdout = nil
	cmd.Stderr = nil
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	_ = cmd.Start()
	if cmd.Process != nil {
		_ = cmd.Process.Release()
	}
}

