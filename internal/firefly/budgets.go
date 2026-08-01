package firefly

import (
	"context"
)

func (c *Client) ListBudgets(ctx context.Context, start, end string, opts ListOptions) (*BudgetArray, error) {
	q := opts.query()
	if start != "" {
		q.Set("start", start)
	}
	if end != "" {
		q.Set("end", end)
	}
	var out BudgetArray
	err := c.do(ctx, "GET", "/budgets", q, nil, &out)
	return &out, err
}

func (c *Client) GetBudget(ctx context.Context, id int64) (*BudgetSingle, error) {
	var out BudgetSingle
	err := c.do(ctx, "GET", "/budgets/"+itoa(id), nil, nil, &out)
	return &out, err
}

func (c *Client) CreateBudget(ctx context.Context, budget BudgetStore) (*BudgetSingle, error) {
	var out BudgetSingle
	err := c.do(ctx, "POST", "/budgets", nil, budget, &out)
	return &out, err
}

func (c *Client) UpdateBudget(ctx context.Context, id int64, budget BudgetStore) (*BudgetSingle, error) {
	var out BudgetSingle
	err := c.do(ctx, "PUT", "/budgets/"+itoa(id), nil, budget, &out)
	return &out, err
}

// ListBudgetLimits returns all budget limits for the date range. When budgetID
// is set, only the limits of that budget are returned.
func (c *Client) ListBudgetLimits(ctx context.Context, budgetID int64, start, end string, opts ListOptions) (*BudgetLimitArray, error) {
	q := opts.query()
	q.Set("start", start)
	q.Set("end", end)
	path := "/budget-limits"
	if budgetID > 0 {
		path = "/budgets/" + itoa(budgetID) + "/limits"
	}
	var out BudgetLimitArray
	err := c.do(ctx, "GET", path, q, nil, &out)
	return &out, err
}
