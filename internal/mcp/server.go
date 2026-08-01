package mcp

import (
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"firefly-mcp/internal/firefly"
)

type Handler struct {
	client *firefly.Client
}

func NewHandler(client *firefly.Client) *Handler {
	return &Handler{client: client}
}

func (h *Handler) Register(s *server.MCPServer) {
	for _, t := range h.tools() {
		s.AddTool(t.tool, t.handler)
	}
}

type toolDef struct {
	tool    mcp.Tool
	handler server.ToolHandlerFunc
}

func (h *Handler) tools() []toolDef {
	return []toolDef{
		{getCurrentUserTool(), h.handleGetCurrentUser},
		{getSystemInfoTool(), h.handleGetSystemInfo},
		{getBasicSummaryTool(), h.handleGetBasicSummary},
		{getExpenseInsightsTool(), h.handleGetExpenseInsights},
		{getIncomeInsightsTool(), h.handleGetIncomeInsights},

		{listAccountsTool(), h.handleListAccounts},
		{getAccountTool(), h.handleGetAccount},
		{createAccountTool(), h.handleCreateAccount},
		{updateAccountTool(), h.handleUpdateAccount},
		{deleteAccountTool(), h.handleDeleteAccount},
		{searchAccountsTool(), h.handleSearchAccounts},

		{listTransactionsTool(), h.handleListTransactions},
		{getTransactionTool(), h.handleGetTransaction},
		{createTransactionTool(), h.handleCreateTransaction},
		{updateTransactionTool(), h.handleUpdateTransaction},
		{deleteTransactionTool(), h.handleDeleteTransaction},
		{searchTransactionsTool(), h.handleSearchTransactions},

		{listBudgetsTool(), h.handleListBudgets},
		{getBudgetTool(), h.handleGetBudget},
		{createBudgetTool(), h.handleCreateBudget},
		{listBudgetLimitsTool(), h.handleListBudgetLimits},

		{listCategoriesTool(), h.handleListCategories},
		{getCategoryTool(), h.handleGetCategory},
		{createCategoryTool(), h.handleCreateCategory},

		{listBillsTool(), h.handleListBills},
		{getBillTool(), h.handleGetBill},
		{createBillTool(), h.handleCreateBill},

		{listPiggyBanksTool(), h.handleListPiggyBanks},
		{getPiggyBankTool(), h.handleGetPiggyBank},
		{createPiggyBankTool(), h.handleCreatePiggyBank},

		{listTagsTool(), h.handleListTags},
		{createTagTool(), h.handleCreateTag},
	}
}

func getCurrentUserTool() mcp.Tool {
	return mcp.NewTool("get_current_user",
		mcp.WithDescription("Returns the currently authenticated Firefly III user."),
	)
}

func getSystemInfoTool() mcp.Tool {
	return mcp.NewTool("get_system_info",
		mcp.WithDescription("Returns general system information and versions of Firefly III and its supporting software."),
	)
}

func getBasicSummaryTool() mcp.Tool {
	return mcp.NewTool("get_basic_summary",
		mcp.WithDescription("Returns basic sums of the user's data (net worth, balance, spent and earned) for a date range."),
		mcp.WithString("start", mcp.Required(), mcp.Description("Start date, YYYY-MM-DD.")),
		mcp.WithString("end", mcp.Required(), mcp.Description("End date, YYYY-MM-DD.")),
		mcp.WithString("currency_code", mcp.Description("A currency code like EUR or USD to filter the result.")),
	)
}

func getExpenseInsightsTool() mcp.Tool {
	return mcp.NewTool("get_expense_insights",
		mcp.WithDescription("Returns the total amount spent between two dates."),
		mcp.WithString("start", mcp.Required(), mcp.Description("Start date, YYYY-MM-DD.")),
		mcp.WithString("end", mcp.Required(), mcp.Description("End date, YYYY-MM-DD.")),
	)
}

func getIncomeInsightsTool() mcp.Tool {
	return mcp.NewTool("get_income_insights",
		mcp.WithDescription("Returns the total amount earned between two dates."),
		mcp.WithString("start", mcp.Required(), mcp.Description("Start date, YYYY-MM-DD.")),
		mcp.WithString("end", mcp.Required(), mcp.Description("End date, YYYY-MM-DD.")),
	)
}

