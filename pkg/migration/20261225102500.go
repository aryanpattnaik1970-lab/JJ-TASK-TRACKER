// JJ TaskFlow: add manager / staff role column to users table.
package migration

import (
	"strings"

	"src.techknowlogick.com/xormigrate"
	"xorm.io/xorm"
)

func addUserRoleColumn(tx *xorm.Engine) error {
	if _, err := tx.Exec("ALTER TABLE users ADD COLUMN role VARCHAR(32) NOT NULL DEFAULT 'staff'"); err != nil {
		msg := strings.ToLower(err.Error())
		if !strings.Contains(msg, "duplicate column") && !strings.Contains(msg, "already exists") {
			return err
		}
	}

	// Set aryan as the initial Manager (JnanaDhir stays Staff by default).
	_, err := tx.Exec("UPDATE users SET role = 'manager' WHERE LOWER(username) = 'aryan'")
	return err
}

func init() {
	migrations = append(migrations, &xormigrate.Migration{
		ID:          "20261225102500",
		Description: "Add manager/staff role column to users table",
		Migrate:     addUserRoleColumn,
		Rollback: func(tx *xorm.Engine) error {
			return nil
		},
	})
}
