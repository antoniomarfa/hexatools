package middleware

import (
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

const corsAllowedOriginsEnv = "CORS_ALLOWED_ORIGINS"

// CORSMiddleware configura CORS en la API leyendo los orígenes permitidos desde
// la variable de entorno CORS_ALLOWED_ORIGINS (separados por coma, ej.
// "https://*.tourmanager.cl,https://tourmanager.cl").
func CORSMiddleware() gin.HandlerFunc {
	origins := parseAllowedOrigins(os.Getenv(corsAllowedOriginsEnv))
	return CORSMiddlewareWithOrigins(origins...)
}

// CORSMiddlewareWithOrigins configura CORS validando orígenes explícitos o patrones
// de subdominio/puerto (ej. "https://*.tourmanager.cl", "http://localhost:*").
// Nunca devuelve Access-Control-Allow-Origin: *, manteniendo compatibilidad con AllowCredentials: true.
func CORSMiddlewareWithOrigins(allowedOrigins ...string) gin.HandlerFunc {
	cleaned := make([]string, 0, len(allowedOrigins))
	for _, o := range allowedOrigins {
		if trimmed := strings.TrimSpace(o); trimmed != "" {
			cleaned = append(cleaned, trimmed)
		}
	}

	return cors.New(cors.Config{
		AllowOriginFunc: func(origin string) bool {
			return isOriginAllowed(origin, cleaned)
		},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "PATCH", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization", "Accept", "x-tenant-schema"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	})
}

func parseAllowedOrigins(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	origins := make([]string, 0, len(parts))
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			origins = append(origins, trimmed)
		}
	}
	return origins
}

func isOriginAllowed(origin string, allowed []string) bool {
	u, err := url.Parse(origin)
	if err != nil || u.Scheme == "" || u.Hostname() == "" {
		return false
	}
	// Un Origin válido no debe incluir ruta, query ni fragmento.
	if u.Path != "" || u.RawQuery != "" || u.Fragment != "" {
		return false
	}

	originScheme := strings.ToLower(u.Scheme)
	originHost := strings.ToLower(u.Hostname())
	originPort := u.Port()

	for _, pattern := range allowed {
		if matchOriginPattern(originScheme, originHost, originPort, pattern) {
			return true
		}
	}
	return false
}

func matchOriginPattern(originScheme, originHost, originPort, pattern string) bool {
	if pattern == "" || pattern == "*" {
		return false
	}

	anyPort := false
	if strings.HasSuffix(pattern, ":*") {
		anyPort = true
		pattern = strings.TrimSuffix(pattern, ":*")
	}

	pu, err := url.Parse(pattern)
	if err != nil || pu.Scheme == "" || pu.Hostname() == "" {
		return false
	}
	if pu.Path != "" || pu.RawQuery != "" || pu.Fragment != "" {
		return false
	}

	if originScheme != strings.ToLower(pu.Scheme) {
		return false
	}
	if !anyPort && originPort != pu.Port() {
		return false
	}

	patternHost := strings.ToLower(pu.Hostname())
	if strings.HasPrefix(patternHost, "*.") {
		baseDomain := strings.TrimPrefix(patternHost, "*.")
		if baseDomain == "" || strings.HasPrefix(baseDomain, ".") || !strings.HasSuffix(originHost, "."+baseDomain) {
			return false
		}
		subdomain := strings.TrimSuffix(originHost, "."+baseDomain)
		return subdomain != "" && !strings.HasPrefix(subdomain, ".") && !strings.HasSuffix(subdomain, ".") && !strings.Contains(subdomain, "..")
	}

	return originHost == patternHost
}
