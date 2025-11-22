package auth

import (
	"errors"

	"golang.org/x/crypto/bcrypt"
)

// bcryptGenerate is a variable so tests can replace it to simulate errors.
var bcryptGenerate = bcrypt.GenerateFromPassword

// Authenticator предоставляет простую in-memory реализацию авторизации.
type Authenticator struct {
	// users maps username -> passwordHash
	users map[string]string
}

// New returns новый инстанс Authenticator.
func New() *Authenticator {
	return &Authenticator{users: make(map[string]string)}
}

// HashPassword возвращает bcrypt-хэш пароля в виде строки.
func HashPassword(password string) (string, error) {
	if password == "" {
		return "", errors.New("empty password")
	}
	b, err := bcryptGenerate([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// Register регистрирует пользователя с указанным паролем (хэшируется).
// Возвращает ошибку если пользователь уже существует или пароль пуст.
func (a *Authenticator) Register(username, password string) error {
	if username == "" {
		return errors.New("empty username")
	}
	if password == "" {
		return errors.New("empty password")
	}
	if _, ok := a.users[username]; ok {
		return errors.New("user already exists")
	}
	h, err := HashPassword(password)
	if err != nil {
		return err
	}
	a.users[username] = h
	return nil
}

// Authenticate проверяет соответствие имени пользователя и пароля.
// Возвращает true, если успешна аутентификация.
func (a *Authenticator) Authenticate(username, password string) (bool, error) {
	h, ok := a.users[username]
	if !ok {
		return false, nil
	}
	if password == "" {
		return false, nil
	}
	err := bcrypt.CompareHashAndPassword([]byte(h), []byte(password))
	if err != nil {
		return false, nil
	}
	return true, nil
}
