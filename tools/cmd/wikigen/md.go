package main

import (
	"fmt"
	"html"
	"regexp"
	"strconv"
	"strings"
)

// Renderer de Markdown mínimo, solo con la biblioteca estándar.
// Soporta: encabezados, párrafos, listas (anidadas, tareas), código con valla,
// tablas, citas, avisos (> [!NOTE]), reglas horizontales y estilos en línea.

type heading struct {
	Level int
	ID    string
	Text  string
}

type mdRenderer struct {
	headings []heading
	ids      map[string]int
	mermaid  bool
}

func newRenderer() *mdRenderer {
	return &mdRenderer{ids: map[string]int{}}
}

var (
	reFence     = regexp.MustCompile("^\\s*```\\s*([\\w+-]*)\\s*$")
	reHeading   = regexp.MustCompile(`^(#{1,6})\s+(.*?)\s*#*\s*$`)
	reHR        = regexp.MustCompile(`^\s*(-{3,}|\*{3,}|_{3,})\s*$`)
	reListItem  = regexp.MustCompile(`^(\s*)([-*+]|\d+[.)])\s+(.*)$`)
	reTableSep  = regexp.MustCompile(`^\s*\|?\s*:?-+:?\s*(\|\s*:?-+:?\s*)*\|?\s*$`)
	reCallout   = regexp.MustCompile(`^\[!(NOTE|TIP|WARNING|IMPORTANT|CAUTION)\]\s*$`)
	reTask      = regexp.MustCompile(`^\[( |x|X)\]\s+(.*)$`)
	reCodeSpan  = regexp.MustCompile("`([^`]+)`")
	reImage     = regexp.MustCompile(`!\[([^\]]*)\]\(([^)\s]+)\)`)
	reLink      = regexp.MustCompile(`\[([^\]]+)\]\(([^)\s]+)\)`)
	reBold      = regexp.MustCompile(`\*\*(.+?)\*\*`)
	reItalic    = regexp.MustCompile(`(^|[^*\w])\*([^*\s][^*]*?)\*($|[^*\w])`)
	reStrike    = regexp.MustCompile(`~~(.+?)~~`)
	reRestore   = regexp.MustCompile("\x00(\\d+)\x00")
	reNonSlug   = regexp.MustCompile(`[^\p{L}\p{N}]+`)
	reStripTags = regexp.MustCompile(`<[^>]*>`)
)

func (r *mdRenderer) render(src string) string {
	lines := strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n")
	var out strings.Builder
	i := 0
	for i < len(lines) {
		line := lines[i]
		switch {
		case strings.TrimSpace(line) == "":
			i++

		case reFence.MatchString(line):
			lang := reFence.FindStringSubmatch(line)[1]
			i++
			var code []string
			for i < len(lines) && !reFence.MatchString(lines[i]) {
				code = append(code, lines[i])
				i++
			}
			i++ // cierre
			body := html.EscapeString(strings.Join(code, "\n"))
			if lang == "mermaid" {
				r.mermaid = true
				fmt.Fprintf(&out, "<pre class=\"mermaid\">%s</pre>\n", body)
			} else {
				cls := ""
				if lang != "" {
					cls = fmt.Sprintf(" class=\"language-%s\"", lang)
				}
				fmt.Fprintf(&out, "<div class=\"codeblock\"><span class=\"lang\">%s</span><pre><code%s>%s</code></pre></div>\n", html.EscapeString(lang), cls, body)
			}

		case reHeading.MatchString(line):
			m := reHeading.FindStringSubmatch(line)
			level := len(m[1])
			text := strings.TrimSpace(m[2])
			id := r.uniqueID(text)
			r.headings = append(r.headings, heading{level, id, stripInline(text)})
			fmt.Fprintf(&out, "<h%d id=\"%s\"><a class=\"anchor\" href=\"#%s\">#</a>%s</h%d>\n", level, id, id, inline(text), level)
			i++

		case reHR.MatchString(line):
			out.WriteString("<hr>\n")
			i++

		case isTableStart(lines, i):
			var n int
			out.WriteString(renderTable(lines[i:], &n))
			i += n

		case strings.HasPrefix(strings.TrimSpace(line), ">"):
			var quote []string
			for i < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[i]), ">") {
				l := strings.TrimSpace(lines[i])
				l = strings.TrimPrefix(l, ">")
				l = strings.TrimPrefix(l, " ")
				quote = append(quote, l)
				i++
			}
			if m := reCallout.FindStringSubmatch(strings.TrimSpace(quote[0])); m != nil {
				kind := strings.ToLower(m[1])
				inner := r.sub(strings.Join(quote[1:], "\n"))
				fmt.Fprintf(&out, "<div class=\"callout %s\"><div class=\"callout-title\">%s</div>%s</div>\n", kind, calloutTitle(kind), inner)
			} else {
				fmt.Fprintf(&out, "<blockquote>%s</blockquote>\n", r.sub(strings.Join(quote, "\n")))
			}

		case reListItem.MatchString(line):
			var n int
			out.WriteString(renderList(lines[i:], &n))
			i += n

		default:
			var para []string
			for i < len(lines) && strings.TrimSpace(lines[i]) != "" && !startsBlock(lines, i) {
				para = append(para, strings.TrimSpace(lines[i]))
				i++
			}
			fmt.Fprintf(&out, "<p>%s</p>\n", inline(strings.Join(para, " ")))
		}
	}
	return out.String()
}

