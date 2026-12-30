package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// standalone packages the same index, styles and scripts used by GitHub
// Pages into one file. It works from file:// without a server or a CDN.
func standalone(root string, index *api) ([]byte, error) {
	page, prefix, dataset := "ru/reference.html", "../", "api-data.js"
	if index.Language == "en" {
		page, prefix, dataset = "reference.html", "", "api-en.js"
	}
	read := func(name string) (string, error) {
		data, err := os.ReadFile(filepath.Join(root, "site", name))
		if err != nil {
			return "", err
		}
		return strings.ReplaceAll(string(data), "\r\n", "\n"), nil
	}
	src, err := read(page)
	if err != nil {
		return nil, err
	}
	// A standalone file has no site root or sibling language directory.
	src = regexp.MustCompile("(?m)^ +<a class=\"download\"[^>]*>[^<]*</a>\\n").ReplaceAllString(src, "")
	src = regexp.MustCompile("(?m)^ +<a id=\"language\"[^>]*>[^<]*</a>\\n").ReplaceAllString(src, "")
	src = regexp.MustCompile(`href="(?:\.\./|en/)?index\.html"`).ReplaceAllString(src, `href="#home"`)
	img := regexp.MustCompile(`(?:href|src)="(` + regexp.QuoteMeta(prefix) + `assets/([a-zA-Z0-9_-]+\.(svg|png|jpg)))"`)
	mime := map[string]string{"svg": "image/svg+xml", "jpg": "image/jpeg", "png": "image/png"}
	// Resolve only files named in the document. Never follow paths outside assets.
	replacements := []string{}
	for _, m := range img.FindAllStringSubmatch(src, -1) {
		b, err := os.ReadFile(filepath.Join(root, "site", "assets", m[2]))
		if err != nil {
			return nil, err
		}
		replacements = append(replacements, `"`+m[1]+`"`, `"data:`+mime[m[3]]+";base64,"+base64.StdEncoding.EncodeToString(b)+`"`)
	}
	src = strings.NewReplacer(replacements...).Replace(src)
	for _, name := range []string{"style.css", "guide.css", "reference.css"} {
		tag := `<link rel="stylesheet" href="` + prefix + name + `">`
		if !strings.Contains(src, tag) {
			return nil, fmt.Errorf("missing stylesheet %s in %s", name, page)
		}
		css, err := read(name)
		if err != nil {
			return nil, err
		}
		src = strings.Replace(src, tag, "<style>\n"+css+"\n</style>", 1)
	}
	start, end := strings.Index(src, "<noscript>"), strings.Index(src, "</noscript>")
	if start < 0 || end < start {
		return nil, fmt.Errorf("missing noscript content in %s", page)
	}
	src = src[:start] + plainReference(index) + src[end+len("</noscript>"):]

	// Marshal with HTML escaping so even Go source containing a literal
	// closing script tag cannot terminate this inline data block.
	data, err := json.Marshal(index)
	if err != nil {
		return nil, err
	}
	var scripts strings.Builder
	for _, name := range []string{dataset, "reference-index.js", "reference.js"} {
		tag := `<script defer src="` + prefix + name + `"></script>`
		var script string
		if name == dataset {
			script = "window.GoFormsAPI = " + string(data) + ";"
		} else {
			script, err = read(name)
			if err != nil {
				return nil, err
			}
		}
		if !strings.Contains(src, tag) || strings.Contains(strings.ToLower(script), "</script") {
			return nil, fmt.Errorf("cannot embed %s", name)
		}
		src = strings.Replace(src, tag, "", 1)
		scripts.WriteString("<script>\n" + script + "\n</script>\n")
	}
	if !strings.Contains(src, "</body>") || strings.Contains(src, `src="../`) || strings.Contains(src, `src="assets/`) || strings.Contains(src, `href="../`) {
		return nil, fmt.Errorf("unexpected external asset or incomplete body in %s", page)
	}
	return []byte(strings.Replace(src, "</body>", scripts.String()+"</body>", 1)), nil
}

// Keep a searchable, printable fallback for computers that disallow local
// JavaScript. Only public declarations are listed on each owner page.
func plainReference(a *api) string {
	var out strings.Builder
	if a.Language == "en" {
		out.WriteString(`<noscript><p>JavaScript is off. Press Ctrl+F to search for names and examples.</p>`)
	} else {
		out.WriteString(`<noscript><p>JavaScript отключён. Используйте Ctrl+F для поиска по именам и примерам.</p>`)
	}
	write := func(s string) { out.WriteString(html.EscapeString(s)) }
	var names []string
	for name := range a.Types {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		p := a.Types[name]
		out.WriteString(`<h2 id="` + html.EscapeString(name) + `">`)
		write(name + " · " + p.About.Title)
		out.WriteString("</h2><p>")
		write(p.About.Use)
		out.WriteString("</p>")
		for _, m := range p.Members {
			out.WriteString(`<p id="` + html.EscapeString(name+"."+m.Name) + `"><code>`)
			write(name + "." + m.Signature)
			out.WriteString("</code><br>")
			write(m.Description)
			out.WriteString("</p>")
		}
	}
	names = nil
	for name := range a.Examples {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		ex := a.Examples[name]
		out.WriteString(`<h2 id="recipe/` + html.EscapeString(name) + `">`)
		write(ex.Title)
		out.WriteString("</h2><pre><code>")
		write(ex.Code)
		out.WriteString("</code></pre>")
	}
	out.WriteString("</noscript>")
	return out.String()
}
