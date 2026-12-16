package firefly

import "encoding/json"

// JSON:API envelope types (Firefly III wraps everything in data/meta/links).

type Meta struct {
	Pagination struct {
		Total       int `json:"total"`
		Count       int `json:"count"`
		PerPage     int `json:"per_page"`
		CurrentPage int `json:"current_page"`
		TotalPages  int `json:"total_pages"`
	} `json:"pagination"`
}

type PageLink struct {
	Self  string  `json:"self,omitempty"`
	First string  `json:"first,omitempty"`
	Last  string  `json:"last,omitempty"`
	Prev  *string `json:"prev"`
	Next  *string `json:"next"`
}

type ObjectLink struct {
	Self    string `json:"self,omitempty"`
	Related string `json:"related,omitempty"`
}

// System and summary.

type SystemInfo struct {
	Data struct {
		Version    string `json:"version"`
		APIVersion string `json:"api_version"`
		PHPVersion string `json:"php_version"`
		OS         string `json:"os"`
		Driver     string `json:"driver"`
	} `json:"data"`
}

type User struct {
	CreatedAt   string `json:"created_at,omitempty"`
	UpdatedAt   string `json:"updated_at,omitempty"`
	Email       string `json:"email,omitempty"`
	Blocked     bool   `json:"blocked,omitempty"`
	BlockedCode string `json:"blocked_code,omitempty"`
	Role        string `json:"role,omitempty"`
}

type UserRead struct {
	Type       string     `json:"type"`
	ID         string     `json:"id"`
	Attributes User       `json:"attributes"`
	Links      ObjectLink `json:"links,omitempty"`
}

type UserSingle struct {
	Data UserRead `json:"data"`
}

// BasicSummaryEntry is one entry of /api/v1/summary/basic.
//
// MonetaryValue is documented as a number in the Firefly III OpenAPI spec,
// but Firefly III serializes it as a decimal string (e.g. "123.450000000000").
// json.Number accepts both forms and keeps the exact decimal value.
type BasicSummaryEntry struct {
	Key                   string      `json:"key,omitempty"`
	Title                 string      `json:"title,omitempty"`
	MonetaryValue         json.Number `json:"monetary_value,omitempty"`
	CurrencyID            string      `json:"currency_id,omitempty"`
	CurrencyCode          string      `json:"currency_code,omitempty"`
	CurrencySymbol        string      `json:"currency_symbol,omitempty"`
	CurrencyDecimalPlaces int         `json:"currency_decimal_places,omitempty"`
	NoAvailableBudgets    bool        `json:"no_available_budgets,omitempty"`
	ValueParsed           string      `json:"value_parsed,omitempty"`
	LocalIcon             string      `json:"local_icon,omitempty"`
	SubTitle              string      `json:"sub_title,omitempty"`
}

type BasicSummary map[string]BasicSummaryEntry

type InsightTotalEntry struct {
	Difference      string  `json:"difference,omitempty"`
	DifferenceFloat float64 `json:"difference_float,omitempty"`
	CurrencyID      string  `json:"currency_id,omitempty"`
	CurrencyCode    string  `json:"currency_code,omitempty"`
}

type InsightTotal []InsightTotalEntry

// Accounts.

