package network

import (
	"context"
	"fmt"
	"net"
	"strings"
	"sync"
	"time"

	"github.com/koron/go-ssdp"
)

func DiscoverSamsungTV() (string, error) {
	// st := "urn:samsung.com:device:RemoteControlReceiver:1"
	list, err := ssdp.Search(ssdp.All, 3, "")
	if err != nil {
		return "", err
	}

	for _, s := range list {
		// Imprimimos los dispositivos que encontro
		fmt.Printf("Dispositivo %s | Server %s \n ", s.Type, s.Server)

		// Filtro
		isSamsung := strings.Contains(strings.ToLower(s.Server), "samsung") ||
			strings.Contains(strings.ToLower(s.Type), "samsung")

		if isSamsung && s.Location != "" {
			rawIP := s.Location
			rawIP = strings.TrimPrefix(rawIP, "http://")
			rawIP = strings.TrimPrefix(rawIP, "https://")

			ip := strings.Split(strings.Split(rawIP, ":")[0], "/")[0]
			return ip, nil
		}
	}
	return "", fmt.Errorf("no se encontro ninguna tv")
}

func ScanLocalNetwork(baseIP string) (string, error) {
	var wg sync.WaitGroup
	resultChan := make(chan string, 1)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	prefix := baseIP[:strings.LastIndex(baseIP, ".")+1]

	for i := 1; i < 255; i++ {
		wg.Add(1)
		go func(lastByte int) {
			defer wg.Done()
			target := fmt.Sprintf("%s%d:8002", prefix, lastByte)

			d := net.Dialer{Timeout: 500 * time.Millisecond}
			conn, err := d.DialContext(ctx, "tcp", target)
			if err == nil {

				func() {
					if err := conn.Close(); err != nil {
						fmt.Println("error al cerrar", err)
						return
					}
				}()
				select {
				case resultChan <- fmt.Sprintf("%s%d", prefix, lastByte):
					cancel()
				default:
				}
			}
		}(i)
	}

	go func() {
		wg.Wait()
		close(resultChan)
	}()

	select {
	case ip := <-resultChan:
		return ip, nil
	case <-ctx.Done():
		return "", fmt.Errorf("no se encontro ninguna tv")
	}
}

func GetLocalIP() string {
	addrs, _ := net.InterfaceAddrs()
	for _, addr := range addrs {
		if ipnet, ok := addr.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
			if ipnet.IP.To4() != nil {
				return ipnet.IP.String()
			}
		}
	}
	return "192.168.1.1"
}
