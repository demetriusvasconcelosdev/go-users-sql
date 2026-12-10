package application

import (
	"crypto/rand"
	"fmt"
	"go-users-sql/internal/domain"
)

type Repository interface {
	All() []domain.User
	Get(string) (domain.User, bool)
	Put(domain.User) error
	Delete(string) error
}

type Service struct{ Repository }

func (s Service) Save(v, old domain.User, found bool) (domain.User, error) {
	v.ID = old.ID
	if !found {
		b := make([]byte, 16)
		rand.Read(b)
		b[6] = b[6]&15 | 64
		b[8] = b[8]&63 | 128
		v.ID = fmt.Sprintf("%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:])
	}

	return v, s.Put(v)
}
