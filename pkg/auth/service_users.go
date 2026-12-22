package auth

import (
	"context"
	"errors"
	"strings"
	"time"

	"hypermedia/pkg/apperr"
	"hypermedia/pkg/secure"
	"hypermedia/pkg/sqlite"
	"hypermedia/pkg/validate"
)

// Register is the public sign-up: the user always gets RoleUser and is
// logged in.
func (s *Service) Register(ctx context.Context, in UserCreate, meta Meta) (SignedIn, error) {
	in.Role = RoleUser

	var signed SignedIn

	u, err := s.createUser(ctx, in, func(repo *repository, u User, now time.Time) error {
		var err error
		signed, err = s.startSession(ctx, repo, u, meta, now)

		return err
	})
	if err != nil {
		return SignedIn{}, err
	}

	s.publish(ctx, UserRegistered{UserID: u.ID, Email: u.Email})

	return signed, nil
}

func (s *Service) CreateUser(ctx context.Context, by User, in UserCreate) (User, error) {
	if !by.Can(PermManageUsers) {
		return User{}, errForbidden
	}

	return s.createUser(ctx, in, nil)
}

// CreateAdmin is the first-admin bootstrap, for the CLI only: there is no
// acting user. An existing user is promoted (password ""); a new one gets a
// generated password to show once.
func (s *Service) CreateAdmin(ctx context.Context, email, name string) (User, string, error) {
	u, _, err := s.repo.UserByEmail(ctx, normalizeEmail(email))
	if err == nil {
		now := s.clock.Now()
		if err := s.repo.SetRole(ctx, u.ID, RoleAdmin, now); err != nil {
			return User{}, "", err
		}

		u.Role, u.UpdatedAt = RoleAdmin, now
		s.log.InfoContext(ctx, "user promoted to admin", "user", u.ID)

		return u, "", nil
	}

	if !errors.Is(err, errNotFound) {
		return User{}, "", err
	}

	password := secure.GenerateToken()

	u, err = s.createUser(ctx, UserCreate{Email: email, Name: name, Password: password, Role: RoleAdmin}, nil)
	if err != nil {
		return User{}, "", err
	}

	return u, password, nil
}

func (s *Service) User(ctx context.Context, id string) (User, error) {
	if !secure.CheckID(userPrefix, id) {
		return User{}, errNoSuchUser
	}

	u, _, err := s.repo.UserByID(ctx, id)
	if errors.Is(err, errNotFound) {
		return User{}, errNoSuchUser
	}

	return u, err
}

func (s *Service) Users(ctx context.Context, by User) ([]User, error) {
	if !by.Can(PermManageUsers) {
		return nil, errForbidden
	}

	return s.repo.Users(ctx)
}

// UpdateUser replaces the profile of user id: allowed for the user
// themself and for PermManageUsers.
func (s *Service) UpdateUser(ctx context.Context, by User, id string, in UserUpdate) (User, error) {
	if by.ID != id && !by.Can(PermManageUsers) {
		return User{}, errForbidden
	}

	in.Email, in.Name = normalizeEmail(in.Email), strings.TrimSpace(in.Name)

	v := validate.New()
	in.check(v)

	if err := v.Err(msgFixFields); err != nil {
		return User{}, err
	}

	var u User

	err := s.opts.DB.Tx(ctx, func(tx sqlite.DBTX) error {
		repo := s.repo.WithTx(tx)

		var err error
		if u, err = userInTx(ctx, repo, id); err != nil {
			return err
		}

		if err := checkEmailFree(ctx, repo, in.Email, id); err != nil {
			return err
		}

		u.Email, u.Name, u.UpdatedAt = in.Email, in.Name, s.clock.Now()

		return repo.UpdateProfile(ctx, u)
	})
	if err != nil {
		return User{}, err
	}

	s.log.InfoContext(ctx, "user updated", "user", u.ID, "by", by.ID)

	return u, nil
}

// SetRole needs PermManageUsers, never changes the acting user's own role
// and never demotes the last admin.
func (s *Service) SetRole(ctx context.Context, by User, id string, role Role) (User, error) {
	if !by.Can(PermManageUsers) {
		return User{}, errForbidden
	}

	if by.ID == id {
		return User{}, errOwnRole
	}

	v := validate.New()
	checkRole(v, role)

	if err := v.Err(msgFixFields); err != nil {
		return User{}, err
	}

	var u User

	err := s.opts.DB.Tx(ctx, func(tx sqlite.DBTX) error {
		repo := s.repo.WithTx(tx)

		var err error
		if u, err = userInTx(ctx, repo, id); err != nil {
			return err
		}

		if u.Role == RoleAdmin && role != RoleAdmin {
			if err := checkNotLastAdmin(ctx, repo); err != nil {
				return err
			}
		}

		u.Role, u.UpdatedAt = role, s.clock.Now()

		return repo.SetRole(ctx, u.ID, role, u.UpdatedAt)
	})
	if err != nil {
		return User{}, err
	}

	s.log.InfoContext(ctx, "role changed", "user", u.ID, "role", role, "by", by.ID)

	return u, nil
}

