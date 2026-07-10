package auth

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"mastergin/core"
	"mastergin/middleware"
)

// Handler exposes HTTP handlers for authentication and the dashboard.
type Handler struct {
	svc *Service
	cfg *core.Config
}

// NewHandler creates a new auth Handler.
func NewHandler(svc *Service, cfg *core.Config) *Handler {
	return &Handler{svc: svc, cfg: cfg}
}

// LoginPage renders the login form.
func (h *Handler) LoginPage(c *gin.Context) {
	c.HTML(http.StatusOK, "login", core.PageData{
		Title: "Sign in · Meridian",
	})
}

// Login processes the login form submission. On success it sets an HTTP-only
// cookie with the JWT and redirects to /dashboard.
func (h *Handler) Login(c *gin.Context) {
	email := c.PostForm("email")
	password := c.PostForm("password")

	token, err := h.svc.Login(email, password)
	if err != nil {
		c.HTML(http.StatusOK, "login", core.PageData{
			Title:     "Sign in · Meridian",
			Flash:     err.Error(),
			FlashType: "error",
		})
		return
	}

	c.SetCookie("auth_token", token, 72*3600, "/", "", false, true)
	c.Redirect(http.StatusFound, "/dashboard")
}

// RegisterPage renders the registration form.
func (h *Handler) RegisterPage(c *gin.Context) {
	c.HTML(http.StatusOK, "register", core.PageData{
		Title: "Create account · Meridian",
	})
}

// Register processes the registration form submission.
func (h *Handler) Register(c *gin.Context) {
	name := c.PostForm("name")
	email := c.PostForm("email")
	password := c.PostForm("password")

	_, err := h.svc.Register(name, email, password)
	if err != nil {
		c.HTML(http.StatusOK, "register", core.PageData{
			Title:     "Create account · Meridian",
			Flash:     err.Error(),
			FlashType: "error",
		})
		return
	}

	c.Redirect(http.StatusFound, "/login")
}

// Logout clears the auth cookie and redirects to /login.
func (h *Handler) Logout(c *gin.Context) {
	c.SetCookie("auth_token", "", -1, "/", "", false, true)
	c.Redirect(http.StatusFound, "/login")
}

// Dashboard renders the main dashboard page (protected route).
func (h *Handler) Dashboard(c *gin.Context) {
	c.HTML(http.StatusOK, "dashboard", core.PageData{
		Title:    "Dashboard · Meridian",
		UserName: middleware.CurrentUserName(c),
	})
}

// NotFound renders the 404 error page.
func (h *Handler) NotFound(c *gin.Context) {
	c.HTML(http.StatusNotFound, "404", core.PageData{
		Title: "404 · Meridian",
	})
}
