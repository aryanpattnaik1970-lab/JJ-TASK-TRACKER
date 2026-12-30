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

package apiv2

import (
	"context"
	"net/http"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/user"

	"github.com/danielgtaylor/huma/v2"
)

type userListBody struct {
	Body Paginated[*user.User]
}

// RegisterUserSearchRoutes wires the two user-search endpoints onto the Huma API:
// a global search and a per-project search used for share autocomplete.
func RegisterUserSearchRoutes(api huma.API) {
	Register(api, huma.Operation{
		OperationID: "users-search",
		Summary:     "Search users",
		Description: "Searches users by username, name or full email. Matching by name or email requires the target user to have made themselves discoverable, unless both users share an external (OIDC/LDAP) team. Email addresses are never returned.",
		Method:      http.MethodGet,
		Path:        "/users",
		Tags:        []string{"user"},
	}, usersSearch)

	Register(api, huma.Operation{
		OperationID: "projects-users-search",
		Summary:     "Search users with access to a project",
		Description: "Returns the users who can access the project — through ownership, a direct share or a team — optionally filtered by a search string. Intended for share autocomplete. Requires read access to the project.",
		Method:      http.MethodGet,
		Path:        "/projects/{project}/users/search",
		Tags:        []string{"sharing"},
	}, projectUsersSearch)

	Register(api, huma.Operation{
		OperationID: "staff-list",
		Summary:     "List all staff accounts and their roles",
		Description: "Returns all non-bot human accounts with their JJ TaskFlow role (manager or staff). Email addresses are never returned.",
		Method:      http.MethodGet,
		Path:        "/staff",
		Tags:        []string{"user"},
	}, staffList)

	Register(api, huma.Operation{
		OperationID: "staff-role-update",
		Summary:     "Update a staff member's role",
		Description: "Promotes or demotes a user between 'manager' and 'staff'. Managers only. Cannot demote the last remaining manager.",
		Method:      http.MethodPatch,
		Path:        "/staff/{user}/role",
		Tags:        []string{"user"},
	}, staffRoleUpdate)
}

func init() { AddRouteRegistrar(RegisterUserSearchRoutes) }

type staffMember struct {
	ID          int64  `json:"id"`
	Username    string `json:"username"`
	Name        string `json:"name"`
	Role        string `json:"role"`
	ManagerID   int64  `json:"manager_id,omitempty"`
	ManagerName string `json:"manager_name,omitempty"`
}

type staffListBody struct {
	Body struct {
		Items []*staffMember `json:"items"`
	}
}

type staffRoleBody struct {
	Body *staffMember
}

func staffList(ctx context.Context, _ *struct{}) (*staffListBody, error) {
	if _, err := authFromCtx(ctx); err != nil {
		return nil, err
	}

	s := db.NewSession()
	defer s.Close()

	var users []*user.User
	err := s.
		Where("bot_owner_id IS NULL OR bot_owner_id = 0").
		OrderBy("id").
		Find(&users)
	if err != nil {
		_ = s.Rollback()
		return nil, translateDomainError(err)
	}

	namesByID := make(map[int64]string, len(users))
	for _, u := range users {
		if u.Name != "" {
			namesByID[u.ID] = u.Name
		} else {
			namesByID[u.ID] = u.Username
		}
	}

	items := make([]*staffMember, 0, len(users))
	for _, u := range users {
		role := u.Role
		if role == "" {
			role = user.RoleStaff
		}
		items = append(items, &staffMember{
			ID:          u.ID,
			Username:    u.Username,
			Name:        u.Name,
			Role:        role,
			ManagerID:   u.ManagerID,
			ManagerName: namesByID[u.ManagerID],
		})
	}
	if err := s.Commit(); err != nil {
		return nil, translateDomainError(err)
	}

	out := &staffListBody{}
	out.Body.Items = items
	return out, nil
}

