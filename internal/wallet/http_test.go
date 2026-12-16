package wallet_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jupitters/go-payments/internal/wallet"
)

func newAPI(t *testing.T) http.Handler {
	t.Helper()
	mux := http.NewServeMux()
	wallet.NewHandler(wallet.NewService(newStore(t))).Register(mux)
	return mux
}

func call(api http.Handler, method, path, body string) *httptest.ResponseRecorder {
	rr := httptest.NewRecorder()
	api.ServeHTTP(rr, httptest.NewRequest(method, path, strings.NewReader(body)))
	return rr
}

func decode[T any](t *testing.T, rr *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(rr.Body.Bytes(), &v); err != nil {
		t.Fatalf("decode %s: %v", rr.Body, err)
	}
	return v
}

type (
	walletJSON struct {
		ID string `json:"id"`
	}
	ballanceJSON struct {
		Balance wallet.Money `json:"balance"`
	}
	entriesJSON struct {
		Entries []struct {
			Amount wallet.Money `json:"amount"`
		} `json:"entries"`
		NextCursor string `json:"next_cursor"`
	}
	errorJSON struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
)

func walletBody(owner, currency string) string {
	return fmt.Sprintf(`{"owner_id": %q, "currency": %q}`, owner, currency)
}

func createWallet(t *testing.T, api http.Handler, currency string) string {
	t.Helper()
	rr := call(api, "POST", "/v1/wallets", walletBody(uuid.NewString(), currency))
	if rr.Code != http.StatusCreated {
		t.Fatalf("create wallet: status %d: %s", rr.Code, rr.Body)
	}
	return decode[walletJSON](t, rr).ID
}

func TestCreateWallet(t *testing.T) {
	t.Parallel()
	api := newAPI(t)
	owner := uuid.NewString()

	tests := []struct {
		name   string
		body   string
		status int
		code   string
	}{
		{"created", walletBody(owner, "USD"), 201, ""},
		{"once per currency", walletBody(owner, "USD"), 409, "conflict"},
		{"another currency", walletBody(owner, "JPY"), 201, ""},
		{"lowercase currency", walletBody(owner, "usd"), 422, "invalid_input"},
		{"unsupported currency", walletBody(owner, "XYZ"), 422, "invalid_input"},
		{"owner not a UUID", walletBody("alice", "USD"), 422, "invalid_input"},
		{"unknown field", `{"currency": "USD", "balance": 100}`, 400, "bad_request"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rr := call(api, "POST", "/v1/wallets", tt.body)
			if rr.Code != tt.status {
				t.Fatalf("status = %d, want %d: %s", rr.Code, tt.code, rr.Body)
			}
			if got := decode[errorJSON](t, rr).Error.Code; got != tt.code {
				t.Errorf("code = %q, want %q", got, tt.code)
			}
		})
	}
}
