// Package mailchimp is a Mailchimp Marketing API v3 client for Laravel for Go:
// audiences (lists), members, campaigns, reports and automations. The
// datacenter comes from the API key suffix.
package mailchimp

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/httpclient"
)

// Object is a JSON object.
type Object = map[string]any

// Config holds the package settings, read from MAILCHIMP_* env vars.
type Config struct {
	APIKey  string // MAILCHIMP_API_KEY, e.g. abc123-us21 (the suffix is the datacenter)
	BaseURL string // MAILCHIMP_BASE_URL, overrides the datacenter URL (e.g. a mock server)
}

// APIError is a non-2xx answer, with Mailchimp's detail (or title) and the full body.
type APIError struct {
	Status  int
	Message string
	Body    any
}

func (e *APIError) Error() string {
	return fmt.Sprintf("mailchimp API error (%d): %s", e.Status, e.Message)
}

// BaseURL is https://<dc>.api.mailchimp.com/3.0, from the key's -<dc> suffix.
func BaseURL(apiKey string) string {
	datacenter := apiKey[strings.LastIndex(apiKey, "-")+1:]
	return "https://" + datacenter + ".api.mailchimp.com/3.0"
}

// SubscriberHash is the MD5 of the lowercased email, Mailchimp's member id.
func SubscriberHash(email string) string {
	sum := md5.Sum([]byte(strings.ToLower(strings.TrimSpace(email))))
	return hex.EncodeToString(sum[:])
}

// Mailchimp is the package and the client.
type Mailchimp struct {
	configure []func(cfg *Config)
	config    Config
}

// New returns the package. Configure functions run after the env is read.
func New(configure ...func(cfg *Config)) *Mailchimp {
	return &Mailchimp{configure: configure}
}

// WithConfig returns a client for cfg, without the package's env reading.
func WithConfig(cfg Config) *Mailchimp {
	return &Mailchimp{config: cfg}
}

// Register reads MAILCHIMP_* and installs the client.
func (m *Mailchimp) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := Config{
		APIKey:  env.String("MAILCHIMP_API_KEY", ""),
		BaseURL: env.String("MAILCHIMP_BASE_URL", ""),
	}
	for _, configure := range m.configure {
		configure(&cfg)
	}
	m.config = cfg
	app.Services(m)
	return nil
}

// From returns the Mailchimp installed on ctx's application.
func From(ctx context.Context) *Mailchimp {
	return laravel.ServicesOf[*Mailchimp](ctx)
}

func (m *Mailchimp) call(ctx context.Context, method, uri string, query url.Values, body any) (any, error) {
	base := m.config.BaseURL
	if base == "" {
		base = BaseURL(m.config.APIKey)
	}
	client := httpclient.BaseURL(strings.TrimRight(base, "/")).
		BasicAuth("anystring", m.config.APIKey).
		AcceptJSON()
	if len(query) > 0 {
		client = client.Query(query)
	}
	if body != nil {
		client = client.JSON(body)
	}
	res, err := client.Send(ctx, method, uri)
	if err != nil {
		return nil, err
	}
	var decoded any
	_ = json.Unmarshal(res.Body, &decoded)
	if res.Failed() {
		message := fmt.Sprintf("Mailchimp API error (HTTP %d).", res.Status)
		if object, ok := decoded.(Object); ok {
			if text, ok := object["detail"].(string); ok {
				message = text
			} else if text, ok := object["title"].(string); ok {
				message = text
			}
		}
		return nil, &APIError{Status: res.Status, Message: message, Body: decoded}
	}
	if decoded == nil {
		decoded = Object{}
	}
	return decoded, nil
}

// Get sends a GET; the result is the decoded JSON.
func (m *Mailchimp) Get(ctx context.Context, uri string, query url.Values) (any, error) {
	return m.call(ctx, "GET", uri, query, nil)
}

// Post sends a POST with a JSON body.
func (m *Mailchimp) Post(ctx context.Context, uri string, body any) (any, error) {
	return m.call(ctx, "POST", uri, nil, body)
}

// Patch sends a PATCH with a JSON body.
func (m *Mailchimp) Patch(ctx context.Context, uri string, body any) (any, error) {
	return m.call(ctx, "PATCH", uri, nil, body)
}

// Page is count/offset paging; zero values are left out.
type Page struct {
	Count, Offset int
}

