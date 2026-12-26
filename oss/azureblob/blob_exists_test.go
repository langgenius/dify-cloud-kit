package azureblob

import (
	"errors"
	"net/http"
	"testing"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
)

func TestAzureExists(t *testing.T) {
	for _, status := range []int{http.StatusOK, http.StatusNotFound, http.StatusForbidden} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			st, _ := newTestStorage(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodHead {
					t.Errorf("unexpected method %s", r.Method)
				}
				w.WriteHeader(status)
			}))

			// The SDK includes the blob URL in errors, even for non-404 responses.
			ok, err := st.Exists("installed/plugin-404")
			if status == http.StatusForbidden {
				var respErr *azcore.ResponseError
				if ok || !errors.As(err, &respErr) || respErr.StatusCode != status {
					t.Fatalf("got (%t, %v), want (false, HTTP %d error)", ok, err, status)
				}
				return
			}
			if want := status == http.StatusOK; err != nil || ok != want {
				t.Fatalf("got (%t, %v), want (%t, nil)", ok, err, want)
			}
		})
	}
}