func listAccountsTool() mcp.Tool {
	return mcp.NewTool("list_accounts",
		mcp.WithDescription("Lists all accounts, optionally filtered by type."),
		mcp.WithString("type", mcp.Description("Account type filter: all, asset, cash, expense, revenue, liability, etc.")),
		mcp.WithInteger("page", mcp.Description("The page number for pagination.")),
		mcp.WithInteger("limit", mcp.Description("The maximum number of items per page.")),
	)
}

func getAccountTool() mcp.Tool {
	return mcp.NewTool("get_account",
		mcp.WithDescription("Returns a single account by id."),
		mcp.WithInteger("id", mcp.Required(), mcp.Description("The account id.")),
	)
}

func createAccountTool() mcp.Tool {
	return mcp.NewTool("create_account",
		mcp.WithDescription("Creates a new account. Type is one of: asset, expense, revenue, cash, liability."),
		mcp.WithString("name", mcp.Required(), mcp.Description("The name of the account.")),
		mcp.WithString("type", mcp.Required(), mcp.Description("The account type: asset, expense, revenue, cash or liability.")),
		mcp.WithString("account_role", mcp.Description("Role of the asset account: defaultAsset, sharedAsset, savingAsset, ccAsset, cashWalletAsset or noRole.")),
		mcp.WithString("currency_code", mcp.Description("Currency code, e.g. EUR. Defaults to the administration's primary currency.")),
		mcp.WithString("opening_balance", mcp.Description("The opening balance of the account.")),
		mcp.WithString("opening_balance_date", mcp.Description("The date of the opening balance, YYYY-MM-DD.")),
		mcp.WithString("virtual_balance", mcp.Description("The virtual balance of the account.")),
		mcp.WithString("iban", mcp.Description("The IBAN of the account.")),
		mcp.WithString("bic", mcp.Description("The BIC of the account.")),
		mcp.WithString("account_number", mcp.Description("The account number.")),
		mcp.WithString("liability_type", mcp.Description("For liabilities: loan, debt or mortgage.")),
		mcp.WithString("interest", mcp.Description("For liabilities: the interest percentage.")),
		mcp.WithString("interest_period", mcp.Description("For liabilities: weekly, monthly, quarterly, half-year or yearly.")),
		mcp.WithString("notes", mcp.Description("Notes about the account.")),
		mcp.WithBoolean("active", mcp.Description("Whether the account is active.")),
		mcp.WithBoolean("include_net_worth", mcp.Description("Whether the account is included in the net worth.")),
	)
}

func updateAccountTool() mcp.Tool {
	return mcp.NewTool("update_account",
		mcp.WithDescription("Updates an existing account. Only the provided fields are changed."),
		mcp.WithInteger("id", mcp.Required(), mcp.Description("The account id.")),
		mcp.WithString("name", mcp.Description("The name of the account.")),
		mcp.WithString("type", mcp.Description("The account type: asset, expense, revenue, cash or liability.")),
		mcp.WithString("account_role", mcp.Description("Role of the asset account.")),
		mcp.WithString("currency_code", mcp.Description("Currency code, e.g. EUR.")),
		mcp.WithString("opening_balance", mcp.Description("The opening balance of the account.")),
		mcp.WithString("opening_balance_date", mcp.Description("The date of the opening balance, YYYY-MM-DD.")),
		mcp.WithString("virtual_balance", mcp.Description("The virtual balance of the account.")),
		mcp.WithString("iban", mcp.Description("The IBAN of the account.")),
		mcp.WithString("bic", mcp.Description("The BIC of the account.")),
		mcp.WithString("account_number", mcp.Description("The account number.")),
		mcp.WithString("liability_type", mcp.Description("For liabilities: loan, debt or mortgage.")),
		mcp.WithString("interest", mcp.Description("For liabilities: the interest percentage.")),
		mcp.WithString("interest_period", mcp.Description("For liabilities: weekly, monthly, quarterly, half-year or yearly.")),
		mcp.WithString("notes", mcp.Description("Notes about the account.")),
		mcp.WithBoolean("active", mcp.Description("Whether the account is active.")),
		mcp.WithBoolean("include_net_worth", mcp.Description("Whether the account is included in the net worth.")),
	)
}

func deleteAccountTool() mcp.Tool {
	return mcp.NewTool("delete_account",
		mcp.WithDescription("Permanently deletes an account."),
		mcp.WithInteger("id", mcp.Required(), mcp.Description("The account id.")),
	)
}

