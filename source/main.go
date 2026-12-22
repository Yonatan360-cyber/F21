package main

import (
	"fmt"
	"net"
	"net/http"
	"os"
	"time"
)

func main() {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		fmt.Println("cannot listen:", err)
		os.Exit(1)
	}
	url := fmt.Sprintf("http://%s/", ln.Addr().String())
	lastPing.Store(time.Now().Unix())
	go autoInstallEmbedded()
	go RunScan()
	go func() {
		for {
			time.Sleep(5 * time.Second)
			idle := time.Now().Unix() - lastPing.Load()
			if idle > 150 && !job.busy() {
				os.Exit(0)
			}
		}
	}()
	if os.Getenv("F21_NO_BROWSER") == "" {
		openApp(url)
	} else {
		fmt.Println(url)
	}
	http.Serve(ln, guard(newMux()))
}
