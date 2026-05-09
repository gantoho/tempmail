package main

import (
	"embed"
	"html/template"
	"log"
	"os"
	"time"

	"github.com/emersion/go-smtp"
	"github.com/gin-gonic/gin"

	"tempmail/internal/config"
	"tempmail/internal/handlers"
	"tempmail/internal/smtpd"
	"tempmail/internal/storage"
)

//go:embed templates/*.html
var templateFS embed.FS

func main() {
	cfg := config.Load()

	log.Printf("Starting TempMail with domains: %v, SMTP: %s, HTTP: %s, Expiry: %d minutes, Storage: %s",
		cfg.Domains, cfg.SMTPAddr, cfg.HTTPAddr, cfg.ExpiryMinutes, cfg.StorageType)

	store := storage.New(cfg.StorageFile)
	if cfg.StorageType == "file" {
		store.LoadFromFile()
	}

	store.StartCleaner(cfg.ExpiryMinutes, cfg.StorageType)

	tmpl := loadTemplates()

	startSMTPServer(cfg, store)
	startHTTPServer(cfg, store, tmpl)
}

func loadTemplates() *template.Template {
	tmpl, err := template.ParseFS(templateFS, "templates/*.html")
	if err != nil {
		log.Printf("Embedded templates not found, trying filesystem: %v", err)
		tmpl = template.Must(template.ParseGlob("templates/*.html"))
	}
	return tmpl
}

func startSMTPServer(cfg *config.Config, store *storage.Store) {
	backend := &smtpd.Backend{
		Domains: cfg.Domains,
		Store:   store,
	}

	smtpServer := smtp.NewServer(backend)
	smtpServer.Addr = cfg.SMTPAddr
	smtpServer.Domain = cfg.Domains[0]
	smtpServer.ReadTimeout = 30 * time.Second
	smtpServer.WriteTimeout = 30 * time.Second
	smtpServer.MaxMessageBytes = 1024 * 1024
	smtpServer.AllowInsecureAuth = true

	go func() {
		log.Println("SMTP server starting on", cfg.SMTPAddr)
		if err := smtpServer.ListenAndServe(); err != nil {
			log.Printf("SMTP server failed to start: %v\n", err)
			if cfg.SMTPAddr == ":25" {
				log.Printf("Hint: Port 25 requires root privileges.\nRun the app with: sudo %s\nOr grant capability: sudo setcap 'cap_net_bind_service=+ep' %s", os.Args[0], os.Args[0])
			}
			log.Println("HTTP server is still running. Use /api/send-test for local testing without SMTP.")
		}
	}()
}

func startHTTPServer(cfg *config.Config, store *storage.Store, tmpl *template.Template) {
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.Use(gin.Recovery())

	h := handlers.New(store, cfg, tmpl)
	h.RegisterRoutes(router)

	log.Println("Web server starting on", cfg.HTTPAddr)
	router.Run(cfg.HTTPAddr)
}
