package cuttly_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/toneflix/cuttly-laravel-go"
	laravel "go.laravel.com"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
)

const link = "https://facebook.com/marxemi"

func newApp(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	t.Helper()

	with = append([]laraveltest.Option{
		laraveltest.Env(map[string]string{"CUTTLY_API_KEY": "regular-key", "CUTTLY_TEAM_API_KEY": "team-key"}),
	}, with...)

	return laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{cuttly.New()},
	}, with...)
}

func TestThePackageReadsTheKeysFromTheEnvironment(t *testing.T) {
	client := newApp(t)

	cfg := cuttly.From(client.Context()).Config()
	if cfg.Key != "regular-key" || cfg.TeamKey != "team-key" {
		t.Fatalf("unexpected config %+v", cfg)
	}
}

func TestAnApplicationCanChangeTheKeysInCode(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{cuttly.New(func(cfg *cuttly.Config) { cfg.Key = "from-code" })},
	})

	if key := cuttly.From(client.Context()).Config().Key; key != "from-code" {
		t.Fatalf("expected the key from code, got %q", key)
	}
}

func TestAMissingKeyIsAnInvalidAPIKeyError(t *testing.T) {
	client := newApp(t, laraveltest.Env(map[string]string{"CUTTLY_API_KEY": "", "CUTTLY_TEAM_API_KEY": ""}))
	fake := httpclienttest.New(client)
	ctx := client.Context()

	if _, err := cuttly.From(ctx).Regular().Shorten(ctx, link); !errors.Is(err, cuttly.ErrInvalidAPIKey) {
		t.Fatalf("expected ErrInvalidAPIKey, got %v", err)
	}

	if _, err := cuttly.From(ctx).Team().Shorten(ctx, link); !errors.Is(err, cuttly.ErrInvalidAPIKey) {
		t.Fatalf("expected ErrInvalidAPIKey, got %v", err)
	}

	fake.AssertNothingSent()
}

func TestTheRegularAPIShortensALink(t *testing.T) {
	client := newApp(t)
	fake := httpclienttest.New(client).Respond("cutt.ly/api/api.php*", httpclienttest.JSON(map[string]any{
		"url": map[string]any{"status": 7, "fullLink": link, "shortLink": "https://cutt.ly/john"},
	}))
	ctx := client.Context()

	res, err := cuttly.From(ctx).Regular().NoTitle().Public().Name("john").Shorten(ctx, link)
	if err != nil {
		t.Fatal(err)
	}

	if res.FullLink != link || res.ShortLink != "https://cutt.ly/john" {
		t.Fatalf("unexpected response %+v", res)
	}

	fake.AssertSent(func(req *httpclienttest.Request) bool {
		return strings.HasPrefix(req.URL, "https://cutt.ly/api/api.php?") &&
			strings.Contains(req.URL, "key=regular-key") &&
			strings.Contains(req.URL, "noTitle=1") &&
			strings.Contains(req.URL, "public=1") &&
			strings.Contains(req.URL, "name=john") &&
			strings.Contains(req.URL, "short=https%3A%2F%2Ffacebook.com%2Fmarxemi")
	})
}

func TestTheRegularAPIEditsAndDeletesALink(t *testing.T) {
	client := newApp(t)
	fake := httpclienttest.New(client).Respond("cutt.ly/api/api.php*", httpclienttest.JSON(map[string]any{"status": 1}))
	ctx := client.Context()

	edit, err := cuttly.From(ctx).Regular().Name("jane").Edit(ctx, "https://cutt.ly/john")
	if err != nil || edit.Status != 1 {
		t.Fatalf("edit: %+v, %v", edit, err)
	}

	deleted, err := cuttly.From(ctx).Regular().Delete(ctx, "https://cutt.ly/jane")
	if err != nil || deleted.Status != 1 {
		t.Fatalf("delete: %+v, %v", deleted, err)
	}

	fake.AssertSent(func(req *httpclienttest.Request) bool {
		return strings.Contains(req.URL, "delete=1") && strings.Contains(req.URL, "edit=https")
	})
}

