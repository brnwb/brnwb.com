package main

import (
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
)

type preview struct {
	mu      sync.RWMutex
	changed chan struct{}
}

func (s *preview) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	if r.URL.Path == "/__reload" {
		changed := s.changed
		s.mu.RUnlock()
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		fmt.Fprint(w, "retry: 1000\n\n")
		if http.NewResponseController(w).Flush() != nil {
			return
		}
		select {
		case <-changed:
			fmt.Fprint(w, "data: reload\n\n")
		case <-r.Context().Done():
		}
		return
	}
	defer s.mu.RUnlock()
	files := os.DirFS("html")
	name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
	if name == "" {
		name = "."
	}
	if info, err := fs.Stat(files, name); err == nil && info.IsDir() {
		name = path.Join(name, "index.html")
	}
	w.Header().Set("Cache-Control", "no-store")
	if !strings.HasSuffix(name, ".html") {
		http.ServeFileFS(w, r, files, name)
		return
	}
	data, err := fs.ReadFile(files, name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	const script = `<script>new EventSource("/__reload").onmessage = () => location.reload();</script>`
	before, after, found := strings.Cut(string(data), "</body>")
	if found {
		after = "</body>" + after
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, before, script, after)
}

func watchTree(w *fsnotify.Watcher, root string) error {
	return filepath.WalkDir(root, func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return w.Add(name)
		}
		return nil
	})
}

func (s *preview) watch(w *fsnotify.Watcher) {
	var rebuild <-chan time.Time
	for {
		select {
		case event, ok := <-w.Events:
			if !ok {
				return
			}
			if event.Has(fsnotify.Create) {
				if err := watchTree(w, event.Name); err != nil && !os.IsNotExist(err) {
					log.Print(err)
				}
			}
			rebuild = time.After(50 * time.Millisecond)
		case err, ok := <-w.Errors:
			if !ok {
				return
			}
			log.Print(err)
		case <-rebuild:
			s.mu.Lock()
			if err := build(); err != nil {
				log.Print(err)
			} else {
				close(s.changed)
				s.changed = make(chan struct{})
			}
			s.mu.Unlock()
		}
	}
}

func dev() error {
	w, err := fsnotify.NewWatcher()
	if err != nil {
		return err
	}
	defer w.Close()
	for _, dir := range []string{"content", "layouts", "static"} {
		if err := watchTree(w, dir); err != nil {
			return err
		}
	}
	if err := build(); err != nil {
		return err
	}
	s := &preview{changed: make(chan struct{})}
	go s.watch(w)
	log.Print("Serving http://127.0.0.1:8080")
	return http.ListenAndServe("127.0.0.1:8080", s)
}
