// Package cuttly is a Laravel Go package for the Cutt.ly link shortening API.
//
// It is the Go port of the toneflix-code/cuttly-laravel PHP package. Install
// it with [New] in laravel.Options.Packages, set CUTTLY_API_KEY (and
// CUTTLY_TEAM_API_KEY for the Team API), then reach the client with [From]:
//
//	link, err := cuttly.From(r).Regular().Name("my-link").Shorten(r, "https://example.com")
package cuttly

import (
	"context"

	laravel "go.laravel.com"
)

// Config is the package's settings.
type Config struct {
	// Key is the Regular API key. CUTTLY_API_KEY sets it.
	Key string
	// TeamKey is the Team API key. CUTTLY_TEAM_API_KEY sets it.
	TeamKey string
}

// Cuttly is the Cutt.ly client and the package's service. Install it with
// laravel.Options.Packages.
type Cuttly struct {
	configure []func(cfg *Config)
	cfg       Config
}

// New returns the package. Each configure function changes the settings
// that the package read from the environment.
func New(configure ...func(cfg *Config)) *Cuttly {
	return &Cuttly{configure: configure}
}

// Register installs the package in an application.
func (c *Cuttly) Register(app *laravel.Registrar) error {
	env := app.Env()
	c.cfg = Config{
		Key:     env.String("CUTTLY_API_KEY", ""),
		TeamKey: env.String("CUTTLY_TEAM_API_KEY", ""),
	}

	for _, change := range c.configure {
		change(&c.cfg)
	}

	app.Services(c)

	return nil
}

// From returns the Cuttly client that ctx's application installed, the Go
// counterpart of the PHP package's Cuttly facade. It panics when the
// application didn't install the package.
func From(ctx context.Context) *Cuttly {
	return laravel.ServicesOf[*Cuttly](ctx)
}

// Config returns the client's settings.
func (c *Cuttly) Config() Config {
	return c.cfg
}

// Regular starts a request to the Regular API, available to every Cutt.ly
// user whatever their subscription plan. Sending it returns an error that
// matches [ErrInvalidAPIKey] when no Regular API key is configured.
func (c *Cuttly) Regular() *Regular {
	return &Regular{request: newRequest(regularURL, c.cfg.Key, "No Cutt.ly API key has been configured.")}
}

// Team starts a request to the Team API, available on the Team plan or
// higher. Sending it returns an error that matches [ErrInvalidAPIKey] when
// no Team API key is configured.
func (c *Cuttly) Team() *Team {
	return &Team{request: newRequest(teamURL, c.cfg.TeamKey, "No Cutt.ly Team API key has been configured.")}
}
