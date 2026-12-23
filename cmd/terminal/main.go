package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/JackWithOneEye/conwaymore/internal/tui"
	"github.com/charmbracelet/colorprofile"
)

func main() {
	host := flag.String("host", "localhost:8080", "API server host:port")
	gameID := flag.Int64("game", 0, "Game ID to connect to (defaults to first available game)")
	flag.Parse()

	if len(os.Getenv("DEBUG")) > 0 {
		f, err := tea.LogToFile("debug.log", "debug")
		if err != nil {
			fmt.Println("fatal:", err)
			os.Exit(1)
		}
		defer f.Close()
	}
	var opts []tea.ProgramOption
	// Cells have 24-bit colours. Bubble Tea rounds them to 256 colours when it cannot detect
	// that the terminal supports more, e.g. over SSH, and drops them under NO_COLOR.
	plain := noColor()
	if plain || colorprofile.Detect(os.Stdout, os.Environ()) > colorprofile.ASCII {
		opts = append(opts, tea.WithColorProfile(colorprofile.TrueColor))
	}
	p := tea.NewProgram(&tui.UIModel{APIHost: *host, GameID: *gameID, NoColor: plain}, opts...)
	if _, err := p.Run(); err != nil {
		log.Printf("Error running terminal UI: %v", err)
		os.Exit(1)
	}
}

// noColor reports whether the environment asks for no colours: NO_COLOR has any
// value, or CLICOLOR is 0 and CLICOLOR_FORCE doesn't override it.
func noColor() bool {
	force := os.Getenv("CLICOLOR_FORCE")
	return os.Getenv("NO_COLOR") != "" ||
		os.Getenv("CLICOLOR") == "0" && (force == "" || force == "0")
}
