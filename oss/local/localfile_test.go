package local

import (
	"errors"
	"io/fs"
	"testing"
)

func TestLocalExists(t *testing.T) {
	st := newTestStorage(t)
	writeFile(t, st, "installed/plugin", []byte("package"))

	if ok, err := st.Exists("installed/plugin"); !ok || err != nil {
		t.Fatalf("existing key: got (%t, %v), want (true, nil)", ok, err)
	}
	if ok, err := st.Exists("installed/missing"); ok || err != nil {
		t.Fatalf("missing key: got (%t, %v), want (false, nil)", ok, err)
	}

	// An invalid path makes Stat fail even when the test runs as root.
	const invalid = "installed/\x00"
	var pathErr *fs.PathError
	if ok, err := st.Exists(invalid); ok || !errors.As(err, &pathErr) {
		t.Fatalf("invalid key: got (%t, %v), want (false, *fs.PathError)", ok, err)
	}
	if _, err := st.List(invalid); !errors.As(err, &pathErr) {
		t.Fatalf("List with invalid prefix: got %v, want *fs.PathError", err)
	}
}
