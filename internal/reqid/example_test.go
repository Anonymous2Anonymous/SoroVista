package reqid_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"

	"github.com/sorotrail/sorovista/internal/reqid"
)

func ExampleMiddleware() {
	handler := reqid.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := reqid.From(r)
		fmt.Printf("Request ID present: %t\n", id != "")
	}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set(reqid.Header, "0123456789abcdef")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	fmt.Println(rec.Header().Get(reqid.Header))
	// Output:
	// Request ID present: true
	// 0123456789abcdef
}
