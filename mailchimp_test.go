package mailchimp_test

import (
	"encoding/json"
	"errors"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	mailchimp "github.com/jeffersongoncalves/laravel-go-mailchimp"
)

func newApp(t *testing.T, env map[string]string) *laraveltest.Client {
	t.Helper()
	return laraveltest.New(t, laravel.Options{Packages: []laravel.Package{mailchimp.New()}}, laraveltest.Env(env))
}

func TestHelpers(t *testing.T) {
	if got := mailchimp.BaseURL("abc123-us21"); got != "https://us21.api.mailchimp.com/3.0" {
		t.Errorf("BaseURL = %s", got)
	}
	if got := mailchimp.SubscriberHash(" Ada@Example.com"); got != "3e3417d7ef77d5932a6734b916515ed5" {
		t.Errorf("SubscriberHash = %s", got)
	}
}

func TestUsesTheDatacenterAndBasicAuth(t *testing.T) {
	client := newApp(t, map[string]string{"MAILCHIMP_API_KEY": "key-us21"})
	fake := httpclienttest.New(client).Respond("*", httpclienttest.JSON(map[string]any{"id": "x"}))
	m := mailchimp.From(client.Context())

	if _, err := m.Members().Add(client.Context(), "list1", "ada@example.com", mailchimp.Member{FirstName: "Ada"}); err != nil {
		t.Fatal(err)
	}
	fake.AssertSent(func(req *httpclienttest.Request) bool {
		var body map[string]any
		_ = json.Unmarshal(req.Body, &body)
		merge, _ := body["merge_fields"].(map[string]any)
		return req.URL == "https://us21.api.mailchimp.com/3.0/lists/list1/members" && req.Method == "POST" &&
			req.HasHeader("Authorization", "Basic YW55c3RyaW5nOmtleS11czIx") &&
			body["status"] == "subscribed" && body["email_address"] == "ada@example.com" &&
			len(merge) == 1 && merge["FNAME"] == "Ada" && body["tags"] == nil
	})

	if _, err := m.Campaigns().List(client.Context(), mailchimp.Page{Count: 10}, "sent", ""); err != nil {
		t.Fatal(err)
	}
	fake.AssertSent(func(req *httpclienttest.Request) bool {
		return req.URL == "https://us21.api.mailchimp.com/3.0/campaigns?count=10&status=sent"
	})
}

func TestErrorsUseDetail(t *testing.T) {
	client := newApp(t, map[string]string{"MAILCHIMP_BASE_URL": "http://mc.test/3.0"})
	httpclienttest.New(client).
		Respond("*/reports/*", httpclienttest.JSON(map[string]any{"title": "Resource Not Found", "detail": "The requested resource could not be found."}).WithStatus(404)).
		Respond("*", httpclienttest.JSON(map[string]any{}))
	m := mailchimp.From(client.Context())

	var apiErr *mailchimp.APIError
	_, err := m.Reports().Get(client.Context(), "c1")
	if !errors.As(err, &apiErr) || apiErr.Status != 404 || apiErr.Message != "The requested resource could not be found." {
		t.Errorf("err = %v", err)
	}
	if _, err := m.Campaigns().Send(client.Context(), "c1"); err != nil {
		t.Fatal(err)
	}
}
