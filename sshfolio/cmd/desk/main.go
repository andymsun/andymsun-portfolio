// Command desk exports the terminal drawing for the browser's terminal view.
package main

import (
	"image/png"
	"log"
	"os"

	"sshfolio/home"
)

func main() {
	if err := png.Encode(os.Stdout, home.DeskImage()); err != nil {
		log.Fatal(err)
	}
}
