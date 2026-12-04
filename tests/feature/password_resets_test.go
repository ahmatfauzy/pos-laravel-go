package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestUsersCanRequestAndUseSingleUsePasswordResetLink(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)
	user.IsActive = true
	if err := model.Save(client.Context(), &user); err != nil {
		t.Fatal(err)
	}

	client.Post("/forgot-password", url.Values{"email": {user.Email}}).AssertRedirect("/")
	sent := emails.Queued[auth.ResetPasswordEmail]()
	if len(sent) != 1 {
		t.Fatalf("queued %d reset emails, want 1", len(sent))
	}
	link, err := url.Parse(sent[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}
	token := strings.TrimPrefix(link.Path, "/reset-password/")
	if token == link.Path || token == "" {
		t.Fatalf("reset link path %q does not contain a reset token", link.Path)
	}
	client.Get("/reset-password/"+token+"?email="+url.QueryEscape(user.Email)).AssertInertia("Auth/ResetPassword").
		AssertProp("email", user.Email)
	client.Post("/reset-password", url.Values{
		"token":                 {token},
		"email":                 {user.Email},
		"password":              {"new-password-strong"},
		"password_confirmation": {"new-password-strong"},
	}).AssertRedirect("/login")

	updated, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !hash.Check("new-password-strong", updated.Password) {
		t.Fatal("password reset did not store the new password hash")
	}
	client.Get("/reset-password/" + token + "?email=" + url.QueryEscape(user.Email)).AssertInertia("Auth/ResetExpired")
}

func TestPasswordResetRequestDoesNotRevealUnknownEmails(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)

	client.Post("/forgot-password", url.Values{"email": {"unknown@example.com"}}).
		AssertRedirect("/").AssertInertia("Auth/Login").AssertFlash("status", "Jika email tersebut terdaftar, tautan reset akan dikirim.")
	emails.AssertNothingSent()
}
