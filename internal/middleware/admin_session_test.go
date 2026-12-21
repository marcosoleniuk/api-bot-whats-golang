package middleware

import (
	"net/http/httptest"
	"testing"
	"time"
)

func TestAdminSessionRoundTrip(t *testing.T) {
	v := SignAdminSession("segredo", "tenant.com.ponto", time.Now().Add(time.Hour))
	tenant, ok := ParseAdminSession("segredo", v)
	if !ok || tenant != "tenant.com.ponto" {
		t.Fatalf("esperava sessão válida, veio ok=%v tenant=%q", ok, tenant)
	}
}

func TestAdminSessionRejects(t *testing.T) {
	valid := SignAdminSession("segredo", "t1", time.Now().Add(time.Hour))
	cases := map[string]struct{ secret, value string }{
		"outro segredo": {"outro", valid},
		"expirada":      {"segredo", SignAdminSession("segredo", "t1", time.Now().Add(-time.Minute))},
		"adulterada":    {"segredo", "dDI." + valid[4:]},
		"formato":       {"segredo", "abc"},
		"vazia":         {"segredo", ""},
	}
	for name, c := range cases {
		if _, ok := ParseAdminSession(c.secret, c.value); ok {
			t.Errorf("%s: deveria ser rejeitada", name)
		}
	}
}

func TestSameOrigin(t *testing.T) {
	cases := []struct {
		name, host, origin, referer, fwd string
		want                             bool
	}{
		{"mesma origem", "painel.exemplo.com", "https://painel.exemplo.com", "", "", true},
		{"origem diferente", "painel.exemplo.com", "https://malicioso.com", "", "", false},
		{"via referer", "localhost:8080", "", "http://localhost:8080/sessoes/", "", true},
		{"sem origem", "localhost:8080", "", "", "", false},
		{"atrás de proxy", "127.0.0.1:8080", "https://painel.exemplo.com", "", "painel.exemplo.com", true},
	}
	for _, c := range cases {
		r := httptest.NewRequest("POST", "http://"+c.host+"/api/v1/messages/text", nil)
		r.Host = c.host
		if c.origin != "" {
			r.Header.Set("Origin", c.origin)
		}
		if c.referer != "" {
			r.Header.Set("Referer", c.referer)
		}
		if c.fwd != "" {
			r.Header.Set("X-Forwarded-Host", c.fwd)
		}
		if got := SameOrigin(r); got != c.want {
			t.Errorf("%s: SameOrigin=%v, esperado %v", c.name, got, c.want)
		}
	}
}
