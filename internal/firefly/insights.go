package firefly

import (
	"context"
	"net/url"
)

func (c *Client) GetExpenseInsights(ctx context.Context, start, end string) (*InsightTotal, error) {
	var out InsightTotal
	err := c.do(ctx, "GET", "/insight/expense/total", periodQuery(start, end), nil, &out)
	return &out, err
}

func (c *Client) GetIncomeInsights(ctx context.Context, start, end string) (*InsightTotal, error) {
	var out InsightTotal
	err := c.do(ctx, "GET", "/insight/income/total", periodQuery(start, end), nil, &out)
	return &out, err
}

func periodQuery(start, end string) url.Values {
	q := url.Values{}
	q.Set("start", start)
	q.Set("end", end)
	return q
}
