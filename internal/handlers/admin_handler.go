package handlers

import (
	"boot-whatsapp-golang/internal/config"
	"boot-whatsapp-golang/internal/middleware"
	"boot-whatsapp-golang/internal/models"
	"boot-whatsapp-golang/pkg/logger"
	"crypto/subtle"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

// AdminHandler cuida do login do painel e de servir o build estático dele.
type AdminHandler struct {
	cfg *config.Config
	log *logger.Logger
}

func NewAdminHandler(cfg *config.Config, log *logger.Logger) *AdminHandler {
	return &AdminHandler{cfg: cfg, log: log}
}

func adminJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func (h *AdminHandler) setSessionCookie(w http.ResponseWriter, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name:     middleware.AdminSessionCookie,
		Value:    value,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   h.cfg.Admin.CookieSecure,
		SameSite: http.SameSiteStrictMode,
	})
}

// Login valida o token da API e abre a sessão do painel (cookie httpOnly).
func (h *AdminHandler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Origin") != "" && !middleware.SameOrigin(r) {
		adminJSON(w, http.StatusForbidden, models.NewErrorResponse("Origem da requisição não permitida", "CSRF_REJECTED", nil))
		return
	}

	var body struct {
		APIToken  string `json:"apiToken"`
		TenantKey string `json:"tenantKey"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 8<<10)).Decode(&body); err != nil {
		adminJSON(w, http.StatusBadRequest, models.NewErrorResponse("Corpo da requisição inválido", "INVALID_JSON", nil))
		return
	}
	token := strings.TrimSpace(body.APIToken)
	tenant := strings.TrimSpace(body.TenantKey)
	if token == "" || tenant == "" {
		adminJSON(w, http.StatusBadRequest, models.NewErrorResponse("Informe o token da API e a chave do tenant.", "VALIDATION_ERROR", nil))
		return
	}

	if subtle.ConstantTimeCompare([]byte(token), []byte(h.cfg.Auth.APIToken)) != 1 {
		h.log.Warnf("Login do painel recusado de %s - token inválido", r.RemoteAddr)
		time.Sleep(500 * time.Millisecond) // dificulta tentativa e erro
		adminJSON(w, http.StatusUnauthorized, models.NewErrorResponse("Token da API inválido.", "AUTH_INVALID", nil))
		return
	}

	exp := time.Now().Add(middleware.AdminSessionTTL)
	h.setSessionCookie(w, middleware.SignAdminSession(h.cfg.Auth.APIToken, tenant, exp), int(middleware.AdminSessionTTL.Seconds()))
	adminJSON(w, http.StatusOK, models.NewSuccessResponse("Login realizado", map[string]string{"tenantKey": tenant}))
}

// Logout encerra a sessão do painel.
func (h *AdminHandler) Logout(w http.ResponseWriter, r *http.Request) {
	if !middleware.SameOrigin(r) {
		adminJSON(w, http.StatusForbidden, models.NewErrorResponse("Origem da requisição não permitida", "CSRF_REJECTED", nil))
		return
	}
	h.setSessionCookie(w, "", -1)
	adminJSON(w, http.StatusOK, models.NewSuccessResponse("Sessão encerrada", nil))
}

// Me informa se há sessão válida e qual o tenant.
func (h *AdminHandler) Me(w http.ResponseWriter, r *http.Request) {
	tenant, ok := middleware.AdminSessionFromRequest(r, h.cfg.Auth.APIToken)
	if !ok {
		adminJSON(w, http.StatusUnauthorized, models.NewErrorResponse("Não autenticado", "UNAUTHORIZED", nil))
		return
	}
	adminJSON(w, http.StatusOK, models.NewSuccessResponse("Autenticado", map[string]string{"tenantKey": tenant}))
}

// UIAvailable indica se a pasta do build do painel existe.
func (h *AdminHandler) UIAvailable() bool {
	dir := h.cfg.Admin.WebDir
	if dir == "" {
		return false
	}
	info, err := os.Stat(filepath.Join(dir, "index.html"))
	return err == nil && !info.IsDir()
}

// nextSegmentPath converte o nome que o cliente do Next.js pede no prefetch de
// segmentos para o caminho gravado pelo export estático:
//
//	/sessoes/__next.!KGFwcCk.sessoes.__PAGE__.txt -> /sessoes/__next.!KGFwcCk/sessoes/__PAGE__.txt
func nextSegmentPath(p string) (string, bool) {
	dir, file := path.Split(p)
	if !strings.HasPrefix(file, "__next.") || !strings.HasSuffix(file, ".txt") {
		return "", false
	}
	parts := strings.Split(strings.TrimSuffix(file, ".txt"), ".")
	if len(parts) < 3 {
		return "", false
	}
	return dir + parts[0] + "." + parts[1] + "/" + strings.Join(parts[2:], "/") + ".txt", true
}

// ServeUI serve o build estático do painel (Next.js "output: export").
// Rotas /api/* e /health nunca caem aqui.
func (h *AdminHandler) ServeUI(notFound http.Handler) http.Handler {
	root := http.Dir(h.cfg.Admin.WebDir)

	open := func(name string) (http.File, os.FileInfo, bool) {
		f, err := root.Open(name)
		if err != nil {
			return nil, nil, false
		}
		info, err := f.Stat()
		if err != nil || info.IsDir() {
			_ = f.Close()
			return nil, nil, false
		}
		return f, info, true
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := path.Clean("/" + r.URL.Path)
		if p == "/api" || strings.HasPrefix(p, "/api/") || p == "/health" {
			notFound.ServeHTTP(w, r)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "método não permitido", http.StatusMethodNotAllowed)
			return
		}

		// /sessoes -> /sessoes/index.html (trailingSlash) ou /sessoes.html
		candidates := []string{p, strings.TrimSuffix(p, "/") + "/index.html", p + ".html"}
		if seg, ok := nextSegmentPath(p); ok {
			candidates = append(candidates, seg)
		}
		for _, name := range candidates {
			f, info, ok := open(name)
			if !ok {
				continue
			}
			defer f.Close()
			if strings.HasPrefix(p, "/_next/static/") {
				w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			} else {
				w.Header().Set("Cache-Control", "no-cache")
			}
			http.ServeContent(w, r, info.Name(), info.ModTime(), f)
			return
		}

		if f, _, ok := open("/404.html"); ok {
			defer f.Close()
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("Cache-Control", "no-cache")
			w.WriteHeader(http.StatusNotFound)
			if r.Method != http.MethodHead {
				_, _ = io.Copy(w, f)
			}
			return
		}
		http.NotFound(w, r)
	})
}
