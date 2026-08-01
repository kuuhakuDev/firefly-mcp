package firefly

import (
	"context"
)

func (c *Client) ListTags(ctx context.Context, opts ListOptions) (*TagArray, error) {
	var out TagArray
	err := c.do(ctx, "GET", "/tags", opts.query(), nil, &out)
	return &out, err
}

func (c *Client) GetTag(ctx context.Context, tag string) (*TagSingle, error) {
	var out TagSingle
	err := c.do(ctx, "GET", "/tags/"+tag, nil, nil, &out)
	return &out, err
}

func (c *Client) CreateTag(ctx context.Context, tag TagModelStore) (*TagSingle, error) {
	var out TagSingle
	err := c.do(ctx, "POST", "/tags", nil, tag, &out)
	return &out, err
}

func (c *Client) UpdateTag(ctx context.Context, tag string, model TagModelStore) (*TagSingle, error) {
	var out TagSingle
	err := c.do(ctx, "PUT", "/tags/"+tag, nil, model, &out)
	return &out, err
}
