package feature_test

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestUsersCanReviewAndEndOtherDatabaseSessions(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"SESSION_DRIVER": "database"}))
	password, err := hash.Make(client.Context(), "correct-horse-battery")
	if err != nil {
		t.Fatal(err)
	}
	user := models.User{Name: "Pemilik", Email: "sessions-owner@example.com", Password: password, IsActive: true}
	if err := model.Create(client.Context(), &user); err != nil {
		t.Fatal(err)
	}
	client.From("/login").Post("/login", url.Values{"email": {user.Email}, "password": {"correct-horse-battery"}}).AssertRedirect("/")

	otherSessionID := "sensitive-session-token-other-device"
	if err := db.Table("sessions").Insert(client.Context(), db.Values{
		"id": otherSessionID, "user_id": user.ID, "ip_address": "203.0.113.7", "user_agent": "Browser on another device",
		"payload": "{}", "last_activity": time.Now().Add(-time.Hour),
	}); err != nil {
		t.Fatal(err)
	}
	client.Get("/profile").AssertInertia("Profile/Index").
		AssertProp("sessionManagementAvailable", true).
		AssertProp("sessions.0.current", true).
		AssertProp("sessions.1.current", false).
		AssertProp("sessions.1.ip_address", "203.0.113.7").
		AssertPropMissing("sessions.0.id").
		AssertDontSee(otherSessionID)

	client.Post("/profile/sessions/end-others", nil).AssertRedirect("/profile")
	count, err := db.Table("sessions").WhereEq("user_id", user.ID).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("active sessions after ending other devices: %d, want 1", count)
	}
}

func TestLoginRateLimitCountsOnlyFailedCredentialsAndClearsAfterSuccess(t *testing.T) {
	client := tests.New(t)
	password, err := hash.Make(client.Context(), "correct-horse-battery")
	if err != nil {
		t.Fatal(err)
	}
	user := models.User{Name: "Pemilik", Email: "rate-limit-owner@example.com", Password: password, IsActive: true}
	if err := model.Create(client.Context(), &user); err != nil {
		t.Fatal(err)
	}

	for range 4 {
		client.From("/login").Post("/login", url.Values{"email": {user.Email}, "password": {"incorrect-password"}}).AssertInvalid("email")
	}
	client.From("/login").Post("/login", url.Values{"email": {user.Email}, "password": {"correct-horse-battery"}}).AssertRedirect("/")
	client.Post("/logout", nil).AssertRedirect("/login")

	for range 5 {
		client.From("/login").Post("/login", url.Values{"email": {user.Email}, "password": {"incorrect-password"}}).AssertInvalid("email")
	}
	client.From("/login").Post("/login", url.Values{"email": {user.Email}, "password": {"correct-horse-battery"}}).
		AssertInvalidMessage("email", "Terlalu banyak percobaan masuk")
}
