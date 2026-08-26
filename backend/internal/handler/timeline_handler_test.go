package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"sterile-packaging-release-control/backend/internal/constants"
	"sterile-packaging-release-control/backend/internal/dto"
	"sterile-packaging-release-control/backend/internal/middleware"
)

type stubTimelineService struct {
	timeline *dto.BatchTimeline
	err      error
	gotID    uint
}

func (s *stubTimelineService) GetBatchTimeline(_ context.Context, id uint) (*dto.BatchTimeline, error) {
	s.gotID = id
	return s.timeline, s.err
}

func timelineTestRouter(role constants.Role, svc *stubTimelineService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(middleware.RequestContext())
	r.Use(func(c *gin.Context) {
		if role != "" {
			c.Set(middleware.ContextRole, role)
		}
		c.Next()
	})
	r.GET("/api/batches/:id/timeline", middleware.RequirePermission("audit:read"), NewTimelineHandler(svc).GetByBatch)
	return r
}

func performTimelineGet(r *gin.Engine, path string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestTimelineHandlerRejectsRoleWithoutAuditPermission(t *testing.T) {
	svc := &stubTimelineService{timeline: &dto.BatchTimeline{}}
	w := performTimelineGet(timelineTestRouter(constants.RoleViewer, svc), "/api/batches/5/timeline")
	if w.Code != http.StatusForbidden {
		t.Fatalf("viewer got status %d, want 403", w.Code)
	}
	if svc.gotID != 0 {
		t.Fatalf("service must not be called for unauthorized roles, got id %d", svc.gotID)
	}
}

func TestTimelineHandlerRejectsAnonymousUser(t *testing.T) {
	svc := &stubTimelineService{timeline: &dto.BatchTimeline{}}
	w := performTimelineGet(timelineTestRouter("", svc), "/api/batches/5/timeline")
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous got status %d, want 401", w.Code)
	}
}

func TestTimelineHandlerReturnsEventsForAuditor(t *testing.T) {
	svc := &stubTimelineService{timeline: &dto.BatchTimeline{
		BatchID: 5,
		BatchNo: "B-TL-01",
		Events: []dto.TimelineEvent{
			{ID: 10, Action: "batch.created", Category: "batch", StatusTo: "draft"},
		},
	}}
	w := performTimelineGet(timelineTestRouter(constants.RoleAdmin, svc), "/api/batches/5/timeline")
	if w.Code != http.StatusOK {
		t.Fatalf("admin got status %d, want 200: %s", w.Code, w.Body.String())
	}
	if svc.gotID != 5 {
		t.Fatalf("service got id %d, want 5", svc.gotID)
	}
	var body struct {
		Data      dto.BatchTimeline `json:"data"`
		RequestID string            `json:"requestId"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.Data.BatchNo != "B-TL-01" || len(body.Data.Events) != 1 || body.Data.Events[0].Action != "batch.created" {
		t.Fatalf("unexpected timeline payload: %+v", body.Data)
	}
	if body.RequestID == "" {
		t.Fatal("response should carry a request ID")
	}
}

func TestTimelineHandlerRejectsInvalidID(t *testing.T) {
	svc := &stubTimelineService{timeline: &dto.BatchTimeline{}}
	w := performTimelineGet(timelineTestRouter(constants.RoleAdmin, svc), "/api/batches/0/timeline")
	if w.Code != http.StatusBadRequest {
		t.Fatalf("invalid id got status %d, want 400", w.Code)
	}
}
