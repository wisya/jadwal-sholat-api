package handler

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"net/url"
	"strings"

	"github.com/wisya/jadwal-sholat-api/docs"
)

// ServeOpenAPI mengirimkan file openapi.json.
func ServeOpenAPI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write(docs.OpenAPIJSON)
}

//go:embed docs.html
var docsTemplate string

type parameter struct {
	Name, In, Description string
	Required              bool
	Example               any
}

func exampleURL(path string, params []parameter) string {
	query := url.Values{}
	for _, p := range params {
		if p.Example == nil {
			continue
		}
		value := fmt.Sprint(p.Example)
		switch p.In {
		case "path":
			path = strings.ReplaceAll(path, "{"+p.Name+"}", url.PathEscape(value))
		case "query":
			query.Set(p.Name, value)
		}
	}
	if len(query) > 0 {
		path += "?" + query.Encode()
	}
	return "/api/v1" + path
}

// Render sekali saat startup dari spesifikasi yang disertakan dalam binary.
var docsPage = renderDocs()

func renderDocs() []byte {
	var spec struct {
		Info  struct{ Title, Version string }
		Paths map[string]struct {
			Get struct {
				Summary, Description string
				Parameters           []parameter
				Responses            map[string]struct {
					Description string
					Content     map[string]struct{ Example json.RawMessage }
				}
			}
		}
	}
	if err := json.Unmarshal(docs.OpenAPIJSON, &spec); err != nil {
		panic(err)
	}
	funcs := template.FuncMap{"exampleURL": exampleURL, "pretty": func(raw json.RawMessage) string {
		var out bytes.Buffer
		if err := json.Indent(&out, raw, "", "  "); err != nil {
			return string(raw)
		}
		return out.String()
	}}
	tmpl := template.Must(template.New("docs").Funcs(funcs).Parse(docsTemplate))
	var page bytes.Buffer
	if err := tmpl.Execute(&page, spec); err != nil {
		panic(err)
	}
	return page.Bytes()
}

func ServeDocs(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Write(docsPage)
}
