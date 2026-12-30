// JJ TaskFlow: ensure a fresh deployment always has at least one Owner / Admin account.
package migration

import (
	"src.techknowlogick.com/xormigrate"
	"xorm.io/xorm"
)

func ensureFirstUserIsAdmin(tx *xorm.Engine) error {
	// Only act when zero admin accounts exist yet (safe no-op on existing local DB).
	if _, err := tx.Exec(`
UPDATE users
SET role = 'admin', manager_id = NULL
WHERE id = (
	SELECT id FROM (
		SELECT id FROM users WHERE bot_owner_id IS NULL OR bot_owner_id = 0 ORDER BY id ASC LIMIT 1
	) first_user
)
AND NOT EXISTS (
	SELECT 1 FROM (
		SELECT id FROM users WHERE LOWER(role) = 'admin' AND (bot_owner_id IS NULL OR bot_owner_id = 0)
	) existing_admins
)`); err != nil {
		return err
	}
	return nil
}

func init() {
	migrations = append(migrations, &xormigrate.Migration{
		ID:          "20261231002500",
		Description: "Promote earliest user to Owner/Admin if no admin exists",
		Migrate:     ensureFirstUserIsAdmin,
		Rollback: func(tx *xorm.Engine) error {
			return nil
		},
	})
}
