// JJ TaskFlow v2: latest visible task comments for live popup and Overview dashboard card.
package apiv2

import (
	"context"
	"html"
	"net/http"
	"strings"
	"time"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/user"

	"github.com/danielgtaylor/huma/v2"
)

type latestCommentRow struct {
	ID       int64     `xorm:"'id' pk autoincr"`
	Comment  string    `xorm:"'comment'"`
	AuthorID int64     `xorm:"'author_id'"`
	TaskID   int64     `xorm:"'task_id'"`
	Created  time.Time `xorm:"'created'"`
}

func (latestCommentRow) TableName() string {
	return "task_comments"
}

type latestCommentDTO struct {
	ID          int64  `json:"id"`
	TaskID      int64  `json:"task_id"`
	TaskTitle   string `json:"task_title"`
	ProjectName string `json:"project_name"`
	AuthorID    int64  `json:"author_id"`
	AuthorName  string `json:"author_name"`
	Comment     string `json:"comment"`
	Created     string `json:"created"`
}

type latestCommentsBody struct {
	Body struct {
		Comments []latestCommentDTO `json:"comments"`
	}
}

func RegisterLatestCommentsRoutes(api huma.API) {
	Register(api, huma.Operation{
		OperationID: "jj-latest-comments",
		Summary:     "Get latest comments on visible tasks",
		Method:      http.MethodGet,
		Path:        "/comments/latest",
		Tags:        []string{"tasks"},
	}, getLatestComments)
}

func init() { AddRouteRegistrar(RegisterLatestCommentsRoutes) }

func cleanCommentText(raw string) string {
	plain := strings.TrimSpace(html.UnescapeString(htmlTagRe.ReplaceAllString(raw, " ")))
	plain = strings.Join(strings.Fields(plain), " ")
	if len(plain) > 220 {
		plain = plain[:217] + "..."
	}
	return plain
}

func getLatestComments(ctx context.Context, _ *struct{}) (*latestCommentsBody, error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	s := db.NewSession()
	defer s.Close()

	authUser, err := user.GetFromAuth(a)
	if err != nil {
		_ = s.Rollback()
		return nil, translateDomainError(err)
	}
	dbUser, err := user.GetUserByID(s, authUser.ID)
	if err != nil {
		_ = s.Rollback()
		return nil, translateDomainError(err)
	}

	users, err := loadUsersMap(s)
	if err != nil {
		_ = s.Rollback()
		return nil, translateDomainError(err)
	}
	assigneesMap, err := loadTaskAssigneesMap(s, users)
	if err != nil {
		_ = s.Rollback()
		return nil, translateDomainError(err)
	}

	var allTasks []*models.Task
	if err := s.Where("deleted_at IS NULL").OrderBy("id").Find(&allTasks); err != nil {
		_ = s.Rollback()
		return nil, translateDomainError(err)
	}

	// Strictly show comments ONLY on tasks where this user is:
	// 1. Assigned to the task (in task_assignees), OR
	// 2. The task creator (created_by_id == dbUser.ID).
	// Applies equally to Employees, Managers, and Owner / Admin.
	tasks := make([]*models.Task, 0)
	for _, t := range allTasks {
		if t.CreatedByID == dbUser.ID {
			tasks = append(tasks, t)
			continue
		}
		for _, as := range assigneesMap[t.ID] {
			if as.ID == dbUser.ID {
				tasks = append(tasks, t)
				break
			}
		}
	}

	out := &latestCommentsBody{}
	out.Body.Comments = []latestCommentDTO{}

	if len(tasks) == 0 {
		_ = s.Commit()
		return out, nil
	}

	projectsMap, err := loadProjectsMap(s)
	if err != nil {
		_ = s.Rollback()
		return nil, translateDomainError(err)
	}

	taskMap := make(map[int64]*models.Task, len(tasks))
	taskIDs := make([]int64, 0, len(tasks))
	for _, t := range tasks {
		taskMap[t.ID] = t
		taskIDs = append(taskIDs, t.ID)
	}

	var rows []latestCommentRow
	if err := s.In("task_id", taskIDs).OrderBy("id DESC").Limit(5).Find(&rows); err != nil {
		_ = s.Rollback()
		return nil, translateDomainError(err)
	}
	_ = s.Commit()

	for _, r := range rows {
		t := taskMap[r.TaskID]
		if t == nil {
			continue
		}
		authorName := "Unknown"
		if u, ok := users[r.AuthorID]; ok {
			if strings.TrimSpace(u.Name) != "" {
				authorName = u.Name
			} else {
				authorName = u.Username
			}
		}
		projName := projectsMap[t.ProjectID]
		if projName == "" {
			projName = "Inbox"
		}
		createdStr := ""
		if !r.Created.IsZero() {
			createdStr = r.Created.UTC().Format(time.RFC3339)
		}
		out.Body.Comments = append(out.Body.Comments, latestCommentDTO{
			ID:          r.ID,
			TaskID:      r.TaskID,
			TaskTitle:   t.Title,
			ProjectName: projName,
			AuthorID:    r.AuthorID,
			AuthorName:  authorName,
			Comment:     cleanCommentText(r.Comment),
			Created:     createdStr,
		})
	}
	return out, nil
}
