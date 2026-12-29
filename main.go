package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func main() {
	myApp := app.New()
	myWindow := myApp.NewWindow("Potty & Number")

	label := widget.NewLabel("Hi all")
	myWindow.Resize(fyne.NewSize(500, 300))
	myWindow.SetContent(container.NewVBox(label))

	myWindow.ShowAndRun()
}
