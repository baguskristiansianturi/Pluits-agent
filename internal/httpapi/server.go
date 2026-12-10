package httpapi

import (
	"crypto/subtle"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/baguskristiansianturi/Pluits-agent/internal/store"
)

type Server struct { ownerToken string; store *store.Store }
func New(token string, repo *store.Store) http.Handler {
	s := &Server{ownerToken:token,store:repo}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz",s.health)
	mux.HandleFunc("GET /readyz",s.ready)
	mux.Handle("GET /api/v1/status",s.owner(http.HandlerFunc(s.status)))
	mux.Handle("GET /api/v1/tasks",s.owner(http.HandlerFunc(s.listTasks)))
	mux.Handle("POST /api/v1/tasks",s.owner(http.HandlerFunc(s.createTask)))
	return securityHeaders(mux)
}

func (s *Server) owner(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request) {
		const prefix = "Bearer "
		header := r.Header.Get("Authorization")
		if !strings.HasPrefix(header,prefix) || subtle.ConstantTimeCompare([]byte(strings.TrimPrefix(header,prefix)),[]byte(s.ownerToken)) != 1 {
			writeJSON(w,http.StatusUnauthorized,map[string]string{"error":"unauthorized"}); return
		}
		next.ServeHTTP(w,r)
	})
}
func (s *Server) health(w http.ResponseWriter,r *http.Request) { writeJSON(w,http.StatusOK,map[string]string{"status":"ok","service":"pluits-agent"}) }
func (s *Server) ready(w http.ResponseWriter,r *http.Request) {
	if err:=s.store.Ping(r.Context()); err!=nil { writeJSON(w,http.StatusServiceUnavailable,map[string]string{"status":"not_ready"}); return }
	writeJSON(w,http.StatusOK,map[string]string{"status":"ready"})
}
func (s *Server) status(w http.ResponseWriter,r *http.Request) {
	if err:=s.store.Ping(r.Context()); err!=nil { writeJSON(w,http.StatusServiceUnavailable,map[string]string{"status":"degraded","database":"unavailable"}); return }
	writeJSON(w,http.StatusOK,map[string]any{"service":"PLUITS Agent","state":"foundation","database":"connected","time":time.Now().UTC()})
}
func (s *Server) listTasks(w http.ResponseWriter,r *http.Request) {
	items,err:=s.store.ListTasks(r.Context(),50); if err!=nil { writeJSON(w,500,map[string]string{"error":"could not list tasks"}); return }
	writeJSON(w,200,map[string]any{"items":items})
}
func (s *Server) createTask(w http.ResponseWriter,r *http.Request) {
	r.Body=http.MaxBytesReader(w,r.Body,1<<20)
	var req struct { Title string `json:"title"`; Kind string `json:"kind"`; Payload json.RawMessage `json:"payload"` }
	dec:=json.NewDecoder(r.Body); dec.DisallowUnknownFields()
	if err:=dec.Decode(&req); err!=nil { writeJSON(w,400,map[string]string{"error":"invalid JSON body"}); return }
	req.Title=strings.TrimSpace(req.Title)
	allowed:=map[string]bool{"research":true,"code_change":true,"test":true,"security_review":true,"content_draft":true,"maintenance":true}
	if req.Title=="" || len(req.Title)>180 || !allowed[req.Kind] { writeJSON(w,400,map[string]string{"error":"title (1-180 chars) and a supported kind are required"}); return }
	if len(req.Payload)==0 { req.Payload=json.RawMessage(`{}`) }
	if !json.Valid(req.Payload) { writeJSON(w,400,map[string]string{"error":"payload must be valid JSON"}); return }
	task,err:=s.store.CreateTask(r.Context(),req.Title,req.Kind,req.Payload)
	if err!=nil { writeJSON(w,500,map[string]string{"error":"could not create task"}); return }
	writeJSON(w,http.StatusCreated,task)
}
func writeJSON(w http.ResponseWriter,status int,v any) { w.Header().Set("Content-Type","application/json; charset=utf-8"); w.WriteHeader(status); _=json.NewEncoder(w).Encode(v) }
func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request) {
		w.Header().Set("X-Content-Type-Options","nosniff")
		w.Header().Set("X-Frame-Options","DENY")
		w.Header().Set("Referrer-Policy","no-referrer")
		w.Header().Set("Cache-Control","no-store")
		next.ServeHTTP(w,r)
	})
}
