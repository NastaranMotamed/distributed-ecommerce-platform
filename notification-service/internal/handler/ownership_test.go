package handler

import (
	"context"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"net/http/httptest"
	db "notification-service/internal/database/sqlc"
	"notification-service/internal/repository"
	"notification-service/internal/service"
	"testing"
)

type notificationRepo struct {
	repository.NotificationRepository
}

func (notificationRepo) GetNotificationByID(context.Context, int64) (db.Notification, error) {
	return db.Notification{ID: 1, UserID: 7}, nil
}
func (notificationRepo) ListNotificationsByUserID(context.Context, int64) ([]db.Notification, error) {
	return []db.Notification{{ID: 1, UserID: 7}}, nil
}
func TestNotificationOwnership(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, path := range []string{"/notifications/1", "/notifications/user/7"} {
		for _, tc := range []struct {
			id   int64
			role string
			want int
		}{{7, "user", 200}, {8, "user", 403}, {8, "admin", 403}, {0, "", 401}} {
			h := NewNotificationHandler(service.NewNotificationService(notificationRepo{}, logrus.New()), logrus.New())
			r := gin.New()
			r.Use(func(c *gin.Context) { c.Set("userID", tc.id); c.Set("role", tc.role) })
			r.GET("/notifications/:id", h.GetNotificationByID)
			r.GET("/notifications/user/:userId", h.ListNotificationsByUserID)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
			if w.Code != tc.want {
				t.Fatalf("%s user %d got %d", path, tc.id, w.Code)
			}
		}
	}
}
