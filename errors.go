package main

import (
	"errors"
	"net"
	"os"
)

func IsTimeoutError(err error) bool {
	if err == nil {
		return false
	}

	var opErr *net.OpError
	if !errors.As(err, &opErr) {
		return false
	}

	return opErr.Timeout()
}

func IsMessageTooLongError(err error) bool {
	if err == nil {
		return false
	}

	var syscallErr *os.SyscallError
	if !errors.As(err, &syscallErr) {
		return false
	}

	return syscallErr.Err.Error() == "message too long"
}