// sub renderiza contenido anidado compartiendo estado de encabezados no;
// los ids no se registran para evitar duplicados en el índice.
func (r *mdRenderer) sub(src string) string {
	s := newRenderer()
	out := s.render(src)
	if s.mermaid {
		r.mermaid = true
	}
	return out
}

func startsBlock(lines []string, i int) bool {
	l := lines[i]
	return reFence.MatchString(l) || reHeading.MatchString(l) || reHR.MatchString(l) ||
		strings.HasPrefix(strings.TrimSpace(l), ">") || reListItem.MatchString(l) || isTableStart(lines, i)
}

func calloutTitle(kind string) string {
	switch kind {
	case "tip":
		return "Consejo"
	case "warning":
		return "Atención"
	case "important":
		return "Importante"
	case "caution":
		return "Cuidado"
	}
	return "Nota"
}

func (r *mdRenderer) uniqueID(text string) string {
	base := strings.Trim(reNonSlug.ReplaceAllString(strings.ToLower(stripInline(text)), "-"), "-")
	if base == "" {
		base = "seccion"
	}
	n := r.ids[base]
	r.ids[base] = n + 1
	if n == 0 {
		return base
	}
	return base + "-" + strconv.Itoa(n)
}

func isTableStart(lines []string, i int) bool {
	return i+1 < len(lines) && strings.Contains(lines[i], "|") && strings.Contains(lines[i+1], "|") && reTableSep.MatchString(lines[i+1])
}

func splitRow(l string) []string {
	l = strings.TrimSpace(l)
	l = strings.TrimPrefix(l, "|")
	l = strings.TrimSuffix(l, "|")
	l = strings.ReplaceAll(l, `\|`, "\x01")
	parts := strings.Split(l, "|")
	for k := range parts {
		parts[k] = strings.TrimSpace(strings.ReplaceAll(parts[k], "\x01", "|"))
	}
	return parts
}

func renderTable(lines []string, consumed *int) string {
	head := splitRow(lines[0])
	aligns := splitRow(lines[1])
	var b strings.Builder
	b.WriteString("<div class=\"table-wrap\"><table>\n<thead><tr>")
	for k, h := range head {
		fmt.Fprintf(&b, "<th%s>%s</th>", alignAttr(aligns, k), inline(h))
	}
	b.WriteString("</tr></thead>\n<tbody>\n")
	n := 2
	for n < len(lines) && strings.Contains(lines[n], "|") && strings.TrimSpace(lines[n]) != "" {
		cells := splitRow(lines[n])
		b.WriteString("<tr>")
		for k := range head {
			c := ""
			if k < len(cells) {
				c = cells[k]
			}
			fmt.Fprintf(&b, "<td%s>%s</td>", alignAttr(aligns, k), inline(c))
		}
		b.WriteString("</tr>\n")
		n++
	}
	b.WriteString("</tbody></table></div>\n")
	*consumed = n
	return b.String()
}

func alignAttr(aligns []string, k int) string {
	if k >= len(aligns) {
		return ""
	}
	a := aligns[k]
	switch {
	case strings.HasPrefix(a, ":") && strings.HasSuffix(a, ":"):
		return ` style="text-align:center"`
	case strings.HasSuffix(a, ":"):
		return ` style="text-align:right"`
	}
	return ""
}

func isOrdered(marker string) bool {
	return marker[0] >= '0' && marker[0] <= '9'
}

func indentOf(s string) int {
	n := 0
	for _, c := range s {
		if c == ' ' {
			n++
		} else if c == '\t' {
			n += 4
		} else {
			break
		}
	}
	return n
}

