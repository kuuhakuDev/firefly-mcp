package firefly

import (
	"context"
)

func (c *Client) ListBills(ctx context.Context, start, end string, opts ListOptions) (*BillArray, error) {
	q := opts.query()
	if start != "" {
		q.Set("start", start)
	}
	if end != "" {
		q.Set("end", end)
	}
	var out BillArray
	err := c.do(ctx, "GET", "/bills", q, nil, &out)
	return &out, err
}

func (c *Client) GetBill(ctx context.Context, id int64) (*BillSingle, error) {
	var out BillSingle
	err := c.do(ctx, "GET", "/bills/"+itoa(id), nil, nil, &out)
	return &out, err
}

func (c *Client) CreateBill(ctx context.Context, bill BillStore) (*BillSingle, error) {
	var out BillSingle
	err := c.do(ctx, "POST", "/bills", nil, bill, &out)
	return &out, err
}

func (c *Client) UpdateBill(ctx context.Context, id int64, bill BillStore) (*BillSingle, error) {
	var out BillSingle
	err := c.do(ctx, "PUT", "/bills/"+itoa(id), nil, bill, &out)
	return &out, err
}
