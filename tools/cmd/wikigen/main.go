// wikigen genera una web estática (HTML) a partir de los .md de docs/wiki.
// Solo usa la biblioteca estándar. Ver README.md del repo.
package main

import (
	"embed"
	"encoding/json"
	"flag"
	"fmt"
	"html/template"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

//go:embed assets/*
var assets embed.FS

type page struct {
	Rel      string // ruta relativa al origen, con /, sin extensión: "api/auth"
	Title    string
	H1       string
	Order    int
	HasOrder bool
	Group    string
	Body     template.HTML
	Plain    string
	TOC      []heading
	Mermaid  bool
	Src      string
}

type navGroup struct {
	Name  string
	Pages []navItem
}

type navItem struct {
	Title string
	URL   string
	Rel   string
}

type pageData struct {
	SiteTitle string
	Title     string
	Root      string
	Accent    string
	Nav       []navGroup
	Current   string
	Content   template.HTML
	TOC       []heading
	Mermaid   bool
	Built     string
}

const defaultExtras = "architecture=docs/architecture,adr=docs/adr,aprendizajes=docs/lessons.md"

func main() {
	src := flag.String("src", "docs/wiki", "carpeta con los .md (relativa a la raíz del repo)")
	extra := flag.String("extra", defaultExtras, "fuentes extra separadas por coma en formato grupo=ruta (directorio o .md)")
	out := flag.String("out", "site", "carpeta de salida (relativa a la raíz del repo)")
	title := flag.String("title", "", "título del sitio (por defecto, el del index.md)")
	accent := flag.String("accent", "#5b8a3c", "color de acento (CSS)")
	strict := flag.Bool("strict", false, "fallar si hay enlaces internos rotos")
	flag.Parse()

	if err := run(*src, *extra, *out, *title, *accent, *strict); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

// findRoot sube desde el directorio actual hasta encontrar AGENTS.md o .git.
func findRoot() string {
	wd, err := os.Getwd()
	if err != nil {
		return "."
	}
	for d := wd; ; d = filepath.Dir(d) {
		for _, m := range []string{"AGENTS.md", ".git"} {
			if _, err := os.Stat(filepath.Join(d, m)); err == nil {
				return d
			}
		}
		if filepath.Dir(d) == d {
			return wd
		}
	}
}

func resolve(root, p string) string {
	if filepath.IsAbs(p) {
		return p
	}
	return filepath.Join(root, p)
}

func run(srcDir, extraSpec, outDir, siteTitle, accent string, strict bool) error {
	root := findRoot()
	srcDir, outDir = resolve(root, srcDir), resolve(root, outDir)
	pages, err := loadPages(srcDir)
	if err != nil {
		return err
	}
	extraPages, err := loadExtras(root, extraSpec)
	if err != nil {
		return err
	}
	pages = append(pages, extraPages...)
	sortPages(pages)
	if len(pages) == 0 {
		return fmt.Errorf("no hay ficheros .md en %s", srcDir)
	}
	if siteTitle == "" {
		siteTitle = "Wiki"
		for _, p := range pages {
			if p.Rel == "index" {
				siteTitle = p.Title
				if p.H1 != "" {
					siteTitle = p.H1
				}
			}
		}
	}

	known := map[string]bool{}
	for _, p := range pages {
		known[p.Rel] = true
	}
	broken := checkLinks(pages, known)
	for _, b := range broken {
		fmt.Fprintln(os.Stderr, "aviso: enlace roto:", b)
	}
	if strict && len(broken) > 0 {
		return fmt.Errorf("%d enlaces rotos", len(broken))
	}

	if err := os.RemoveAll(outDir); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(outDir, "assets"), 0o755); err != nil {
		return err
	}
	for _, f := range []string{"style.css", "app.js"} {
		data, _ := assets.ReadFile("assets/" + f)
		if err := os.WriteFile(filepath.Join(outDir, "assets", f), data, 0o644); err != nil {
			return err
		}
	}
	// Copiar recursos no-md (imágenes, etc.) manteniendo estructura.
	if err := copyStatic(srcDir, outDir); err != nil {
		return err
	}

	tpl, err := template.ParseFS(assets, "assets/page.html")
	if err != nil {
		return err
	}
	nav := buildNav(pages)
	built := time.Now().Format("2006-01-02 15:04")

	type searchEntry struct {
		Title string `json:"t"`
		URL   string `json:"u"`
		Text  string `json:"x"`
	}
	var index []searchEntry

	for _, p := range pages {
		depth := strings.Count(p.Rel, "/")
		root := strings.Repeat("../", depth)
		file := filepath.Join(outDir, filepath.FromSlash(p.Rel)+".html")
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			return err
		}
		f, err := os.Create(file)
		if err != nil {
			return err
		}
		data := pageData{
			SiteTitle: siteTitle, Title: p.Title, Root: root, Accent: accent,
			Nav: nav, Current: p.Rel, Content: p.Body, TOC: tocFor(p.TOC),
			Mermaid: p.Mermaid, Built: built,
		}
		err = tpl.Execute(f, data)
		f.Close()
		if err != nil {
			return err
		}
		text := p.Plain
		if len(text) > 4000 {
			text = text[:4000]
		}
		index = append(index, searchEntry{p.Title, p.Rel + ".html", text})
	}

	js, _ := json.Marshal(index)
	idx := "window.WIKI_INDEX=" + string(js) + ";\n"
	if err := os.WriteFile(filepath.Join(outDir, "assets", "search-index.js"), []byte(idx), 0o644); err != nil {
		return err
	}

	fmt.Printf("wiki generada: %d páginas en %s/\n", len(pages), outDir)
	return nil
}

