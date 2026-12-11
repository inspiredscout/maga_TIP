package httpx

import (
	"example.com/pz12/internal/api"
	"example.com/pz12/internal/core/service"
	"example.com/pz12/internal/http/handlers"
	"example.com/pz12/internal/repo"
	"net/http"
)

type adapter struct{ h handlers.Handler }

func (a adapter) ListNotes(w http.ResponseWriter, r *http.Request, params api.ListNotesParams) {
	a.h.List(w, r)
}
func (a adapter) CreateNote(w http.ResponseWriter, r *http.Request)           { a.h.Create(w, r) }
func (a adapter) GetNote(w http.ResponseWriter, r *http.Request, id int64)    { a.h.Get(w, r) }
func (a adapter) PatchNote(w http.ResponseWriter, r *http.Request, id int64)  { a.h.Patch(w, r) }
func (a adapter) DeleteNote(w http.ResponseWriter, r *http.Request, id int64) { a.h.Delete(w, r) }
func New() http.Handler {
	h := handlers.Handler{Service: service.Notes{Repo: repo.New()}}
	m := http.NewServeMux()
	api.HandlerFromMux(adapter{h}, m)
	m.HandleFunc("GET /docs", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(`<!doctype html><html lang="ru"><head><meta charset="utf-8"><title>Notes API</title><link rel="stylesheet" href="/docs/swagger-ui.css"></head><body><div id="swagger-ui"></div><script src="/docs/swagger-ui-bundle.js"></script><script>window.onload=()=>SwaggerUIBundle({url:'/docs/openapi.yaml',dom_id:'#swagger-ui',deepLinking:true});</script></body></html>`))
	})
	m.HandleFunc("GET /docs/openapi.yaml", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
		_, _ = w.Write([]byte(api.Spec))
	})
	m.HandleFunc("GET /docs/swagger-ui-bundle.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/javascript")
		_, _ = w.Write([]byte(api.Bundle))
	})
	m.HandleFunc("GET /docs/swagger-ui.css", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/css")
		_, _ = w.Write([]byte(api.Style))
	})
	return m
}
