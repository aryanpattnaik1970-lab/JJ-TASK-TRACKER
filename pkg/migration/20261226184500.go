// JJ TaskFlow v2: add manager_id to users and workflow status/approval fields to tasks.
package migration

import (
	"strings"

	"src.techknowlogick.com/xormigrate"
	"xorm.io/xorm"
	"xorm.io/xorm/schemas"
)

func execIgnoreDuplicateColumn(tx *xorm.Engine, query string) error {
	if _, err := tx.Exec(query); err != nil {
		msg := strings.ToLower(err.Error())
		if !strings.Contains(msg, "duplicate column") && !strings.Contains(msg, "already exists") {
			return err
		}
	}
	return nil
}

func addWorkflowAndHierarchyColumns(tx *xorm.Engine) error {
	stmts := []string{
		"ALTER TABLE users ADD COLUMN manager_id BIGINT NULL",
		"ALTER TABLE tasks ADD COLUMN workflow_status VARCHAR(32) NOT NULL DEFAULT 'pending'",
		"ALTER TABLE tasks ADD COLUMN pending_status VARCHAR(32) NULL",
		"ALTER TABLE tasks ADD COLUMN approval_note TEXT NULL",
	}
	for _, stmt := range stmts {
		if err := execIgnoreDuplicateColumn(tx, stmt); err != nil {
			return err
		}
	}

	// Keep existing done tasks marked completed in workflow_status (Postgres uses boolean, SQLite uses 1).
	doneExpr := "1"
	if tx.Dialect().URI().DBType == schemas.POSTGRES {
		doneExpr = "true"
	}
	if _, err := tx.Exec("UPDATE tasks SET workflow_status = 'completed' WHERE done = " + doneExpr + " AND workflow_status = 'pending'"); err != nil {
		return err
	}

	// Set initial confirmed hierarchy:
	// aryan = Owner/Admin, JnanaDhir = Manager, ranjan & amit = Employees under JnanaDhir.
	if _, err := tx.Exec("UPDATE users SET role = 'admin', manager_id = NULL WHERE LOWER(username) = 'aryan'"); err != nil {
		return err
	}
	if _, err := tx.Exec("UPDATE users SET role = 'manager', manager_id = NULL WHERE LOWER(username) = 'jnanadhir'"); err != nil {
		return err
	}
	if _, err := tx.Exec("UPDATE users SET role = 'staff' WHERE role = '' OR role IS NULL"); err != nil {
		return err
	}
	if _, err := tx.Exec("UPDATE users SET manager_id = (SELECT id FROM users WHERE LOWER(username) = 'jnanadhir' LIMIT 1) WHERE role = 'staff' AND manager_id IS NULL"); err != nil {
		return err
	}
	return nil
}

func init() {
	migrations = append(migrations, &xormigrate.Migration{
		ID:          "20261226184500",
		Description: "Add workflow status, approval columns, and manager hierarchy",
		Migrate:     addWorkflowAndHierarchyColumns,
		Rollback: func(tx *xorm.Engine) error {
			return nil
		},
	})
}
