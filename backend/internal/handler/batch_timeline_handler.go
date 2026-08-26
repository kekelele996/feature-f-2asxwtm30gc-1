package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"sterile-packaging-release-control/backend/internal/service"
	"sterile-packaging-release-control/backend/internal/util"
)

type BatchTimelineHandler struct{ service service.BatchTimelineService }

func NewBatchTimelineHandler(timelineService service.BatchTimelineService) *BatchTimelineHandler {
	return &BatchTimelineHandler{service: timelineService}
}

func (h *BatchTimelineHandler) Get(c *gin.Context) {
	id, ok := util.ParseID(c)
	if !ok {
		return
	}
	timeline, err := h.service.Timeline(c.Request.Context(), id)
	if err != nil {
		util.RespondError(c, err)
		return
	}
	util.Respond(c, http.StatusOK, timeline)
}
