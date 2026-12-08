package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMdHref(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"internal md", "arquitectura.md", "arquitectura.html"},
		{"internal md with anchor", "guia/api.md#auth", "guia/api.html#auth"},
		{"external https", "https://example.com/a.md", "https://example.com/a.md"},
		{"mailto", "mailto:dev@example.com", "mailto:dev@example.com"},
		{"anchor only", "#seccion", "#seccion"},
		{"javascript blocked", "javascript:alert(1)", "#"},
		{"javascript mixed case blocked", "  JavaScript:alert(1)", "#"},
		{"data uri blocked", "data:text/html,<script>", "#"},
		{"vbscript blocked", "vbscript:msgbox(1)", "#"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := mdHref(tc.in); got != tc.want {
				t.Errorf("mdHref(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestMermaidInsideCallout(t *testing.T) {
	src := `> [!NOTE]
> Diagrama dentro de un aviso:
> ` + "```mermaid" + `
> flowchart LR
>   A --> B
> ` + "```"

	r := newRenderer()
	out := r.render(src)
	if !r.mermaid {
		t.Fatalf("expected r.mermaid to be true when mermaid block is inside callout")
	}
	if !strings.Contains(out, `<pre class="mermaid">`) {
		t.Errorf("expected mermaid pre block in output, got:\n%s", out)
	}
	if !strings.Contains(out, `class="callout note"`) {
		t.Errorf("expected callout wrapper in output, got:\n%s", out)
	}
}

func TestCheckLinksIgnoresCodeBlocks(t *testing.T) {
	pages := []*page{
		{
			Rel: "index",
			Src: strings.Join([]string{
				"Enlace válido: [Arq](arquitectura.md)",
				"Enlace en inline code: `[roto](no-existe-inline.md)`",
				"```markdown",
				"Ejemplo en bloque de código: [ejemplo](no-existe-fence.md)",
				"```",
				"Enlace externo: [ext](https://example.com/foo.md)",
			}, "\n"),
		},
		{
			Rel: "arquitectura",
			Src: "Enlace real roto: [mal](fantasma.md)",
		},
	}
	known := map[string]bool{"index": true, "arquitectura": true}
	broken := checkLinks(pages, known)
	if len(broken) != 1 {
		t.Fatalf("expected 1 broken link, got %d: %v", len(broken), broken)
	}
	if broken[0] != "arquitectura.md -> fantasma.md" {
		t.Errorf("unexpected broken link: %q", broken[0])
	}
}

func TestRunEndToEnd(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "wiki")
	out := filepath.Join(dir, "site")
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "index.md"), []byte("---\ntitle: Inicio\norder: 0\n---\n# Mi Wiki\n\nVer [Guía](guia.md).\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "guia.md"), []byte("---\ntitle: Guía\norder: 1\n---\n# Guía\n\n## Instalación\n\nTexto.\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := run(src, "", out, "Proyecto", "#5b8a3c", true); err != nil {
		t.Fatalf("run() unexpected error: %v", err)
	}

	for _, rel := range []string{"index.html", "guia.html", "assets/style.css", "assets/app.js", "assets/search-index.js"} {
		if _, err := os.Stat(filepath.Join(out, rel)); err != nil {
			t.Errorf("expected output file %s to exist: %v", rel, err)
		}
	}

	indexHTML, err := os.ReadFile(filepath.Join(out, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(indexHTML), `href="guia.html"`) {
		t.Errorf("expected .md link converted to .html in index.html")
	}

	// Enlace roto en modo estricto debe fallar.
	if err := os.WriteFile(filepath.Join(src, "guia.md"), []byte("# Guía\n\n[Roto](inexistente.md)\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := run(src, "", out, "Proyecto", "#5b8a3c", true); err == nil {
		t.Fatalf("expected error in strict mode with broken link")
	}
}

func TestRunPortalWithExtras(t *testing.T) {
	dir := t.TempDir()
	write := func(rel, content string) string {
		p := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	write("wiki/index.md", "---\ntitle: Inicio\norder: 0\n---\n# Portal\n")
	write("arch/brief.md", "---\ntitle: Brief de arquitectura\norder: 1\n---\n# Brief\n")
	write("adr/0001-db.md", "---\ntitle: \"ADR 0001: Base de datos\"\norder: 1\n---\n# ADR 0001\n")
	lessonsFile := write("lessons.md", "---\ntitle: Aprendizajes\norder: 1\n---\n# Aprendizajes\n\n- Lección uno.\n")

	out := filepath.Join(dir, "site")
	extra := strings.Join([]string{
		"architecture=" + filepath.Join(dir, "arch"),
		"adr=" + filepath.Join(dir, "adr"),
		"aprendizajes=" + lessonsFile,
		"opcional=" + filepath.Join(dir, "no-existe"),
	}, ",")

	if err := run(filepath.Join(dir, "wiki"), extra, out, "Portal", "#5b8a3c", true); err != nil {
		t.Fatalf("run() with extras error: %v", err)
	}

	for _, rel := range []string{
		"index.html",
		"architecture/brief.html",
		"adr/0001-db.html",
		"aprendizajes/lessons.html",
	} {
		if _, err := os.Stat(filepath.Join(out, rel)); err != nil {
			t.Errorf("expected portal file %s to exist: %v", rel, err)
		}
	}

	idx, err := os.ReadFile(filepath.Join(out, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	for _, label := range []string{"Arquitectura", "ADRs", "Aprendizajes"} {
		if !strings.Contains(string(idx), label) {
			t.Errorf("expected nav group %q in index.html", label)
		}
	}
}
