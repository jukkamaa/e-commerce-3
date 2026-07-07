package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// RequireAdmin enforces administrator role-based access control and 2FA checks.
func RequireAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		role, existsRole := c.Get("role")
		mfaVerified, existsMFA := c.Get("mfa_verified")

		// Rule 1: Block admin endpoints if JWT token claims do not contain role: "admin".
		if !existsRole || role != "admin" {
			c.JSON(http.StatusForbidden, gin.H{"error": "forbidden: administrator access required"})
			c.Abort()
			return
		}

		// Rule 2: Block admin commands if the admin account has not completed TOTP setup
		// (claims do not verify that MFA was completed, mfa claim is false).
		// Return 403 Forbidden with a message instructing 2FA setup.
		if !existsMFA || mfaVerified != true {
			c.JSON(http.StatusForbidden, gin.H{
				"error": "2FA setup required. Please enable and verify TOTP 2FA in your account settings.",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}
