// Package network contiene la logica para conectarse al smart TV
package network

import (
	"crypto/tls"
	"encoding/json"
	"fmt"
	"log"
	"net/url"
	"time"

	"fyne.io/fyne/v2"
	"github.com/gorilla/websocket"
)

type TVRemote struct {
	App fyne.App
}

type AuthResponse struct {
	Data struct {
		Token string `json:"token"`
	} `json:""`
}

var savedToken = ""

func (r *TVRemote) SendCommand(tvIP string, key string) {
	token := r.App.Preferences().StringWithFallback("tv_token", "")
	u := url.URL{
		Scheme:   "wss",
		Host:     tvIP + ":8002",
		Path:     "/api/v2/channels/samsung.remote.control",
		RawQuery: "name=GoControl&token=" + token,
	}

	fmt.Println(u)

	dialer := websocket.Dialer{
		TLSClientConfig:  &tls.Config{InsecureSkipVerify: true},
		HandshakeTimeout: 2 * time.Second,
	}

	// Establecemos la conexion
	c, _, err := dialer.Dial(u.String(), nil)
	if err != nil {
		log.Fatal("Error de conexion", err)
		return
	}

	defer func() {
		if err := c.Close(); err != nil {
			log.Fatal("Error al cerrar conexion", err)
		}
	}()

	_, message, err := c.ReadMessage()
	if err == nil {
		var resp AuthResponse
		if err := json.Unmarshal(message, &resp); err != nil {
			log.Fatal("Error al recibir mensaje", err)
		}

		if resp.Data.Token != "" && resp.Data.Token != token {
			r.App.Preferences().SetString("tv_token", resp.Data.Token)
			savedToken = resp.Data.Token
			fmt.Println("token guardado en preferencias: ", resp.Data.Token)
		}
	}

	// Crear un comando
	payload := map[string]interface{}{
		"method": "ms.remote.control",
		"params": map[string]interface{}{
			"Cmd": "Click", "DataOfCmd": key, "Option": "false", "TypeOfRemote": "SendRemoteKey",
		},
	}

	// 192.168.1.134

	// Enviar comando
	data, _ := json.Marshal(payload)
	err = c.WriteMessage(websocket.TextMessage, data)
	if err != nil {
		log.Println("Error al enviar el mensaje", err)
		return
	}
}
