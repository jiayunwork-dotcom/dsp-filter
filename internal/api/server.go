package api

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"strconv"
	"strings"
)

type Server struct {
	web     fs.FS
	example fs.FS
	mux     *http.ServeMux
}

func New(webFS, exampleFS fs.FS) *Server {
	s := &Server{web: webFS, example: exampleFS}
	mux := http.NewServeMux()
	mux.HandleFunc("/health", handleHealth)
	mux.HandleFunc("/api/design", s.handleDesign)
	mux.HandleFunc("/api/response", s.handleResponse)
	mux.HandleFunc("/api/zplane", s.handleZPlane)
	mux.HandleFunc("/api/apply", s.handleApply)
	mux.HandleFunc("/api/meta", s.handleMeta)
	mux.HandleFunc("/example/", s.handleExample)
	mux.HandleFunc("/", s.handleStatic)
	s.mux = mux
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}

func FormatAddr(addr string) string {
	port := ParsePort(addr)
	if port == 0 {
		return addr
	}
	return fmt.Sprintf("http://0.0.0.0:%d", port)
}

func ParsePort(addr string) int {
	parts := strings.Split(addr, ":")
	if len(parts) < 2 {
		return 0
	}
	p, _ := strconv.Atoi(parts[len(parts)-1])
	return p
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}
