package s3

import (
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

func TestS3SaveCustomHTTPSChecksum(t *testing.T) {
	const data = "123456789"
	for _, tt := range []struct {
		name        string
		calculation aws.RequestChecksumCalculation
		wantCRC32   string
	}{
		{"when supported", aws.RequestChecksumCalculationWhenSupported, "y/Q5Jg=="}, // CRC32 of "123456789"
		{"when required", aws.RequestChecksumCalculationWhenRequired, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var puts atomic.Int32
			srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method == http.MethodPut {
					puts.Add(1)
				}
				if trailer := r.Header.Get("X-Amz-Trailer"); trailer != "" {
					t.Errorf("unexpected X-Amz-Trailer: %s", trailer)
					w.WriteHeader(http.StatusNotImplemented)
					return
				}
				if got := r.Header.Get("X-Amz-Checksum-Crc32"); got != tt.wantCRC32 {
					t.Errorf("X-Amz-Checksum-Crc32 = %q, want %q", got, tt.wantCRC32)
				}
				if got := r.Header.Get("Content-Encoding"); got != "" {
					t.Errorf("unexpected Content-Encoding: %s", got)
				}
				body, err := io.ReadAll(r.Body)
				if err != nil || string(body) != data {
					t.Errorf("body = %q, err = %v, want %q", body, err, data)
				}
			}))
			defer srv.Close()
			client := s3.New(s3.Options{
				Region:                     "us-east-1",
				UsePathStyle:               true,
				BaseEndpoint:               aws.String(srv.URL),
				HTTPClient:                 srv.Client(),
				Credentials:                aws.AnonymousCredentials{},
				RequestChecksumCalculation: tt.calculation,
			})
			st := &S3Storage{bucket: "bkt", client: client}
			if err := st.Save("icon", []byte(data)); err != nil {
				t.Fatalf("Save: %v", err)
			}
			if got := puts.Load(); got != 1 {
				t.Errorf("PUT requests = %d, want 1", got)
			}
		})
	}
}
