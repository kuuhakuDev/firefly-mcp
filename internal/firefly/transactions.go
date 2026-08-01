package firefly

import (
	"context"
)

func (c *Client) ListTransactions(ctx context.Context, start, end, txType string, opts ListOptions) (*TransactionArray, error) {
	q := opts.query()
	if start != "" {
		q.Set("start", start)
	}
	if end != "" {
		q.Set("end", end)
	}
	if txType != "" {
		q.Set("type", txType)
	}
	var out TransactionArray
	err := c.do(ctx, "GET", "/transactions", q, nil, &out)
	return &out, err
}

func (c *Client) GetTransaction(ctx context.Context, id int64) (*TransactionSingle, error) {
	var out TransactionSingle
	err := c.do(ctx, "GET", "/transactions/"+itoa(id), nil, nil, &out)
	return &out, err
}

func (c *Client) CreateTransaction(ctx context.Context, tx TransactionStore) (*TransactionSingle, error) {
	var out TransactionSingle
	err := c.do(ctx, "POST", "/transactions", nil, tx, &out)
	return &out, err
}

func (c *Client) UpdateTransaction(ctx context.Context, id int64, tx TransactionStore) (*TransactionSingle, error) {
	var out TransactionSingle
	err := c.do(ctx, "PUT", "/transactions/"+itoa(id), nil, tx, &out)
	return &out, err
}

func (c *Client) DeleteTransaction(ctx context.Context, id int64) error {
	return c.do(ctx, "DELETE", "/transactions/"+itoa(id), nil, nil, nil)
}

func (c *Client) SearchTransactions(ctx context.Context, query string, opts ListOptions) (*TransactionArray, error) {
	q := opts.query()
	q.Set("query", query)
	var out TransactionArray
	err := c.do(ctx, "GET", "/search/transactions", q, nil, &out)
	return &out, err
}
