package handlers

import (
	"html/template"
	"net/http"
	"time"

	assets "go-web-app"
)

var (
	funcMap = template.FuncMap{
		"year": func() int { return time.Now().Year() },
	}

	// tmpl is parsed once at startup from the embedded templates.
	tmpl = func() *template.Template {
		t, err := template.New("").Funcs(funcMap).ParseFS(assets.Templates, "internal/templates/*.html")
		if err != nil {
			panic("handlers: failed to parse embedded templates: " + err.Error())
		}
		return t
	}()
)

func renderTemplate(w http.ResponseWriter, data map[string]any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tmpl.ExecuteTemplate(w, "layout.html", data); err != nil {
		http.Error(w, "Render error: "+err.Error(), http.StatusInternalServerError)
	}
}

func Index(w http.ResponseWriter, r *http.Request) {
	renderTemplate(w, map[string]any{
		"Title":  "Home",
		"Active": "home",
		"Year":   time.Now().Year(),
	})
}

func About(w http.ResponseWriter, r *http.Request) {
	renderTemplate(w, map[string]any{
		"Title":  "About",
		"Active": "about",
		"Year":   time.Now().Year(),
	})
}

func Health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"status":"ok"}`))
}