// DeleteUser removes user id and their sessions: allowed for the user
// themself and for PermManageUsers, never for the last admin.
func (s *Service) DeleteUser(ctx context.Context, by User, id string) error {
	if by.ID != id && !by.Can(PermManageUsers) {
		return errForbidden
	}

	err := s.opts.DB.Tx(ctx, func(tx sqlite.DBTX) error {
		repo := s.repo.WithTx(tx)

		u, err := userInTx(ctx, repo, id)
		if err != nil {
			return err
		}

		if u.Role == RoleAdmin {
			if err := checkNotLastAdmin(ctx, repo); err != nil {
				return err
			}
		}

		return repo.DeleteUser(ctx, id)
	})
	if err != nil {
		return err
	}

	s.log.InfoContext(ctx, "user deleted", "user", id, "by", by.ID)

	return nil
}

// createUser validates in and stores the user; then, if given, runs in the
// same transaction (Register starts the session there).
func (s *Service) createUser(ctx context.Context, in UserCreate, then func(*repository, User, time.Time) error) (User, error) {
	in.Email, in.Name = normalizeEmail(in.Email), strings.TrimSpace(in.Name)

	v := validate.New()
	in.check(v)

	if err := v.Err(msgFixFields); err != nil {
		return User{}, err
	}

	// Hash before the transaction: it is slow and SQLite has one writer.
	hash := s.opts.Passwords.Hash(in.Password)
	now := s.clock.Now()
	u := User{
		ID:        secure.GenerateID(userPrefix),
		Email:     in.Email,
		Name:      in.Name,
		Role:      in.Role,
		CreatedAt: now,
		UpdatedAt: now,
	}

	err := s.opts.DB.Tx(ctx, func(tx sqlite.DBTX) error {
		repo := s.repo.WithTx(tx)

		if err := checkEmailFree(ctx, repo, u.Email, ""); err != nil {
			return err
		}

		if err := repo.CreateUser(ctx, u, hash); err != nil {
			return err
		}

		if then == nil {
			return nil
		}

		return then(repo, u, now)
	})
	if err != nil {
		return User{}, err
	}

	s.log.InfoContext(ctx, "user created", "user", u.ID, "role", u.Role)

	return u, nil
}

func (in UserCreate) check(v *validate.Validator) {
	checkProfile(v, in.Email, in.Name)
	checkPassword(v, FieldPassword, in.Password, in.Email)
	checkRole(v, in.Role)
}

func (in UserUpdate) check(v *validate.Validator) {
	checkProfile(v, in.Email, in.Name)
}

func checkProfile(v *validate.Validator, email, name string) {
	v.String(FieldEmail, email).Required().Email().MaxLen(emailMaxLen)
	v.String(FieldName, name).Required().MaxLen(nameMaxLen)
}

func checkRole(v *validate.Validator, role Role) {
	names := make([]string, 0, len(Roles()))
	for _, r := range Roles() {
		names = append(names, string(r))
	}

	v.String(FieldRole, string(role)).Required().OneOf(names...)
}

func userInTx(ctx context.Context, repo *repository, id string) (User, error) {
	u, _, err := repo.UserByID(ctx, id)
	if errors.Is(err, errNotFound) {
		return User{}, errNoSuchUser
	}

	return u, err
}

// checkEmailFree is race-free inside a transaction: it holds the single
// writer from BEGIN.
func checkEmailFree(ctx context.Context, repo *repository, email, exceptID string) error {
	taken, err := repo.EmailTaken(ctx, email, exceptID)
	if err != nil {
		return err
	}

	if taken {
		return apperr.Invalid(msgFixFields, apperr.Field(FieldEmail, validate.CodeTaken))
	}

	return nil
}

func checkNotLastAdmin(ctx context.Context, repo *repository) error {
	n, err := repo.CountRole(ctx, RoleAdmin)
	if err != nil {
		return err
	}

	if n <= 1 {
		return errLastAdmin
	}

	return nil
}
