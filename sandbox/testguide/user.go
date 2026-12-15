package testguide

import (
	"context"

	"github.com/goiridium/iridium/core/auth/user"
)

// User is the app's account type. A real app loads it from its database; the
// tests only need one in memory.
type User struct {
	ID    uint
	Email string
}

func (u *User) GetID() string { return user.FormatID(u.ID) }

// Users finds the app's users for its sign-in (a user.Provider). A real app
// queries its database here; the tests sign in through a guard of their own,
// so this one finds nobody.
type Users struct{}

func (Users) FindByID(ctx context.Context, id string) (user.IUser, error) { return nil, nil }

func (Users) FindByIdentifier(ctx context.Context, identifier string) (user.IUser, error) {
	return nil, nil
}
