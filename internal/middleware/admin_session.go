package middleware

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Sessão do painel de administração.
//
// O cookie não guarda o API_TOKEN: guarda a chave do tenant e a expiração,
// assinadas com HMAC-SHA256 usando o API_TOKEN como chave. Trocar o
// API_TOKEN invalida todas as sessões do painel.
const (
	AdminSessionCookie = "wb_session"
	AdminSessionTTL    = 7 * 24 * time.Hour
	adminSessionScope  = "wb-admin-v1|"
)

var b64 = base64.RawURLEncoding

func adminSignature(secret, payload string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(adminSessionScope + payload))
	return b64.EncodeToString(mac.Sum(nil))
}

// SignAdminSession gera o valor do cookie de sessão para um tenant.
func SignAdminSession(secret, tenant string, exp time.Time) string {
	payload := b64.EncodeToString([]byte(tenant)) + "." + strconv.FormatInt(exp.Unix(), 10)
	return payload + "." + adminSignature(secret, payload)
}

// ParseAdminSession valida o cookie e devolve a chave do tenant.
func ParseAdminSession(secret, value string) (string, bool) {
	parts := strings.Split(value, ".")
	if len(parts) != 3 {
		return "", false
	}
	payload := parts[0] + "." + parts[1]
	if !hmac.Equal([]byte(parts[2]), []byte(adminSignature(secret, payload))) {
		return "", false
	}
	exp, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil || time.Now().Unix() > exp {
		return "", false
	}
	tenant, err := b64.DecodeString(parts[0])
	if err != nil || len(tenant) == 0 {
		return "", false
	}
	return string(tenant), true
}

// AdminSessionFromRequest devolve o tenant do cookie de sessão, se válido.
func AdminSessionFromRequest(r *http.Request, secret string) (string, bool) {
	c, err := r.Cookie(AdminSessionCookie)
	if err != nil || c.Value == "" {
		return "", false
	}
	return ParseAdminSession(secret, c.Value)
}

// SameOrigin confere se a requisição veio de uma página do próprio servidor
// (proteção contra CSRF para quem se autentica pelo cookie).
func SameOrigin(r *http.Request) bool {
	src := r.Header.Get("Origin")
	if src == "" {
		src = r.Header.Get("Referer")
	}
	if src == "" {
		return false
	}
	u, err := url.Parse(src)
	if err != nil || u.Host == "" {
		return false
	}
	host := r.Host
	if fwd := r.Header.Get("X-Forwarded-Host"); fwd != "" {
		host = strings.TrimSpace(strings.Split(fwd, ",")[0])
	}
	return strings.EqualFold(u.Host, host)
}

// IsSafeMethod indica métodos que não alteram estado.
func IsSafeMethod(method string) bool {
	return method == http.MethodGet || method == http.MethodHead || method == http.MethodOptions
}
