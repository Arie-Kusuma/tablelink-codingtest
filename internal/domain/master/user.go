package master

import (
	"fmt"
	"strings"

	"math/rand"

	"golang.org/x/crypto/bcrypt"
	"gopkg.in/guregu/null.v4"
)

type User struct {
	ID         string    `db:"id"`
	RoleID     string    `db:"role_id"`
	RoleName   string    `db:"role_name"`
	Name       string    `db:"name"`
	Email      string    `db:"email"`
	Password   string    `db:"password"`
	LastAccess null.Time `db:"last_access,omitempty"`
}

func (u *User) GeneratePassword(password, secret string) error {
	saltChar := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ!@#$%^&*()_+"

	b := make([]byte, 32)
	for i := range b {
		b[i] = saltChar[rand.Intn(len(saltChar))]
	}

	saltSecret := string(b) + secret

	saltSecretHash, err := bcrypt.GenerateFromPassword([]byte(saltSecret), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(string(saltSecretHash)+password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	u.Password = fmt.Sprintf("%s|%s", passwordHash, saltSecretHash)

	return nil
}

func (u *User) ValidatePassword(password string) bool {
	if len(strings.TrimSpace(password)) > 12 {
		return false
	}

	splitted := strings.Split(strings.TrimSpace(u.Password), "|")
	if len(splitted) != 2 {
		return false
	}

	passDB := splitted[0]
	salt := splitted[1]

	err := bcrypt.CompareHashAndPassword([]byte(passDB), []byte(salt+password))
	return err == nil
}
