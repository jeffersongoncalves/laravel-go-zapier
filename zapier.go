// Package zapier is a Zapier client for Laravel for Go: send data to named Catch Hooks, and
// manage zaps, tasks and the profile through the API.
package zapier

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/httpclient"
)

// Config is the client config, read from ZAPIER_* env vars.
type Config struct {
	// APIKey (ZAPIER_API_KEY) is sent as X-API-Key (API calls only; hooks need none).
	APIKey string
	// BaseURL (ZAPIER_BASE_URL), default https://api.zapier.com/v1.
	BaseURL string
	// Timeout (ZAPIER_TIMEOUT, seconds), default 10.
	Timeout time.Duration
	// Hooks are named Catch Hook URLs: ZAPIER_HOOKS (name=url;name=url) plus
	// ZAPIER_HOOK_NEW_LEAD as new-lead.
	Hooks map[string]string
}

// DefaultConfig is the config without env vars.
func DefaultConfig() Config {
	return Config{BaseURL: "https://api.zapier.com/v1", Timeout: 10 * time.Second, Hooks: map[string]string{}}
}

var (
	// ErrMissingAPIKey is returned, before sending anything, by API calls without an API key.
	ErrMissingAPIKey = errors.New("Zapier API key is missing. Set ZAPIER_API_KEY.")
	// ErrUnknownHook is returned, before sending anything, for a hook name that isn't configured.
	ErrUnknownHook = errors.New("Zapier hook is not configured")
)

// APIError is an error status from Zapier: the status and the raw body.
type APIError struct {
	Status int
	Body   string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("Zapier answered HTTP %d: %s", e.Status, e.Body)
}

// Client is the package and the client.
type Client struct {
	configure []func(cfg *Config)
	config    Config
}

// New returns the package. configure runs after the env vars.
func New(configure ...func(cfg *Config)) *Client {
	c := &Client{configure: configure, config: DefaultConfig()}
	for _, f := range configure {
		f(&c.config)
	}
	return c
}

// WithConfig returns a client for cfg, without the package's env reading.
func WithConfig(cfg Config) *Client { return &Client{config: cfg} }

// Register reads ZAPIER_* and installs the client.
func (c *Client) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := DefaultConfig()
	cfg.APIKey = env.String("ZAPIER_API_KEY", "")
	if base := env.String("ZAPIER_BASE_URL", ""); base != "" {
		cfg.BaseURL = base
	}
	cfg.Timeout = time.Duration(env.Int("ZAPIER_TIMEOUT", 10)) * time.Second
	if url := env.String("ZAPIER_HOOK_NEW_LEAD", ""); url != "" {
		cfg.Hooks["new-lead"] = url
	}
	for name, url := range ParseHooks(env.String("ZAPIER_HOOKS", "")) {
		cfg.Hooks[name] = url
	}
	for _, f := range c.configure {
		f(&cfg)
	}
	c.config = cfg
	app.Services(c)
	return nil
}

// From resolves the registered client.
func From(ctx context.Context) *Client { return laravel.ServicesOf[*Client](ctx) }

// ParseHooks reads name=url;name=url into a map; blank or malformed entries are skipped.
func ParseHooks(value string) map[string]string {
	hooks := map[string]string{}
	for pair := range strings.SplitSeq(value, ";") {
		name, url, ok := strings.Cut(pair, "=")
		name, url = strings.TrimSpace(name), strings.TrimSpace(url)
		if ok && name != "" && url != "" {
			hooks[name] = url
		}
	}
	return hooks
}

func run(ctx context.Context, req *httpclient.Client, method, url string) (any, error) {
	res, err := req.Send(ctx, method, url)
	if err != nil {
		return nil, err
	}
	if res.Failed() {
		return nil, &APIError{Status: res.Status, Body: res.Text()}
	}
	data, _ := res.JSON[any]()
	return data, nil
}

func object(data any, err error) (map[string]any, error) {
	m, _ := data.(map[string]any)
	return m, err
}

// HookURL returns the URL of a named hook, or hook itself when it is a URL.
func (c *Client) HookURL(hook string) (string, error) {
	if strings.HasPrefix(hook, "http://") || strings.HasPrefix(hook, "https://") {
		return hook, nil
	}
	if url := c.config.Hooks[hook]; url != "" {
		return url, nil
	}
	return "", fmt.Errorf("%w: [%s]", ErrUnknownHook, hook)
}

// Send POSTs data as JSON to a Catch Hook (name or URL).
func (c *Client) Send(ctx context.Context, hook string, data any) (map[string]any, error) {
	url, err := c.HookURL(hook)
	if err != nil {
		return nil, err
	}
	return object(run(ctx, httpclient.Timeout(c.config.Timeout).AcceptJSON().JSON(data), http.MethodPost, url))
}

func (c *Client) api(ctx context.Context, method, path string) (any, error) {
	if c.config.APIKey == "" {
		return nil, ErrMissingAPIKey
	}
	req := httpclient.BaseURL(strings.TrimRight(c.config.BaseURL, "/")).
		Header("X-API-Key", c.config.APIKey).Timeout(c.config.Timeout).AcceptJSON()
	return run(ctx, req, method, path)
}

// Get sends GET path to the API.
func (c *Client) Get(ctx context.Context, path string) (any, error) {
	return c.api(ctx, http.MethodGet, path)
}

// Post sends POST path to the API.
func (c *Client) Post(ctx context.Context, path string) (any, error) {
	return c.api(ctx, http.MethodPost, path)
}

func (c *Client) Zaps(ctx context.Context) (any, error) { return c.Get(ctx, "/zaps") }

func (c *Client) Zap(ctx context.Context, id string) (map[string]any, error) {
	return object(c.Get(ctx, "/zaps/"+id))
}

func (c *Client) EnableZap(ctx context.Context, id string) (map[string]any, error) {
	return object(c.Post(ctx, "/zaps/"+id+"/on"))
}

func (c *Client) DisableZap(ctx context.Context, id string) (map[string]any, error) {
	return object(c.Post(ctx, "/zaps/"+id+"/off"))
}

func (c *Client) Tasks(ctx context.Context, zapID string) (any, error) {
	return c.Get(ctx, "/zaps/"+zapID+"/tasks")
}

func (c *Client) Profile(ctx context.Context) (map[string]any, error) {
	return object(c.Get(ctx, "/profiles/me"))
}