type AccountProperties struct {
	CreatedAt          string  `json:"created_at,omitempty"`
	UpdatedAt          string  `json:"updated_at,omitempty"`
	Active             bool    `json:"active,omitempty"`
	Order              *int    `json:"order,omitempty"`
	Name               string  `json:"name,omitempty"`
	Type               string  `json:"type,omitempty"`
	AccountRole        string  `json:"account_role,omitempty"`
	CurrencyID         string  `json:"currency_id,omitempty"`
	CurrencyCode       string  `json:"currency_code,omitempty"`
	CurrencyName       string  `json:"currency_name,omitempty"`
	CurrencySymbol     string  `json:"currency_symbol,omitempty"`
	CurrentBalance     string  `json:"current_balance,omitempty"`
	BalanceDifference  string  `json:"balance_difference,omitempty"`
	OpeningBalance     string  `json:"opening_balance,omitempty"`
	VirtualBalance     string  `json:"virtual_balance,omitempty"`
	DebtAmount         *string `json:"debt_amount,omitempty"`
	CurrentBalanceDate string  `json:"current_balance_date,omitempty"`
	Notes              *string `json:"notes,omitempty"`
	AccountNumber      *string `json:"account_number,omitempty"`
	Iban               *string `json:"iban,omitempty"`
	Bic                *string `json:"bic,omitempty"`
	OpeningBalanceDate *string `json:"opening_balance_date,omitempty"`
	LiabilityType      string  `json:"liability_type,omitempty"`
	LiabilityDirection string  `json:"liability_direction,omitempty"`
	Interest           *string `json:"interest,omitempty"`
	InterestPeriod     string  `json:"interest_period,omitempty"`
	IncludeNetWorth    bool    `json:"include_net_worth,omitempty"`
	ObjectGroupID      string  `json:"object_group_id,omitempty"`
	ObjectGroupTitle   *string `json:"object_group_title,omitempty"`
	LastActivity       *string `json:"last_activity,omitempty"`
}

type AccountRead struct {
	Type       string            `json:"type"`
	ID         string            `json:"id"`
	Attributes AccountProperties `json:"attributes"`
	Links      ObjectLink        `json:"links,omitempty"`
}

type AccountSingle struct {
	Data AccountRead `json:"data"`
}

type AccountArray struct {
	Data  []AccountRead `json:"data"`
	Meta  Meta          `json:"meta,omitempty"`
	Links PageLink      `json:"links,omitempty"`
}

type AccountStore struct {
	Name               string `json:"name"`
	Type               string `json:"type"`
	AccountRole        string `json:"account_role,omitempty"`
	CurrencyID         string `json:"currency_id,omitempty"`
	CurrencyCode       string `json:"currency_code,omitempty"`
	Iban               string `json:"iban,omitempty"`
	Bic                string `json:"bic,omitempty"`
	AccountNumber      string `json:"account_number,omitempty"`
	OpeningBalance     string `json:"opening_balance,omitempty"`
	OpeningBalanceDate string `json:"opening_balance_date,omitempty"`
	VirtualBalance     string `json:"virtual_balance,omitempty"`
	Active             bool   `json:"active,omitempty"`
	Order              int    `json:"order,omitempty"`
	IncludeNetWorth    bool   `json:"include_net_worth,omitempty"`
	LiabilityType      string `json:"liability_type,omitempty"`
	LiabilityDirection string `json:"liability_direction,omitempty"`
	Interest           string `json:"interest,omitempty"`
	InterestPeriod     string `json:"interest_period,omitempty"`
	Notes              string `json:"notes,omitempty"`
}

// Transactions.

type TransactionSplit struct {
	User                 string   `json:"user,omitempty"`
	TransactionJournalID string   `json:"transaction_journal_id,omitempty"`
	Type                 string   `json:"type,omitempty"`
	Date                 string   `json:"date,omitempty"`
	Order                *int     `json:"order,omitempty"`
	CurrencyID           string   `json:"currency_id,omitempty"`
	CurrencyCode         string   `json:"currency_code,omitempty"`
	CurrencySymbol       string   `json:"currency_symbol,omitempty"`
	CurrencyName         string   `json:"currency_name,omitempty"`
	Amount               string   `json:"amount,omitempty"`
	ForeignAmount        *string  `json:"foreign_amount,omitempty"`
	Description          string   `json:"description,omitempty"`
	SourceID             string   `json:"source_id,omitempty"`
	SourceName           string   `json:"source_name,omitempty"`
	SourceType           string   `json:"source_type,omitempty"`
	DestinationID        string   `json:"destination_id,omitempty"`
	DestinationName      string   `json:"destination_name,omitempty"`
	DestinationType      string   `json:"destination_type,omitempty"`
	BudgetID             string   `json:"budget_id,omitempty"`
	BudgetName           string   `json:"budget_name,omitempty"`
	CategoryID           string   `json:"category_id,omitempty"`
	CategoryName         string   `json:"category_name,omitempty"`
	BillID               string   `json:"bill_id,omitempty"`
	BillName             string   `json:"bill_name,omitempty"`
	Reconciled           bool     `json:"reconciled,omitempty"`
	Notes                *string  `json:"notes,omitempty"`
	Tags                 []string `json:"tags,omitempty"`
	InternalReference    *string  `json:"internal_reference,omitempty"`
	HasAttachments       bool     `json:"has_attachments,omitempty"`
}

