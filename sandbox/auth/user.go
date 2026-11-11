package auth

import (
	"errors"
	"strings"

	"github.com/goiridium/iridium/core/auth/user"
	ircontext "github.com/goiridium/iridium/core/context"
)

// Examples for v1/docs/authentication/. The live examples sign in with
// accounts kept in memory, in the reader's browser.

// #region user
// User is the account your users sign in with. Any type that implements
// user.IUser works.
type User struct {
	ID           uint
	Name         string
	Email        string
	Role         string
	PasswordHash string
}

func (u *User) GetID() uint             { return u.ID }
func (u *User) GetIdentifier() string   { return u.Email }
func (u *User) GetPasswordHash() string { return u.PasswordHash }

// GetByID loads the signed in user, on every request.
func (u *User) GetByID(id uint) (user.IUser, error) {
	for _, account := range accounts {
		if account.ID == id {
			return account, nil
		}
	}
	return nil, errNoAccount
}

// GetByIdentifier finds the account a sign-in names (here, by email).
func (u *User) GetByIdentifier(identifier string) (user.IUser, error) {
	for _, account := range accounts {
		if strings.EqualFold(account.Email, identifier) {
			return account, nil
		}
	}
	return nil, errNoAccount
}

// #endregion user

var errNoAccount = errors.New("no such account")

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

func init() {
	// #region register
	user.RegisterType[*User]()
	// #endregion register
}

// newAccount is shown in the docs only.
func newAccount(name, email, password string) (*User, error) {
	// #region hash
	hash, err := ircontext.HashPassword(password) // bcrypt, cost 12
	if err != nil {
		return nil, err
	}
	account := &User{Name: name, Email: email, Role: "viewer", PasswordHash: hash}
	// #endregion hash
	return account, nil
}
