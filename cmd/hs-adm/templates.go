package main

import (
	"fmt"
	"html/template"
	"io/fs"
	"path/filepath"
	"strings"

	"hs-adm/ui"
)

type templateData struct {
	FlashError      string
	FlashSuccess    string
	IsAuthenticated bool
	CurrentUser     string
	CSRFToken       string
	Data            any
	Menu            []perfilMenuView
}

type permissaoView struct {
	Nome    string
	Rotulo  string
	Marcado bool
}

type botaoPaginaView struct {
	Texto  string
	Rotulo string
	Link   string
}

const shellTemplateFile = "html/base.html"

func baseTemplateFile(page string) string {
	switch page {
	case "login.html":
		return "html/base_login.html"
	default:
		return shellTemplateFile
	}
}

func newTemplateCache() (map[string]*template.Template, error) {
	cache := make(map[string]*template.Template)

	pages, err := fs.Glob(ui.Files, "html/pages/*.html")
	if err != nil {
		return nil, err
	}

	for _, page := range pages {
		name := filepath.Base(page)

		ts, err := template.New(name).Funcs(functions).ParseFS(ui.Files,
			baseTemplateFile(name),
			"html/partials/*.html",
			page,
		)
		if err != nil {
			return nil, err
		}
		cache[name] = ts
	}

	return cache, nil
}

var functions = template.FuncMap{
	"rotulo": func(codigo any, descricao string) string {
		return rotuloCodigo(fmt.Sprint(codigo), descricao)
	},
	"permissao": func(nome, rotulo string, marcado bool) permissaoView {
		return permissaoView{nome, rotulo, marcado}
	},
	"botaoPagina": func(texto, rotulo, link string) botaoPaginaView {
		return botaoPaginaView{texto, rotulo, link}
	},
	"userInitial": func(s string) string {
		if s == "" {
			return "?"
		}
		return strings.ToUpper(string([]rune(s)[0]))
	},
}
