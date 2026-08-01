package mcp

import (
	"context"
	"encoding/json"
	"strconv"

	"github.com/mark3labs/mcp-go/mcp"

	"firefly-mcp/internal/firefly"
)

func jsonResult(v any) *mcp.CallToolResult {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return mcp.NewToolResultError("failed to encode result: " + err.Error())
	}
	return mcp.NewToolResultText(string(data))
}

func errResult(err error) *mcp.CallToolResult {
	return mcp.NewToolResultError(err.Error())
}

func listOpts(req mcp.CallToolRequest) firefly.ListOptions {
	return firefly.ListOptions{
		Page:  req.GetInt("page", 0),
		Limit: req.GetInt("limit", 0),
	}
}

func requireID(req mcp.CallToolRequest) (int64, error) {
	id, err := req.RequireInt("id")
	if err != nil {
		return 0, err
	}
	return int64(id), nil
}

func dateRange(req mcp.CallToolRequest) (string, string) {
	return req.GetString("start", ""), req.GetString("end", "")
}

func argString(args map[string]any, key string) string {
	if v, ok := args[key]; ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

func argInt(args map[string]any, key string) int64 {
	if v, ok := args[key]; ok {
		switch n := v.(type) {
		case float64:
			return int64(n)
		case string:
			id, _ := strconv.ParseInt(n, 10, 64)
			return id
		}
	}
	return 0
}

func argBool(args map[string]any, key string) (bool, bool) {
	v, ok := args[key]
	if !ok {
		return false, false
	}
	b, ok := v.(bool)
	return b, ok
}

func argTags(args map[string]any) []string {
	v, ok := args["tags"]
	if !ok {
		return nil
	}
	switch t := v.(type) {
	case []string:
		return t
	case []any:
		out := make([]string, 0, len(t))
		for _, item := range t {
			if s, ok := item.(string); ok {
				out = append(out, s)
			}
		}
		return out
	}
	return nil
}

func (h *Handler) handleGetCurrentUser(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	user, err := h.client.GetCurrentUser(ctx)
	if err != nil {
		return errResult(err), nil
	}
	return jsonResult(user), nil
}

func (h *Handler) handleGetSystemInfo(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	info, err := h.client.GetSystemInfo(ctx)
	if err != nil {
		return errResult(err), nil
	}
	return jsonResult(info), nil
}

func (h *Handler) handleGetBasicSummary(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	start, end := dateRange(req)
	if start == "" || end == "" {
		return errResult(strError("start and end are required")), nil
	}
	summary, err := h.client.GetBasicSummary(ctx, start, end, req.GetString("currency_code", ""))
	if err != nil {
		return errResult(err), nil
	}
	return jsonResult(summary), nil
}

func (h *Handler) handleGetExpenseInsights(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	start, end := dateRange(req)
	if start == "" || end == "" {
		return errResult(strError("start and end are required")), nil
	}
	insights, err := h.client.GetExpenseInsights(ctx, start, end)
	if err != nil {
		return errResult(err), nil
	}
	return jsonResult(insights), nil
}

func (h *Handler) handleGetIncomeInsights(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	start, end := dateRange(req)
	if start == "" || end == "" {
		return errResult(strError("start and end are required")), nil
	}
	insights, err := h.client.GetIncomeInsights(ctx, start, end)
	if err != nil {
		return errResult(err), nil
	}
	return jsonResult(insights), nil
}

func (h *Handler) handleListAccounts(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	accounts, err := h.client.ListAccounts(ctx, listOpts(req), req.GetString("type", ""))
	if err != nil {
		return errResult(err), nil
	}
	return jsonResult(accounts), nil
}

func (h *Handler) handleGetAccount(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	id, err := requireID(req)
	if err != nil {
		return errResult(err), nil
	}
	account, err := h.client.GetAccount(ctx, id)
	if err != nil {
		return errResult(err), nil
	}
	return jsonResult(account), nil
}

func accountFromArgs(args map[string]any) firefly.AccountStore {
	store := firefly.AccountStore{
		Name:               argString(args, "name"),
		Type:               argString(args, "type"),
		AccountRole:        argString(args, "account_role"),
		CurrencyCode:       argString(args, "currency_code"),
		OpeningBalance:     argString(args, "opening_balance"),
		OpeningBalanceDate: argString(args, "opening_balance_date"),
		VirtualBalance:     argString(args, "virtual_balance"),
		Iban:               argString(args, "iban"),
		Bic:                argString(args, "bic"),
		AccountNumber:      argString(args, "account_number"),
		LiabilityType:      argString(args, "liability_type"),
		Interest:           argString(args, "interest"),
		InterestPeriod:     argString(args, "interest_period"),
		Notes:              argString(args, "notes"),
	}
	if v, ok := argBool(args, "active"); ok {
		store.Active = v
	}
	if v, ok := argBool(args, "include_net_worth"); ok {
		store.IncludeNetWorth = v
	}
	return store
}

func (h *Handler) handleCreateAccount(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args := req.GetArguments()
	if argString(args, "name") == "" {
		return errResult(strError("name is required")), nil
	}
	if argString(args, "type") == "" {
		return errResult(strError("type is required")), nil
	}
	created, err := h.client.CreateAccount(ctx, accountFromArgs(args))
	if err != nil {
		return errResult(err), nil
	}
	return jsonResult(created), nil
}

func (h *Handler) handleUpdateAccount(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	id, err := requireID(req)
	if err != nil {
		return errResult(err), nil
	}
	updated, err := h.client.UpdateAccount(ctx, id, accountFromArgs(req.GetArguments()))
	if err != nil {
		return errResult(err), nil
	}
	return jsonResult(updated), nil
}

func (h *Handler) handleDeleteAccount(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	id, err := requireID(req)
	if err != nil {
		return errResult(err), nil
	}
	if err := h.client.DeleteAccount(ctx, id); err != nil {
		return errResult(err), nil
	}
	return mcp.NewToolResultText("Account deleted."), nil
}

func (h *Handler) handleSearchAccounts(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	query, err := req.RequireString("query")
	if err != nil {
		return errResult(err), nil
	}
	accounts, err := h.client.SearchAccounts(ctx, query, listOpts(req), req.GetString("type", ""), req.GetString("field", "all"))
	if err != nil {
		return errResult(err), nil
	}
	return jsonResult(accounts), nil
}

func splitFromArgs(args map[string]any) firefly.TransactionSplitStore {
	split := firefly.TransactionSplitStore{
		Type:            argString(args, "type"),
		Date:            argString(args, "date"),
		Amount:          argString(args, "amount"),
		Description:     argString(args, "description"),
		CurrencyCode:    argString(args, "currency_code"),
		SourceName:      argString(args, "source_name"),
		DestinationName: argString(args, "destination_name"),
		Notes:           argString(args, "notes"),
	}
	if v := argInt(args, "source_id"); v > 0 {
		split.SourceID = strconv.FormatInt(v, 10)
	}
	if v := argInt(args, "destination_id"); v > 0 {
		split.DestinationID = strconv.FormatInt(v, 10)
	}
	if v := argInt(args, "budget_id"); v > 0 {
		split.BudgetID = strconv.FormatInt(v, 10)
	}
	if v := argInt(args, "category_id"); v > 0 {
		split.CategoryID = strconv.FormatInt(v, 10)
	}
	if v := argInt(args, "bill_id"); v > 0 {
		split.BillID = strconv.FormatInt(v, 10)
	}
	if v := argInt(args, "piggy_bank_id"); v > 0 {
		split.PiggyBankID = int(v)
	}
	split.Tags = argTags(args)
	return split
}

func (h *Handler) handleListTransactions(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	start, end := dateRange(req)
	transactions, err := h.client.ListTransactions(ctx, start, end, req.GetString("type", ""), listOpts(req))
	if err != nil {
		return errResult(err), nil
	}
	return jsonResult(transactions), nil
}

func (h *Handler) handleGetTransaction(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	id, err := requireID(req)
	if err != nil {
		return errResult(err), nil
	}
	transaction, err := h.client.GetTransaction(ctx, id)
	if err != nil {
		return errResult(err), nil
	}
	return jsonResult(transaction), nil
}

func (h *Handler) handleCreateTransaction(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args := req.GetArguments()
	if argString(args, "type") == "" {
		return errResult(strError("type is required")), nil
	}
	if argString(args, "amount") == "" {
		return errResult(strError("amount is required")), nil
	}
	if argString(args, "date") == "" {
		return errResult(strError("date is required")), nil
	}
	if argString(args, "description") == "" {
		return errResult(strError("description is required")), nil
	}

	store := firefly.TransactionStore{Transactions: []firefly.TransactionSplitStore{splitFromArgs(args)}}
	if v, ok := argBool(args, "apply_rules"); ok {
		store.ApplyRules = v
	}
	created, err := h.client.CreateTransaction(ctx, store)
	if err != nil {
		return errResult(err), nil
	}
	return jsonResult(created), nil
}

func (h *Handler) handleUpdateTransaction(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	id, err := requireID(req)
	if err != nil {
		return errResult(err), nil
	}
	store := firefly.TransactionStore{Transactions: []firefly.TransactionSplitStore{splitFromArgs(req.GetArguments())}}
	updated, err := h.client.UpdateTransaction(ctx, id, store)
	if err != nil {
		return errResult(err), nil
	}
	return jsonResult(updated), nil
}

func (h *Handler) handleDeleteTransaction(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	id, err := requireID(req)
	if err != nil {
		return errResult(err), nil
	}
	if err := h.client.DeleteTransaction(ctx, id); err != nil {
		return errResult(err), nil
	}
	return mcp.NewToolResultText("Transaction deleted."), nil
}

func (h *Handler) handleSearchTransactions(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	query, err := req.RequireString("query")
	if err != nil {
		return errResult(err), nil
	}
	transactions, err := h.client.SearchTransactions(ctx, query, listOpts(req))
	if err != nil {
		return errResult(err), nil
	}
	return jsonResult(transactions), nil
}

func (h *Handler) handleListBudgets(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	start, end := dateRange(req)
	budgets, err := h.client.ListBudgets(ctx, start, end, listOpts(req))
	if err != nil {
		return errResult(err), nil
	}
	return jsonResult(budgets), nil
}

func (h *Handler) handleGetBudget(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	id, err := requireID(req)
	if err != nil {
		return errResult(err), nil
	}
	budget, err := h.client.GetBudget(ctx, id)
	if err != nil {
		return errResult(err), nil
	}
	return jsonResult(budget), nil
}

func (h *Handler) handleCreateBudget(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args := req.GetArguments()
	name := argString(args, "name")
	if name == "" {
		return errResult(strError("name is required")), nil
	}
	store := firefly.BudgetStore{
		Name:         name,
		Notes:        argString(args, "notes"),
		CurrencyCode: argString(args, "currency_code"),
	}
	if v, ok := argBool(args, "active"); ok {
		store.Active = v
	}
	created, err := h.client.CreateBudget(ctx, store)
	if err != nil {
		return errResult(err), nil
	}
	return jsonResult(created), nil
}

func (h *Handler) handleListBudgetLimits(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	start, end := dateRange(req)
	if start == "" || end == "" {
		return errResult(strError("start and end are required")), nil
	}
	budgetID := req.GetInt("budget_id", 0)
	limits, err := h.client.ListBudgetLimits(ctx, int64(budgetID), start, end, listOpts(req))
	if err != nil {
		return errResult(err), nil
	}
	return jsonResult(limits), nil
}

func (h *Handler) handleListCategories(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	categories, err := h.client.ListCategories(ctx, listOpts(req))
	if err != nil {
		return errResult(err), nil
	}
	return jsonResult(categories), nil
}

func (h *Handler) handleGetCategory(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	id, err := requireID(req)
	if err != nil {
		return errResult(err), nil
	}
	category, err := h.client.GetCategory(ctx, id)
	if err != nil {
		return errResult(err), nil
	}
	return jsonResult(category), nil
}

func (h *Handler) handleCreateCategory(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args := req.GetArguments()
	name := argString(args, "name")
	if name == "" {
		return errResult(strError("name is required")), nil
	}
	created, err := h.client.CreateCategory(ctx, firefly.CategoryStore{Name: name, Notes: argString(args, "notes")})
	if err != nil {
		return errResult(err), nil
	}
	return jsonResult(created), nil
}

func (h *Handler) handleListBills(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	start, end := dateRange(req)
	bills, err := h.client.ListBills(ctx, start, end, listOpts(req))
	if err != nil {
		return errResult(err), nil
	}
	return jsonResult(bills), nil
}

func (h *Handler) handleGetBill(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	id, err := requireID(req)
	if err != nil {
		return errResult(err), nil
	}
	bill, err := h.client.GetBill(ctx, id)
	if err != nil {
		return errResult(err), nil
	}
	return jsonResult(bill), nil
}

func (h *Handler) handleCreateBill(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args := req.GetArguments()
	store := firefly.BillStore{
		Name:         argString(args, "name"),
		AmountMin:    argString(args, "amount_min"),
		AmountMax:    argString(args, "amount_max"),
		Date:         argString(args, "date"),
		RepeatFreq:   argString(args, "repeat_freq"),
		CurrencyCode: argString(args, "currency_code"),
		EndDate:      argString(args, "end_date"),
		Notes:        argString(args, "notes"),
		Skip:         int(argInt(args, "skip")),
	}
	if store.Name == "" || store.AmountMin == "" || store.AmountMax == "" || store.Date == "" || store.RepeatFreq == "" {
		return errResult(strError("name, amount_min, amount_max, date and repeat_freq are required")), nil
	}
	if v, ok := argBool(args, "active"); ok {
		store.Active = v
	}
	created, err := h.client.CreateBill(ctx, store)
	if err != nil {
		return errResult(err), nil
	}
	return jsonResult(created), nil
}

func (h *Handler) handleListPiggyBanks(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	piggyBanks, err := h.client.ListPiggyBanks(ctx, listOpts(req))
	if err != nil {
		return errResult(err), nil
	}
	return jsonResult(piggyBanks), nil
}

func (h *Handler) handleGetPiggyBank(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	id, err := requireID(req)
	if err != nil {
		return errResult(err), nil
	}
	piggyBank, err := h.client.GetPiggyBank(ctx, id)
	if err != nil {
		return errResult(err), nil
	}
	return jsonResult(piggyBank), nil
}

func (h *Handler) handleCreatePiggyBank(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args := req.GetArguments()
	accountID, err := req.RequireInt("account_id")
	if err != nil {
		return errResult(err), nil
	}
	store := firefly.PiggyBankStore{
		Name:         argString(args, "name"),
		TargetAmount: argString(args, "target_amount"),
		StartDate:    argString(args, "start_date"),
		TargetDate:   argString(args, "target_date"),
		Notes:        argString(args, "notes"),
		Accounts: []firefly.PiggyBankAccountStore{
			{AccountID: strconv.Itoa(accountID)},
		},
	}
	if store.Name == "" || store.TargetAmount == "" || store.StartDate == "" {
		return errResult(strError("name, account_id, target_amount and start_date are required")), nil
	}
	created, err := h.client.CreatePiggyBank(ctx, store)
	if err != nil {
		return errResult(err), nil
	}
	return jsonResult(created), nil
}

func (h *Handler) handleListTags(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	tags, err := h.client.ListTags(ctx, listOpts(req))
	if err != nil {
		return errResult(err), nil
	}
	return jsonResult(tags), nil
}

func (h *Handler) handleCreateTag(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args := req.GetArguments()
	tag, err := req.RequireString("tag")
	if err != nil {
		return errResult(err), nil
	}
	created, err := h.client.CreateTag(ctx, firefly.TagModelStore{
		Tag:         tag,
		Description: argString(args, "description"),
		Date:        argString(args, "date"),
	})
	if err != nil {
		return errResult(err), nil
	}
	return jsonResult(created), nil
}

type stringError string

func (e stringError) Error() string { return string(e) }

func strError(msg string) error { return stringError(msg) }
