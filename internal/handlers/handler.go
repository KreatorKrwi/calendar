package handler

import (
	"net/http"

	"calendar/internal/model"
	"calendar/internal/service"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *service.CalendarService
}

func NewHandler(service *service.CalendarService) *Handler {
	return &Handler{service: service}
}

func (h *Handler) InitRoutes(router *gin.Engine) {
	api := router.Group("/")
	{
		api.POST("/create_event", h.createEvent)
		api.POST("/update_event", h.updateEvent)
		api.POST("/delete_event", h.deleteEvent)
		api.GET("/events_for_day", h.eventsForDay)
		api.GET("/events_for_week", h.eventsForWeek)
		api.GET("/events_for_month", h.eventsForMonth)
	}
}

func (h *Handler) createEvent(c *gin.Context) {
	var req model.CreateEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.Response{Error: "Invalid request: " + err.Error()})
		return
	}

	event, err := h.service.CreateEvent(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, model.Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, model.Response{Result: event})
}

func (h *Handler) updateEvent(c *gin.Context) {
	var req model.UpdateEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.Response{Error: "Invalid request: " + err.Error()})
		return
	}

	event, err := h.service.UpdateEvent(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, model.Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, model.Response{Result: event})
}

func (h *Handler) deleteEvent(c *gin.Context) {
	var req model.DeleteEventRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.Response{Error: "Invalid request: " + err.Error()})
		return
	}

	if err := h.service.DeleteEvent(c.Request.Context(), req.EventID); err != nil {
		c.JSON(http.StatusServiceUnavailable, model.Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, model.Response{Result: "event deleted"})
}
func (h *Handler) eventsForDay(c *gin.Context) {
	var req model.EventsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.Response{Error: "Invalid request: " + err.Error()})
		return
	}

	events, err := h.service.GetEventsForDay(c.Request.Context(), req.UserID, req.Date)
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, model.Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, model.Response{Result: events})
}

func (h *Handler) eventsForWeek(c *gin.Context) {
	var req model.EventsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.Response{Error: "Invalid request: " + err.Error()})
		return
	}

	events, err := h.service.GetEventsForWeek(c.Request.Context(), req.UserID, req.Date)
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, model.Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, model.Response{Result: events})
}

func (h *Handler) eventsForMonth(c *gin.Context) {
	var req model.EventsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.Response{Error: "Invalid request: " + err.Error()})
		return
	}

	events, err := h.service.GetEventsForMonth(c.Request.Context(), req.UserID, req.Date)
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, model.Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, model.Response{Result: events})
}