type Transaction struct {
	CreatedAt    string             `json:"created_at,omitempty"`
	UpdatedAt    string             `json:"updated_at,omitempty"`
	User         string             `json:"user,omitempty"`
	GroupTitle   *string            `json:"group_title,omitempty"`
	Transactions []TransactionSplit `json:"transactions"`
}

type TransactionRead struct {
	Type       string      `json:"type"`
	ID         string      `json:"id"`
	Attributes Transaction `json:"attributes"`
	Links      ObjectLink  `json:"links,omitempty"`
}

type TransactionSingle struct {
	Data TransactionRead `json:"data"`
}

type TransactionArray struct {
	Data  []TransactionRead `json:"data"`
	Meta  Meta              `json:"meta,omitempty"`
	Links PageLink          `json:"links,omitempty"`
}

type TransactionSplitStore struct {
	Type                string   `json:"type"`
	Date                string   `json:"date"`
	Amount              string   `json:"amount"`
	Description         string   `json:"description"`
	CurrencyCode        string   `json:"currency_code,omitempty"`
	ForeignCurrencyCode string   `json:"foreign_currency_code,omitempty"`
	ForeignAmount       string   `json:"foreign_amount,omitempty"`
	SourceID            string   `json:"source_id,omitempty"`
	SourceName          string   `json:"source_name,omitempty"`
	DestinationID       string   `json:"destination_id,omitempty"`
	DestinationName     string   `json:"destination_name,omitempty"`
	BudgetID            string   `json:"budget_id,omitempty"`
	BudgetName          string   `json:"budget_name,omitempty"`
	CategoryID          string   `json:"category_id,omitempty"`
	CategoryName        string   `json:"category_name,omitempty"`
	BillID              string   `json:"bill_id,omitempty"`
	BillName            string   `json:"bill_name,omitempty"`
	PiggyBankID         int      `json:"piggy_bank_id,omitempty"`
	Tags                []string `json:"tags,omitempty"`
	Notes               string   `json:"notes,omitempty"`
	InternalReference   string   `json:"internal_reference,omitempty"`
	ExternalID          string   `json:"external_id,omitempty"`
}

type TransactionStore struct {
	ErrorIfDuplicateHash bool                    `json:"error_if_duplicate_hash,omitempty"`
	ApplyRules           bool                    `json:"apply_rules,omitempty"`
	FireWebhooks         bool                    `json:"fire_webhooks,omitempty"`
	GroupTitle           string                  `json:"group_title,omitempty"`
	Transactions         []TransactionSplitStore `json:"transactions"`
}

// Budgets.

type BudgetProperties struct {
	CreatedAt        string  `json:"created_at,omitempty"`
	UpdatedAt        string  `json:"updated_at,omitempty"`
	Active           bool    `json:"active,omitempty"`
	Name             string  `json:"name,omitempty"`
	Order            int     `json:"order,omitempty"`
	Notes            *string `json:"notes,omitempty"`
	CurrencyID       string  `json:"currency_id,omitempty"`
	CurrencyCode     string  `json:"currency_code,omitempty"`
	AutoBudgetType   string  `json:"auto_budget_type,omitempty"`
	AutoBudgetPeriod string  `json:"auto_budget_period,omitempty"`
	AutoBudgetAmount *string `json:"auto_budget_amount,omitempty"`
}

type BudgetRead struct {
	Type       string           `json:"type"`
	ID         string           `json:"id"`
	Attributes BudgetProperties `json:"attributes"`
	Links      ObjectLink       `json:"links,omitempty"`
}

type BudgetSingle struct {
	Data BudgetRead `json:"data"`
}

type BudgetArray struct {
	Data  []BudgetRead `json:"data"`
	Meta  Meta         `json:"meta,omitempty"`
	Links PageLink     `json:"links,omitempty"`
}

