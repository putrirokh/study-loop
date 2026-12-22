package api

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/putrirokh/study-loop/internal/events"
)

type EventsAPI interface {
	Stream(c *gin.Context)
}

type eventsAPI struct {
	hub *events.Hub
}

func NewEventsAPI(hub *events.Hub) *eventsAPI {
	return &eventsAPI{hub}
}

// Stream keeps an SSE connection open and pushes a "refresh" event on
// every task/category mutation, with a heartbeat comment to keep
// proxies from closing the connection (see ADR-0009).
//
// @Summary      Live event stream
// @Description  Server-Sent Events: emits a `refresh` event whenever tasks or categories change; sends a heartbeat comment every 15 seconds.
// @Tags         events
// @Produce      plain
// @Security     session_token
// @Success      200 {string} string "event stream"
// @Failure      401 {object} model.ErrorResponse
// @Router       /events [get]
func (e *eventsAPI) Stream(c *gin.Context) {
	flusher, ok := c.Writer.(http.Flusher)
	if !ok {
		c.String(http.StatusInternalServerError, "streaming unsupported")
		return
	}

	c.Writer.Header().Set("Content-Type", "text/event-stream")
	c.Writer.Header().Set("Cache-Control", "no-cache")
	c.Writer.WriteHeader(http.StatusOK)
	flusher.Flush()

	id, ch := e.hub.Subscribe()
	defer e.hub.Unsubscribe(id)

	heartbeat := time.NewTicker(15 * time.Second)
	defer heartbeat.Stop()

	for {
		select {
		case <-c.Request.Context().Done():
			return // client went away
		case evt, ok := <-ch:
			if !ok {
				return // unsubscribed by the hub shutting down
			}
			fmt.Fprintf(c.Writer, "event: %s\ndata: {}\n\n", evt.Type)
			flusher.Flush()
		case <-heartbeat.C:
			fmt.Fprint(c.Writer, ": ping\n\n")
			flusher.Flush()
		}
	}
}
