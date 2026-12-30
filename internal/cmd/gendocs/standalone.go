package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// standalone packages the same index, styles and scripts used by GitHub
// Pages into one file. It works from file:// without a server or a CDN.
func standalone(root string, index *api) ([]byte, error) {
	const page = "ru/reference.html"
	assets := make(map[string]string)
	for _, name := range []string{page, "style.css", "reference.css", "assets/favicon.svg", "assets/logo.svg", "reference-index.js", "reference.js"} {
		b, err := os.ReadFile(filepath.Join(root, "site", name))
		if err != nil {
			return nil, err
		}
		if strings.HasSuffix(name, ".svg") {
			assets[name] = "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString(b)
		} else {
			assets[name] = strings.ReplaceAll(string(b), "\r\n", "\n")
		}
	}
	src := assets[page]
	for _, name := range []string{"assets/favicon.svg", "assets/logo.svg"} {
		src = strings.ReplaceAll(src, "../"+name, assets[name])
	}
	for _, name := range []string{"style.css", "reference.css"} {
		tag := `<link rel="stylesheet" href="../` + name + `">`
		if !strings.Contains(src, tag) {
			return nil, fmt.Errorf("missing stylesheet %s in %s", name, page)
		}
		src = strings.Replace(src, tag, "<style>\n"+assets[name]+"\n</style>", 1)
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
	assets["api-data.js"] = "window.GoFormsAPI = " + string(data) + ";"
	var scripts strings.Builder
	nav := strings.NewReplacer(`href="guide.html"`, `href="#start"`, `href="datagridview.html"`, `href="#DataGridView"`, `href="index.html"`, `href="#home"`)
	for _, name := range []string{"api-data.js", "reference-index.js", "reference.js"} {
		tag := `<script defer src="../` + name + `"></script>`
		if !strings.Contains(src, tag) || strings.Contains(strings.ToLower(assets[name]), "</script") {
			return nil, fmt.Errorf("cannot embed %s", name)
		}
		src = strings.Replace(src, tag, "", 1)
		script := assets[name]
		if name == "reference.js" {
			script = nav.Replace(script)
		}
		scripts.WriteString("<script>\n" + script + "\n</script>\n")
	}
	src = nav.Replace(src)
	if !strings.Contains(src, "</body>") || strings.Contains(src, `src="../`) || strings.Contains(src, `href="../`) {
		return nil, fmt.Errorf("unexpected external asset or incomplete body in %s", page)
	}
	return []byte(strings.Replace(src, "</body>", scripts.String()+"</body>", 1)), nil
}

// Keep a searchable, printable fallback for computers that disallow local
// JavaScript. Only public declarations are listed on each owner page.
func plainReference(a *api) string {
	var out strings.Builder
	out.WriteString(`<noscript><h1>Справочник GoForms</h1><p>JavaScript отключён. Используйте Ctrl+F для поиска по именам и примерам.</p>`)
	write := func(s string) { out.WriteString(html.EscapeString(s)) }
	var names []string
	for name := range a.Types {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		p := a.Types[name]
		out.WriteString("<h2>")
		write(name + " · " + p.About.Title)
		out.WriteString("</h2><p>")
		write(p.About.Use)
		out.WriteString("</p>")
		for _, m := range p.Members {
			out.WriteString("<p><code>")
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
		out.WriteString("<h2>")
		write(ex.Title)
		out.WriteString("</h2><pre><code>")
		write(ex.Code)
		out.WriteString("</code></pre>")
	}
	out.WriteString("</noscript>")
	return out.String()
}
