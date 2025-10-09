package main

import (
	"fyne.io/fyne/v2/app"
)

func main() {
	myApp := app.New()
	myWindow := myApp.NewWindow("boxx")

	NewControlPanelView(&myWindow)

	myWindow.SetFixedSize(true)
	myWindow.ShowAndRun()
}
