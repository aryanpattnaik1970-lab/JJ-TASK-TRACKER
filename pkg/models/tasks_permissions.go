// Vikunja is a to-do list application to facilitate your life.
// Copyright 2018-present Vikunja and contributors. All rights reserved.
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

package models

import (
	"code.vikunja.io/api/pkg/user"
	"code.vikunja.io/api/pkg/web"
	"xorm.io/xorm"
)

func isUserTaskAssignee(s *xorm.Session, taskID, userID int64) (bool, error) {
	return s.Where("task_id = ? AND user_id = ?", taskID, userID).Exist(&TaskAssginee{})
}

func isManagerOfAnyTaskAssignee(s *xorm.Session, taskID, managerID int64) (bool, error) {
	return s.Table("task_assignees").
		Join("INNER", "users", "users.id = task_assignees.user_id").
		Where("task_assignees.task_id = ? AND users.manager_id = ?", taskID, managerID).
		Exist()
}

// userCanAccessTask enforces JJ TaskFlow's 3-tier hierarchy & task privacy:
// - Owner/Admin: full access to every task.
// - Manager: tasks they created, are assigned to, or assigned to their employees.
// - Employee (Staff): ONLY tasks they created or are assigned to.
func userCanAccessTask(s *xorm.Session, a web.Auth, task Task) (canAccess bool, maxPermission int, err error) {
	authUser, isUser := a.(*user.User)
	if !isUser {
		l := &Project{ID: task.ProjectID}
		return l.CanRead(s, a)
	}

	dbUser, err := user.GetUserByID(s, authUser.ID)
	if err != nil {
		return false, 0, err
	}

	if dbUser.IsOwnerAdmin() {
		return true, int(PermissionAdmin), nil
	}

	if task.CreatedByID == dbUser.ID {
		return true, int(PermissionAdmin), nil
	}

	assigned, err := isUserTaskAssignee(s, task.ID, dbUser.ID)
	if err != nil {
		return false, 0, err
	}
	if assigned {
		return true, int(PermissionWrite), nil
	}

	if dbUser.IsManager() {
		managesAssignee, err := isManagerOfAnyTaskAssignee(s, task.ID, dbUser.ID)
		if err != nil {
			return false, 0, err
		}
		if managesAssignee {
			return true, int(PermissionWrite), nil
		}
		creator, cErr := user.GetUserByID(s, task.CreatedByID)
		if cErr == nil && creator.ManagerID == dbUser.ID {
			return true, int(PermissionWrite), nil
		}
	}

	return false, 0, nil
}

// CanDelete checks if the user can delete a task
func (t *Task) CanDelete(s *xorm.Session, a web.Auth) (bool, error) {
	ot, err := getTaskByIDForAuth(s, a, t.ID)
	if err != nil {
		return false, err
	}
	if authUser, isUser := a.(*user.User); isUser {
		dbUser, err := user.GetUserByID(s, authUser.ID)
		if err != nil {
			return false, err
		}
		if dbUser.IsOwnerAdmin() {
			return true, nil
		}
		return ot.CreatedByID == dbUser.ID, nil
	}
	l := &Project{ID: ot.ProjectID}
	return l.CanWrite(s, a)
}

// CanUpdate determines if a user has the permission to update a project task
func (t *Task) CanUpdate(s *xorm.Session, a web.Auth) (bool, error) {
	return t.canDoTask(s, a)
}

// CanCreate determines if a user has the permission to create a project task
func (t *Task) CanCreate(s *xorm.Session, a web.Auth) (bool, error) {
	// A user can do a task if he has write acces to its project
	l := &Project{ID: t.ProjectID}
	return l.CanWrite(s, a)
}

// CanRead determines if a user can read a task
func (t *Task) CanRead(s *xorm.Session, a web.Auth) (canRead bool, maxPermission int, err error) {
	expand := t.Expand
	if err = t.resolveIDFromProjectAndIndex(s); err != nil {
		return
	}
	*t, err = getTaskByIDForAuth(s, a, t.ID)
	if err != nil {
		return
	}

	t.Expand = expand

	return userCanAccessTask(s, a, *t)
}

// CanWrite checks if a user has write access to a task
func (t *Task) CanWrite(s *xorm.Session, a web.Auth) (canWrite bool, err error) {
	return t.canDoTask(s, a)
}

func (t *Task) canDoTrashedTask(s *xorm.Session, a web.Auth, can func(*Project, *xorm.Session, web.Auth) (bool, error)) (bool, error) {
	trashed, err := getReadableTrashedTask(s, a, t.ID)
	if err != nil {
		return false, err
	}
	allowed, err := trashedTaskAllows(s, a, trashed, can)
	if err != nil {
		return false, err
	}
	*t = *trashed
	return allowed, nil
}

func trashedTaskAllows(s *xorm.Session, a web.Auth, trashed *Task, can func(*Project, *xorm.Session, web.Auth) (bool, error)) (bool, error) {
	// CanWrite lets instance admins past archived projects
	if err := (&Project{ID: trashed.ProjectID}).CheckIsArchived(s); err != nil {
		return false, err
	}
	return can(&Project{ID: trashed.ProjectID}, s, a)
}

// CanRestore checks whether the auth may restore the trashed task.
func (t *Task) CanRestore(s *xorm.Session, a web.Auth) (bool, error) {
	can, err := t.canDoTrashedTask(s, a, (*Project).CanWrite)
	if IsErrTaskDoesNotExist(err) {
		return false, taskRestoreError(s, a, t.ID, err)
	}
	return can, err
}

// CanDeletePermanently checks whether the auth is admin of the trashed task's project.
// Link shares have no trash, so they can't.
func (t *Task) CanDeletePermanently(s *xorm.Session, a web.Auth) (bool, error) {
	if _, isShare := a.(*LinkSharing); isShare {
		return false, nil
	}
	return t.canDoTrashedTask(s, a, (*Project).IsAdmin)
}

// Helper function to check if a user can do stuff on a project task
func (t *Task) canDoTask(s *xorm.Session, a web.Auth) (bool, error) {
	ot, err := getTaskByIDForAuth(s, a, t.ID)
	if err != nil {
		return false, err
	}

	// Check if we're moving the task into a different project to check if the user has sufficient permissions for that on the new project
	if t.ProjectID != 0 && t.ProjectID != ot.ProjectID {
		newProject := &Project{ID: t.ProjectID}
		can, err := newProject.CanWrite(s, a)
		if err != nil {
			return false, err
		}
		if !can {
			return false, ErrGenericForbidden{}
		}
	}

	can, _, err := userCanAccessTask(s, a, ot)
	return can, err
}
