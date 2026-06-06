package webui

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"
)

type Server struct {
	schema []Command
	runner Runner
}

func NewServer(schema []Command, runner Runner) *Server {
	if len(schema) == 0 {
		schema = DefaultSchema()
	}
	if runner == nil {
		execRunner := NewExecRunner("")
		runner = execRunner
	}
	return &Server{schema: schema, runner: runner}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.handleIndex)
	mux.HandleFunc("/api/schema", s.handleSchema)
	mux.HandleFunc("/api/command", s.handleCommand)
	mux.HandleFunc("/api/run", s.handleRun)
	return mux
}

func (s *Server) Serve(ctx context.Context, addr string, ready func(string)) error {
	if addr == "" {
		addr = "127.0.0.1:8088"
	}
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	server := &http.Server{Handler: s.Handler(), ReadHeaderTimeout: 5 * time.Second}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = server.Shutdown(shutdownCtx)
	}()

	if ready != nil {
		ready("http://" + publicAddr(listener.Addr().String()))
	}
	err = server.Serve(listener)
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

func (s *Server) handleIndex(response http.ResponseWriter, request *http.Request) {
	if request.URL.Path != "/" {
		http.NotFound(response, request)
		return
	}
	response.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = response.Write([]byte(indexHTML))
}

func (s *Server) handleSchema(response http.ResponseWriter, request *http.Request) {
	writeJSON(response, http.StatusOK, map[string]any{"commands": s.schema})
}

func (s *Server) handleCommand(response http.ResponseWriter, request *http.Request) {
	var payload CommandRequest
	if err := json.NewDecoder(request.Body).Decode(&payload); err != nil {
		writeJSON(response, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	result, err := BuildCommand(s.schema, payload)
	if err != nil {
		writeJSON(response, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(response, http.StatusOK, result)
}

func (s *Server) handleRun(response http.ResponseWriter, request *http.Request) {
	var payload CommandRequest
	if err := json.NewDecoder(request.Body).Decode(&payload); err != nil {
		writeJSON(response, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	result, err := BuildConfirmedCommand(s.schema, payload)
	if errors.Is(err, ErrConfirmationRequired) {
		writeJSON(response, http.StatusConflict, result)
		return
	}
	if err != nil {
		writeJSON(response, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	response.Header().Set("Content-Type", "text/event-stream")
	response.Header().Set("Cache-Control", "no-cache")
	response.Header().Set("X-Accel-Buffering", "no")
	flusher, _ := response.(http.Flusher)
	emit := func(event string, value any) {
		payload, _ := json.Marshal(value)
		fmt.Fprintf(response, "event: %s\n", event)
		fmt.Fprintf(response, "data: %s\n\n", payload)
		if flusher != nil {
			flusher.Flush()
		}
	}

	emit("command", result)
	err = s.runner.Run(request.Context(), result.Args, func(event LogEvent) {
		emit("log", event)
	})
	if err != nil {
		emit("exit", map[string]any{"ok": false, "error": err.Error()})
		return
	}
	emit("exit", map[string]any{"ok": true})
}

func writeJSON(response http.ResponseWriter, status int, value any) {
	response.Header().Set("Content-Type", "application/json")
	response.WriteHeader(status)
	_ = json.NewEncoder(response).Encode(value)
}

func publicAddr(addr string) string {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return addr
	}
	if host == "" || host == "::" || host == "0.0.0.0" {
		host = "localhost"
	}
	if strings.Contains(host, ":") {
		host = "[" + host + "]"
	}
	return net.JoinHostPort(host, port)
}
