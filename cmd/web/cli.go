package main

import (
	"context"
	"fmt"
	"os"
)

func command(name string, args []string) error {
	switch name {
	case "create-admin":
		return createAdmin(args)
	default:
		return errUsage
	}
}

// createAdmin bootstraps the first admin: web create-admin <email> [name].
// An existing user is promoted; a new one gets a generated password, printed
// once.
func createAdmin(args []string) error {
	if len(args) < 1 || len(args) > 2 {
		return errUsage
	}

	name := defaultAdminName
	if len(args) == 2 {
		name = args[1]
	}

	cfg, logger, err := setup()
	if err != nil {
		return err
	}

	ctx := context.Background()

	a, err := newApp(ctx, cfg, logger)
	if err != nil {
		return err
	}

	defer a.Close()

	u, password, err := a.Auth.CreateAdmin(ctx, args[0], name)
	if err != nil {
		return err
	}

	if password == "" {
		_, err = fmt.Fprintf(os.Stdout, "%s is now an admin.\n", u.Email)

		return err
	}

	_, err = fmt.Fprintf(os.Stdout, "Created admin %s.\nPassword (shown once, change it after logging in): %s\n", u.Email, password)

	return err
}
