package actions

import (
	"context"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"rackhand/live"
	"rackhand/models"
)

// CreateUser adds someone who can sign in. Everyone who signs in can do everything: a Rackhand
// belongs to one lab and the people who run it.
func CreateUser(ctx context.Context, name, email, password string) (models.User, error) {
	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return models.User{}, err
	}

	user := models.User{Name: strings.TrimSpace(name), Email: strings.ToLower(strings.TrimSpace(email)), Password: hashed}
	if err := model.Create(ctx, &user); err != nil {
		return user, err
	}
	Audit(ctx, "login.created", user.Email, nil)
	live.Changed(ctx, "")

	return user, nil
}

// RemoveUser stops someone signing in. Nobody can remove themselves, so the lab always keeps one
// login.
func RemoveUser(ctx context.Context, current *models.User, user models.User) error {
	if user.ID == current.ID {
		return &Problem{"user", "You can't remove your own login."}
	}
	if err := model.Delete(ctx, &user); err != nil {
		return err
	}
	Audit(ctx, "login.deleted", user.Email, nil)
	live.Changed(ctx, "")

	return nil
}

// Setup is what the first-run screen collects: the lab's first login and its first site.
type Setup struct {
	Name     string
	Email    string
	Password string
	Site     string
}

// SetUp creates the first login and the first site.
func SetUp(ctx context.Context, s Setup) (models.User, error) {
	var user models.User
	err := db.Transaction(ctx, func(ctx context.Context) error {
		var err error
		if user, err = CreateUser(ctx, s.Name, s.Email, s.Password); err != nil {
			return err
		}
		ctx = auth.WithUser(ctx, &user)
		site := strings.TrimSpace(s.Site)
		if site == "" {
			site = "Home"
		}
		_, err = CreateSite(ctx, SiteDetails{Name: site})

		return err
	})

	return user, err
}