type BudgetStore struct {
	Name             string `json:"name"`
	Active           bool   `json:"active,omitempty"`
	Notes            string `json:"notes,omitempty"`
	CurrencyID       string `json:"currency_id,omitempty"`
	CurrencyCode     string `json:"currency_code,omitempty"`
	AutoBudgetType   string `json:"auto_budget_type,omitempty"`
	AutoBudgetAmount string `json:"auto_budget_amount,omitempty"`
	AutoBudgetPeriod string `json:"auto_budget_period,omitempty"`
}

type BudgetLimitProperties struct {
	CreatedAt    string  `json:"created_at,omitempty"`
	UpdatedAt    string  `json:"updated_at,omitempty"`
	Start        string  `json:"start,omitempty"`
	End          string  `json:"end,omitempty"`
	BudgetID     string  `json:"budget_id,omitempty"`
	CurrencyID   string  `json:"currency_id,omitempty"`
	CurrencyCode string  `json:"currency_code,omitempty"`
	Amount       string  `json:"amount,omitempty"`
	Period       string  `json:"period,omitempty"`
	Notes        *string `json:"notes,omitempty"`
}

type BudgetLimitRead struct {
	Type       string                `json:"type"`
	ID         string                `json:"id"`
	Attributes BudgetLimitProperties `json:"attributes"`
	Links      ObjectLink            `json:"links,omitempty"`
}

type BudgetLimitArray struct {
	Data  []BudgetLimitRead `json:"data"`
	Meta  Meta              `json:"meta,omitempty"`
	Links PageLink          `json:"links,omitempty"`
}

// Categories.

type CategoryProperties struct {
	CreatedAt    string  `json:"created_at,omitempty"`
	UpdatedAt    string  `json:"updated_at,omitempty"`
	Name         string  `json:"name,omitempty"`
	Notes        *string `json:"notes,omitempty"`
	CurrencyCode string  `json:"currency_code,omitempty"`
}

type CategoryRead struct {
	Type       string             `json:"type"`
	ID         string             `json:"id"`
	Attributes CategoryProperties `json:"attributes"`
	Links      ObjectLink         `json:"links,omitempty"`
}

type CategorySingle struct {
	Data CategoryRead `json:"data"`
}

type CategoryArray struct {
	Data  []CategoryRead `json:"data"`
	Meta  Meta           `json:"meta,omitempty"`
	Links PageLink       `json:"links,omitempty"`
}

type CategoryStore struct {
	Name  string `json:"name"`
	Notes string `json:"notes,omitempty"`
}

// Bills.

type BillProperties struct {
	CreatedAt         string   `json:"created_at,omitempty"`
	UpdatedAt         string   `json:"updated_at,omitempty"`
	Name              string   `json:"name,omitempty"`
	CurrencyID        string   `json:"currency_id,omitempty"`
	CurrencyCode      string   `json:"currency_code,omitempty"`
	CurrencySymbol    string   `json:"currency_symbol,omitempty"`
	AmountMin         string   `json:"amount_min,omitempty"`
	AmountMax         string   `json:"amount_max,omitempty"`
	AmountAvg         string   `json:"amount_avg,omitempty"`
	Date              string   `json:"date,omitempty"`
	EndDate           *string  `json:"end_date,omitempty"`
	ExtensionDate     *string  `json:"extension_date,omitempty"`
	RepeatFreq        string   `json:"repeat_freq,omitempty"`
	Skip              int      `json:"skip,omitempty"`
	Active            bool     `json:"active,omitempty"`
	Order             int      `json:"order,omitempty"`
	Notes             *string  `json:"notes,omitempty"`
	NextExpectedMatch *string  `json:"next_expected_match,omitempty"`
	PayDates          []string `json:"pay_dates,omitempty"`
}

type BillRead struct {
	Type       string         `json:"type"`
	ID         string         `json:"id"`
	Attributes BillProperties `json:"attributes"`
	Links      ObjectLink     `json:"links,omitempty"`
}

type BillSingle struct {
	Data BillRead `json:"data"`
}

type BillArray struct {
	Data  []BillRead `json:"data"`
	Meta  Meta       `json:"meta,omitempty"`
	Links PageLink   `json:"links,omitempty"`
}

