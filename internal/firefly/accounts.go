package firefly

import (
	"context"
	"strconv"
)

func (c *Client) ListAccounts(ctx context.Context, opts ListOptions, accountType string) (*AccountArray, error) {
	q := opts.query()
	if accountType != "" {
		q.Set("type", accountType)
	}
	var out AccountArray
	err := c.do(ctx, "GET", "/accounts", q, nil, &out)
	return &out, err
}

func (c *Client) GetAccount(ctx context.Context, id int64) (*AccountSingle, error) {
	var out AccountSingle
	err := c.do(ctx, "GET", "/accounts/"+itoa(id), nil, nil, &out)
	return &out, err
}

func (c *Client) CreateAccount(ctx context.Context, account AccountStore) (*AccountSingle, error) {
	var out AccountSingle
	err := c.do(ctx, "POST", "/accounts", nil, account, &out)
	return &out, err
}

func (c *Client) UpdateAccount(ctx context.Context, id int64, account AccountStore) (*AccountSingle, error) {
	var out AccountSingle
	err := c.do(ctx, "PUT", "/accounts/"+itoa(id), nil, account, &out)
	return &out, err
}

func (c *Client) DeleteAccount(ctx context.Context, id int64) error {
	return c.do(ctx, "DELETE", "/accounts/"+itoa(id), nil, nil, nil)
}

func (c *Client) SearchAccounts(ctx context.Context, query string, opts ListOptions, accountType, field string) (*AccountArray, error) {
	q := opts.query()
	q.Set("query", query)
	if accountType != "" {
		q.Set("type", accountType)
	}
	if field == "" {
		field = "all"
	}
	q.Set("field", field)
	var out AccountArray
	err := c.do(ctx, "GET", "/search/accounts", q, nil, &out)
	return &out, err
}

func itoa(v int64) string {
	return strconv.FormatInt(v, 10)
}
