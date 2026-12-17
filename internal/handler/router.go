package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/HuyDoan-2112/cdc-cache-invalidation/internal/ticket"
)

func SetupRouter(tickets *ticket.Handler) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())

	r.GET("/health", health)

	v1 := r.Group("/api/v1")
	tickets.RegisterRoutes(v1)

	return r
}

func health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
