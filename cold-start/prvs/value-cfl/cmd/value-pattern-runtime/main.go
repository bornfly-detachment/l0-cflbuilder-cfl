package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"sync"
	"syscall"
	"time"

	"value/internal/cfl"
)

type runtimeLog struct {
	path string
	mu   sync.Mutex
	prev string
}

func main() {
	addr := flag.String("addr", "127.0.0.1:18187", "listen address for Value Pattern runtime")
	logPath := flag.String("log", ".value-cfl-state/pattern-runtime.jsonl", "append-only judgement log")
	flag.Parse()

	lg, err := openRuntimeLog(*logPath)
	if err != nil {
		slog.Error("open runtime log", "err", err)
		os.Exit(1)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "runtime": "value-pattern-runtime", "mode": "judge-only"})
	})
	handler := func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"verdict": "fail", "error": "POST required"})
			return
		}
		defer r.Body.Close()
		var in cfl.PatternGateInput
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<20)).Decode(&in); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"verdict": "fail", "error": err.Error()})
			return
		}
		if in.Hook == "" {
			in.Hook = r.URL.Path
		}
		out, _, err := cfl.EvalPatternGate(in, time.Now().UTC())
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"verdict": "fail", "error": err.Error()})
			return
		}
		recordHash, err := lg.Append(map[string]any{"ts": time.Now().UTC().Format(time.RFC3339Nano), "path": r.URL.Path, "request": in, "judgement": out})
		if err != nil {
			slog.Warn("append judgement log", "err", err)
		} else {
			out.PermissionDelta["judge_record_hash"] = recordHash
		}
		writeJSON(w, http.StatusOK, out)
	}
	mux.HandleFunc("/judge/pattern", handler)
	mux.HandleFunc("/hook/llm", handler)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	srv := &http.Server{Addr: *addr, Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	go func() {
		slog.Info("value pattern runtime started", "addr", *addr, "log", *logPath)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("server failed", "err", err)
			stop()
		}
	}()
	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
	slog.Info("value pattern runtime stopped")
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
}

func openRuntimeLog(path string) (*runtimeLog, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	return &runtimeLog{path: path, prev: lastHash(path)}, nil
}

func (l *runtimeLog) Append(rec map[string]any) (string, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	rec["prev_hash"] = l.prev
	delete(rec, "self_hash")
	base, _ := json.Marshal(rec)
	h := sha256.Sum256(base)
	self := "sha256:" + hex.EncodeToString(h[:])
	rec["self_hash"] = self
	line, err := json.Marshal(rec)
	if err != nil {
		return "", err
	}
	f, err := os.OpenFile(l.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return "", err
	}
	defer f.Close()
	if _, err := fmt.Fprintln(f, string(line)); err != nil {
		return "", err
	}
	l.prev = self
	return self, nil
}

func lastHash(path string) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	dec := json.NewDecoder(f)
	last := ""
	for {
		var m map[string]any
		err := dec.Decode(&m)
		if err == io.EOF {
			return last
		}
		if err != nil {
			return last
		}
		if s, ok := m["self_hash"].(string); ok {
			last = s
		}
	}
}
