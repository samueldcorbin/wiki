package main

import (
	"flag"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"regexp"
	"strings"

	templatestatic "github.com/samueldcorbin/go-template-static"
)

var validPage = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_-]*$`)

var tmpl *template.Template

type Page struct {
	Title   string
	Content string
}

func main() {
	addr := flag.String("addr", ":8080", "listen address")
	flag.Parse()

	base, err := template.ParseFiles("templates/layout.gohtml")
	if err != nil {
		log.Fatal(err)
	}

	tmpl, err = templatestatic.Parse(base, nil, "./static", "/static")
	if err != nil {
		log.Fatal(err)
	}

	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("./static"))))
	http.HandleFunc("/", handler)

	fmt.Printf("wiki listening on %s\n", *addr)
	log.Fatal(http.ListenAndServe(*addr, nil))
}

func handler(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path

	if path == "/" {
		http.Redirect(w, r, "/index", http.StatusFound)
		return
	}

	name := strings.TrimPrefix(path, "/")

	if !validPage.MatchString(name) {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	data, err := os.ReadFile("content/" + name + ".md")
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	page := Page{
		Title:   name,
		Content: string(data),
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tmpl.Execute(w, page); err != nil {
		log.Printf("template error: %v", err)
	}
}
