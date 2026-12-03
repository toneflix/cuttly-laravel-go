package cuttly

import (
	"context"
	"encoding/json"
	"net/url"
	"strconv"

	"go.laravel.com/httpclient"
)

const (
	regularURL = "https://cutt.ly/api/api.php"
	teamURL    = "https://cutt.ly/team/API/index.php"
)

// request holds what the Regular and Team builders share.
type request struct {
	baseURL    string
	key        string
	missingKey string
	query      url.Values
}

func newRequest(baseURL, key, missingKey string) request {
	return request{baseURL: baseURL, key: key, missingKey: missingKey, query: url.Values{}}
}

func (r *request) dates(from, to string) {
	if from != "" {
		r.query.Set("date_from", from)
	}

	if to != "" {
		r.query.Set("date_to", to)
	}
}

// send sends the request and decodes the JSON body, turning Cutt.ly's error
// answers into errors.
func (r *request) send(ctx context.Context, op operation) (any, error) {
	if r.key == "" {
		return nil, invalidKey(r.missingKey)
	}

	query := url.Values{"key": {r.key}}
	for key, values := range r.query {
		query[key] = values
	}

	res, err := httpclient.Query(query).AcceptJSON().Get(ctx, r.baseURL)
	if err != nil {
		return nil, err
	}

	body := res.Text()
	if res.ClientError() || res.ServerError() {
		return nil, fromBody(op, body)
	}

	var data any
	if err := json.Unmarshal([]byte(body), &data); err != nil {
		return nil, failed("No Data Available", 1)
	}

	if _, ok := data.(string); ok {
		return nil, fromBody(op, body)
	}

	return data, nil
}

func decode[T any](data any) (*T, error) {
	raw, err := json.Marshal(data)
	if err != nil {
		return nil, failed(err.Error(), 1)
	}

	var out T
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, failed(err.Error(), 1)
	}

	return &out, nil
}

func shortenResponse(data any) (*ShortenResponse, error) {
	if status, ok := intField(data, "status"); ok {
		if err := fromStatus(opShorten, status); err != nil {
			return nil, err
		}
	}

	return decode[ShortenResponse](data)
}

func baseResponse(data any) (*BaseResponse, error) {
	if status, ok := intField(data, "status"); ok {
		if err := fromStatus(opEdit, status); err != nil {
			return nil, err
		}
	}

	return decode[BaseResponse](data)
}

func statsResponse(data any) (*StatsResponse, error) {
	stats, ok := field(data, "stats")
	if !ok {
		raw, _ := json.Marshal(data)
		return nil, fromBody(opStats, string(raw))
	}

	if status, ok := intField(stats, "status"); ok && status != 1 {
		raw, _ := json.Marshal(stats)
		return nil, fromBody(opStats, string(raw))
	}

	return decode[StatsResponse](stats)
}

// Regular is a request to the Regular API, available to every Cutt.ly user.
type Regular struct {
	request
}

// Tag sets the tag to add to the shortened link.
func (r *Regular) Tag(tag string) *Regular { r.query.Set("tag", tag); return r }

// Source changes the source URL of a shortened link.
func (r *Regular) Source(source string) *Regular { r.query.Set("source", source); return r }

// Unique sets a unique stat count for a short link.
func (r *Regular) Unique(unique int) *Regular { r.query.Set("unique", strconv.Itoa(unique)); return r }

// Name sets your desired short link alias, if it isn't already taken.
func (r *Regular) Name(name string) *Regular { r.query.Set("name", name); return r }

// NoTitle skips fetching the page title, for a faster answer. Available on
// the Team Enterprise plan.
func (r *Regular) NoTitle() *Regular { r.query.Set("noTitle", "1"); return r }

// Public makes the link's click stats public. Available from the Single plan.
func (r *Regular) Public() *Regular { r.query.Set("public", "1"); return r }

// UserDomain uses the approved, active domain from your account. Available
// from the Single plan.
func (r *Regular) UserDomain() *Regular { r.query.Set("userDomain", "1"); return r }

