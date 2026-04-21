// Package ui Define la interfaz del control remoto
package ui

import (
	"fmt"

	"tv-movil/network"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func CreateMainLayout(myApp fyne.App) fyne.CanvasObject {
	remote := &network.TVRemote{App: myApp}

	saveIP := myApp.Preferences().StringWithFallback("tv_ip", "IP del TV")
	inputIP := widget.NewEntry()
	inputIP.SetText(saveIP)

	// Si cambia la IP la guarda
	inputIP.OnChanged = func(s string) {
		myApp.Preferences().StringWithFallback("tv_ip", s)
	}

	// <<< BOTONES DE VOLUMEN >>>
	btnVolUp := widget.NewButtonWithIcon("", theme.VolumeUpIcon(), func() { remote.SendCommand(inputIP.Text, "KEY_VOLUP") })
	btnVolDown := widget.NewButtonWithIcon("", theme.VolumeDownIcon(), func() { remote.SendCommand(inputIP.Text, "KEY_VOLDOWN") })
	btnMute := widget.NewButtonWithIcon("MUTE", theme.VolumeMuteIcon(), func() { remote.SendCommand(inputIP.Text, "KEY_MUTE") })

	// <<< APAGAR >>>
	btnPower := widget.NewButtonWithIcon("POWER", nil, func() { remote.SendCommand(inputIP.Text, "KEY_POWER") })

	// <<< BOTONES DE NAVEGACIÓN >>>
	btnUp := widget.NewButtonWithIcon("UP", theme.MoveUpIcon(), func() { remote.SendCommand(inputIP.Text, "KEY_UP") })
	btnDown := widget.NewButtonWithIcon("DOWN", theme.MoveDownIcon(), func() { remote.SendCommand(inputIP.Text, "KEY_DOWN") })
	btnLeft := widget.NewButtonWithIcon("LEFT", theme.NavigateBackIcon(), func() { remote.SendCommand(inputIP.Text, "KEY_LEFT") })
	btnRight := widget.NewButtonWithIcon("RIGHT", theme.NavigateNextIcon(), func() { remote.SendCommand(inputIP.Text, "KEY_RIGHT") })
	btnEnter := widget.NewButtonWithIcon("OK", theme.ConfirmIcon(), func() { remote.SendCommand(inputIP.Text, "KEY_ENTER") })
	btnBack := widget.NewButtonWithIcon("BACK", theme.MailReplyIcon(), func() { remote.SendCommand(inputIP.Text, "KEY_RETURN") })

	// --- BOTONES DE FUNCIONES ESPECIALES ---
	btnHome := widget.NewButtonWithIcon("SMART HUB", theme.HomeIcon(), func() {
		remote.SendCommand(inputIP.Text, "KEY_HOME")
	})

	btnSource := widget.NewButtonWithIcon("ENTRADAS", theme.SettingsIcon(), func() {
		remote.SendCommand(inputIP.Text, "KEY_SOURCE")
	})

	btnMenu := widget.NewButtonWithIcon("MENU", theme.MenuIcon(), func() {
		remote.SendCommand(inputIP.Text, "KEY_MENU")
	})

	// Botones de colores (típicos de Samsung para funciones extra)
	btnRed := widget.NewButton("Red", func() { remote.SendCommand(inputIP.Text, "KEY_RED") })
	// ... podés hacer lo mismo con GREEN, YELLOW, BLUE

	// --- LAYOUT DE ACCESOS DIRECTOS ---
	specialActions := container.NewGridWithColumns(2,
		btnHome, btnSource,
		btnMenu, btnRed, // Podés agregar más aquí
	)

	btnNetflix := widget.NewButton("NETFLIX", func() {
		remote.SendCommand(inputIP.Text, "KEY_NETFLIX")
	})

	btnYouTube := widget.NewButton("YOUTUBE", func() {
		// Algunos modelos no tienen KEY_YOUTUBE, pero podés probar
		// o usar una secuencia de comandos.
		remote.SendCommand(inputIP.Text, "KEY_YOUTUBE")
	})

	// <<< BOTON DE ESCANEAR >>>
	btnScan := widget.NewButtonWithIcon("", theme.SearchReplaceIcon(), func() {
		inputIP.SetPlaceHolder("Buscando...")

		go func() {
			myIP := network.GetLocalIP()
			foundIP, err := network.ScanLocalNetwork(myIP)
			if err == nil {
				inputIP.SetText(foundIP)
				myApp.Preferences().SetString("tv_ip", foundIP)
			} else {
				fmt.Println("no se encontro nada")
				return
			}
			fmt.Println("TV Encotrada")
		}()
	})

	ipConfig := container.NewBorder(nil, nil, nil, btnScan, inputIP)

	// <<< LAYOUT >>>
	navGrid := container.NewGridWithColumns(3,
		layout.NewSpacer(), btnUp, layout.NewSpacer(),
		btnLeft, btnEnter, btnRight,
		layout.NewSpacer(), btnDown, layout.NewSpacer(),
	)

	// En tu función CreateMainLayout:

	// Pestaña 1: Control Remoto (Pad, Volumen, Power)
	controlTab := container.NewVBox(
		btnPower,
		widget.NewSeparator(),
		navGrid,
		container.NewHBox(layout.NewSpacer(), btnBack, layout.NewSpacer()),
		widget.NewSeparator(),
		container.NewGridWithColumns(3, btnVolUp, btnMute, btnVolDown),
	)

	// Pestaña 2: Funciones y Apps
	appsTab := container.NewVBox(
		widget.NewLabelWithStyle("Accesos Directos", fyne.TextAlignCenter, fyne.TextStyle{Bold: true}),
		specialActions,
		widget.NewSeparator(),
		container.NewGridWithColumns(2, btnNetflix, btnYouTube),
	)

	// Combinamos todo en un TabContainer
	tabs := container.NewAppTabs(
		container.NewTabItem("Control", controlTab),
		container.NewTabItem("Apps", appsTab),
		container.NewTabItem("Red", container.NewVBox(widget.NewLabel("Configuración IP"), ipConfig)),
	)

	return tabs
}
