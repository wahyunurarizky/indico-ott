package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/yourname/subscription-api/config"
	"github.com/yourname/subscription-api/internal/handler"
	"github.com/yourname/subscription-api/internal/middleware"
	"github.com/yourname/subscription-api/internal/provider"
	"github.com/yourname/subscription-api/internal/store"
)

func main() {
	cfg := config.Load()

	// Wire up dependencies
	registry := provider.NewRegistry(cfg)
	subscriptionStore := store.NewInMemoryStore()

	// SMS link for activation (from env or default)
	smsLink := cfg.SmsLink

	subscriptionHandler := handler.NewSubscriptionHandler(registry, subscriptionStore, smsLink)

	// Router
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.Logger())

	// Enable CORS for frontend development
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// Routes
	api := r.Group("/api")
	{
		api.POST("/subscribe", subscriptionHandler.Subscribe)
		api.POST("/activate", subscriptionHandler.Activate)
		api.GET("/subscription-status", subscriptionHandler.GetSubscriptionStatus)
		api.GET("/providers", subscriptionHandler.GetProviders)
	}

	log.Printf("Server running on :%s", cfg.Port)
	log.Printf("SMS activation link base: %s", smsLink)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}
