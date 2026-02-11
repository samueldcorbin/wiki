package main

import (
	"bytes"
	"flag"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"regexp"
	"strings"
)

var validPage = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_-]*$`)

var tmpl *template.Template
var cssBytes []byte

type Page struct {
	Title   string
	Content string
}

func main() {
	addr := flag.String("addr", ":8080", "listen address")
	flag.Parse()

	var err error
	tmpl, err = template.ParseFiles("templates/layout.gohtml")
	if err != nil {
		log.Fatal(err)
	}

	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buf, "static-css-main", nil); err != nil {
		log.Fatal(err)
	}
	cssBytes = buf.Bytes()

	http.HandleFunc("/static/style.css", cssHandler)
	http.HandleFunc("/", handler)

	fmt.Printf("wiki listening on %s\n", *addr)
	log.Fatal(http.ListenAndServe(*addr, nil))
}

func cssHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/css; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	w.Write(cssBytes)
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
