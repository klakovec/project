package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type PostPayload struct {
	DeviceName  string `json:"device_name"`
	DeviceType  string `json:"device_type"`
	IPAddress   string `json:"ip_address"`
	RoutingType string `json:"routing_type"`
}

func main() {
	url := "http://localhost:8080/"

	devices := []PostPayload{
		{DeviceName: "PC0", DeviceType: "PC", IPAddress: "192.168.1.2", RoutingType: "RIP v2"},
		{DeviceName: "PC1", DeviceType: "PC", IPAddress: "192.168.1.3", RoutingType: "RIP v2"},
		{DeviceName: "Laptop0", DeviceType: "Laptop", IPAddress: "192.168.1.4", RoutingType: "RIP v2"},
		{DeviceName: "Laptop1", DeviceType: "Laptop", IPAddress: "192.168.1.5", RoutingType: "RIP v2"},
		{DeviceName: "Laptop2", DeviceType: "Laptop", IPAddress: "192.168.1.6", RoutingType: "RIP v2"},
		{DeviceName: "Printer0", DeviceType: "Printer", IPAddress: "192.168.1.34", RoutingType: "RIP v2"},
		{DeviceName: "Printer1", DeviceType: "Printer", IPAddress: "192.168.1.35", RoutingType: "RIP v2"},
		{DeviceName: "Server0", DeviceType: "Server", IPAddress: "192.168.1.36", RoutingType: "RIP v2"},
		{DeviceName: "PC0(1)", DeviceType: "PC", IPAddress: "192.168.2.2", RoutingType: "RIP v2"},
		{DeviceName: "Server1", DeviceType: "Server", IPAddress: "192.168.2.67", RoutingType: "RIP v2"},
	}

	client := &http.Client{Timeout: 5 * time.Second}

	for i, d := range devices {
		body, err := json.Marshal(d)
		if err != nil {
			fmt.Println("json.Marshal error:", err)
			return
		}

		req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
		if err != nil {
			fmt.Println("NewRequest error:", err)
			return
		}
		req.Header.Set("Content-Type", "application/json")

		resp, err := client.Do(req)
		if err != nil {
			fmt.Println("POST error:", err)
			return
		}

		respBody, _ := io.ReadAll(resp.Body)
		resp.Body.Close()

		fmt.Printf("[%02d] %s -> %s\n", i+1, d.DeviceName, resp.Status)
		_ = respBody

		time.Sleep(150 * time.Millisecond)
	}

	fmt.Println("Done: 10 POST requests sent.")
}