//go:build live

package cuttly_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/toneflix/cuttly-laravel-go"
	"go.laravel.com/laraveltest"
)

// newLiveClient returns a client for the real Cutt.ly API, using the keys in
// CUTTLY_API_KEY and CUTTLY_TEAM_API_KEY.
func newLiveClient(t *testing.T) (context.Context, *cuttly.Cuttly) {
	t.Helper()

	client := newApp(t, laraveltest.Env(map[string]string{
		"CUTTLY_API_KEY":      os.Getenv("CUTTLY_API_KEY"),
		"CUTTLY_TEAM_API_KEY": os.Getenv("CUTTLY_TEAM_API_KEY"),
	}))
	ctx := client.Context()

	return ctx, cuttly.From(ctx)
}

func uniqueName() string {
	return fmt.Sprintf("john%d", time.Now().UnixNano())
}

// renamed returns the short link that shortLink becomes once its alias is
// changed to name.
func renamed(shortLink, name string) string {
	return shortLink[:strings.LastIndex(shortLink, "/")+1] + name
}

// throttle pauses for CUTTLY_THROTTLE_SECONDS so calls stay within the API's
// per-minute limit.
func throttle() {
	seconds, _ := strconv.Atoi(os.Getenv("CUTTLY_THROTTLE_SECONDS"))

	time.Sleep(time.Duration(seconds) * time.Second)
}

// runLive runs calls against Cutt.ly, waiting out the rate limit and trying
// once more if it refuses them.
func runLive(t *testing.T, calls func() error) {
	t.Helper()
	throttle()

	err := calls()

	var cuttlyErr *cuttly.Error
	if errors.As(err, &cuttlyErr) && strings.Contains(cuttlyErr.Message, "Too many requests") {
		throttle()
		err = calls()
	}

	if err != nil {
		t.Fatal(err)
	}
}

func TestLiveRegularAPIShortensALink(t *testing.T) {
	ctx, c := newLiveClient(t)

	runLive(t, func() error {
		res, err := c.Regular().NoTitle().Public().Name(uniqueName()).Shorten(ctx, link)
		if err != nil {
			return err
		}

		if res.FullLink != link {
			t.Errorf("expected the full link %q, got %q", link, res.FullLink)
		}

		_, err = c.Regular().Delete(ctx, res.ShortLink)

		return err
	})
}

func TestLiveRegularAPIShortensALinkWithMinimalOptions(t *testing.T) {
	ctx, c := newLiveClient(t)

	runLive(t, func() error {
		res, err := c.Regular().Shorten(ctx, link)
		if err != nil {
			return err
		}

		if res.FullLink != link {
			t.Errorf("expected the full link %q, got %q", link, res.FullLink)
		}

		_, err = c.Regular().Delete(ctx, res.ShortLink)

		return err
	})
}

func TestLiveRegularAPIEditsALink(t *testing.T) {
	ctx, c := newLiveClient(t)

	runLive(t, func() error {
		res, err := c.Regular().NoTitle().Public().Name(uniqueName()).Shorten(ctx, link)
		if err != nil {
			return err
		}

		name := uniqueName()
		edit, err := c.Regular().NoTitle().Name(name).Edit(ctx, res.ShortLink)
		if err != nil {
			return err
		}

		if edit.Status != 1 {
			t.Errorf("expected status 1, got %d", edit.Status)
		}

		_, err = c.Regular().Delete(ctx, renamed(res.ShortLink, name))

		return err
	})
}

func TestLiveRegularAPIDeletesALink(t *testing.T) {
	ctx, c := newLiveClient(t)

	runLive(t, func() error {
		res, err := c.Regular().NoTitle().Public().Name(uniqueName()).Shorten(ctx, link)
		if err != nil {
			return err
		}

		deleted, err := c.Regular().Delete(ctx, res.ShortLink)
		if err != nil {
			return err
		}

		if deleted.Status != 1 {
			t.Errorf("expected status 1, got %d", deleted.Status)
		}

		return nil
	})
}

func TestLiveRegularAPIGetsStats(t *testing.T) {
	ctx, c := newLiveClient(t)

	runLive(t, func() error {
		res, err := c.Regular().NoTitle().Public().Name(uniqueName()).Shorten(ctx, link)
		if err != nil {
			return err
		}

		stats, err := c.Regular().Stats(ctx, res.ShortLink, "", "")
		if err != nil {
			return err
		}

		if stats.FullLink != link || stats.ShortLink != res.ShortLink {
			t.Errorf("unexpected stats %+v", stats)
		}

		_, err = c.Regular().Delete(ctx, res.ShortLink)

		return err
	})
}

func TestLiveTeamAPIShortensALink(t *testing.T) {
	ctx, c := newLiveClient(t)

	runLive(t, func() error {
		res, err := c.Team().NoTitle().Public().Name(uniqueName()).Shorten(ctx, link)
		if err != nil {
			return err
		}

		if res.FullLink != link {
			t.Errorf("expected the full link %q, got %q", link, res.FullLink)
		}

		_, err = c.Team().Delete(ctx, res.ShortLink)

		return err
	})
}

func TestLiveTeamAPIEditsALink(t *testing.T) {
	ctx, c := newLiveClient(t)

	runLive(t, func() error {
		res, err := c.Team().NoTitle().Public().Name(uniqueName()).Shorten(ctx, link)
		if err != nil {
			return err
		}

		name := uniqueName()
		edit, err := c.Team().NoTitle().Name(name).Edit(ctx, res.ShortLink)
		if err != nil {
			return err
		}

		if edit.Status != 1 {
			t.Errorf("expected status 1, got %d", edit.Status)
		}

		_, err = c.Team().Delete(ctx, renamed(res.ShortLink, name))

		return err
	})
}

func TestLiveTeamAPIDeletesALink(t *testing.T) {
	ctx, c := newLiveClient(t)

	runLive(t, func() error {
		res, err := c.Team().NoTitle().Public().Name(uniqueName()).Shorten(ctx, link)
		if err != nil {
			return err
		}

		deleted, err := c.Team().Delete(ctx, res.ShortLink)
		if err != nil {
			return err
		}

		if deleted.Status != 1 {
			t.Errorf("expected status 1, got %d", deleted.Status)
		}

		return nil
	})
}

func TestLiveTeamAPIGetsStats(t *testing.T) {
	ctx, c := newLiveClient(t)

	runLive(t, func() error {
		res, err := c.Team().NoTitle().Public().Name(uniqueName()).Shorten(ctx, link)
		if err != nil {
			return err
		}

		stats, err := c.Team().Stats(ctx, res.ShortLink, "", "")
		if err != nil {
			return err
		}

		if stats.FullLink != link || stats.ShortLink != res.ShortLink {
			t.Errorf("unexpected stats %+v", stats)
		}

		_, err = c.Team().Delete(ctx, res.ShortLink)

		return err
	})
}
