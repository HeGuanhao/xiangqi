package server

import (
	"encoding/hex"
	"encoding/json"
	"io"
	"io/fs"
	"mime"
	"net"
	"net/http"
	"net/url"
	"strings"
)

type Address struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type Server struct {
	hub       *hub
	files     http.Handler
	addresses []Address
}

func New(web fs.FS, addresses []Address) *Server {
	return &Server{hub: newHub(), files: http.FileServer(http.FS(web)), addresses: addresses}
}

func (s *Server) Close() { s.hub.close() }

func respond(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Content-Security-Policy", "default-src 'self'; base-uri 'none'; frame-ancestors 'none'; form-action 'self'; object-src 'none'")
	addr, _, _ := net.SplitHostPort(r.RemoteAddr)
	ip := net.ParseIP(addr)
	if !ip.IsLoopback() && !ip.IsPrivate() && !ip.IsLinkLocalUnicast() {
		http.Error(w, "仅限本机或局域网访问", http.StatusForbidden)
		return
	}
	switch r.URL.Path {
	case "/api":
		s.api(w, r)
	case "/addresses":
		// Remote guests already know a usable address. Do not disclose
		// the host's other network interfaces to them.
		if ip.IsLoopback() {
			respond(w, 200, s.addresses)
		} else {
			respond(w, 200, []Address{})
		}
	default:
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		// Some Windows installations register .js as text/plain.
		switch {
		case strings.HasSuffix(r.URL.Path, ".js"):
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		case strings.HasSuffix(r.URL.Path, ".css"):
			w.Header().Set("Content-Type", "text/css; charset=utf-8")
		}
		s.files.ServeHTTP(w, r)
	}
}

func (s *Server) api(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respond(w, http.StatusMethodNotAllowed, invalid("请求方法错误"))
		return
	}
	if origin := r.Header.Get("Origin"); origin != "" {
		u, err := url.Parse(origin)
		if err != nil || !strings.EqualFold(u.Host, r.Host) || u.Scheme != "http" {
			respond(w, http.StatusForbidden, invalid("请从本机或局域网地址进入"))
			return
		}
	}
	media, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	player := r.Header.Get("X-Player")
	token, err := hex.DecodeString(player)
	if media != "application/json" || err != nil || len(token) != 16 {
		respond(w, http.StatusBadRequest, invalid("会话信息无效，请刷新"))
		return
	}
	var c command
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048))
	dec.DisallowUnknownFields()
	if dec.Decode(&c) != nil || dec.Decode(&struct{}{}) != io.EOF {
		respond(w, http.StatusBadRequest, invalid("请求格式错误"))
		return
	}
	v, problem := s.hub.do(r.Context(), player, c)
	if problem != nil {
		respond(w, problem.Status, problem)
		return
	}
	if v == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	respond(w, http.StatusOK, v)
}
