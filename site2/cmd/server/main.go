package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type DeviceLog struct {
	DeviceName    string `json:"device_name"`
	DeviceType    string `json:"device_type"`
	IPAddress     string `json:"ip_address"`
	RoutingType   string `json:"routing_type"`
	TimestampISO  string `json:"timestamp"`
}

type ServerState struct {
	mu      sync.Mutex
	logs    []DeviceLog
	logPath string
}

func main() {
	state := &ServerState{
		logPath: filepath.Join("data", "network_logs.json"),
	}

	if err := state.loadFromFile(); err != nil {
		log.Printf("loadFromFile: %v (продовжуємо з порожнім журналом)", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/", state.handleRoot)

	addr := ":8080"
	log.Printf("HTTP server started on http://localhost%s/", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}

func (s *ServerState) handleRoot(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		s.handleGet(w, r)
	case http.MethodPost:
		s.handlePost(w, r)
	case http.MethodDelete:
		s.handleDelete(w, r)
	default:
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
	}
}

func (s *ServerState) handleGet(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	_ = enc.Encode(s.logs)
}

type PostPayload struct {
	DeviceName  string `json:"device_name"`
	DeviceType  string `json:"device_type"`
	IPAddress   string `json:"ip_address"`
	RoutingType string `json:"routing_type"`
}

func (s *ServerState) handlePost(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20)) 
	if err != nil {
		http.Error(w, "Cannot read body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	var p PostPayload
	if err := json.Unmarshal(body, &p); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if strings.TrimSpace(p.DeviceName) == "" ||
		strings.TrimSpace(p.DeviceType) == "" ||
		strings.TrimSpace(p.IPAddress) == "" ||
		strings.TrimSpace(p.RoutingType) == "" {
		http.Error(w, "All fields are required: device_name, device_type, ip_address, routing_type", http.StatusBadRequest)
		return
	}

	newLog := DeviceLog{
		DeviceName:   p.DeviceName,
		DeviceType:   p.DeviceType,
		IPAddress:    p.IPAddress,
		RoutingType:  p.RoutingType,
		TimestampISO: time.Now().Format(time.RFC3339),
	}

	s.mu.Lock()
	s.logs = append(s.logs, newLog)
	err = s.saveToFileLocked()
	s.mu.Unlock()

	if err != nil {
		http.Error(w, "Failed to save logs", http.StatusInternalServerError)
		return
	}

	log.Printf("POST: %+v", newLog)

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusCreated)

	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	_ = enc.Encode(newLog)
}

func (s *ServerState) handleDelete(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	s.logs = []DeviceLog{}
	err := s.saveToFileLocked()
	s.mu.Unlock()

	if err != nil {
		http.Error(w, "Failed to clear logs", http.StatusInternalServerError)
		return
	}

	log.Printf("DELETE: logs cleared")

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ok","message":"logs cleared"}`))
}

func (s *ServerState) loadFromFile() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	b, err := os.ReadFile(s.logPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			s.logs = []DeviceLog{}
			return nil
		}
		return err
	}

	if len(strings.TrimSpace(string(b))) == 0 {
		s.logs = []DeviceLog{}
		return nil
	}

	var loaded []DeviceLog
	if err := json.Unmarshal(b, &loaded); err != nil {
		return fmt.Errorf("bad json in %s: %w", s.logPath, err)
	}
	s.logs = loaded
	return nil
}

func (s *ServerState) saveToFileLocked() error {

	if err := os.MkdirAll(filepath.Dir(s.logPath), 0755); err != nil {
		return err
	}

	tmp := s.logPath + ".tmp"

	data, err := json.MarshalIndent(s.logs, "", "  ")
	if err != nil {
		return err
	}

	if err := os.WriteFile(tmp, data, 0644); err != nil {
		return err
	}

	return os.Rename(tmp, s.logPath)
}
