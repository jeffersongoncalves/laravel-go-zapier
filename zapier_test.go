package zapier_test

import (
	"errors"
	"reflect"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"github.com/jeffersongoncalves/laravel-go-zapier"
)

func zap(apiKey string) *zapier.Client {
	cfg := zapier.DefaultConfig()
	cfg.APIKey = apiKey
	cfg.Hooks = zapier.ParseHooks("new-lead=https://hooks.zapier.com/hooks/catch/1/abc; broken ;=x")
	return zapier.WithConfig(cfg)
}

func TestParsesHooks(t *testing.T) {
	hooks := zapier.ParseHooks("a=https://x; b = https://y ;c=")
	if len(hooks) != 2 || hooks["b"] != "https://y" {
		t.Errorf("hooks = %v", hooks)
	}
}

func TestSendsToHooksAndCallsTheAPI(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{zapier.New()}})
	http := httpclienttest.New(client).
		Respond("https://hooks.zapier.com/*", httpclienttest.JSON(map[string]any{"status": "success"})).
		Respond("*", httpclienttest.JSON(map[string]any{"id": "z1"}))
	ctx := client.Context()
	z := zap("key")

	res, err := z.Send(ctx, "new-lead", map[string]any{"email": "ann@acme.com"})
	if err != nil || res["status"] != "success" {
		t.Fatalf("res = %v, %v", res, err)
	}
	if _, err := z.Send(ctx, "https://hooks.zapier.com/hooks/catch/9/xyz", map[string]any{}); err != nil {
		t.Fatal(err)
	}
	if _, err := z.EnableZap(ctx, "z1"); err != nil {
		t.Fatal(err)
	}

	sent := http.Sent()
	body, _ := sent[0].JSON[map[string]any]()
	if sent[0].URL != "https://hooks.zapier.com/hooks/catch/1/abc" || sent[0].Header.Get("X-API-Key") != "" ||
		!reflect.DeepEqual(body, map[string]any{"email": "ann@acme.com"}) {
		t.Errorf("sent[0] = %s %v %v", sent[0].URL, sent[0].Header, body)
	}
	if sent[1].URL != "https://hooks.zapier.com/hooks/catch/9/xyz" {
		t.Errorf("sent[1] = %s", sent[1].URL)
	}
	if sent[2].Method != "POST" || sent[2].URL != "https://api.zapier.com/v1/zaps/z1/on" || !sent[2].HasHeader("X-API-Key", "key") {
		t.Errorf("sent[2] = %s %s %v", sent[2].Method, sent[2].URL, sent[2].Header)
	}
}

func TestErrors(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{})
	http := httpclienttest.New(client).Respond("*", httpclienttest.Text("gone").WithStatus(410))
	ctx := client.Context()

	if _, err := zap("key").Send(ctx, "unknown", map[string]any{}); !errors.Is(err, zapier.ErrUnknownHook) {
		t.Errorf("err = %v", err)
	}
	if _, err := zap("").Zaps(ctx); !errors.Is(err, zapier.ErrMissingAPIKey) {
		t.Errorf("err = %v", err)
	}
	if n := len(http.Sent()); n != 0 {
		t.Errorf("sent %d requests", n)
	}
	_, err := zap("key").Send(ctx, "new-lead", map[string]any{})
	var api *zapier.APIError
	if !errors.As(err, &api) || api.Status != 410 || api.Body != "gone" {
		t.Errorf("err = %v", err)
	}
}
