package firefly

import (
	"context"
)

func (c *Client) ListPiggyBanks(ctx context.Context, opts ListOptions) (*PiggyBankArray, error) {
	var out PiggyBankArray
	err := c.do(ctx, "GET", "/piggy-banks", opts.query(), nil, &out)
	return &out, err
}

func (c *Client) GetPiggyBank(ctx context.Context, id int64) (*PiggyBankSingle, error) {
	var out PiggyBankSingle
	err := c.do(ctx, "GET", "/piggy-banks/"+itoa(id), nil, nil, &out)
	return &out, err
}

func (c *Client) CreatePiggyBank(ctx context.Context, piggy PiggyBankStore) (*PiggyBankSingle, error) {
	var out PiggyBankSingle
	err := c.do(ctx, "POST", "/piggy-banks", nil, piggy, &out)
	return &out, err
}

func (c *Client) UpdatePiggyBank(ctx context.Context, id int64, piggy PiggyBankStore) (*PiggyBankSingle, error) {
	var out PiggyBankSingle
	err := c.do(ctx, "PUT", "/piggy-banks/"+itoa(id), nil, piggy, &out)
	return &out, err
}
