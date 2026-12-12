// Command desk exports the terminal drawing for the browser's terminal view.
package main

import (
	"flag"
	"image/png"
	"log"
	"os"

	"sshfolio/home"
)

func main() {
	objects := flag.Bool("objects", false, "export the project and page art")
	flag.Parse()
	draw := home.DeskImage
	if *objects {
		draw = home.ObjectsImage
	}
	if err := png.Encode(os.Stdout, draw()); err != nil {
		log.Fatal(err)
	}
}
