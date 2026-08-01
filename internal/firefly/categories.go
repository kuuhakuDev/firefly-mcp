package firefly

import (
	"context"
)

func (c *Client) ListCategories(ctx context.Context, opts ListOptions) (*CategoryArray, error) {
	var out CategoryArray
	err := c.do(ctx, "GET", "/categories", opts.query(), nil, &out)
	return &out, err
}

func (c *Client) GetCategory(ctx context.Context, id int64) (*CategorySingle, error) {
	var out CategorySingle
	err := c.do(ctx, "GET", "/categories/"+itoa(id), nil, nil, &out)
	return &out, err
}

func (c *Client) CreateCategory(ctx context.Context, category CategoryStore) (*CategorySingle, error) {
	var out CategorySingle
	err := c.do(ctx, "POST", "/categories", nil, category, &out)
	return &out, err
}

func (c *Client) UpdateCategory(ctx context.Context, id int64, category CategoryStore) (*CategorySingle, error) {
	var out CategorySingle
	err := c.do(ctx, "PUT", "/categories/"+itoa(id), nil, category, &out)
	return &out, err
}