type BillStore struct {
	Name          string `json:"name"`
	AmountMin     string `json:"amount_min"`
	AmountMax     string `json:"amount_max"`
	Date          string `json:"date"`
	RepeatFreq    string `json:"repeat_freq"`
	CurrencyID    string `json:"currency_id,omitempty"`
	CurrencyCode  string `json:"currency_code,omitempty"`
	EndDate       string `json:"end_date,omitempty"`
	ExtensionDate string `json:"extension_date,omitempty"`
	Skip          int    `json:"skip,omitempty"`
	Active        bool   `json:"active,omitempty"`
	Notes         string `json:"notes,omitempty"`
}

// Piggy banks.

type PiggyBankAccount struct {
	ID        int64  `json:"id,omitempty"`
	AccountID string `json:"account_id,omitempty"`
	Name      string `json:"name,omitempty"`
}

type PiggyBankAccountStore struct {
	AccountID string `json:"account_id"`
}

type PiggyBankProperties struct {
	CreatedAt      string             `json:"created_at,omitempty"`
	UpdatedAt      string             `json:"updated_at,omitempty"`
	Name           string             `json:"name,omitempty"`
	Percentage     *int               `json:"percentage,omitempty"`
	StartDate      string             `json:"start_date,omitempty"`
	TargetDate     *string            `json:"target_date,omitempty"`
	Order          int                `json:"order,omitempty"`
	Active         bool               `json:"active,omitempty"`
	Notes          *string            `json:"notes,omitempty"`
	Accounts       []PiggyBankAccount `json:"accounts,omitempty"`
	CurrencyID     string             `json:"currency_id,omitempty"`
	CurrencyCode   string             `json:"currency_code,omitempty"`
	CurrencySymbol string             `json:"currency_symbol,omitempty"`
	TargetAmount   *string            `json:"target_amount,omitempty"`
	CurrentAmount  string             `json:"current_amount,omitempty"`
	LeftToSave     *string            `json:"left_to_save,omitempty"`
	SavePerMonth   *string            `json:"save_per_month,omitempty"`
}

type PiggyBankRead struct {
	Type       string              `json:"type"`
	ID         string              `json:"id"`
	Attributes PiggyBankProperties `json:"attributes"`
	Links      ObjectLink          `json:"links,omitempty"`
}

type PiggyBankSingle struct {
	Data PiggyBankRead `json:"data"`
}

type PiggyBankArray struct {
	Data  []PiggyBankRead `json:"data"`
	Meta  Meta            `json:"meta,omitempty"`
	Links PageLink        `json:"links,omitempty"`
}

type PiggyBankStore struct {
	Name             string                  `json:"name"`
	Accounts         []PiggyBankAccountStore `json:"accounts,omitempty"`
	TargetAmount     string                  `json:"target_amount,omitempty"`
	CurrentAmount    string                  `json:"current_amount,omitempty"`
	StartDate        string                  `json:"start_date,omitempty"`
	TargetDate       string                  `json:"target_date,omitempty"`
	Order            int                     `json:"order,omitempty"`
	Notes            string                  `json:"notes,omitempty"`
	ObjectGroupID    string                  `json:"object_group_id,omitempty"`
	ObjectGroupTitle string                  `json:"object_group_title,omitempty"`
}

// Tags.

type TagModel struct {
	CreatedAt   string  `json:"created_at,omitempty"`
	UpdatedAt   string  `json:"updated_at,omitempty"`
	Tag         string  `json:"tag,omitempty"`
	Date        *string `json:"date,omitempty"`
	Description *string `json:"description,omitempty"`
}

type TagRead struct {
	Type       string     `json:"type"`
	ID         string     `json:"id"`
	Attributes TagModel   `json:"attributes"`
	Links      ObjectLink `json:"links,omitempty"`
}

type TagSingle struct {
	Data TagRead `json:"data"`
}

type TagArray struct {
	Data  []TagRead `json:"data"`
	Meta  Meta      `json:"meta,omitempty"`
	Links PageLink  `json:"links,omitempty"`
}

type TagModelStore struct {
	Tag         string `json:"tag"`
	Date        string `json:"date,omitempty"`
	Description string `json:"description,omitempty"`
}
