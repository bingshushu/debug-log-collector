package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type config struct {
	hostRoot  string
	mountRoot string
	port      string
}

type logRequest struct {
	ProjectRoot string         `json:"projectRoot"`
	Message     string         `json:"message"`
	Data        map[string]any `json:"data,omitempty"`
}

func main() {
	cfg := config{
		hostRoot:  envOr("HOST_ROOT", "/Users/sen/Documents"),
		mountRoot: envOr("MOUNT_ROOT", "/data/documents"),
		port:      envOr("PORT", "7242"),
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/health", withCORS(handleHealth))
	mux.HandleFunc("/log", withCORS(handleLog(cfg)))

	addr := fmt.Sprintf(":%s", cfg.port)
	log.Printf("debug-log-collector listening on %s (HOST_ROOT=%s MOUNT_ROOT=%s)", addr, cfg.hostRoot, cfg.mountRoot)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func withCORS(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next(w, r)
	}
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}

func handleLog(cfg config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			handlePostLog(w, r, cfg)
		case http.MethodDelete:
			handleDeleteLog(w, r, cfg)
		case http.MethodGet:
			handleGetLog(w, r, cfg)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	}
}

func handlePostLog(w http.ResponseWriter, r *http.Request, cfg config) {
	var req logRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON body", http.StatusBadRequest)
		return
	}

	if req.ProjectRoot == "" || req.Message == "" {
		http.Error(w, "projectRoot and message are required", http.StatusBadRequest)
		return
	}

	logPath, err := resolveLogPath(cfg, req.ProjectRoot)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := os.MkdirAll(filepath.Dir(logPath), 0o755); err != nil {
		http.Error(w, "failed to create log directory", http.StatusInternalServerError)
		return
	}

	line := formatLogLine(req)
	f, err := os.OpenFile(logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		http.Error(w, "failed to open log file", http.StatusInternalServerError)
		return
	}
	defer f.Close()

	if _, err := f.WriteString(line); err != nil {
		http.Error(w, "failed to write log", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func handleDeleteLog(w http.ResponseWriter, r *http.Request, cfg config) {
	projectRoot := r.URL.Query().Get("projectRoot")
	if projectRoot == "" {
		http.Error(w, "projectRoot query parameter is required", http.StatusBadRequest)
		return
	}

	logPath, err := resolveLogPath(cfg, projectRoot)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := os.MkdirAll(filepath.Dir(logPath), 0o755); err != nil {
		http.Error(w, "failed to create log directory", http.StatusInternalServerError)
		return
	}

	if err := os.WriteFile(logPath, nil, 0o644); err != nil {
		http.Error(w, "failed to clear log file", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func handleGetLog(w http.ResponseWriter, r *http.Request, cfg config) {
	projectRoot := r.URL.Query().Get("projectRoot")
	if projectRoot == "" {
		http.Error(w, "projectRoot query parameter is required", http.StatusBadRequest)
		return
	}

	logPath, err := resolveLogPath(cfg, projectRoot)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	data, err := os.ReadFile(logPath)
	if err != nil {
		if os.IsNotExist(err) {
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			w.WriteHeader(http.StatusOK)
			return
		}
		http.Error(w, "failed to read log file", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

func resolveLogPath(cfg config, projectRoot string) (string, error) {
	cleanRoot := filepath.Clean(projectRoot)
	cleanHost := filepath.Clean(cfg.hostRoot)

	if cleanRoot != cfg.hostRoot && !strings.HasPrefix(cleanRoot, cleanHost+string(filepath.Separator)) {
		return "", fmt.Errorf("projectRoot must be under %s", cfg.hostRoot)
	}

	rel, err := filepath.Rel(cleanHost, cleanRoot)
	if err != nil {
		return "", fmt.Errorf("invalid projectRoot")
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("projectRoot must be under %s", cfg.hostRoot)
	}

	logPath := filepath.Join(cfg.mountRoot, rel, ".claude", "debug.log")
	cleanLog := filepath.Clean(logPath)
	mountPrefix := filepath.Clean(cfg.mountRoot) + string(filepath.Separator)
	if cleanLog != cfg.mountRoot && !strings.HasPrefix(cleanLog, mountPrefix) {
		return "", fmt.Errorf("resolved log path escapes mount root")
	}

	return cleanLog, nil
}

func formatLogLine(req logRequest) string {
	ts := time.Now().UTC().Format(time.RFC3339Nano)
	if len(req.Data) == 0 {
		return fmt.Sprintf("%s %s\n", ts, req.Message)
	}

	dataJSON, err := json.Marshal(req.Data)
	if err != nil {
		return fmt.Sprintf("%s %s\n", ts, req.Message)
	}
	return fmt.Sprintf("%s %s %s\n", ts, req.Message, string(dataJSON))
}
