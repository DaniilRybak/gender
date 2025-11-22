package auth

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRegisterAndAuthenticate(t *testing.T) {
	a := New()
	err := a.Register("alice", "s3cr3t")
	require.NoError(t, err)

	ok, err := a.Authenticate("alice", "s3cr3t")
	require.NoError(t, err)
	require.True(t, ok)

	// wrong password
	ok, _ = a.Authenticate("alice", "badpass")
	require.False(t, ok)

	// unknown user
	ok, _ = a.Authenticate("bob", "whatever")
	require.False(t, ok)
}

func TestRegisterErrors(t *testing.T) {
	a := New()
	require.Error(t, a.Register("", "p"))
	require.Error(t, a.Register("u", ""))

	require.NoError(t, a.Register("user1", "pass1"))
	require.Error(t, a.Register("user1", "pass2")) // duplicate
}

func TestHashPassword_Empty(t *testing.T) {
	_, err := HashPassword("")
	require.Error(t, err)
}

func TestAuthenticate_EmptyPassword(t *testing.T) {
	a := New()
	require.NoError(t, a.Register("joe", "mypassword"))

	ok, _ := a.Authenticate("joe", "")
	require.False(t, ok)
}

func TestHashPassword_BcryptError(t *testing.T) {
	old := bcryptGenerate
	defer func() { bcryptGenerate = old }()

	bcryptGenerate = func(pw []byte, cost int) ([]byte, error) {
		return nil, errors.New("gen fail")
	}

	_, err := HashPassword("abc")
	require.Error(t, err)
}

func TestRegister_BcryptErrorPropagates(t *testing.T) {
	old := bcryptGenerate
	defer func() { bcryptGenerate = old }()

	bcryptGenerate = func(pw []byte, cost int) ([]byte, error) {
		return nil, errors.New("gen fail")
	}

	a := New()
	err := a.Register("u", "pass")
	require.Error(t, err)
}
