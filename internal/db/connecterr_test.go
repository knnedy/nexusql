package db_test

import (
	"context"
	"errors"
	"fmt"
	"net"
	"testing"

	"github.com/knnedy/nexusql/internal/db"
)

func TestNetReason(t *testing.T) {
	_, refused := net.Dial("tcp", "127.0.0.1:1") // nothing listens on port 1
	for _, c := range []struct {
		name string
		err  error
		want db.ConnectReason
	}{
		{"nothing listening", fmt.Errorf("dial: %w", refused), db.ReasonRefused},
		{"unknown host", &net.DNSError{Err: "no such host", Name: "nope.invalid", IsNotFound: true}, db.ReasonHost},
		{"no answer in time", fmt.Errorf("ping: %w", context.DeadlineExceeded), db.ReasonTimeout},
		{"anything else", errors.New("tls: handshake failure"), ""},
	} {
		if got := db.NetReason(c.err); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}
