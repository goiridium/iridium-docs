package testguide

import (
	"errors"

	"github.com/goiridium/iridium/core/auth/user"
)

// User is the app's account type. A real app loads it from its database; the
// tests only need one in memory.
type User struct {
	ID    uint
	Email string
}

func (u *User) GetID() uint             { return u.ID }
func (u *User) GetIdentifier() string   { return u.Email }
func (u *User) GetPasswordHash() string { return "" }

func (u *User) GetByID(id uint) (user.IUser, error) { return nil, errNoUser }

func (u *User) GetByIdentifier(string) (user.IUser, error) { return nil, errNoUser }

var errNoUser = errors.New("no such user")
