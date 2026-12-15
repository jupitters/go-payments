package wallet_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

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