var reFront = regexp.MustCompile(`(?s)\A---\n(.*?)\n---\n?`)

func loadPage(p, rel, group string) (*page, error) {
	raw, err := os.ReadFile(p)
	if err != nil {
		return nil, err
	}
	pg := &page{Rel: rel, Src: string(raw)}
	body := strings.ReplaceAll(string(raw), "\r\n", "\n")
	if m := reFront.FindStringSubmatch(body); m != nil {
		body = body[len(m[0]):]
		for _, l := range strings.Split(m[1], "\n") {
			k, v, ok := strings.Cut(l, ":")
			if !ok {
				continue
			}
			v = strings.Trim(strings.TrimSpace(v), `"'`)
			switch strings.TrimSpace(k) {
			case "title":
				pg.Title = v
			case "order":
				if n, err := strconv.Atoi(v); err == nil {
					pg.Order, pg.HasOrder = n, true
				}
			}
		}
	}
	r := newRenderer()
	html := r.render(body)
	pg.Body = template.HTML(html)
	pg.Plain = plainText(html)
	pg.TOC = r.headings
	pg.Mermaid = r.mermaid
	for _, h := range r.headings {
		if h.Level == 1 {
			pg.H1 = h.Text
			break
		}
	}
	if pg.Title == "" {
		pg.Title = pg.H1
	}
	if pg.Title == "" {
		pg.Title = path.Base(rel)
	}
	pg.Group = group
	return pg, nil
}

func loadPages(srcDir string) ([]*page, error) {
	var pages []*page
	err := filepath.WalkDir(srcDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(strings.ToLower(d.Name()), ".md") {
			return nil
		}
		rel, _ := filepath.Rel(srcDir, p)
		rel = strings.TrimSuffix(filepath.ToSlash(rel), ".md")
		group := path.Dir(rel)
		if group == "." {
			group = ""
		}
		pg, err := loadPage(p, rel, group)
		if err != nil {
			return err
		}
		pages = append(pages, pg)
		return nil
	})
	return pages, err
}

