package firefly

import (
	"context"
	"net/url"
)

func (c *Client) GetCurrentUser(ctx context.Context) (*UserSingle, error) {
	var out UserSingle
	err := c.do(ctx, "GET", "/about/user", nil, nil, &out)
	return &out, err
}

func (c *Client) GetSystemInfo(ctx context.Context) (*SystemInfo, error) {
	var out SystemInfo
	err := c.do(ctx, "GET", "/about", nil, nil, &out)
	return &out, err
}

func (c *Client) GetBasicSummary(ctx context.Context, start, end, currencyCode string) (*BasicSummary, error) {
	q := url.Values{}
	q.Set("start", start)
	q.Set("end", end)
	if currencyCode != "" {
		q.Set("currency_code", currencyCode)
	}
	var out BasicSummary
	err := c.do(ctx, "GET", "/summary/basic", q, nil, &out)
	return &out, err
}
