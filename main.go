package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

const maxPromptBytes = 1 << 20

type routeRequest struct {
	Prompt string `json:"prompt"`
}

type routeResponse struct {
	Handler string `json:"handler"`
	Prefix  string `json:"prefix"`
}

func main() {
	log.SetFlags(log.LstdFlags)
	if err := run(os.Args[1:], os.Stdout, log.Default()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer, logger *log.Logger) error {
	if len(args) == 0 {
		return errors.New("usage: prouter serve --rules routes.ini")
	}
	switch args[0] {
	case "serve":
		return serve(args[1:], out, logger)
	default:
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func serve(args []string, out io.Writer, logger *log.Logger) error {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	fs.SetOutput(out)
	rulesPath := fs.String("rules", "routes.ini", "path to route rules")
	addr := fs.String("addr", "127.0.0.1:8080", "listen address")
	if err := fs.Parse(args); err != nil {
		return err
	}
	router, err := LoadRouter(*rulesPath)
	if err != nil {
		return fmt.Errorf("load rules: %w", err)
	}
	mux := http.NewServeMux()
	mux.Handle("/route", routeHandler(router, logger))
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, "ok\n")
	})
	server := &http.Server{
		Addr:              *addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	logger.Printf("serving %d rules on %s", len(router.Rules()), *addr)
	return server.ListenAndServe()
}

func routeHandler(router *Router, logger *log.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, maxPromptBytes)
		defer r.Body.Close()
		var req routeRequest
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&req); err != nil {
			http.Error(w, "invalid json body", http.StatusBadRequest)
			return
		}
		prompt := strings.TrimSpace(req.Prompt)
		if prompt == "" {
			http.Error(w, "prompt is required", http.StatusBadRequest)
			return
		}
		rule, ok := router.Match(prompt)
		if !ok {
			logger.Printf("no route prompt=%q", shortPrompt(prompt))
			http.Error(w, "no matching route", http.StatusNotFound)
			return
		}
		logger.Printf("route handler=%s prefix=%s prompt=%q", rule.Handler, rule.Prefix, shortPrompt(prompt))
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(routeResponse{Handler: rule.Handler, Prefix: rule.Prefix}); err != nil {
			logger.Printf("write response: %v", err)
		}
	}
}

func shortPrompt(prompt string) string {
	const limit = 80
	if len(prompt) <= limit {
		return prompt
	}
	return prompt[:limit] + "..."
}