func searchAccountsTool() mcp.Tool {
	return mcp.NewTool("search_accounts",
		mcp.WithDescription("Searches for accounts by a query term."),
		mcp.WithString("query", mcp.Required(), mcp.Description("The query you wish to search for.")),
		mcp.WithString("type", mcp.Description("The type of accounts to limit the search to.")),
		mcp.WithString("field", mcp.Description("The account field(s) to search in: all, iban, name, number or id. Defaults to all.")),
		mcp.WithInteger("page", mcp.Description("The page number for pagination.")),
		mcp.WithInteger("limit", mcp.Description("The maximum number of items per page.")),
	)
}

func listTransactionsTool() mcp.Tool {
	return mcp.NewTool("list_transactions",
		mcp.WithDescription("Lists transactions, optionally filtered by date range and type."),
		mcp.WithString("start", mcp.Description("Start date, YYYY-MM-DD (inclusive).")),
		mcp.WithString("end", mcp.Description("End date, YYYY-MM-DD (inclusive).")),
		mcp.WithString("type", mcp.Description("Transaction type filter: all, withdrawal, deposit, transfer, etc.")),
		mcp.WithInteger("page", mcp.Description("The page number for pagination.")),
		mcp.WithInteger("limit", mcp.Description("The maximum number of items per page.")),
	)
}

func getTransactionTool() mcp.Tool {
	return mcp.NewTool("get_transaction",
		mcp.WithDescription("Returns a single transaction by id."),
		mcp.WithInteger("id", mcp.Required(), mcp.Description("The transaction id.")),
	)
}

func createTransactionTool() mcp.Tool {
	return mcp.NewTool("create_transaction",
		mcp.WithDescription("Creates a new transaction. For a withdrawal: source is an asset account and destination an expense account. For a deposit: source is a revenue account and destination an asset account. For a transfer: both are asset accounts. Expense/revenue accounts are auto-created from the name if they do not exist."),
		mcp.WithString("type", mcp.Required(), mcp.Description("Transaction type: withdrawal, deposit or transfer.")),
		mcp.WithString("amount", mcp.Required(), mcp.Description("The amount, e.g. 12.34.")),
		mcp.WithString("date", mcp.Required(), mcp.Description("The date of the transaction, YYYY-MM-DD.")),
		mcp.WithString("description", mcp.Required(), mcp.Description("The description of the transaction.")),
		mcp.WithString("source_name", mcp.Description("Name of the source account. For a deposit this can be filled in freely and the account is created.")),
		mcp.WithInteger("source_id", mcp.Description("ID of the source account.")),
		mcp.WithString("destination_name", mcp.Description("Name of the destination account. For a withdrawal this can be filled in freely and the account is created.")),
		mcp.WithInteger("destination_id", mcp.Description("ID of the destination account.")),
		mcp.WithString("currency_code", mcp.Description("Currency code, e.g. EUR. Defaults to the source account's currency.")),
		mcp.WithInteger("budget_id", mcp.Description("The budget ID for this transaction.")),
		mcp.WithInteger("category_id", mcp.Description("The category ID for this transaction.")),
		mcp.WithInteger("bill_id", mcp.Description("The associated subscription (bill) ID for this transaction.")),
		mcp.WithInteger("piggy_bank_id", mcp.Description("The piggy bank ID for this transaction.")),
		mcp.WithArray("tags", mcp.Description("Array of tags."), mcp.Items(map[string]any{"type": "string"})),
		mcp.WithString("notes", mcp.Description("Notes for this transaction.")),
		mcp.WithBoolean("apply_rules", mcp.Description("Whether to apply rules when submitting the transaction.")),
	)
}

