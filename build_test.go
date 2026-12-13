package main

import (
	"os"
	"strings"
	"testing"
)

func TestBuild(t *testing.T) {
	root := t.TempDir()
	if err := os.CopyFS(root+"/layouts", os.DirFS("layouts")); err != nil {
		t.Fatal(err)
	}
	t.Chdir(root)
	for _, dir := range []string{"static", "content/posts"} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	write := func(name, body string) {
		t.Helper()
		if err := os.WriteFile(name, []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
	}
	read := func(name string) string {
		t.Helper()
		b, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	write("static/style.css", "body {}")
	write("content/index.dj", "---\ntitle: Brian Webb\n---\n# About Me\n")
	write("content/posts/2024-03-01-old.dj", "---\ntitle: Older\n---\nOld")
	write("content/posts/new.dj", "---\ntitle: A & B\ndate: 2025-01-02\nslug: new\n---\n*Hi*")
	write("content/posts/draft.dj", "---\ntitle: Hidden\ndraft: true\n---\nSecret")
	if err := build(); err != nil {
		t.Fatal(err)
	}
	home := read("html/index.html")
	for _, want := range []string{`<section id="About-Me">`, `href="/posts/new/"`, `href="/posts/old/"`, "Jan 2, 2025", "A &amp; B"} {
		if !strings.Contains(home, want) {
			t.Errorf("missing %q", want)
		}
	}
	if strings.Contains(home, "Hidden") || strings.Index(home, "/posts/new/") > strings.Index(home, "/posts/old/") {
		t.Error("incorrect post list")
	}
	post := read("html/posts/new/index.html")
	if !strings.Contains(post, "<title>A &amp; B | Brian Webb</title>") || !strings.Contains(post, "<strong>Hi</strong>") {
		t.Error(post)
	}
	if read("html/style.css") != "body {}" {
		t.Error("static file changed")
	}
	write("content/posts/new.dj", "---\ntitle: New\ndraft: true\n---\n")
	if err := build(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat("html/posts/new/index.html"); !os.IsNotExist(err) {
		t.Error("stale post")
	}
	write("content/posts/new.dj", "---\ntitle: New\ndate: 2025-01-02\nslug: ../../escape\n---\n")
	if err := build(); err == nil {
		t.Error("accepted unsafe slug")
	}
}

func TestInvalidFrontmatter(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, fields := range []string{"title: 123", "title: Test\ndraft: \"true\"", "summary: No title", "title: Test\nslug: false"} {
		if err := os.WriteFile("page.dj", []byte("---\n"+fields+"\n---\n"), 0644); err != nil {
			t.Fatal(err)
		}
		if _, err := readPage("page.dj"); err == nil {
			t.Errorf("accepted %q", fields)
		}
	}
}