func staffRoleUpdate(ctx context.Context, in *struct {
	UserID int64 `path:"user"`
	Body   struct {
		Role string `json:"role" doc:"New role: 'admin', 'manager', or 'staff'."`
	}
}) (*staffRoleBody, error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}

	newRole := in.Body.Role
	if newRole != user.RoleOwnerAdmin && newRole != user.RoleManager && newRole != user.RoleStaff {
		return nil, huma.Error400BadRequest("role must be 'admin', 'manager', or 'staff'")
	}

	s := db.NewSession()
	defer s.Close()

	authUser, err := user.GetFromAuth(a)
	if err != nil {
		_ = s.Rollback()
		return nil, translateDomainError(err)
	}
	doer, err := user.GetUserByID(s, authUser.ID)
	if err != nil {
		_ = s.Rollback()
		return nil, translateDomainError(err)
	}
	if !doer.IsOwnerAdmin() {
		_ = s.Rollback()
		return nil, huma.Error403Forbidden("only owner/admin can change user roles")
	}

	target, err := user.GetUserByID(s, in.UserID)
	if err != nil {
		_ = s.Rollback()
		return nil, translateDomainError(err)
	}

	// Prevent demoting the last remaining owner/admin.
	if target.IsOwnerAdmin() && newRole != user.RoleOwnerAdmin {
		adminCount, err := s.Where("role = ?", user.RoleOwnerAdmin).Count(&user.User{})
		if err != nil {
			_ = s.Rollback()
			return nil, translateDomainError(err)
		}
		if adminCount <= 1 {
			_ = s.Rollback()
			return nil, huma.Error400BadRequest("cannot demote the last remaining owner/admin")
		}
	}

	mgrID := target.ManagerID
	if newRole != user.RoleStaff {
		mgrID = 0
	}
	if _, err := s.ID(target.ID).Cols("role", "manager_id").Update(&user.User{Role: newRole, ManagerID: mgrID}); err != nil {
		_ = s.Rollback()
		return nil, translateDomainError(err)
	}
	if err := s.Commit(); err != nil {
		return nil, translateDomainError(err)
	}

	return &staffRoleBody{
		Body: &staffMember{
			ID:        target.ID,
			Username:  target.Username,
			Name:      target.Name,
			Role:      newRole,
			ManagerID: mgrID,
		},
	}, nil
}

func usersSearch(ctx context.Context, in *struct {
	Q string `query:"q" doc:"Search query matched against username, name or full email."`
}) (*userListBody, error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}

	s := db.NewSession()
	defer s.Close()

	currentUser, err := user.GetFromAuth(a)
	if err != nil {
		_ = s.Rollback()
		return nil, translateDomainError(err)
	}

	users, err := user.SearchUsers(s, in.Q, currentUser)
	if err != nil {
		_ = s.Rollback()
		return nil, translateDomainError(err)
	}
	if err := s.Commit(); err != nil {
		return nil, translateDomainError(err)
	}

	return &userListBody{Body: NewPaginated(users, int64(len(users)), 1, len(users))}, nil
}

func projectUsersSearch(ctx context.Context, in *struct {
	ProjectID int64  `path:"project"`
	Q         string `query:"q" doc:"Search query matched against username and name."`
}) (*userListBody, error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}

	s := db.NewSession()
	defer s.Close()

	currentUser, err := user.GetFromAuth(a)
	if err != nil {
		_ = s.Rollback()
		return nil, translateDomainError(err)
	}

	project := &models.Project{ID: in.ProjectID}
	users, canRead, err := models.SearchUsersForProject(s, project, a, currentUser, in.Q)
	if err != nil {
		_ = s.Rollback()
		return nil, translateDomainError(err)
	}
	if !canRead {
		_ = s.Rollback()
		return nil, huma.Error403Forbidden("forbidden")
	}
	if err := s.Commit(); err != nil {
		return nil, translateDomainError(err)
	}

	return &userListBody{Body: NewPaginated(users, int64(len(users)), 1, len(users))}, nil
}
