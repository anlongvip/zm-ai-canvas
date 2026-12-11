package handler

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

const defaultControlPlaneJSONBodyLimit = 4 << 20

var controlPlaneJSONPrefixes = []string{
	"/api/wallet",
	"/api/payments",
	"/api/announcements",
	"/api/admin/settings",
	"/api/admin/payments",
	"/api/admin/billing",
	"/api/admin/credits",
	"/api/admin/redeem",
	"/api/admin/topup",
	"/api/admin/logical-models",
	"/api/admin/announcements",
	"/api/admin/api-logs",
	"/api/admin/official-assets",
	"/api/admin/channels",
	"/api/admin/feature-availability",
}

// DefaultJSONBodyLimitMiddleware bounds control-plane JSON request bodies that
// do not declare a tighter per-route MaxBytesReader, without interfering with
// large canvas, asset, media upload, or relay endpoints.
func DefaultJSONBodyLimitMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request == nil || c.Request.Body == nil {
			c.Next()
			return
		}
		switch c.Request.Method {
		case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		default:
			c.Next()
			return
		}
		contentType := strings.ToLower(strings.TrimSpace(c.GetHeader("Content-Type")))
		if !strings.HasPrefix(contentType, "application/json") {
			c.Next()
			return
		}
		path := c.Request.URL.Path
		for _, prefix := range controlPlaneJSONPrefixes {
			if strings.HasPrefix(path, prefix) {
				c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, defaultControlPlaneJSONBodyLimit)
				break
			}
		}
		c.Next()
	}
}
