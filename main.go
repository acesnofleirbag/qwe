// Copyright (c) The Quickware Editor, 2026

package main

import (
	"fmt"
	"os"
	"qwe/internal"

	"github.com/gdamore/tcell/v2"
)

func usage() {
	fmt.Print(`The Quickware Editor: 

    -h, --help: This help message
    -v, --version: Print the quickware editor version
`)
}

func evalArgs(args []string) {
	for i := 1; i < len(args); i++ {
		switch args[i] {
		case "-h", "--help":
			usage()
			os.Exit(0)
		case "-v", "--version":
			fmt.Println("The Quickware Editor 1.0.0")
			os.Exit(0)
		default:
			internal.EDITOR.OpenPath(args[i])
		}
	}
}

func main() {
	evalArgs(os.Args)

	tui := internal.NewScreen()

	S := tui.GetScreen()
	defer S.Fini()

	events := make(chan tcell.Event)

	go func() {
		for {
			events <- S.PollEvent()
		}
	}()

	for !internal.EDITOR.Finished() {
		event := <-events

		switch event := event.(type) {
		case *tcell.EventResize:
			S.Sync()
		default:
			internal.EDITOR.Compute(event)
		}

		tui.Rehydrate()
	}
}
