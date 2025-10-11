package main

import (
	"errors"
	"image/color"
	"log"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

// =============================================================================
// CONTROL PANEL VIEW
// =============================================================================

func NewControlPanelView(window *fyne.Window) {
	entry := widget.NewEntry()
	entry.SetPlaceHolder("Enter time...")

	entry.Validator = func(text string) error {
		if text == "" {
			return nil
		}
		if _, err := strconv.Atoi(text); err != nil {
			return errors.New("must be an int")
		}
		return nil
	}

	form := &widget.Form{
		Items: []*widget.FormItem{
			{Text: "Time", Widget: entry}},
		OnSubmit: func() {
			log.Println("Form submitted:", entry.Text)
			value, _ := strconv.Atoi(entry.Text)
			NewSessionView(window, value)
		},
	}

	content := container.New(layout.NewVBoxLayout(), form)

	(*window).SetContent(container.New(layout.NewVBoxLayout(), content))
	(*window).Resize(fyne.NewSize(400, 400))
}

// =============================================================================
//	SESSION VIEW
// =============================================================================

func NewSessionView(window *fyne.Window, time int) {
	grid := renderSessionGrid(time)
	timerPanel := renderSessionTimer(window)

	(*window).SetContent(container.New(layout.NewVBoxLayout(), grid, layout.NewSpacer(), timerPanel))
	(*window).Resize(fyne.NewSize(400, 400))
}

// render functions

func renderSessionGrid(time int) *fyne.Container {
	dimensions := calculateBoxLayout(time)
	neutralColor := color.NRGBA{R: 224, G: 224, B: 244, A: 255}

	boxes := make([]fyne.CanvasObject, dimensions.amount)
	for i := range dimensions.amount {
		box := canvas.NewRectangle(neutralColor)
		box.SetMinSize(fyne.NewSize(1, float32(dimensions.height)))
		boxes[i] = box
	}

	grid := container.New(layout.NewGridLayout(6), boxes...)
	return grid
}

func renderSessionTimer(window *fyne.Window) *fyne.Container {
	timeText := canvas.NewText("10:00", color.Black)
	stopButton := widget.NewButton("Stop", func() {
		log.Println("Wayo")
	})
	exitButton := widget.NewButton("Exit", func() {
		NewControlPanelView(window)
	})

	timerPanel := container.New(layout.NewHBoxLayout(), timeText, stopButton, layout.NewSpacer(), exitButton)
	return timerPanel
}

// helper functions

type BoxDimensions struct {
	amount int
	height int
}

func calculateBoxLayout(time int) BoxDimensions {
	const AMOUNT_FACTOR = 6
	const MAXIMUM_HEIGHT = 320

	dimensions := BoxDimensions{}

	dimensions.amount = time * AMOUNT_FACTOR
	dimensions.height = MAXIMUM_HEIGHT / time

	return dimensions
}