func TestTheRegularAPIGetsStats(t *testing.T) {
	client := newApp(t)
	httpclienttest.New(client).Respond("cutt.ly/api/api.php*", httpclienttest.JSON(map[string]any{
		"stats": map[string]any{"status": 1, "clicks": 3, "fullLink": link, "facebook": 2, "devices": map[string]any{"dev": []any{}}},
	}))
	ctx := client.Context()

	stats, err := cuttly.From(ctx).Regular().Stats(ctx, "https://cutt.ly/john", "2026-01-01", "")
	if err != nil {
		t.Fatal(err)
	}

	if stats.Clicks != 3 || stats.Facebook != 2 || stats.FullLink != link || string(stats.Devices) != `{"dev":[]}` {
		t.Fatalf("unexpected stats %+v", stats)
	}
}

func TestTheTeamAPIUsesActions(t *testing.T) {
	client := newApp(t)
	fake := httpclienttest.New(client).Respond("cutt.ly/team/API/index.php*", httpclienttest.JSON(map[string]any{
		"status": 7, "fullLink": link, "shortLink": "https://cutt.ly/team-john",
	}))
	ctx := client.Context()

	res, err := cuttly.From(ctx).Team().Title("Marx").Domain("toneflix.link").Shorten(ctx, link)
	if err != nil {
		t.Fatal(err)
	}

	if res.ShortLink != "https://cutt.ly/team-john" {
		t.Fatalf("unexpected response %+v", res)
	}

	fake.AssertSent(func(req *httpclienttest.Request) bool {
		return strings.Contains(req.URL, "key=team-key") && strings.Contains(req.URL, "action=shorten") &&
			strings.Contains(req.URL, "title=Marx") && strings.Contains(req.URL, "domain=toneflix.link")
	})
}

func TestErrorsUseThePHPMessages(t *testing.T) {
	cases := []struct {
		name    string
		pattern string
		answer  httpclienttest.Answer
		send    func(c *cuttly.Cuttly, client *laraveltest.Client) error
		message string
		badKey  bool
	}{
		{
			name: "shorten", pattern: "cutt.ly/api/api.php*",
			answer: httpclienttest.JSON(map[string]any{"url": map[string]any{"status": 3}}),
			send: func(c *cuttly.Cuttly, client *laraveltest.Client) error {
				_, err := c.Regular().Shorten(client.Context(), link)
				return err
			},
			message: "The preferred link name you provided is already taken.",
		},
		{
			name: "rejected key", pattern: "cutt.ly/api/api.php*",
			answer: httpclienttest.JSON(map[string]any{"auth": false}).WithStatus(401),
			send: func(c *cuttly.Cuttly, client *laraveltest.Client) error {
				_, err := c.Regular().Shorten(client.Context(), link)
				return err
			},
			message: "Invalid api key provided.", badKey: true,
		},
		{
			name: "edit", pattern: "cutt.ly/api/api.php*",
			answer: httpclienttest.JSON(map[string]any{"status": 3}),
			send: func(c *cuttly.Cuttly, client *laraveltest.Client) error {
				_, err := c.Regular().Edit(client.Context(), "https://cutt.ly/nope")
				return err
			},
			message: "The url does not exist or you do not own it.",
		},
		{
			name: "stats", pattern: "cutt.ly/team/API/index.php*",
			answer: httpclienttest.JSON(map[string]any{"stats": map[string]any{"status": 0}}),
			send: func(c *cuttly.Cuttly, client *laraveltest.Client) error {
				_, err := c.Team().Stats(client.Context(), "https://cutt.ly/nope", "", "")
				return err
			},
			message: "This shortened link does not exist.",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client := newApp(t)
			httpclienttest.New(client).Respond(tc.pattern, tc.answer)

			err := tc.send(cuttly.From(client.Context()), client)

			var cuttlyErr *cuttly.Error
			if !errors.As(err, &cuttlyErr) || cuttlyErr.Message != tc.message {
				t.Fatalf("expected %q, got %v", tc.message, err)
			}

			if errors.Is(err, cuttly.ErrInvalidAPIKey) != tc.badKey {
				t.Fatalf("ErrInvalidAPIKey match should be %v", tc.badKey)
			}
		})
	}
}
