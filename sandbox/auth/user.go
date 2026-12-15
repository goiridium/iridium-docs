package auth

import (
	"context"
	"strings"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/auth/sessionguard"
	"github.com/goiridium/iridium/core/auth/user"
	"github.com/goiridium/iridium/core/context/ctxbase"
)

// Examples for v1/docs/authentication/. The live examples sign in with
// accounts kept in memory, in the reader's browser.

// #region user
// User is the account your users sign in with. Any type that implements
// user.IUser works; GetPasswordHash (user.WithPassword) lets it sign in
// with a password.
type User struct {
	ID           uint
	Name         string
	Email        string
	Role         string
	PasswordHash string
}

func (u *User) GetID() string           { return user.FormatID(u.ID) } // "" until saved
func (u *User) GetPasswordHash() string { return u.PasswordHash }

// #endregion user

// #region provider
// Users finds the accounts for Iridium's sign-in: it's the user.Provider
// the guard is given.
type Users struct{}

// FindByID loads the signed in user, on every request, by the ID the
// session keeps.
func (Users) FindByID(ctx context.Context, id string) (user.IUser, error) {
	for _, account := range accounts {
		if account.GetID() == id {
			return account, nil
		}
	}
	return nil, nil // no such user: not an error
}

// FindByIdentifier finds the account a sign-in names (here, by email).
func (Users) FindByIdentifier(ctx context.Context, identifier string) (user.IUser, error) {
	for _, account := range accounts {
		if strings.EqualFold(account.Email, identifier) {
			return account, nil
		}
	}
	return nil, nil
}

// #endregion provider

// #region accounts
// The docs' two accounts, both with the password "password". The hashes are
// bcrypt at cost 4 so signing in is quick in your browser; HashPassword
// (cost 12) is what real accounts should store.
var accounts = []*User{
	{ID: 1, Name: "Ada Lovelace", Email: "demo@example.com", Role: "admin",
		PasswordHash: "$2a$04$g2BvkePb8dyGnQbEIpLqh.uadF7cTuy./vd9hwvuIhqAHFCllIvpu"},
	{ID: 2, Name: "Grace Hopper", Email: "viewer@example.com", Role: "viewer",
		PasswordHash: "$2a$04$g2BvkePb8dyGnQbEIpLqh.uadF7cTuy./vd9hwvuIhqAHFCllIvpu"},
}

// #endregion accounts

// Configure sets up sign-in on the sandbox's config; main calls it.
func Configure(cfg *config.IridiumConfig) {
	// #region register
	cfg.Guard = sessionguard.New(Users{})
	// #endregion register
}

// newAccount is shown in the docs only.
func newAccount(name, email, password string) (*User, error) {
	// #region hash
	hash, err := ctxbase.HashPassword(password) // bcrypt, cost 12
	if err != nil {
		return nil, err
	}
	account := &User{Name: name, Email: email, Role: "viewer", PasswordHash: hash}
	// #endregion hash
	return account, nil
}
