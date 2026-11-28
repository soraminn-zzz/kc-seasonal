// Package wiki talks to the English KanColle Wiki's MediaWiki API.
package wiki

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// DefaultAPI is the MediaWiki API endpoint of the English KanColle Wiki.
const DefaultAPI = "https://en.kancollewiki.net/w/api.php"

// Client is a small MediaWiki API client. Requests are sent one at a time.
type Client struct {
	API       string
	UserAgent string
	HTTP      *http.Client
}

// NewClient returns a client with a timeout and a descriptive User-Agent.
func NewClient(userAgent string) *Client {
	return &Client{
		API:       DefaultAPI,
		UserAgent: userAgent,
		HTTP:      &http.Client{Timeout: 60 * time.Second},
	}
}

// ParsedHTML returns the rendered HTML of a page, with templates and
// transcluded pages expanded (action=parse&prop=text).
func (c *Client) ParsedHTML(ctx context.Context, page string) (string, error) {
	q := url.Values{
		"action":        {"parse"},
		"page":          {page},
		"prop":          {"text"},
		"format":        {"json"},
		"formatversion": {"2"},
	}
	var resp struct {
		Parse struct {
			Text string `json:"text"`
		} `json:"parse"`
		Error *struct {
			Code string `json:"code"`
			Info string `json:"info"`
		} `json:"error"`
	}
	if err := c.get(ctx, q, &resp); err != nil {
		return "", err
	}
	if resp.Error != nil {
		return "", fmt.Errorf("wiki API error %s: %s", resp.Error.Code, resp.Error.Info)
	}
	if resp.Parse.Text == "" {
		return "", fmt.Errorf("wiki page %q returned no text", page)
	}
	return resp.Parse.Text, nil
}

func (c *Client) get(ctx context.Context, q url.Values, v any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.API+"?"+q.Encode(), nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", c.UserAgent)
	res, err := c.HTTP.Do(req)
	if err != nil {
		return fmt.Errorf("wiki request: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("wiki request: status %s", res.Status)
	}
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return fmt.Errorf("wiki response: %w", err)
	}
	if err := json.Unmarshal(body, v); err != nil {
		return fmt.Errorf("wiki response: %w", err)
	}
	return nil
}

// ImageAPI is the MediaWiki API of the site that holds the English wiki's
// image files.
const ImageAPI = "https://yksk.kancollewiki.net/w/api.php"

// ImageInfo is the file information of one image on the wiki.
type ImageInfo struct {
	Title  string // without "File:", with spaces
	URL    string
	Width  int
	Height int
	Size   int
	SHA1   string
}

// ImageInfos looks up files (names without "File:") on the image site,
// 50 per request, waiting pause between requests. Files that do not exist
// are left out of the result.
func (c *Client) ImageInfos(ctx context.Context, files []string, pause time.Duration) (map[string]ImageInfo, error) {
	out := map[string]ImageInfo{}
	for start := 0; start < len(files); start += 50 {
		end := min(start+50, len(files))
		titles := make([]string, 0, end-start)
		for _, f := range files[start:end] {
			titles = append(titles, "File:"+f)
		}
		q := url.Values{
			"action":        {"query"},
			"titles":        {strings.Join(titles, "|")},
			"prop":          {"imageinfo"},
			"iiprop":        {"url|size|sha1"},
			"format":        {"json"},
			"formatversion": {"2"},
		}
		var resp struct {
			Query struct {
				Pages []struct {
					Title     string `json:"title"`
					ImageInfo []struct {
						URL    string `json:"url"`
						Width  int    `json:"width"`
						Height int    `json:"height"`
						Size   int    `json:"size"`
						SHA1   string `json:"sha1"`
					} `json:"imageinfo"`
				} `json:"pages"`
			} `json:"query"`
		}
		saved := c.API
		c.API = ImageAPI
		err := c.get(ctx, q, &resp)
		c.API = saved
		if err != nil {
			return nil, err
		}
		for _, p := range resp.Query.Pages {
			if len(p.ImageInfo) == 0 {
				continue
			}
			ii := p.ImageInfo[0]
			title := strings.TrimPrefix(p.Title, "File:")
			out[title] = ImageInfo{Title: title, URL: ii.URL, Width: ii.Width, Height: ii.Height, Size: ii.Size, SHA1: ii.SHA1}
		}
		if end < len(files) {
			if err := sleep(ctx, pause); err != nil {
				return nil, err
			}
		}
	}
	return out, nil
}

// Download fetches url and returns the body.
func (c *Client) Download(ctx context.Context, rawURL string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", c.UserAgent)
	res, err := c.HTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("download: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("download %s: status %s", rawURL, res.Status)
	}
	return io.ReadAll(res.Body)
}

func sleep(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}
