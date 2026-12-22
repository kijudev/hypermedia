package unit

import (
	"testing"

	"hypermedia/pkg/apperr"
	"hypermedia/pkg/auth"
)

func TestAuthRolePermissions(t *testing.T) {
	cases := []struct {
		role         auth.Role
		edit, manage bool
	}{
		{auth.RoleUser, false, false},
		{auth.RoleEditor, true, false},
		{auth.RoleAdmin, true, true},
	}

	for _, c := range cases {
		if !c.role.Valid() || c.role.Can(auth.PermEditContent) != c.edit || c.role.Can(auth.PermManageUsers) != c.manage {
			t.Errorf("%s: wrong permissions", c.role)
		}
	}

	if auth.Role("root").Valid() || auth.Role("root").Can(auth.PermEditContent) {
		t.Error("an unknown role must be invalid and powerless")
	}

	u := auth.User{ID: "usr_1", Email: "a@b.c", Name: "Ada", Role: auth.RoleEditor}
	if u.Public() != (auth.UserPublic{ID: "usr_1", Name: "Ada", Role: auth.RoleEditor}) {
		t.Errorf("public %+v", u.Public())
	}
}

func TestAuthUserManagement(t *testing.T) {
	ctx := t.Context()
	svc, _ := newAuth(t, newClock(), cheap)

	admin, password, err := svc.CreateAdmin(ctx, "root@example.com", "Root")
	if err != nil || admin.Role != auth.RoleAdmin || password == "" {
		t.Fatalf("create admin: %+v %q %v", admin, password, err)
	}

	if _, err := svc.Login(ctx, "root@example.com", password, testMeta); err != nil {
		t.Errorf("login with the generated password: %v", err)
	}

	signed, err := svc.Register(ctx, auth.UserCreate{Email: testEmail, Name: "Ada", Password: testPassword, Role: auth.RoleAdmin}, testMeta)
	if err != nil {
		t.Fatal(err)
	}

	ada := signed.User
	if ada.Role != auth.RoleUser {
		t.Errorf("sign-up picked role %s", ada.Role)
	}

	// Every role passes the database's CHECK.
	for _, r := range auth.Roles() {
		if _, err := svc.SetRole(ctx, admin, ada.ID, r); err != nil {
			t.Errorf("set role %s: %v", r, err)
		}
	}

	if _, err := svc.SetRole(ctx, admin, ada.ID, auth.RoleUser); err != nil {
		t.Fatal(err)
	}

	ada.Role = auth.RoleUser

	if _, err := svc.CreateUser(ctx, ada, auth.UserCreate{Email: "x@example.com", Name: "X", Password: testPassword, Role: auth.RoleUser}); !apperr.Is(err, apperr.KindForbidden) {
		t.Errorf("a user creating users: %v", err)
	}

	editor, err := svc.CreateUser(ctx, admin, auth.UserCreate{Email: "ed@example.com", Name: "Ed", Password: testPassword, Role: auth.RoleEditor})
	if err != nil || editor.Role != auth.RoleEditor {
		t.Fatalf("create editor: %+v %v", editor, err)
	}

	if _, err := svc.CreateUser(ctx, admin, auth.UserCreate{Email: "bad@example.com", Name: "B", Password: testPassword, Role: "root"}); fieldCode(err, auth.FieldRole) != "one_of" {
		t.Errorf("unknown role: %v", err)
	}

	if _, err := svc.Users(ctx, ada); !apperr.Is(err, apperr.KindForbidden) {
		t.Errorf("a user listing users: %v", err)
	}

	if all, err := svc.Users(ctx, admin); err != nil || len(all) != 3 {
		t.Errorf("users: %d %v", len(all), err)
	}

	// Profile: yourself or a manager; emails stay unique.
	updated, err := svc.UpdateUser(ctx, ada, ada.ID, auth.UserUpdate{Email: " ADA2@example.com", Name: " Ada L "})
	if err != nil || updated.Email != "ada2@example.com" || updated.Name != "Ada L" {
		t.Errorf("update self: %+v %v", updated, err)
	}

	if _, err := svc.UpdateUser(ctx, ada, editor.ID, auth.UserUpdate{Email: "e@example.com", Name: "E"}); !apperr.Is(err, apperr.KindForbidden) {
		t.Errorf("updating someone else: %v", err)
	}

	if _, err := svc.UpdateUser(ctx, admin, editor.ID, auth.UserUpdate{Email: "ada2@example.com", Name: "E"}); fieldCode(err, auth.FieldEmail) != "taken" {
		t.Errorf("taken email: %v", err)
	}

	// Roles: never your own, never the last admin.
	if _, err := svc.SetRole(ctx, admin, admin.ID, auth.RoleUser); !apperr.Is(err, apperr.KindForbidden) {
		t.Errorf("own role: %v", err)
	}

	if err := svc.DeleteUser(ctx, admin, admin.ID); !apperr.Is(err, apperr.KindConflict) {
		t.Errorf("deleting the last admin: %v", err)
	}

	if _, err := svc.SetRole(ctx, admin, editor.ID, auth.RoleAdmin); err != nil {
		t.Fatal(err)
	}

	editor.Role = auth.RoleAdmin

	if _, err := svc.SetRole(ctx, editor, admin.ID, auth.RoleUser); err != nil {
		t.Errorf("demoting one of two admins: %v", err)
	}

	if err := svc.DeleteUser(ctx, editor, editor.ID); !apperr.Is(err, apperr.KindConflict) {
		t.Errorf("the last admin deleting themself: %v", err)
	}

	// Deleting a user ends their sessions.
	if err := svc.DeleteUser(ctx, ada, ada.ID); err != nil {
		t.Fatal(err)
	}

	if _, _, err := svc.Authenticate(ctx, signed.Token); !apperr.Is(err, apperr.KindUnauthorized) {
		t.Errorf("session of a deleted user: %v", err)
	}

	if _, err := svc.User(ctx, ada.ID); !apperr.Is(err, apperr.KindNotFound) {
		t.Errorf("deleted user: %v", err)
	}

	// CreateAdmin promotes an existing user, keeping their password.
	promoted, password, err := svc.CreateAdmin(ctx, "root@example.com", "")
	if err != nil || promoted.Role != auth.RoleAdmin || password != "" {
		t.Errorf("promote: %+v %q %v", promoted, password, err)
	}
}
