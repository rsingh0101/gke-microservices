package api

import (
	"net/http"
	"strconv"

	"github.com/Brief.io/backend/internal/service"
	"github.com/gin-gonic/gin"
)

type NextMonthHandler struct {
	NextMonthService *service.NextMonthService
}

func NewNextMonthHandler(svc *service.NextMonthService) *NextMonthHandler {
	return &NextMonthHandler{NextMonthService: svc}
}

func (h *NextMonthHandler) RegisterRoutes(router *gin.Engine) {
	users := router.Group("/users")
	{
		users.GET("/next-month", h.NextMonth)
	}

}

func (h *NextMonthHandler) NextMonth(c *gin.Context) {
	idStr := c.Query("id")
	if idStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing id parameter"})
		return
	}
	userID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	err = h.NextMonthService.UpdateNextMonth(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}
