package ytdlp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

const defaultEndpoint = "https://www.youtube.com/youtubei/v1/player?prettyPrint=false"

// Client talks to YouTube. The zero value is not usable; call New.
// A Client is safe for concurrent use.
type Client struct {
	http      *http.Client
	endpoint  string
	profiles  []ClientProfile
	hl, gl    string
	chunkSize int64
}

// Option configures a Client.
type Option func(*Client)

// WithHTTPClient sets the HTTP client (proxies, timeouts, cookie jars...).
func WithHTTPClient(h *http.Client) Option { return func(c *Client) { c.http = h } }

// WithLanguage sets the interface language (hl) and country (gl), e.g. "en", "US".
func WithLanguage(hl, gl string) Option { return func(c *Client) { c.hl, c.gl = hl, gl } }

// WithClients overrides the InnerTube client profiles and their order.
func WithClients(p ...ClientProfile) Option { return func(c *Client) { c.profiles = p } }

// WithEndpoint overrides the player endpoint (useful for tests).
func WithEndpoint(url string) Option { return func(c *Client) { c.endpoint = url } }

// WithChunkSize sets the byte range size used by Download (default 9 MiB).
func WithChunkSize(n int64) Option { return func(c *Client) { c.chunkSize = n } }

// New creates a Client.
func New(opts ...Option) *Client {
	c := &Client{
		http:      &http.Client{Timeout: 60 * time.Second},
		endpoint:  defaultEndpoint,
		profiles:  DefaultClients,
		hl:        "en",
		gl:        "US",
		chunkSize: 9 << 20,
	}
	for _, o := range opts {
		o(c)
	}
	return c
}

// GetVideo resolves a video ID or URL into metadata and streams.
//
// Each configured client is tried in order; the first one that returns
// directly downloadable formats wins. If none does, the returned error
// joins the individual failures.
func (c *Client) GetVideo(ctx context.Context, idOrURL string) (*Video, error) {
	id, err := ParseVideoID(idOrURL)
	if err != nil {
		return nil, err
	}
	var errs []error
	var fallback *Video // metadata-only result if no client gave usable formats
	for _, p := range c.profiles {
		resp, err := c.fetchPlayer(ctx, p, id)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", p.Name, err))
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			continue
		}
		if st := resp.PlayabilityStatus.Status; st != "OK" {
			errs = append(errs, &PlayabilityError{Client: p.Name, Status: st, Reason: resp.PlayabilityStatus.Reason})
			continue
		}
		v := resp.toVideo(p)
		if len(v.Formats.Downloadable()) == 0 && v.HLSManifestURL == "" {
			if fallback == nil {
				fallback = v
			}
			errs = append(errs, fmt.Errorf("%s: %w", p.Name, ErrNoFormats))
			continue
		}
		return v, nil
	}
	if fallback != nil {
		return fallback, errors.Join(errs...)
	}
	return nil, errors.Join(errs...)
}

func (c *Client) fetchPlayer(ctx context.Context, p ClientProfile, videoID string) (*playerResponse, error) {
	body, err := json.Marshal(p.requestBody(videoID, c.hl, c.gl))
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", p.UserAgent)
	req.Header.Set("X-YouTube-Client-Name", p.NameID)
	req.Header.Set("X-YouTube-Client-Version", p.Version)
	req.Header.Set("Origin", "https://www.youtube.com")

	res, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		io.Copy(io.Discard, io.LimitReader(res.Body, 1<<16))
		return nil, &HTTPError{StatusCode: res.StatusCode, URL: c.endpoint}
	}
	var pr playerResponse
	if err := json.NewDecoder(io.LimitReader(res.Body, 32<<20)).Decode(&pr); err != nil {
		return nil, fmt.Errorf("decoding player response: %w", err)
	}
	return &pr, nil
}
