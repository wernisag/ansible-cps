package cpscli

import (
	"fmt"
	"net/url"

	"github.com/wernisag/ansible-cps/internal/config"
)

// PGDSN собирает DSN PostgreSQL из config: db.dsn + разрешённый пароль-секрет.
// Пароль не логируется и не коммитится.
func PGDSN(cfg *config.Config) (string, error) {
	pw, err := ResolveSecret(cfg.DB.Password)
	if err != nil {
		return "", fmt.Errorf("db password: %w", err)
	}
	u, err := url.Parse(cfg.DB.DSN)
	if err != nil {
		return "", fmt.Errorf("db.dsn: %w", err)
	}
	user := u.User.Username()
	if user == "" {
		return "", fmt.Errorf("db.dsn must include a username")
	}
	u.User = url.UserPassword(user, pw)
	return u.String(), nil
}
