package service

import (
	"errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"testing"
)

type stubRepo struct {
	users map[string]User
	err   error
	calls []string
}

func (r *stubRepo) ByEmail(email string) (User, error) {
	r.calls = append(r.calls, email)
	if r.err != nil {
		return User{}, r.err
	}
	u, ok := r.users[email]
	if !ok {
		return User{}, ErrNotFound
	}
	return u, nil
}
func TestService_FindIDByEmail(t *testing.T) {
	backend := errors.New("backend failed")
	for _, c := range []struct {
		name, email string
		id          int64
		err         error
	}{{"found", "a@example.com", 7, nil}, {"missing", "no@example.com", 0, ErrNotFound}, {"backend", "a@example.com", 0, backend}} {
		t.Run(c.name, func(t *testing.T) {
			r := &stubRepo{users: map[string]User{"a@example.com": {ID: 7, Email: "a@example.com"}}}
			if c.name == "backend" {
				r.err = backend
			}
			s := New(r)
			id, err := s.FindIDByEmail(c.email)
			if c.err == nil {
				require.NoError(t, err)
			} else {
				require.Error(t, err)
				assert.ErrorIs(t, err, c.err)
			}
			assert.Equal(t, c.id, id)
			assert.Equal(t, []string{c.email}, r.calls)
		})
	}
}
