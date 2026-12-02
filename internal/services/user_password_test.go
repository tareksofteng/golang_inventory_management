package services

import (
	"errors"
	"testing"

	"inventory-api/internal/models"
	"inventory-api/internal/repositories"
	"inventory-api/pkg/auth"
)

// stubUserRepo serves one user and captures the update ChangeOwnPassword makes.
type stubUserRepo struct {
	repositories.UserRepository
	user    *models.User
	updated *models.User
}

func (s *stubUserRepo) FindByID(uint) (*models.User, error) { return s.user, nil }
func (s *stubUserRepo) Update(u *models.User) error         { s.updated = u; return nil }

func userWithPassword(plain string) *models.User {
	hash, _ := auth.HashPassword(plain)
	u := &models.User{Name: "Jane", Email: "jane@acme.test", Password: hash, Role: "admin"}
	u.ID = 1
	return u
}

// A self-service password change must prove the caller knows the current
// password before it is replaced — otherwise a hijacked session could lock the
// real owner out. A wrong current password changes nothing; a correct one swaps
// in a new, verifiable hash.
func TestChangeOwnPassword(t *testing.T) {
	t.Run("wrong current password is rejected and nothing is written", func(t *testing.T) {
		repo := &stubUserRepo{user: userWithPassword("correct-horse")}
		svc := NewUserService(repo, nil)

		err := svc.ChangeOwnPassword(1, "WRONG", "new-secret")
		if !errors.Is(err, ErrWrongPassword) {
			t.Fatalf("got %v, want ErrWrongPassword", err)
		}
		if repo.updated != nil {
			t.Error("password must not be updated when the current one is wrong")
		}
	})

	t.Run("correct current password stores a new usable hash", func(t *testing.T) {
		repo := &stubUserRepo{user: userWithPassword("correct-horse")}
		svc := NewUserService(repo, nil)

		if err := svc.ChangeOwnPassword(1, "correct-horse", "new-secret"); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if repo.updated == nil {
			t.Fatal("expected the user to be updated")
		}
		if !auth.CheckPassword(repo.updated.Password, "new-secret") {
			t.Error("stored hash does not verify against the new password")
		}
		if auth.CheckPassword(repo.updated.Password, "correct-horse") {
			t.Error("old password should no longer verify")
		}
	})
}
