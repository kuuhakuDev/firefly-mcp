package firefly

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newTestClient(t *testing.T, handler http.HandlerFunc) (*Client, *httptest.Server) {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)

	c, err := NewClient(srv.URL, "test-token")
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	return c, srv
}

func TestListAccounts(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/accounts" {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		if r.URL.Query().Get("type") != "asset" {
			t.Errorf("expected type=asset, got %q", r.URL.Query().Get("type"))
		}
		if r.URL.Query().Get("limit") != "10" {
			t.Errorf("expected limit=10, got %q", r.URL.Query().Get("limit"))
		}
		if got := r.Header.Get("Authorization"); got != "Bearer test-token" {
			t.Errorf("unexpected authorization header %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[{"type":"accounts","id":"2","attributes":{"name":"Checking","type":"asset","current_balance":"123.45"}}]}`))
	})

	accounts, err := c.ListAccounts(context.Background(), ListOptions{Limit: 10}, "asset")
	if err != nil {
		t.Fatalf("ListAccounts: %v", err)
	}
	if len(accounts.Data) != 1 || accounts.Data[0].ID != "2" || accounts.Data[0].Attributes.Name != "Checking" {
		t.Fatalf("unexpected accounts: %+v", accounts)
	}
}

func TestGetAccountUsesPath(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/accounts/42" {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		_, _ = w.Write([]byte(`{"data":{"type":"accounts","id":"42","attributes":{"name":"A"}}}`))
	})

	account, err := c.GetAccount(context.Background(), 42)
	if err != nil {
		t.Fatalf("GetAccount: %v", err)
	}
	if account.Data.ID != "42" {
		t.Fatalf("unexpected account: %+v", account)
	}
}

func TestCreateAccountSendsBody(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		if body["name"] != "Savings" || body["type"] != "asset" {
			t.Fatalf("unexpected body: %+v", body)
		}
		_, _ = w.Write([]byte(`{"data":{"type":"accounts","id":"9","attributes":{"name":"Savings"}}}`))
	})

	created, err := c.CreateAccount(context.Background(), AccountStore{Name: "Savings", Type: "asset"})
	if err != nil {
		t.Fatalf("CreateAccount: %v", err)
	}
	if created.Data.ID != "9" {
		t.Fatalf("unexpected created account: %+v", created)
	}
}

func TestCreateTransactionSendsSplit(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/api/v1/transactions" {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		var body TransactionStore
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		if len(body.Transactions) != 1 {
			t.Fatalf("expected one split, got %d", len(body.Transactions))
		}
		split := body.Transactions[0]
		if split.Type != "withdrawal" || split.Amount != "12.34" || split.Description != "Coffee" {
			t.Fatalf("unexpected split: %+v", split)
		}
		if split.SourceName != "Checking" || split.DestinationName != "Cafe" {
			t.Fatalf("unexpected split accounts: %+v", split)
		}
		_, _ = w.Write([]byte(`{"data":{"type":"transactions","id":"7","attributes":{"transactions":[]}}}`))
	})

	tx := TransactionStore{Transactions: []TransactionSplitStore{
		{Type: "withdrawal", Amount: "12.34", Description: "Coffee", Date: "2026-03-01", SourceName: "Checking", DestinationName: "Cafe"},
	}}
	created, err := c.CreateTransaction(context.Background(), tx)
	if err != nil {
		t.Fatalf("CreateTransaction: %v", err)
	}
	if created.Data.ID != "7" {
		t.Fatalf("unexpected created transaction: %+v", created)
	}
}

func TestListBudgetLimitsResolvesPath(t *testing.T) {
	var calls []string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls = append(calls, r.URL.Path)
		if r.URL.Query().Get("start") != "2026-03-01" {
			t.Errorf("expected start param, got %q", r.URL.Query().Get("start"))
		}
		_, _ = w.Write([]byte(`{"data":[]}`))
	})

	if _, err := c.ListBudgetLimits(context.Background(), 0, "2026-03-01", "2026-03-31", ListOptions{}); err != nil {
		t.Fatalf("ListBudgetLimits: %v", err)
	}
	if _, err := c.ListBudgetLimits(context.Background(), 5, "2026-03-01", "2026-03-31", ListOptions{}); err != nil {
		t.Fatalf("ListBudgetLimits by budget: %v", err)
	}
	want := []string{"/api/v1/budget-limits", "/api/v1/budgets/5/limits"}
	if strings.Join(calls, ",") != strings.Join(want, ",") {
		t.Fatalf("unexpected call sequence: %v", calls)
	}
}