func updateTransactionTool() mcp.Tool {
	return mcp.NewTool("update_transaction",
		mcp.WithDescription("Updates an existing transaction. Only the provided fields are changed."),
		mcp.WithInteger("id", mcp.Required(), mcp.Description("The transaction id.")),
		mcp.WithString("type", mcp.Description("Transaction type: withdrawal, deposit or transfer.")),
		mcp.WithString("amount", mcp.Description("The amount, e.g. 12.34.")),
		mcp.WithString("date", mcp.Description("The date of the transaction, YYYY-MM-DD.")),
		mcp.WithString("description", mcp.Description("The description of the transaction.")),
		mcp.WithString("source_name", mcp.Description("Name of the source account.")),
		mcp.WithInteger("source_id", mcp.Description("ID of the source account.")),
		mcp.WithString("destination_name", mcp.Description("Name of the destination account.")),
		mcp.WithInteger("destination_id", mcp.Description("ID of the destination account.")),
		mcp.WithString("currency_code", mcp.Description("Currency code, e.g. EUR.")),
		mcp.WithInteger("budget_id", mcp.Description("The budget ID for this transaction.")),
		mcp.WithInteger("category_id", mcp.Description("The category ID for this transaction.")),
		mcp.WithInteger("bill_id", mcp.Description("The associated subscription (bill) ID for this transaction.")),
		mcp.WithArray("tags", mcp.Description("Array of tags."), mcp.Items(map[string]any{"type": "string"})),
		mcp.WithString("notes", mcp.Description("Notes for this transaction.")),
	)
}

func deleteTransactionTool() mcp.Tool {
	return mcp.NewTool("delete_transaction",
		mcp.WithDescription("Deletes a transaction."),
		mcp.WithInteger("id", mcp.Required(), mcp.Description("The transaction id.")),
	)
}

func searchTransactionsTool() mcp.Tool {
	return mcp.NewTool("search_transactions",
		mcp.WithDescription("Searches through the user's transactions."),
		mcp.WithString("query", mcp.Required(), mcp.Description("The query you wish to search for.")),
		mcp.WithInteger("page", mcp.Description("The page number for pagination.")),
		mcp.WithInteger("limit", mcp.Description("The maximum number of items per page.")),
	)
}

func listBudgetsTool() mcp.Tool {
	return mcp.NewTool("list_budgets",
		mcp.WithDescription("Lists all budgets, optionally including spent amounts for a date range."),
		mcp.WithString("start", mcp.Description("Start date, YYYY-MM-DD.")),
		mcp.WithString("end", mcp.Description("End date, YYYY-MM-DD.")),
		mcp.WithInteger("page", mcp.Description("The page number for pagination.")),
		mcp.WithInteger("limit", mcp.Description("The maximum number of items per page.")),
	)
}

func getBudgetTool() mcp.Tool {
	return mcp.NewTool("get_budget",
		mcp.WithDescription("Returns a single budget by id."),
		mcp.WithInteger("id", mcp.Required(), mcp.Description("The budget id.")),
	)
}

func createBudgetTool() mcp.Tool {
	return mcp.NewTool("create_budget",
		mcp.WithDescription("Creates a new budget."),
		mcp.WithString("name", mcp.Required(), mcp.Description("The name of the budget.")),
		mcp.WithString("notes", mcp.Description("Notes about the budget.")),
		mcp.WithBoolean("active", mcp.Description("Whether the budget is active.")),
		mcp.WithString("currency_code", mcp.Description("Currency code, e.g. EUR.")),
	)
}

func listBudgetLimitsTool() mcp.Tool {
	return mcp.NewTool("list_budget_limits",
		mcp.WithDescription("Lists budget limits for a date range, optionally restricted to one budget."),
		mcp.WithInteger("budget_id", mcp.Description("If set, only the limits of this budget are returned.")),
		mcp.WithString("start", mcp.Required(), mcp.Description("Start date, YYYY-MM-DD.")),
		mcp.WithString("end", mcp.Required(), mcp.Description("End date, YYYY-MM-DD.")),
		mcp.WithInteger("page", mcp.Description("The page number for pagination.")),
		mcp.WithInteger("limit", mcp.Description("The maximum number of items per page.")),
	)
}

func listCategoriesTool() mcp.Tool {
	return mcp.NewTool("list_categories",
		mcp.WithDescription("Lists all categories."),
		mcp.WithInteger("page", mcp.Description("The page number for pagination.")),
		mcp.WithInteger("limit", mcp.Description("The maximum number of items per page.")),
	)
}

func getCategoryTool() mcp.Tool {
	return mcp.NewTool("get_category",
		mcp.WithDescription("Returns a single category by id."),
		mcp.WithInteger("id", mcp.Required(), mcp.Description("The category id.")),
	)
}

func createCategoryTool() mcp.Tool {
	return mcp.NewTool("create_category",
		mcp.WithDescription("Creates a new category."),
		mcp.WithString("name", mcp.Required(), mcp.Description("The name of the category.")),
		mcp.WithString("notes", mcp.Description("Notes about the category.")),
	)
}

