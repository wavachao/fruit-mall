package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"fruitmall/internal/domain"
	"fruitmall/internal/service"
)

const (
	ContextCustomerToken = "customer_token"
	ContextCustomerID    = "customer_id"
	ContextMerchant      = "merchant_account"
)

// Bearer extracts the Bearer token from the Authorization header.
func Bearer(r *http.Request) string {
	token, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	return token
}

// APIDefaultHeaders sets standard JSON & Cache-Control headers on API routes.
func APIDefaultHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		c.Next()
	}
}

// RequireNotCatalogOnly blocks transactional endpoints when MALL_CATALOG_ONLY=1.
func RequireNotCatalogOnly(catalogOnly bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		if catalogOnly {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "当前仅开放商品展示和咨询"})
			return
		}
		c.Next()
	}
}

// RequireMerchant enforces MerchantSession or MALL_ADMIN_KEY authentication.
// statusOnFail allows 401 on /admin/auth/* self routes and 403 on operational /admin/* routes.
func RequireMerchant(auth *service.AuthService, statusOnFail int, msg string) gin.HandlerFunc {
	return func(c *gin.Context) {
		m, ok := auth.ResolveMerchant(Bearer(c.Request))
		if !ok {
			c.AbortWithStatusJSON(statusOnFail, gin.H{"error": msg})
			return
		}
		c.Set(ContextMerchant, m)
		c.Next()
	}
}

// RequireOwner enforces that the authenticated merchant holds the "owner" role.
func RequireOwner(msg string) gin.HandlerFunc {
	return func(c *gin.Context) {
		m, ok := MerchantFromContext(c)
		if !ok || m.Role != "owner" {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": msg})
			return
		}
		c.Next()
	}
}

// RequireCustomer verifies customer Bearer token before decoding request bodies.
func RequireCustomer(auth *service.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		tok := Bearer(c.Request)
		uid, ok := auth.ResolveCustomer(tok)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "请重新登录"})
			return
		}
		c.Set(ContextCustomerID, uid)
		c.Set(ContextCustomerToken, tok)
		c.Next()
	}
}

// OptionalCustomer attaches customer ID if a valid customer token is present.
func OptionalCustomer(auth *service.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		if tok := Bearer(c.Request); tok != "" {
			if uid, ok := auth.ResolveCustomer(tok); ok {
				c.Set(ContextCustomerID, uid)
				c.Set(ContextCustomerToken, tok)
			}
		}
		c.Next()
	}
}

func MerchantFromContext(c *gin.Context) (*domain.MerchantAccount, bool) {
	v, exists := c.Get(ContextMerchant)
	if !exists {
		return nil, false
	}
	m, ok := v.(*domain.MerchantAccount)
	return m, ok && m != nil
}