func TestSearchTransactions(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/search/transactions" {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		if r.URL.Query().Get("query") != "groceries" {
			t.Errorf("expected query=groceries, got %q", r.URL.Query().Get("query"))
		}
		_, _ = w.Write([]byte(`{"data":[]}`))
	})

	if _, err := c.SearchTransactions(context.Background(), "groceries", ListOptions{}); err != nil {
		t.Fatalf("SearchTransactions: %v", err)
	}
}

func TestSearchAccounts(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/search/accounts" {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		if r.URL.Query().Get("query") != "checking" {
			t.Errorf("expected query=checking, got %q", r.URL.Query().Get("query"))
		}
		if r.URL.Query().Get("field") != "all" {
			t.Errorf("expected default field=all, got %q", r.URL.Query().Get("field"))
		}
		_, _ = w.Write([]byte(`{"data":[]}`))
	})

	if _, err := c.SearchAccounts(context.Background(), "checking", ListOptions{}, "", ""); err != nil {
		t.Fatalf("SearchAccounts: %v", err)
	}
}

func TestBasicSummary(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/summary/basic" {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		_, _ = w.Write([]byte(`{"net-worth-in-EUR":{"key":"net-worth-in-EUR","monetary_value":123.45,"currency_code":"EUR"}}`))
	})

	summary, err := c.GetBasicSummary(context.Background(), "2026-03-01", "2026-03-31", "")
	if err != nil {
		t.Fatalf("GetBasicSummary: %v", err)
	}
	entry, ok := (*summary)["net-worth-in-EUR"]
	if !ok || entry.MonetaryValue.String() != "123.45" {
		t.Fatalf("unexpected summary: %+v", summary)
	}
}

// Firefly III (at least 6.7.x) serializes monetary_value as a decimal string,
// even though the published OpenAPI spec documents it as a number.
func TestBasicSummaryStringMonetaryValue(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"net-worth-in-AED":{"key":"net-worth-in-AED","monetary_value":"1234.560000000000","currency_code":"AED","value_parsed":"AED 1,234.56"},"spent-in-AED":{"key":"spent-in-AED","monetary_value":"-789.010000000000","currency_code":"AED"}}`))
	})

	summary, err := c.GetBasicSummary(context.Background(), "2026-03-01", "2026-03-31", "")
	if err != nil {
		t.Fatalf("GetBasicSummary: %v", err)
	}
	if got := (*summary)["net-worth-in-AED"].MonetaryValue.String(); got != "1234.560000000000" {
		t.Fatalf("unexpected net worth %q", got)
	}
	if got := (*summary)["spent-in-AED"].MonetaryValue.String(); got != "-789.010000000000" {
		t.Fatalf("unexpected spent %q", got)
	}

	// The tool output should expose the value as a JSON number without losing precision.
	out, err := json.Marshal((*summary)["net-worth-in-AED"])
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if !strings.Contains(string(out), `"monetary_value":1234.560000000000`) {
		t.Fatalf("unexpected marshaled entry: %s", out)
	}
}

func TestBasicSummaryInvalidMonetaryValue(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"net-worth-in-EUR":{"monetary_value":"not-a-number"}}`))
	})

	if _, err := c.GetBasicSummary(context.Background(), "2026-03-01", "2026-03-31", ""); err == nil {
		t.Fatal("expected error for non-numeric monetary_value")
	}
}

func TestDeleteAccountNoBody(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Errorf("expected DELETE, got %s", r.Method)
		}
		if r.URL.Path != "/api/v1/accounts/3" {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		w.WriteHeader(http.StatusNoContent)
	})

	if err := c.DeleteAccount(context.Background(), 3); err != nil {
		t.Fatalf("DeleteAccount: %v", err)
	}
}

func TestAPIError(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"message":"Unauthenticated. Please log in or sign up."}`))
	})

	_, err := c.GetAccount(context.Background(), 1)
	apiErr, ok := err.(*APIError)
	if !ok {
		t.Fatalf("expected *APIError, got %T: %v", err, err)
	}
	if apiErr.StatusCode != http.StatusUnauthorized {
		t.Fatalf("unexpected status: %+v", apiErr)
	}
	if !strings.Contains(apiErr.Error(), "Unauthenticated") {
		t.Fatalf("unexpected error message: %s", apiErr.Error())
	}
}

func TestMissingConfig(t *testing.T) {
	if _, err := NewClient("", "tok"); err == nil {
		t.Fatal("expected error for empty url")
	}
	if _, err := NewClient("http://localhost", ""); err == nil {
		t.Fatal("expected error for empty token")
	}
	if _, err := NewClient("ftp://localhost", "tok"); err == nil {
		t.Fatal("expected error for invalid scheme")
	}
}