func listBillsTool() mcp.Tool {
	return mcp.NewTool("list_bills",
		mcp.WithDescription("Lists all bills (subscriptions), optionally filtered by date range."),
		mcp.WithString("start", mcp.Description("Start date, YYYY-MM-DD.")),
		mcp.WithString("end", mcp.Description("End date, YYYY-MM-DD.")),
		mcp.WithInteger("page", mcp.Description("The page number for pagination.")),
		mcp.WithInteger("limit", mcp.Description("The maximum number of items per page.")),
	)
}

func getBillTool() mcp.Tool {
	return mcp.NewTool("get_bill",
		mcp.WithDescription("Returns a single bill (subscription) by id."),
		mcp.WithInteger("id", mcp.Required(), mcp.Description("The bill id.")),
	)
}

func createBillTool() mcp.Tool {
	return mcp.NewTool("create_bill",
		mcp.WithDescription("Creates a new bill (subscription)."),
		mcp.WithString("name", mcp.Required(), mcp.Description("The name of the bill.")),
		mcp.WithString("amount_min", mcp.Required(), mcp.Description("The minimum expected amount.")),
		mcp.WithString("amount_max", mcp.Required(), mcp.Description("The maximum expected amount.")),
		mcp.WithString("date", mcp.Required(), mcp.Description("The date the bill was started, YYYY-MM-DD.")),
		mcp.WithString("repeat_freq", mcp.Required(), mcp.Description("How often the bill must be paid: weekly, monthly, quarterly, half-year or yearly.")),
		mcp.WithString("currency_code", mcp.Description("Currency code, e.g. EUR.")),
		mcp.WithString("end_date", mcp.Description("The date after which the bill is no longer valid, YYYY-MM-DD.")),
		mcp.WithInteger("skip", mcp.Description("How often the bill must be skipped. 1 means a bi-monthly bill.")),
		mcp.WithBoolean("active", mcp.Description("Whether the bill is active.")),
		mcp.WithString("notes", mcp.Description("Notes about the bill.")),
	)
}

func listPiggyBanksTool() mcp.Tool {
	return mcp.NewTool("list_piggy_banks",
		mcp.WithDescription("Lists all piggy banks."),
		mcp.WithInteger("page", mcp.Description("The page number for pagination.")),
		mcp.WithInteger("limit", mcp.Description("The maximum number of items per page.")),
	)
}

func getPiggyBankTool() mcp.Tool {
	return mcp.NewTool("get_piggy_bank",
		mcp.WithDescription("Returns a single piggy bank by id."),
		mcp.WithInteger("id", mcp.Required(), mcp.Description("The piggy bank id.")),
	)
}

func createPiggyBankTool() mcp.Tool {
	return mcp.NewTool("create_piggy_bank",
		mcp.WithDescription("Creates a new piggy bank linked to an asset account."),
		mcp.WithString("name", mcp.Required(), mcp.Description("The name of the piggy bank.")),
		mcp.WithInteger("account_id", mcp.Required(), mcp.Description("The id of the asset account the piggy bank is linked to.")),
		mcp.WithString("target_amount", mcp.Required(), mcp.Description("The saving target amount.")),
		mcp.WithString("start_date", mcp.Required(), mcp.Description("The date you started saving, YYYY-MM-DD.")),
		mcp.WithString("target_date", mcp.Description("The date you intend to finish saving, YYYY-MM-DD.")),
		mcp.WithString("currency_code", mcp.Description("Currency code, e.g. EUR.")),
		mcp.WithString("notes", mcp.Description("Notes about the piggy bank.")),
	)
}

func listTagsTool() mcp.Tool {
	return mcp.NewTool("list_tags",
		mcp.WithDescription("Lists all tags."),
		mcp.WithInteger("page", mcp.Description("The page number for pagination.")),
		mcp.WithInteger("limit", mcp.Description("The maximum number of items per page.")),
	)
}

func createTagTool() mcp.Tool {
	return mcp.NewTool("create_tag",
		mcp.WithDescription("Creates a new tag."),
		mcp.WithString("tag", mcp.Required(), mcp.Description("The tag, e.g. expensive.")),
		mcp.WithString("description", mcp.Description("A description of the tag.")),
		mcp.WithString("date", mcp.Description("The date to which the tag is applicable, YYYY-MM-DD.")),
	)
}
