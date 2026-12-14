package main

import (
	"fmt"
	"os"

	. "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

func main() {
	heading := H1(Text("Hat Shop"))

	// A Node is a fmt.Stringer, so printing it is the quickest way to see
	// what it renders to.
	fmt.Println("Stringer:", heading)

	// Render is the real interface: a Node writes itself to an io.Writer.
	fmt.Print("Render:   ")
	if err := heading.Render(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "render:", err)
		os.Exit(1)
	}
	fmt.Println()
}
