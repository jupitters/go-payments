package wallet_test

import (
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
