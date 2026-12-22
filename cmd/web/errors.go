package main

import (
	"errors"
	"fmt"

	"hypermedia/pkg/secure"
)

var (
	errUsage    = errors.New("usage: web [create-admin <email> [name]]")
	errLogLevel = errors.New("must be like info or info,jobs=debug (levels: trace, debug, info, warn, error)")
	errUint32   = errors.New("must be a whole number from 1 to 4294967295")
	errUint8    = errors.New("must be a whole number from 1 to 255")
	errSecret   = fmt.Errorf("must be at least %d bytes; make one with: openssl rand -base64 48", secure.SecretMinLen)
)
