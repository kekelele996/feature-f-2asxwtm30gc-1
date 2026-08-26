package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"sterile-packaging-release-control/backend/internal/service"
	"sterile-packaging-release-control/backend/internal/util"
)

type TimelineHandler struct{ service service.TimelineService }

func NewTimelineHandler(timelineService service.TimelineService) *TimelineHandler {
	return &TimelineHandler{service: timelineService}
}

func (h *TimelineHandler) GetByBatch(c *gin.Context) {
	id, ok := util.ParseID(c)
	if !ok {
		return
	}
	timeline, err := h.service.GetBatchTimeline(c.Request.Context(), id)
	if err != nil {
		util.RespondError(c, err)
		return
	}
	util.Respond(c, http.StatusOK, timeline)
}
