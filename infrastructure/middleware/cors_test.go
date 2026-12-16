package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func setupCORSTestRouter(mw gin.HandlerFunc) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(mw)
	r.GET("/api/v3.5/company", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})
	return r
}

func TestCORSMiddlewareWithOrigins_SaaSSubdomains(t *testing.T) {
	r := setupCORSTestRouter(CORSMiddlewareWithOrigins(
		"https://*.tourmanager.cl",
		"https://tourmanager.cl",
		"http://localhost:*",
		"http://*.localhost:5173",
	))

	t.Run("preflight OPTIONS en subdominio SaaS devuelve origen exacto y credenciales", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodOptions, "/api/v3.5/company?subdominio=demotravel", nil)
		req.Header.Set("Origin", "https://demotravel.tourmanager.cl")
		req.Header.Set("Access-Control-Request-Method", http.MethodGet)
		req.Header.Set("Access-Control-Request-Headers", "Authorization,x-tenant-schema")

		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusNoContent, w.Code)
		assert.Equal(t, "https://demotravel.tourmanager.cl", w.Header().Get("Access-Control-Allow-Origin"))
		assert.NotEqual(t, "*", w.Header().Get("Access-Control-Allow-Origin"))
		assert.Equal(t, "true", w.Header().Get("Access-Control-Allow-Credentials"))
		assert.Contains(t, w.Header().Values("Vary"), "Origin")
	})

	t.Run("petición GET desde otro subdominio tenant es permitida", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v3.5/company", nil)
		req.Header.Set("Origin", "https://agencia2.tourmanager.cl")

		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, "https://agencia2.tourmanager.cl", w.Header().Get("Access-Control-Allow-Origin"))
		assert.Equal(t, "true", w.Header().Get("Access-Control-Allow-Credentials"))
		assert.Contains(t, w.Header().Values("Vary"), "Origin")
	})

	t.Run("dominio raíz permitido explícitamente", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v3.5/company", nil)
		req.Header.Set("Origin", "https://tourmanager.cl")

		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, "https://tourmanager.cl", w.Header().Get("Access-Control-Allow-Origin"))
	})

	t.Run("orígenes locales permitidos en desarrollo", func(t *testing.T) {
		for _, origin := range []string{"http://localhost:5173", "http://localhost:3000", "http://demotravel.localhost:5173"} {
			req := httptest.NewRequest(http.MethodGet, "/api/v3.5/company", nil)
			req.Header.Set("Origin", origin)

			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			assert.Equal(t, http.StatusOK, w.Code, "origin=%s", origin)
			assert.Equal(t, origin, w.Header().Get("Access-Control-Allow-Origin"))
		}
	})

	t.Run("rechaza orígenes maliciosos o inválidos", func(t *testing.T) {
		rejected := []string{
			"https://evil.com",
			"https://faketourmanager.cl",
			"https://evil.com/.tourmanager.cl",
			"http://demotravel.tourmanager.cl",
			"https://.tourmanager.cl",
			"https://demotravel.tourmanager.cl:8443",
			"https://demotravel.tourmanager.cl/ruta",
			"https://demotravel.localhost:3000",
		}

		for _, origin := range rejected {
			req := httptest.NewRequest(http.MethodOptions, "/api/v3.5/company", nil)
			req.Header.Set("Origin", origin)
			req.Header.Set("Access-Control-Request-Method", http.MethodGet)

			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			assert.Equal(t, http.StatusForbidden, w.Code, "origin=%s debería ser rechazado", origin)
			assert.Empty(t, w.Header().Get("Access-Control-Allow-Origin"))
		}
	})
}

func TestCORSMiddleware_FromEnv(t *testing.T) {
	t.Run("lee CORS_ALLOWED_ORIGINS desde variable de entorno", func(t *testing.T) {
		t.Setenv(corsAllowedOriginsEnv, "https://*.tourmanager.cl, https://tourmanager.cl")
		r := setupCORSTestRouter(CORSMiddleware())

		req := httptest.NewRequest(http.MethodOptions, "/api/v3.5/company", nil)
		req.Header.Set("Origin", "https://demotravel.tourmanager.cl")
		req.Header.Set("Access-Control-Request-Method", http.MethodGet)

		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusNoContent, w.Code)
		assert.Equal(t, "https://demotravel.tourmanager.cl", w.Header().Get("Access-Control-Allow-Origin"))
		assert.Equal(t, "true", w.Header().Get("Access-Control-Allow-Credentials"))
	})

	t.Run("rechaza orígenes si CORS_ALLOWED_ORIGINS está vacía y nunca usa *", func(t *testing.T) {
		t.Setenv(corsAllowedOriginsEnv, "")
		r := setupCORSTestRouter(CORSMiddleware())

		req := httptest.NewRequest(http.MethodOptions, "/api/v3.5/company", nil)
		req.Header.Set("Origin", "https://demotravel.tourmanager.cl")
		req.Header.Set("Access-Control-Request-Method", http.MethodGet)

		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusForbidden, w.Code)
		assert.Empty(t, w.Header().Get("Access-Control-Allow-Origin"))
	})

	t.Run("ignora comodín * para no romper AllowCredentials", func(t *testing.T) {
		r := setupCORSTestRouter(CORSMiddlewareWithOrigins("*"))

		req := httptest.NewRequest(http.MethodOptions, "/api/v3.5/company", nil)
		req.Header.Set("Origin", "https://demotravel.tourmanager.cl")
		req.Header.Set("Access-Control-Request-Method", http.MethodGet)

		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusForbidden, w.Code)
		assert.Empty(t, w.Header().Get("Access-Control-Allow-Origin"))
	})
}
