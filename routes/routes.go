package routes

import (
	"backend/modules/auth"
	"backend/modules/rbac"
	"backend/modules/users"

	"github.com/labstack/echo/v4"
)

// SetupAuthRoutes registers public authentication routes.
func SetupAuthRoutes(g *echo.Group, handler auth.Handler) {
	g.POST("/login", handler.Login)
	g.POST("/register", handler.Register)
	g.POST("/refresh", handler.RefreshToken)
	g.POST("/forgot-password", handler.RequestPasswordReset)
	g.POST("/reset-password", handler.ResetPassword)
}

// SetupUserRoutes registers user management routes (protected).
func SetupUserRoutes(g *echo.Group, handler users.Handler) {
	g.POST("/users", handler.Create)
	g.GET("/users", handler.List)
	g.GET("/users/:id", handler.Get)
	g.PUT("/users/:id", handler.Update)
	g.DELETE("/users/:id", handler.Delete)
}

// SetupRBACRoutes registers RBAC management routes (protected, admin-only).
func SetupRBACRoutes(g *echo.Group, handler rbac.Handler) {
	g.GET("/permissions", handler.ListPermissions)
	g.GET("/roles", handler.ListRoles)
	g.POST("/roles", handler.CreateRole)
}
