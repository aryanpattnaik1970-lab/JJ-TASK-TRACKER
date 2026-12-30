// JJ TaskFlow v2: create leave_requests table for employee leave tracking and approvals.
package migration

import (
	"src.techknowlogick.com/xormigrate"
	"xorm.io/xorm"
	"xorm.io/xorm/schemas"
)

func createLeaveRequestsTable(tx *xorm.Engine) error {
	idCol := "id INTEGER PRIMARY KEY AUTOINCREMENT"
	if tx.Dialect().URI().DBType == schemas.POSTGRES {
		idCol = "id BIGSERIAL PRIMARY KEY"
	}
	query := `
CREATE TABLE IF NOT EXISTS leave_requests (
	` + idCol + `,
	user_id BIGINT NOT NULL,
	leave_type VARCHAR(32) NOT NULL DEFAULT 'casual',
	from_date VARCHAR(10) NOT NULL,
	to_date VARCHAR(10) NOT NULL,
	reason TEXT NOT NULL,
	status VARCHAR(24) NOT NULL DEFAULT 'pending',
	reviewed_by_id BIGINT NULL,
	review_note TEXT NULL,
	reviewed_at BIGINT NULL,
	created_at BIGINT NOT NULL,
	updated_at BIGINT NOT NULL
);`
	if _, err := tx.Exec(query); err != nil {
		return err
	}
	if _, err := tx.Exec("CREATE INDEX IF NOT EXISTS idx_leave_requests_user_id ON leave_requests(user_id);"); err != nil {
		return err
	}
	if _, err := tx.Exec("CREATE INDEX IF NOT EXISTS idx_leave_requests_status ON leave_requests(status);"); err != nil {
		return err
	}
	return nil
}

func init() {
	migrations = append(migrations, &xormigrate.Migration{
		ID:          "20261228142000",
		Description: "Create leave_requests table",
		Migrate:     createLeaveRequestsTable,
		Rollback: func(tx *xorm.Engine) error {
			return nil
		},
	})
}
