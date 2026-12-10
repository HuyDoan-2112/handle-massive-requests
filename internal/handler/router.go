package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func SetupRouter(tickets TicketService) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())

	r.GET("/health", health)

	h := &ticketHandler{svc: tickets}
	v1 := r.Group("/api/v1")
	v1.GET("/tickets", h.search)
	v1.POST("/tickets", h.create)
	v1.GET("/tickets/:id", h.get)
	v1.UPDATE("/tickets/:id", h.update)
	v1.DELETE("/tickets/:id", h.delete)

	return r
}

func health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
