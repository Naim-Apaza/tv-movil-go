package main

import (
	"tv-movil/ui"

	"fyne.io/fyne/v2/app"
)

type RemotePayload struct {
	Method string `json:"method"`
	Params Params `json:"params"`
}

type Params struct {
	Cmd          string `json:"Cmd"`
	DataOfCmd    string `json:"DataOfCmd"`
	Option       string `json:"Option"`
	TypeOfRemote string `json:"TypeOfRemote"`
}

func main() {
	myApp := app.NewWithID("com.naim.samsungremote")
	myWindow := myApp.NewWindow("Samsung Remote")

	myWindow.SetContent(ui.CreateMainLayout(myApp))

	myWindow.ShowAndRun()
}