func (p Page) query(extra ...string) url.Values {
	query := url.Values{}
	if p.Count > 0 {
		query.Set("count", strconv.Itoa(p.Count))
	}
	if p.Offset > 0 {
		query.Set("offset", strconv.Itoa(p.Offset))
	}
	for i := 0; i+1 < len(extra); i += 2 {
		if extra[i+1] != "" {
			query.Set(extra[i], extra[i+1])
		}
	}
	return query
}

// Lists are the audiences.
func (m *Mailchimp) Lists() Lists { return Lists{m} }

// Members are audience members.
func (m *Mailchimp) Members() Members { return Members{m} }

// Campaigns are the campaigns.
func (m *Mailchimp) Campaigns() Campaigns { return Campaigns{m} }

// Reports are the campaign reports.
func (m *Mailchimp) Reports() Reports { return Reports{m} }

// Automations are the classic automations.
func (m *Mailchimp) Automations() Automations { return Automations{m} }

type Lists struct{ m *Mailchimp }

func (l Lists) List(ctx context.Context, page Page) (any, error) {
	return l.m.Get(ctx, "/lists", page.query())
}

func (l Lists) Get(ctx context.Context, listID string) (any, error) {
	return l.m.Get(ctx, "/lists/"+url.PathEscape(listID), nil)
}

// Member holds the fields for adding or updating a member. Empty fields are left out.
type Member struct {
	Status    string // subscribed, unsubscribed, cleaned, pending or transactional
	FirstName string
	LastName  string
	Tags      []string
}

func (mb Member) payload(email string) Object {
	payload := Object{}
	if email != "" {
		payload["email_address"] = email
	}
	if mb.Status != "" {
		payload["status"] = mb.Status
	}
	merge := Object{}
	if mb.FirstName != "" {
		merge["FNAME"] = mb.FirstName
	}
	if mb.LastName != "" {
		merge["LNAME"] = mb.LastName
	}
	if len(merge) > 0 {
		payload["merge_fields"] = merge
	}
	if mb.Tags != nil {
		payload["tags"] = mb.Tags
	}
	return payload
}

type Members struct{ m *Mailchimp }

// List lists members; an empty status lists all.
func (ms Members) List(ctx context.Context, listID string, page Page, status string) (any, error) {
	return ms.m.Get(ctx, "/lists/"+url.PathEscape(listID)+"/members", page.query("status", status))
}

// Add adds a member; Status defaults to subscribed.
func (ms Members) Add(ctx context.Context, listID, email string, member Member) (any, error) {
	if member.Status == "" {
		member.Status = "subscribed"
	}
	return ms.m.Post(ctx, "/lists/"+url.PathEscape(listID)+"/members", member.payload(email))
}

// Update patches a member; subscriberHash is SubscriberHash(email).
func (ms Members) Update(ctx context.Context, listID, subscriberHash string, member Member) (any, error) {
	return ms.m.Patch(ctx, "/lists/"+url.PathEscape(listID)+"/members/"+url.PathEscape(subscriberHash), member.payload(""))
}

type Campaigns struct{ m *Mailchimp }

// List lists campaigns; empty status and kind (type) are left out.
func (c Campaigns) List(ctx context.Context, page Page, status, kind string) (any, error) {
	return c.m.Get(ctx, "/campaigns", page.query("status", status, "type", kind))
}

func (c Campaigns) Get(ctx context.Context, campaignID string) (any, error) {
	return c.m.Get(ctx, "/campaigns/"+url.PathEscape(campaignID), nil)
}

// Create creates a campaign; settings holds subject_line, from_name, reply_to, title, ...
func (c Campaigns) Create(ctx context.Context, listID, kind string, settings Object) (any, error) {
	clean := Object{}
	for key, value := range settings {
		if value != nil {
			clean[key] = value
		}
	}
	return c.m.Post(ctx, "/campaigns", Object{
		"type":       kind,
		"recipients": Object{"list_id": listID},
		"settings":   clean,
	})
}

func (c Campaigns) Send(ctx context.Context, campaignID string) (any, error) {
	return c.m.Post(ctx, "/campaigns/"+url.PathEscape(campaignID)+"/actions/send", Object{})
}

type Reports struct{ m *Mailchimp }

func (r Reports) Get(ctx context.Context, campaignID string) (any, error) {
	return r.m.Get(ctx, "/reports/"+url.PathEscape(campaignID), nil)
}

type Automations struct{ m *Mailchimp }

func (a Automations) List(ctx context.Context, page Page) (any, error) {
	return a.m.Get(ctx, "/automations", page.query())
}
