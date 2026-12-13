package main

import (
	"github.com/gdamore/tcell/v2"
)

type Track struct {
	Name string
	Type string
}

type App struct {
	screen tcell.Screen
	tracks []Track
	selected int
	currentPage string
}

func main() {
	screen, err := tcell.NewScreen()
	if err != nil {
		panic(err)
	}

	if err := screen.Init(); err != nil {
		panic(err)
	}
	defer screen.Fini()

	app := App{
		screen:      screen,
		tracks: []Track{
			{Name: "Drums", Type: "Drum"},
			{Name: "Bass", Type: "Synth"},
			{Name: "Lead", Type: "Synth"},
		},
		selected:    0,
		currentPage: "main",
	}

	app.run()
}

func (app *App) run() {
	for {
		app.draw()

		event := app.screen.PollEvent()

		switch event := event.(type) {
		case *tcell.EventKey:
			app.handleKey(event)

		case *tcell.EventResize:
			app.screen.Sync()
		}
	}
}

func (app *App) handleKey(event *tcell.EventKey) {
	switch event.Key() {
	case tcell.KeyCtrlC:
		app.screen.Fini()
		panic("exit")

	case tcell.KeyEscape:
		app.currentPage = "main"

	case tcell.KeyUp:
		if app.currentPage == "main" && app.selected > 0 {
			app.selected--
		}

	case tcell.KeyDown:
		if app.currentPage == "main" && app.selected < len(app.tracks)-1 {
			app.selected++
		}

	case tcell.KeyEnter:
		if app.currentPage == "main" {
			app.currentPage = "track"
		}
	}
}

func (app *App) draw() {
	width, height := app.screen.Size()

	if width < 40 || height < 12 {
		app.screen.Clear()

		style := tcell.StyleDefault.Foreground(tcell.ColorYellow).Background(tcell.ColorBlack)
		app.putText(1, 1, "Terminal to small!11!! DDDDD:", style)
		app.screen.Show()
		return
	}

	app.screen.Clear()

	normal := tcell.StyleDefault.
		Foreground(tcell.ColorWhite).
		Background(tcell.ColorBlack)

	accent := tcell.StyleDefault.
		Foreground(tcell.ColorGreen).
		Background(tcell.ColorBlack).
		Bold(true)

	border := tcell.StyleDefault.
		Foreground(tcell.ColorGray).
		Background(tcell.ColorBlack)

	app.putText(2, 0, "AcidWorks", accent)
	app.putText(width-14, 0, "BPM: 174", normal)

	app.drawHorizontal(0, width, 1, border)

	if app.currentPage == "main" {
		app.drawMain(normal, accent, border)
	} else {
		app.drawTrack(normal, accent)
	}

	app.drawHorizontal(0, width, height-2, border)
	app.putText(2, height-1,
		"↑↓ Navigate  |  Enter Select  |  Esc Back  |  Ctrl+C Exit",
		normal)

	app.screen.Show()
}

func (app *App) drawMain(normal, accent, border tcell.Style) {
	_, height := app.screen.Size()

	app.putText(2, 2, "TRACKS", accent)
	app.drawVertical(22, 2, height-2, border)

	app.putText(24, 2, "SEQUENCER", accent)
	app.putText(24, 4, "No track selected for editing.", normal)

	for i, track := range app.tracks {
		style := normal
		prefix := "  "

		if i == app.selected {
			style = accent
			prefix = "> "
		}

		app.putText(2, 4+i, prefix+track.Name, style)
	}
}

func (app *App) drawTrack(normal, accent tcell.Style) {
	app.putText(2, 2, "TRACK EDITOR", accent)
	app.putText(2, 4, "Selected track: "+app.tracks[app.selected].Name, normal)
	app.putText(2, 6, "Track editing will be implemented later.", normal)
}

func (app *App) putText(x, y int, text string, style tcell.Style) {
	width, height := app.screen.Size()

	if y < 0 || y >= height {
		return
	}

	for _, char := range text {
		if x >= 0 && x < width {
			app.screen.SetContent(x, y, char, nil, style)
		}
		x++
	}
}

func (app *App) drawHorizontal(x, width, y int, style tcell.Style) {
	for i := x; i < width; i++ {
		app.screen.SetContent(i, y, tcell.RuneHLine, nil, style)
	}
}

func (app *App) drawVertical(x, y, height int, style tcell.Style) {
	for i := y; i < height; i++ {
		app.screen.SetContent(x, i, tcell.RuneVLine, nil, style)
	}
}
