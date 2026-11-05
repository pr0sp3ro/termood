package main

import (
	"fmt"
	"os"

	"github.com/pr0sp3ro/termood/internal/ui"
)

func main() {
	var err error
	err = ui.Run()

	if err != nil {
		fmt.Fprintln(os.Stderr, "Termood:", err)
		os.Exit(1)
	}
}
