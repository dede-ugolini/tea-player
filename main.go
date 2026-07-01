package main

import (
	"flag"
	"os"

	"tea-player/ui"

	tea "charm.land/bubbletea/v2"
)

const Version = 0.1

func parseCommandLine() {
	version := flag.Bool("version", false, "print the version")
	flag.Parse()
	if *version {
		println(Version)
		os.Exit(0)
	}
}

func main() {
	parseCommandLine()
	m, err := ui.NewModel()
	if err != nil {
		os.Exit(1)
	}
	if _, err := tea.NewProgram(m).Run(); err != nil {
		os.Exit(1)
	}
}
