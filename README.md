# Cuttly Laravel for Go

A [Laravel Go](https://laravel.com/go) package for the [Cutt.ly](https://cutt.ly) link shortening API. It's the Go port of [toneflix-code/cuttly-laravel](https://github.com/toneflix/cuttly-laravel), with the same Regular and Team APIs, options and error messages.

## Requirements

- Go 1.27 or newer
- `go.laravel.com` v0.2

## Installation

```shell
go get github.com/toneflix/cuttly-laravel-go
```

Add the package to `bootstrap/app.go`:

```go
import cuttly "github.com/toneflix/cuttly-laravel-go"

func Options() laravel.Options {
	return laravel.Options{
		Packages: []laravel.Package{cuttly.New()},
	}
}
```

Then set your keys in `.env`:

```dotenv
CUTTLY_API_KEY=
CUTTLY_TEAM_API_KEY=
```

To set them in code instead, pass a function to `New`:

```go
cuttly.New(func(cfg *cuttly.Config) {
	cfg.Key = "my-key"
})
```

## Usage

`cuttly.From(ctx)` returns the client. It's the counterpart of the PHP `Cuttly` facade, and a `*web.Request` works as the context.

```go
func Shorten(r *web.Request) *web.Response {
	c := cuttly.From(r)

	// Regular API
	link, err := c.Regular().NoTitle().Public().Name("my-link").Shorten(r, "https://example.com")
	if err != nil {
		return web.Fail(err)
	}

	c.Regular().Name("new-name").Edit(r, link.ShortLink)
	stats, _ := c.Regular().Stats(r, link.ShortLink, "2026-01-01", "")
	c.Regular().Delete(r, link.ShortLink)

	// Team API
	c.Team().Title("Example").Domain("my.domain").Shorten(r, "https://example.com")

	return web.Text(fmt.Sprintf("%s has %d clicks", link.ShortLink, stats.Clicks))
}
```

| PHP | Go |
| --- | --- |
| `Cuttly::regular()` / `Cuttly::team()` | `c.Regular()` / `c.Team()` |
| `tag`, `source`, `unique`, `name`, `public`, `noTitle`, `userDomain` | `Tag`, `Source`, `Unique`, `Name`, `Public`, `NoTitle`, `UserDomain` |
| `shorten`, `edit`, `delete` | `Shorten`, `Edit`, `Delete`, each taking a context |
| `stats($url, $from, $to)` | `Stats(ctx, url, from, to)`, with `""` for no date |
| `InvalidApiKeyException` | `errors.Is(err, cuttly.ErrInvalidAPIKey)` |
| `FailedRequestException` | `*cuttly.Error` with `Message` and `Code` |

### Differences from the PHP package

- A missing key is reported when the request is sent, not when `Regular()` or `Team()` is called. That keeps the builder chainable.
- A shorten or edit answer whose status is a known Cutt.ly error code returns an error with the PHP package's message. The PHP package returned those as a response with that status.
- An answer that isn't JSON is a `*cuttly.Error` with the message "No Data Available" and code 1. The PHP package returned an empty `BaseResponse`.
- The nested `Bots`, `Refs` and `Devices` stats stay as `json.RawMessage`, exactly as Cutt.ly sends them.

## Testing

```shell
go test ./...
```

The tests fake Cutt.ly with `httpclienttest`, so they don't need API keys or network access.

The tests in `live_test.go` call the real API and only build with the `live` tag. To run them, set both keys and space the tests out to stay within Cutt.ly's rate limit:

```shell
CUTTLY_THROTTLE_SECONDS=61 go test -tags live -run '^TestLive' -v -count=1 -timeout 30m .
```

## License

MIT. See [LICENSE.md](LICENSE.md).