// renderList consume líneas de lista (con anidación por sangría).
func renderList(lines []string, consumed *int) string {
	first := reListItem.FindStringSubmatch(lines[0])
	base := indentOf(first[1])
	ordered := isOrdered(first[2])
	tag := "ul"
	if ordered {
		tag = "ol"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "<%s>\n", tag)
	i := 0
	for i < len(lines) {
		m := reListItem.FindStringSubmatch(lines[i])
		if m == nil {
			break
		}
		ind := indentOf(m[1])
		if ind < base {
			break
		}
		if ind > base {
			// sublista: la gestiona el elemento anterior
			break
		}
		if isOrdered(m[2]) != ordered {
			break // cambia el tipo de lista: empieza otra
		}
		text := m[3]
		i++
		var extra []string
		var nested string
		for i < len(lines) {
			if strings.TrimSpace(lines[i]) == "" {
				break
			}
			nm := reListItem.FindStringSubmatch(lines[i])
			if nm != nil {
				if indentOf(nm[1]) > base {
					var n int
					nested += renderList(lines[i:], &n)
					i += n
					continue
				}
				break
			}
			if indentOf(lines[i]) > base {
				extra = append(extra, strings.TrimSpace(lines[i]))
				i++
				continue
			}
			break
		}
		if len(extra) > 0 {
			text += " " + strings.Join(extra, " ")
		}
		cls := ""
		if t := reTask.FindStringSubmatch(text); t != nil {
			checked := ""
			if t[1] != " " {
				checked = " checked"
			}
			text = fmt.Sprintf("<input type=\"checkbox\" disabled%s> %s", checked, inline(t[2]))
			cls = " class=\"task\""
			fmt.Fprintf(&b, "<li%s>%s%s</li>\n", cls, text, nested)
			continue
		}
		fmt.Fprintf(&b, "<li>%s%s</li>\n", inline(text), nested)
	}
	fmt.Fprintf(&b, "</%s>\n", tag)
	*consumed = i
	return b.String()
}

func stripInline(s string) string {
	s = reCodeSpan.ReplaceAllString(s, "$1")
	s = reImage.ReplaceAllString(s, "$1")
	s = reLink.ReplaceAllString(s, "$1")
	s = strings.NewReplacer("**", "", "~~", "").Replace(s)
	return s
}

func inline(s string) string {
	var codes []string
	s = reCodeSpan.ReplaceAllStringFunc(s, func(m string) string {
		codes = append(codes, "<code>"+html.EscapeString(m[1:len(m)-1])+"</code>")
		return "\x00" + strconv.Itoa(len(codes)-1) + "\x00"
	})
	s = html.EscapeString(s)
	s = reImage.ReplaceAllString(s, `<img src="$2" alt="$1" loading="lazy">`)
	s = reLink.ReplaceAllStringFunc(s, func(m string) string {
		p := reLink.FindStringSubmatch(m)
		return fmt.Sprintf(`<a href="%s">%s</a>`, mdHref(p[2]), p[1])
	})
	s = reBold.ReplaceAllString(s, "<strong>$1</strong>")
	s = reItalic.ReplaceAllString(s, "$1<em>$2</em>$3")
	s = reStrike.ReplaceAllString(s, "<del>$1</del>")
	s = reRestore.ReplaceAllStringFunc(s, func(m string) string {
		idx, _ := strconv.Atoi(strings.Trim(m, "\x00"))
		return codes[idx]
	})
	return s
}

// mdHref convierte enlaces internos a .md en enlaces a .html y bloquea esquemas peligrosos.
func mdHref(href string) string {
	lower := strings.ToLower(strings.TrimSpace(href))
	if strings.HasPrefix(lower, "javascript:") || strings.HasPrefix(lower, "vbscript:") || strings.HasPrefix(lower, "data:") {
		return "#"
	}
	if strings.Contains(href, "://") || strings.HasPrefix(href, "mailto:") || strings.HasPrefix(href, "#") {
		return href
	}
	path, frag := href, ""
	if k := strings.Index(href, "#"); k >= 0 {
		path, frag = href[:k], href[k:]
	}
	if strings.HasSuffix(path, ".md") {
		path = strings.TrimSuffix(path, ".md") + ".html"
	}
	return path + frag
}

func plainText(htmlStr string) string {
	t := reStripTags.ReplaceAllString(htmlStr, " ")
	t = html.UnescapeString(t)
	return strings.Join(strings.Fields(t), " ")
}
