package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"html/template"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"tempmail/internal/config"
	"tempmail/internal/models"
	"tempmail/internal/storage"
)

type Handler struct {
	Store     *storage.Store
	Config    *config.Config
	templates *template.Template
}

func New(store *storage.Store, cfg *config.Config, tmpl *template.Template) *Handler {
	return &Handler{
		Store:     store,
		Config:    cfg,
		templates: tmpl,
	}
}

func (h *Handler) RegisterRoutes(router *gin.Engine) {
	router.SetHTMLTemplate(h.templates)

	router.GET("/", h.Index)
	router.GET("/mailbox/:address", h.Mailbox)
	router.GET("/mailbox/:address/:id", h.MailDetail)

	router.GET("/api/new", h.APINew)
	router.GET("/api/mailbox/:address", h.APIMailbox)
	router.GET("/api/mailbox/:address/:id", h.APIMailDetail)
	router.POST("/api/send-test", h.APISendTest)
}

func (h *Handler) Index(c *gin.Context) {
	addr := randomAddress(h.Config.Domains[0])
	prefix := strings.SplitN(addr, "@", 2)[0]
	c.HTML(http.StatusOK, "index.html", gin.H{
		"Prefix":        prefix,
		"Domain":        h.Config.Domains[0],
		"ExpiryMinutes": h.Config.ExpiryMinutes,
	})
}

func (h *Handler) Mailbox(c *gin.Context) {
	address := c.Param("address")
	emails := h.Store.GetMailbox(address)

	c.HTML(http.StatusOK, "mailbox.html", gin.H{
		"Address": address,
		"Emails":  emails,
	})
}

func (h *Handler) MailDetail(c *gin.Context) {
	address := c.Param("address")
	id := c.Param("id")

	email := h.Store.GetEmail(address, id)
	if email == nil {
		c.String(http.StatusNotFound, "Email not found")
		return
	}

	c.HTML(http.StatusOK, "mail_detail.html", gin.H{
		"Email": email,
	})
}

func (h *Handler) APINew(c *gin.Context) {
	addr := randomAddress(h.Config.Domains[0])
	c.JSON(http.StatusOK, gin.H{"address": addr})
}

func (h *Handler) APIMailbox(c *gin.Context) {
	address := c.Param("address")
	emails := h.Store.GetMailbox(address)
	c.JSON(http.StatusOK, gin.H{"emails": emails})
}

func (h *Handler) APIMailDetail(c *gin.Context) {
	address := c.Param("address")
	id := c.Param("id")

	email := h.Store.GetEmail(address, id)
	if email == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Email not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"email": email})
}

func (h *Handler) APISendTest(c *gin.Context) {
	var req struct {
		To      string `json:"to" binding:"required"`
		From    string `json:"from"`
		Subject string `json:"subject"`
		Body    string `json:"body"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if req.From == "" {
		req.From = "test@example.com"
	}
	if req.Subject == "" {
		req.Subject = "Test Email"
	}
	if req.Body == "" {
		req.Body = "This is a test email."
	}

	email := &models.Email{
		ID:       uuid.New().String()[:8],
		From:     req.From,
		To:       req.To,
		Subject:  req.Subject,
		Body:     "<pre>" + req.Body + "</pre>",
		BodyType: "text",
		Date:     time.Now(),
	}

	h.Store.Append(req.To, email)

	log.Printf("Test email sent: ID=%s, To=%s, Subject=%s", email.ID, req.To, req.Subject)

	if h.Config.StorageType == "file" {
		h.Store.SaveToFile()
	}

	c.JSON(http.StatusOK, gin.H{"message": "Test email sent", "email": email})
}

func randomAddress(domain string) string {
	b := make([]byte, 6)
	rand.Read(b)
	return hex.EncodeToString(b) + "@" + domain
}
