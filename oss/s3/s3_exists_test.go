package s3

import (
	"errors"
	"net/http"
	"testing"

	awshttp "github.com/aws/aws-sdk-go-v2/aws/transport/http"
)

func TestS3Exists(t *testing.T) {
	for _, status := range []int{http.StatusOK, http.StatusNotFound, http.StatusForbidden} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			st, _ := newTestStorage(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodHead {
					t.Errorf("unexpected method %s", r.Method)
				}
				w.WriteHeader(status)
			}))

			ok, err := st.Exists("installed/plugin")
			if status == http.StatusForbidden {
				var respErr *awshttp.ResponseError
				if ok || !errors.As(err, &respErr) || respErr.HTTPStatusCode() != status {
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
