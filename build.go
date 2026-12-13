package main

import (
	"bytes"
	"fmt"
	"html/template"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/danielledeleo/djot-go"
	"go.yaml.in/yaml/v3"
)

type metadata struct {
	Title, Summary, Date, Slug string
	Draft                      bool
}

// Reject implicit YAML conversions (for example, draft: "true").
func (m *metadata) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind != yaml.MappingNode {
		return fmt.Errorf("expected a frontmatter mapping")
	}
	for i := 0; i < len(node.Content); i += 2 {
		key, value := node.Content[i].Value, node.Content[i+1]
		switch key {
		case "draft":
			if value.ShortTag() != "!!bool" {
				return fmt.Errorf("draft must be a boolean")
			}
		case "date":
			if value.ShortTag() == "!!timestamp" {
				continue
			}
			fallthrough
		case "title", "summary", "slug":
			if value.ShortTag() != "!!str" {
				return fmt.Errorf("%s must be a string", key)
			}
		}
	}
	type plain metadata
	return node.Decode((*plain)(m))
}

type page struct {
	metadata
	Content     template.HTML
	DisplayDate string
	IsPost      bool
	Posts       []page
}

var frontmatter = regexp.MustCompile("(?s)^---\\r?\\n(.*?)\\r?\\n---(?:\\r?\\n|$)")
var postName = regexp.MustCompile("^([0-9]{4}-[0-9]{2}-[0-9]{2})-(.+)\\.dj$")

func readPage(path string) (page, error) {
	src, err := os.ReadFile(path)
	if err != nil {
		return page{}, err
	}
	match := frontmatter.FindSubmatch(src)
	if match == nil {
		return page{}, fmt.Errorf("%s: missing YAML frontmatter", path)
	}
	var p page
	if err := yaml.Unmarshal(match[1], &p.metadata); err != nil {
		return page{}, fmt.Errorf("%s: %w", path, err)
	}
	if strings.TrimSpace(p.Title) == "" {
		return page{}, fmt.Errorf("%s: title required", path)
	}
	// Only repository-authored Djot is trusted as HTML.
	p.Content = template.HTML(djot.RenderHTML(djot.Parse(string(src[len(match[0]):]))))
	return p, nil
}

func collectPosts() ([]page, error) {
	entries, err := os.ReadDir("content/posts")
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var posts []page
	seen := map[string]bool{}
	for _, entry := range entries {
		name := entry.Name()
		if !entry.Type().IsRegular() || !strings.HasSuffix(name, ".dj") {
			continue
		}
		p, err := readPage(filepath.Join("content/posts", name))
		if err != nil {
			return nil, err
		}
		if p.Draft {
			continue
		}
		if m := postName.FindStringSubmatch(name); m != nil {
			if p.Date == "" {
				p.Date = m[1]
			}
			if p.Slug == "" {
				p.Slug = m[2]
			}
		}
		date, err := time.Parse(time.DateOnly, p.Date)
		if err != nil {
			return nil, fmt.Errorf("%s: expected YYYY-MM-DD date, got %q", name, p.Date)
		}
		if !filepath.IsLocal(p.Slug) || p.Slug == "." || strings.ContainsAny(p.Slug, "/\\") || seen[p.Slug] {
			return nil, fmt.Errorf("%s: invalid or duplicate slug %q", name, p.Slug)
		}
		seen[p.Slug] = true
		p.DisplayDate = date.Format("Jan 2, 2006")
		p.IsPost = true
		posts = append(posts, p)
	}
	sort.SliceStable(posts, func(i, j int) bool { return posts[i].Date > posts[j].Date })
	return posts, nil
}

func build() error {
	layouts, err := template.ParseGlob("layouts/*.html")
	if err != nil {
		return err
	}
	home, err := readPage("content/index.dj")
	if err != nil {
		return err
	}
	home.Posts, err = collectPosts()
	if err != nil {
		return err
	}
	if err := os.RemoveAll("html"); err != nil {
		return err
	}
	if err := os.CopyFS("html", os.DirFS("static")); err != nil {
		return err
	}
	for _, p := range append([]page{home}, home.Posts...) {
		dir := "html"
		if p.IsPost {
			dir = filepath.Join(dir, "posts", p.Slug)
		}
		var buf bytes.Buffer
		if err := layouts.ExecuteTemplate(&buf, "base.html", p); err != nil {
			return err
		}
		buf.WriteByte('\n')
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dir, "index.html"), buf.Bytes(), 0644); err != nil {
			return err
		}
	}
	log.Printf("Built %d pages into html/", len(home.Posts)+1)
	return nil
}