func loadExtras(root, spec string) ([]*page, error) {
	if strings.TrimSpace(spec) == "" {
		return nil, nil
	}
	var pages []*page
	for _, item := range strings.Split(spec, ",") {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		group, rawPath, ok := strings.Cut(item, "=")
		if !ok {
			return nil, fmt.Errorf("formato inválido en -extra %q (usa grupo=ruta)", item)
		}
		group = strings.Trim(strings.TrimSpace(group), "/")
		target := resolve(root, strings.TrimSpace(rawPath))
		info, err := os.Stat(target)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, err
		}
		if !info.IsDir() {
			if !strings.HasSuffix(strings.ToLower(info.Name()), ".md") {
				continue
			}
			base := strings.TrimSuffix(info.Name(), filepath.Ext(info.Name()))
			rel := path.Join(group, base)
			pg, err := loadPage(target, rel, group)
			if err != nil {
				return nil, err
			}
			pages = append(pages, pg)
			continue
		}
		err = filepath.WalkDir(target, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() || !strings.HasSuffix(strings.ToLower(d.Name()), ".md") {
				return nil
			}
			rel, _ := filepath.Rel(target, p)
			rel = path.Join(group, strings.TrimSuffix(filepath.ToSlash(rel), ".md"))
			pg, err := loadPage(p, rel, group)
			if err != nil {
				return err
			}
			pages = append(pages, pg)
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return pages, nil
}

func groupRank(g string) int {
	switch g {
	case "":
		return 0
	case "architecture":
		return 1
	case "adr":
		return 2
	case "aprendizajes":
		return 3
	default:
		return 4
	}
}

func groupLabel(g string) string {
	switch g {
	case "":
		return ""
	case "architecture":
		return "Arquitectura"
	case "adr":
		return "ADRs"
	case "aprendizajes":
		return "Aprendizajes"
	default:
		return strings.ToUpper(g[:1]) + strings.ReplaceAll(g[1:], "-", " ")
	}
}

func sortPages(pages []*page) {
	sort.SliceStable(pages, func(i, j int) bool {
		a, b := pages[i], pages[j]
		if a.Group != b.Group {
			ra, rb := groupRank(a.Group), groupRank(b.Group)
			if ra != rb {
				return ra < rb
			}
			return a.Group < b.Group
		}
		if a.HasOrder != b.HasOrder {
			return a.HasOrder
		}
		if a.Order != b.Order {
			return a.Order < b.Order
		}
		return strings.ToLower(a.Title) < strings.ToLower(b.Title)
	})
}

func buildNav(pages []*page) []navGroup {
	var groups []navGroup
	idx := map[string]int{}
	for _, p := range pages {
		i, ok := idx[p.Group]
		if !ok {
			groups = append(groups, navGroup{Name: groupLabel(p.Group)})
			i = len(groups) - 1
			idx[p.Group] = i
		}
		groups[i].Pages = append(groups[i].Pages, navItem{Title: p.Title, URL: p.Rel + ".html", Rel: p.Rel})
	}
	return groups
}

// tocFor deja solo h2 y h3 para el índice lateral.
func tocFor(hs []heading) []heading {
	var out []heading
	for _, h := range hs {
		if h.Level == 2 || h.Level == 3 {
			out = append(out, h)
		}
	}
	return out
}

var reMDLink = regexp.MustCompile(`\]\(([^)\s#]+\.md)(#[^)\s]*)?\)`)

// stripCodeBlocks elimina bloques de código con valla y código en línea para evitar
// falsos positivos al comprobar enlaces internos.
func stripCodeBlocks(src string) string {
	lines := strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n")
	var out []string
	inFence := false
	for _, l := range lines {
		if reFence.MatchString(l) {
			inFence = !inFence
			continue
		}
		if !inFence {
			out = append(out, reCodeSpan.ReplaceAllString(l, ""))
		}
	}
	return strings.Join(out, "\n")
}

func checkLinks(pages []*page, known map[string]bool) []string {
	var broken []string
	for _, p := range pages {
		clean := stripCodeBlocks(p.Src)
		for _, m := range reMDLink.FindAllStringSubmatch(clean, -1) {
			target := m[1]
			if strings.Contains(target, "://") {
				continue
			}
			resolved := path.Clean(path.Join(path.Dir(p.Rel), strings.TrimSuffix(target, ".md")))
			if !known[resolved] {
				broken = append(broken, fmt.Sprintf("%s.md -> %s", p.Rel, target))
			}
		}
	}
	return broken
}

func copyStatic(srcDir, outDir string) error {
	return filepath.WalkDir(srcDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || strings.HasSuffix(strings.ToLower(d.Name()), ".md") {
			return err
		}
		rel, _ := filepath.Rel(srcDir, p)
		dst := filepath.Join(outDir, rel)
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(dst, data, 0o644)
	})
}
