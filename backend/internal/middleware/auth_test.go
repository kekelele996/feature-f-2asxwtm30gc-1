package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"sterile-packaging-release-control/backend/internal/constants"
	"sterile-packaging-release-control/backend/internal/model"
	"sterile-packaging-release-control/backend/internal/util"
)

type authUserRepository struct{ user *model.User }

func (r authUserRepository) FindByUsername(context.Context, string) (*model.User, error) {
	return r.user, nil
}
func (r authUserRepository) Find(context.Context, uint) (*model.User, error) { return r.user, nil }
func (r authUserRepository) Create(context.Context, *model.User) error       { return nil }
func (r authUserRepository) Count(context.Context) (int64, error)            { return 1, nil }

func signedRequest(t *testing.T, role constants.Role, user *model.User) *httptest.ResponseRecorder {
	t.Helper()
	const secret = "test-secret-that-is-long-enough"
	token, _, err := util.SignToken(secret, time.Hour, user.ID, user.Username, user.DisplayName, role)
	if err != nil {
		t.Fatal(err)
	}
	r := gin.New()
	r.Use(RequestContext(), Auth(secret, authUserRepository{user: user}), RequirePermission("release:write"))
	r.GET("/secured", func(c *gin.Context) { c.Status(http.StatusNoContent) })
	req := httptest.NewRequest(http.MethodGet, "/secured", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	response := httptest.NewRecorder()
	r.ServeHTTP(response, req)
	return response
}

func TestAuthUsesCurrentDatabaseRole(t *testing.T) {
	gin.SetMode(gin.TestMode)
	user := &model.User{Base: model.Base{ID: 7}, Username: "reviewer", DisplayName: "复核员", Role: constants.RoleViewer, Active: true}
	response := signedRequest(t, constants.RoleApprover, user)
	if response.Code != http.StatusForbidden {
		t.Fatalf("stale privileged token returned %d, want 403", response.Code)
	}
}

func TestAuthRejectsDisabledUser(t *testing.T) {
	gin.SetMode(gin.TestMode)
	user := &model.User{Base: model.Base{ID: 7}, Username: "reviewer", DisplayName: "复核员", Role: constants.RoleApprover, Active: false}
	response := signedRequest(t, constants.RoleApprover, user)
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("disabled user returned %d, want 401", response.Code)
	}
}

func TestRequestContextReplacesUnsafeRequestID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(RequestContext())
	r.GET("/", func(c *gin.Context) { c.Status(http.StatusNoContent) })
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("X-Request-ID", "invalid request id")
	response := httptest.NewRecorder()
	r.ServeHTTP(response, req)
	if got := response.Header().Get("X-Request-ID"); got == "" || got == req.Header.Get("X-Request-ID") {
		t.Fatalf("unsafe request ID was not replaced: %q", got)
	}
}

func signedRequestWithPermission(t *testing.T, role constants.Role, permission string, user *model.User) *httptest.ResponseRecorder {
	t.Helper()
	const secret = "test-secret-that-is-long-enough"
	token, _, err := util.SignToken(secret, time.Hour, user.ID, user.Username, user.DisplayName, role)
	if err != nil {
		t.Fatal(err)
	}
	r := gin.New()
	r.Use(RequestContext(), Auth(secret, authUserRepository{user: user}), RequirePermission(permission))
	r.GET("/secured", func(c *gin.Context) { c.Status(http.StatusNoContent) })
	req := httptest.NewRequest(http.MethodGet, "/secured", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	response := httptest.NewRecorder()
	r.ServeHTTP(response, req)
	return response
}

func TestAuditReadPermissionEnforcement(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cases := []struct {
		name     string
		role     constants.Role
		expected int
	}{
		{"admin has audit:read", constants.RoleAdmin, http.StatusNoContent},
		{"inspector has audit:read", constants.RoleInspector, http.StatusNoContent},
		{"approver has audit:read", constants.RoleApprover, http.StatusNoContent},
		{"operator lacks audit:read", constants.RoleOperator, http.StatusForbidden},
		{"viewer lacks audit:read", constants.RoleViewer, http.StatusForbidden},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			user := &model.User{Base: model.Base{ID: 1}, Username: string(tc.role), DisplayName: "测试用户", Role: tc.role, Active: true}
			response := signedRequestWithPermission(t, tc.role, "audit:read", user)
			if response.Code != tc.expected {
				t.Fatalf("role %s returned %d, want %d", tc.role, response.Code, tc.expected)
			}
		})
	}
}
