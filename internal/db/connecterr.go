package db

import (
	"context"
	"errors"
	"net"
	"syscall"
)

// ConnectReason says, the same for every dialect, why a connection failed.
type ConnectReason string

const (
	ReasonRefused    ConnectReason = "refused"  // nothing listens at that host and port
	ReasonHost       ConnectReason = "host"     // the host name does not resolve
	ReasonTimeout    ConnectReason = "timeout"  // no answer in time
	ReasonAuth       ConnectReason = "auth"     // user or password turned down
	ReasonNoDatabase ConnectReason = "database" // the server has no such database
	ReasonNoFile     ConnectReason = "file"     // no database file at that path; see Nearby
	ReasonNoFolder   ConnectReason = "folder"   // the file's folder does not exist
)

// ConnectError is a failed connection with its reason, when one is known.
type ConnectError struct {
	Reason ConnectReason
	Err    error
	Nearby []string // ReasonNoFile: database files in the same folder, by name
}

func (e *ConnectError) Error() string { return e.Err.Error() }
func (e *ConnectError) Unwrap() error { return e.Err }

// NetReason reads the network failures every driver shares; "" when err is none of them.
func NetReason(err error) ConnectReason {
	var dns *net.DNSError
	var ne net.Error
	switch {
	case errors.Is(err, syscall.ECONNREFUSED):
		return ReasonRefused
	case errors.As(err, &dns):
		return ReasonHost
	case errors.Is(err, context.DeadlineExceeded), errors.As(err, &ne) && ne.Timeout():
		return ReasonTimeout
	}
	return ""
}