// Shorten shortens a link.
func (r *Regular) Shorten(ctx context.Context, link string) (*ShortenResponse, error) {
	r.query.Set("short", link)

	data, err := r.send(ctx, opShorten)
	if err != nil {
		return nil, err
	}

	shortened, _ := field(data, "url")

	return shortenResponse(shortened)
}

// Edit edits a shortened link with the options set on this request.
func (r *Regular) Edit(ctx context.Context, shortLink string) (*BaseResponse, error) {
	r.query.Set("edit", shortLink)

	data, err := r.send(ctx, opEdit)
	if err != nil {
		return nil, err
	}

	return baseResponse(data)
}

// Delete deletes a shortened link.
func (r *Regular) Delete(ctx context.Context, shortLink string) (*BaseResponse, error) {
	r.query.Set("delete", "1")

	return r.Edit(ctx, shortLink)
}

// Stats returns the click statistics for a shortened link, limited to dates
// between from and to (YYYY-MM-DD) when they aren't empty.
func (r *Regular) Stats(ctx context.Context, shortLink, from, to string) (*StatsResponse, error) {
	r.query.Set("stats", shortLink)
	r.dates(from, to)

	data, err := r.send(ctx, opStats)
	if err != nil {
		return nil, err
	}

	return statsResponse(data)
}

// Team is a request to the Team API, available on the Team plan or higher.
type Team struct {
	request
}

// Tag sets the tag to add to the shortened link.
func (t *Team) Tag(tag string) *Team { t.query.Set("tag", tag); return t }

// Source changes the source URL of a shortened link.
func (t *Team) Source(source string) *Team { t.query.Set("source", source); return t }

// Unique sets a unique stat count for a short link.
func (t *Team) Unique(unique int) *Team { t.query.Set("unique", strconv.Itoa(unique)); return t }

// Name sets your desired short link alias, if it isn't already taken.
func (t *Team) Name(name string) *Team { t.query.Set("name", name); return t }

// NoTitle skips fetching the page title, for a faster answer. Available on
// the Team Enterprise plan.
func (t *Team) NoTitle() *Team { t.query.Set("noTitle", "1"); return t }

// Public makes the link's click stats public.
func (t *Team) Public() *Team { t.query.Set("public", "1"); return t }

// Title changes the title of a shortened link.
func (t *Team) Title(title string) *Team { t.query.Set("title", title); return t }

// Domain sets the domain to use for a new short link.
func (t *Team) Domain(domain string) *Team { t.query.Set("domain", domain); return t }

// Shorten shortens a link.
func (t *Team) Shorten(ctx context.Context, link string) (*ShortenResponse, error) {
	t.query.Set("action", "shorten")
	t.query.Set("url", link)

	data, err := t.send(ctx, opShorten)
	if err != nil {
		return nil, err
	}

	return shortenResponse(data)
}

// Edit edits a shortened link with the options set on this request.
func (t *Team) Edit(ctx context.Context, shortLink string) (*BaseResponse, error) {
	t.query.Set("action", "edit")
	t.query.Set("url", shortLink)

	data, err := t.send(ctx, opEdit)
	if err != nil {
		return nil, err
	}

	return baseResponse(data)
}

// Delete deletes a shortened link.
func (t *Team) Delete(ctx context.Context, shortLink string) (*BaseResponse, error) {
	t.query.Set("delete", "1")

	return t.Edit(ctx, shortLink)
}

// Stats returns the click statistics for a shortened link, limited to dates
// between from and to (YYYY-MM-DD) when they aren't empty.
func (t *Team) Stats(ctx context.Context, shortLink, from, to string) (*StatsResponse, error) {
	t.query.Set("action", "stats")
	t.query.Set("url", shortLink)
	t.dates(from, to)

	data, err := t.send(ctx, opStats)
	if err != nil {
		return nil, err
	}

	return statsResponse(data)
}
