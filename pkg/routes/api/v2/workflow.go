// JJ TaskFlow v2: dashboard, workflow status, approval, due date extension, and team overview APIs.
package apiv2

import (
	"context"
	"html"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"time"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/user"

	"github.com/danielgtaylor/huma/v2"
	"xorm.io/xorm"
)

type workflowAssignee struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	Name     string `json:"name"`
	Role     string `json:"role"`
}

type workflowTaskSummary struct {
	ID             int64              `json:"id"`
	ProjectID      int64              `json:"project_id"`
	ProjectName    string             `json:"project_name"`
	Title          string             `json:"title"`
	WorkflowStatus string             `json:"workflow_status"`
	PendingStatus  string             `json:"pending_status,omitempty"`
	ApprovalNote    string             `json:"approval_note,omitempty"`
	Remark          string             `json:"remark,omitempty"`
	LatestComment   string             `json:"latest_comment,omitempty"`
	LatestCommentBy string             `json:"latest_comment_by,omitempty"`
	Done            bool               `json:"done"`
	Priority       int64              `json:"priority"`
	DueDate        string             `json:"due_date,omitempty"`
	IsOverdue      bool               `json:"is_overdue"`
	CreatedByID    int64              `json:"created_by_id"`
	CreatedByName  string             `json:"created_by_name"`
	Assignees      []workflowAssignee `json:"assignees"`
}

type dashboardBody struct {
	Body struct {
		Role             string                `json:"role"`
		PendingCount     int                   `json:"pending_count"`
		InProgressCount  int                   `json:"in_progress_count"`
		OnHoldCount      int                   `json:"on_hold_count"`
		PendingApproval  int                   `json:"pending_approval_count"`
		CompletedCount   int                   `json:"completed_count"`
		OverdueCount     int                   `json:"overdue_count"`
		DueFirstTasks    []workflowTaskSummary `json:"due_first_tasks"`
		ApprovalsWaiting []workflowTaskSummary `json:"approvals_waiting"`
		Tasks            []workflowTaskSummary `json:"tasks"`
	}
}

type teamEmployeeGroup struct {
	Employee workflowAssignee      `json:"employee"`
	Tasks    []workflowTaskSummary `json:"tasks"`
}

type teamManagerGroup struct {
	Manager   workflowAssignee    `json:"manager"`
	Employees []teamEmployeeGroup `json:"employees"`
	OwnTasks  []workflowTaskSummary `json:"own_tasks"`
}

type teamOverviewBody struct {
	Body struct {
		Role              string                `json:"role"`
		Employees         []teamEmployeeGroup   `json:"employees,omitempty"`
		Managers          []teamManagerGroup    `json:"managers,omitempty"`
		UnassignedManager []teamEmployeeGroup   `json:"unassigned_employees,omitempty"`
		AdminDirectTasks  []workflowTaskSummary `json:"admin_direct_tasks,omitempty"`
	}
}

type workflowTaskBody struct {
	Body workflowTaskSummary
}

func RegisterWorkflowRoutes(api huma.API) {
	Register(api, huma.Operation{
		OperationID: "jj-dashboard",
		Summary:     "Get personal JJ TaskFlow dashboard",
		Method:      http.MethodGet,
		Path:        "/dashboard",
		Tags:        []string{"tasks"},
	}, getDashboard)

	Register(api, huma.Operation{
		OperationID: "jj-task-workflow-update",
		Summary:     "Update task workflow status",
		Method:      http.MethodPatch,
		Path:        "/tasks/{task}/workflow",
		Tags:        []string{"tasks"},
	}, updateTaskWorkflow)

	Register(api, huma.Operation{
		OperationID: "jj-task-approval",
		Summary:     "Approve or send back a task completion",
		Method:      http.MethodPost,
		Path:        "/tasks/{task}/approval",
		Tags:        []string{"tasks"},
	}, handleTaskApproval)

	Register(api, huma.Operation{
		OperationID: "jj-task-extend-due",
		Summary:     "Extend or update a task due date (Manager/Admin)",
		Method:      http.MethodPatch,
		Path:        "/tasks/{task}/extend-due",
		Tags:        []string{"tasks"},
	}, extendTaskDueDate)

	Register(api, huma.Operation{
		OperationID: "jj-team-overview",
		Summary:     "Get Manager or Owner/Admin team overview",
		Method:      http.MethodGet,
		Path:        "/team-overview",
		Tags:        []string{"tasks"},
	}, getTeamOverview)

	Register(api, huma.Operation{
		OperationID: "jj-staff-manager-update",
		Summary:     "Assign an employee's manager (Owner/Admin only)",
		Method:      http.MethodPatch,
		Path:        "/staff/{user}/manager",
		Tags:        []string{"user"},
	}, updateStaffManager)
}

func init() { AddRouteRegistrar(RegisterWorkflowRoutes) }

func effectiveStatus(t *models.Task) string {
	if t.Done {
		return models.WorkflowCompleted
	}
	switch t.WorkflowStatus {
	case models.WorkflowInProgress, models.WorkflowOnHold, models.WorkflowPendingApproval, models.WorkflowCompleted:
		return t.WorkflowStatus
	default:
		return models.WorkflowPending
	}
}

func loadUsersMap(s *xorm.Session) (map[int64]*user.User, error) {
	var all []*user.User
	if err := s.Where("bot_owner_id IS NULL OR bot_owner_id = 0").OrderBy("id").Find(&all); err != nil {
		return nil, err
	}
	m := make(map[int64]*user.User, len(all))
	for _, u := range all {
		if u.Role == "" {
			u.Role = user.RoleStaff
		}
		m[u.ID] = u
	}
	return m, nil
}

func loadTaskAssigneesMap(s *xorm.Session, users map[int64]*user.User) (map[int64][]workflowAssignee, error) {
	var rows []models.TaskAssginee
	if err := s.Find(&rows); err != nil {
		return nil, err
	}
	out := make(map[int64][]workflowAssignee)
	for _, r := range rows {
		u, ok := users[r.UserID]
		if !ok {
			continue
		}
		out[r.TaskID] = append(out[r.TaskID], workflowAssignee{
			ID:       u.ID,
			Username: u.Username,
			Name:     u.Name,
			Role:     u.Role,
		})
	}
	return out, nil
}

var htmlTagRe = regexp.MustCompile(`<[^>]*>`)

func loadProjectsMap(s *xorm.Session) (map[int64]string, error) {
	var projects []*models.Project
	if err := s.Find(&projects); err != nil {
		return nil, err
	}
	m := make(map[int64]string, len(projects))
	for _, p := range projects {
		m[p.ID] = p.Title
	}
	return m, nil
}

func extractRemark(t *models.Task) string {
	if note := strings.TrimSpace(t.ApprovalNote); note != "" {
		return note
	}
	plain := strings.TrimSpace(html.UnescapeString(htmlTagRe.ReplaceAllString(t.Description, " ")))
	plain = strings.Join(strings.Fields(plain), " ")
	if len(plain) > 160 {
		plain = plain[:157] + "..."
	}
	return plain
}

func toSummary(t *models.Task, users map[int64]*user.User, assignees map[int64][]workflowAssignee, now time.Time, projects ...map[int64]string) workflowTaskSummary {
	status := effectiveStatus(t)
	dueStr := ""
	overdue := false
	if !t.DueDate.IsZero() && t.DueDate.Year() > 1900 {
		dueStr = t.DueDate.UTC().Format(time.RFC3339)
		if status != models.WorkflowCompleted && t.DueDate.Before(now) {
			overdue = true
		}
	}
	creatorName := ""
	if c, ok := users[t.CreatedByID]; ok {
		if c.Name != "" {
			creatorName = c.Name
		} else {
			creatorName = c.Username
		}
	}
	projectName := ""
	if len(projects) > 0 && projects[0] != nil {
		projectName = projects[0][t.ProjectID]
	}
	as := assignees[t.ID]
	if as == nil {
		as = []workflowAssignee{}
	}
	return workflowTaskSummary{
		ID:             t.ID,
		ProjectID:      t.ProjectID,
		ProjectName:    projectName,
		Title:          t.Title,
		WorkflowStatus: status,
		PendingStatus:  t.PendingStatus,
		ApprovalNote:   t.ApprovalNote,
		Remark:         extractRemark(t),
		Done:           t.Done,
		Priority:       t.Priority,
		DueDate:        dueStr,
		IsOverdue:      overdue,
		CreatedByID:    t.CreatedByID,
		CreatedByName:  creatorName,
		Assignees:      as,
	}
}

func loadVisibleTasks(s *xorm.Session, dbUser *user.User) ([]*models.Task, map[int64]*user.User, map[int64][]workflowAssignee, error) {
	users, err := loadUsersMap(s)
	if err != nil {
		return nil, nil, nil, err
	}
	assignees, err := loadTaskAssigneesMap(s, users)
	if err != nil {
		return nil, nil, nil, err
	}

	var allTasks []*models.Task
	if err := s.Where("deleted_at IS NULL").OrderBy("id").Find(&allTasks); err != nil {
		return nil, nil, nil, err
	}

	var visible []*models.Task
	for _, t := range allTasks {
		if dbUser.IsOwnerAdmin() {
			visible = append(visible, t)
			continue
		}
		if t.CreatedByID == dbUser.ID {
			visible = append(visible, t)
			continue
		}
		if dbUser.IsManager() {
			if creator, ok := users[t.CreatedByID]; ok && creator.ManagerID == dbUser.ID {
				visible = append(visible, t)
				continue
			}
		}
		show := false
		for _, a := range assignees[t.ID] {
			if a.ID == dbUser.ID {
				show = true
				break
			}
			if dbUser.IsManager() {
				if emp, ok := users[a.ID]; ok && emp.ManagerID == dbUser.ID {
					show = true
					break
				}
			}
		}
		if show {
			visible = append(visible, t)
		}
	}
	return visible, users, assignees, nil
}

func getDashboard(ctx context.Context, _ *struct{}) (*dashboardBody, error) {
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

	tasks, users, assignees, err := loadVisibleTasks(s, dbUser)
	if err != nil {
		_ = s.Rollback()
		return nil, translateDomainError(err)
	}
	projectsMap, err := loadProjectsMap(s)
	if err != nil {
		_ = s.Rollback()
		return nil, translateDomainError(err)
	}
	latestCommentMap := make(map[int64]latestCommentRow)
	var commentRows []latestCommentRow
	if err := s.OrderBy("id DESC").Find(&commentRows); err == nil {
		for _, cr := range commentRows {
			if _, exists := latestCommentMap[cr.TaskID]; !exists {
				latestCommentMap[cr.TaskID] = cr
			}
		}
	}
	_ = s.Commit()

	now := time.Now()
	out := &dashboardBody{}
	out.Body.Role = dbUser.Role
	if out.Body.Role == "" {
		out.Body.Role = user.RoleStaff
	}
	out.Body.DueFirstTasks = []workflowTaskSummary{}
	out.Body.ApprovalsWaiting = []workflowTaskSummary{}
	out.Body.Tasks = make([]workflowTaskSummary, 0, len(tasks))

	candidates := []workflowTaskSummary{}
	for _, t := range tasks {
		sum := toSummary(t, users, assignees, now, projectsMap)
		if cr, ok := latestCommentMap[t.ID]; ok {
			sum.LatestComment = cleanCommentText(cr.Comment)
			if u, uok := users[cr.AuthorID]; uok {
				if strings.TrimSpace(u.Name) != "" {
					sum.LatestCommentBy = u.Name
				} else {
					sum.LatestCommentBy = u.Username
				}
			}
		}
		out.Body.Tasks = append(out.Body.Tasks, sum)
		switch sum.WorkflowStatus {
		case models.WorkflowPending:
			out.Body.PendingCount++
		case models.WorkflowInProgress:
			out.Body.InProgressCount++
		case models.WorkflowOnHold:
			out.Body.OnHoldCount++
		case models.WorkflowPendingApproval:
			out.Body.PendingApproval++
			if dbUser.IsManagerOrAdmin() {
				out.Body.ApprovalsWaiting = append(out.Body.ApprovalsWaiting, sum)
			}
		case models.WorkflowCompleted:
			out.Body.CompletedCount++
		}
		if sum.IsOverdue {
			out.Body.OverdueCount++
		}
		if sum.WorkflowStatus != models.WorkflowCompleted {
			candidates = append(candidates, sum)
		}
	}

	// Sort open tasks with earliest due date first; tasks with due dates come before undated tasks.
	sort.Slice(candidates, func(i, j int) bool {
		di, dj := candidates[i].DueDate, candidates[j].DueDate
		if di != "" && dj == "" {
			return true
		}
		if di == "" && dj != "" {
			return false
		}
		if di != dj {
			return di < dj
		}
		if candidates[i].Priority != candidates[j].Priority {
			return candidates[i].Priority > candidates[j].Priority
		}
		return candidates[i].ID < candidates[j].ID
	})
	if len(candidates) > 5 {
		candidates = candidates[:5]
	}
	out.Body.DueFirstTasks = candidates
	return out, nil
}

func updateTaskWorkflow(ctx context.Context, in *struct {
	TaskID int64 `path:"task"`
	Body   struct {
		Status string `json:"status"`
		Note   string `json:"note,omitempty"`
	}
}) (*workflowTaskBody, error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	newStatus := in.Body.Status
	switch newStatus {
	case models.WorkflowPending, models.WorkflowInProgress, models.WorkflowOnHold, models.WorkflowCompleted:
	default:
		return nil, huma.Error400BadRequest("status must be pending, in_progress, on_hold, or completed")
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

	task := &models.Task{ID: in.TaskID}
	canRead, _, err := task.CanRead(s, dbUser)
	if err != nil {
		_ = s.Rollback()
		return nil, translateDomainError(err)
	}
	if !canRead {
		_ = s.Rollback()
		return nil, huma.Error403Forbidden("forbidden")
	}

	isManagerOrAdmin := dbUser.IsManagerOrAdmin()
	finalStatus := newStatus
	pendingStatus := ""
	note := task.ApprovalNote

	if in.Body.Note != "" && isManagerOrAdmin {
		note = in.Body.Note
	}

	if !isManagerOrAdmin {
		if newStatus == models.WorkflowOnHold {
			_ = s.Rollback()
			return nil, huma.Error403Forbidden("only managers or admin can put a task on hold")
		}
		if newStatus == models.WorkflowCompleted && task.CreatedByID != dbUser.ID {
			creator, cErr := user.GetUserByID(s, task.CreatedByID)
			if cErr == nil && creator.IsManagerOrAdmin() {
				// Employee completing a Manager/Admin-assigned task requires approval!
				finalStatus = models.WorkflowPendingApproval
				pendingStatus = models.WorkflowCompleted
			}
		}
	}

	done := finalStatus == models.WorkflowCompleted
	var doneAt time.Time
	if done {
		doneAt = time.Now()
	}

	upd := &models.Task{
		Done:           done,
		DoneAt:         doneAt,
		WorkflowStatus: finalStatus,
		PendingStatus:  pendingStatus,
		ApprovalNote:   note,
	}
	if _, err := s.ID(task.ID).Cols("done", "done_at", "workflow_status", "pending_status", "approval_note").Update(upd); err != nil {
		_ = s.Rollback()
		return nil, translateDomainError(err)
	}

	users, _ := loadUsersMap(s)
	assignees, _ := loadTaskAssigneesMap(s, users)
	if err := s.Commit(); err != nil {
		return nil, translateDomainError(err)
	}

	task.Done = done
	task.DoneAt = doneAt
	task.WorkflowStatus = finalStatus
	task.PendingStatus = pendingStatus
	task.ApprovalNote = note
	return &workflowTaskBody{Body: toSummary(task, users, assignees, time.Now())}, nil
}

func handleTaskApproval(ctx context.Context, in *struct {
	TaskID int64 `path:"task"`
	Body   struct {
		Action string `json:"action"` // "approve" or "send_back"
		Note   string `json:"note,omitempty"`
	}
}) (*workflowTaskBody, error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	if in.Body.Action != "approve" && in.Body.Action != "send_back" {
		return nil, huma.Error400BadRequest("action must be 'approve' or 'send_back'")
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
	if !dbUser.IsManagerOrAdmin() {
		_ = s.Rollback()
		return nil, huma.Error403Forbidden("only managers or admin can approve tasks")
	}

	task := &models.Task{ID: in.TaskID}
	canRead, _, err := task.CanRead(s, dbUser)
	if err != nil {
		_ = s.Rollback()
		return nil, translateDomainError(err)
	}
	if !canRead {
		_ = s.Rollback()
		return nil, huma.Error403Forbidden("forbidden")
	}

	var done bool
	var doneAt time.Time
	var finalStatus string
	if in.Body.Action == "approve" {
		done = true
		doneAt = time.Now()
		finalStatus = models.WorkflowCompleted
	} else {
		done = false
		finalStatus = models.WorkflowInProgress
	}

	upd := &models.Task{
		Done:           done,
		DoneAt:         doneAt,
		WorkflowStatus: finalStatus,
		PendingStatus:  "",
		ApprovalNote:   in.Body.Note,
	}
	if _, err := s.ID(task.ID).Cols("done", "done_at", "workflow_status", "pending_status", "approval_note").Update(upd); err != nil {
		_ = s.Rollback()
		return nil, translateDomainError(err)
	}

	users, _ := loadUsersMap(s)
	assignees, _ := loadTaskAssigneesMap(s, users)
	if err := s.Commit(); err != nil {
		return nil, translateDomainError(err)
	}

	task.Done = done
	task.DoneAt = doneAt
	task.WorkflowStatus = finalStatus
	task.PendingStatus = ""
	task.ApprovalNote = in.Body.Note
	return &workflowTaskBody{Body: toSummary(task, users, assignees, time.Now())}, nil
}

func extendTaskDueDate(ctx context.Context, in *struct {
	TaskID int64 `path:"task"`
	Body   struct {
		DueDate string `json:"due_date"`
		Note    string `json:"note,omitempty"`
	}
}) (*workflowTaskBody, error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	parsed, err := time.Parse(time.RFC3339, in.Body.DueDate)
	if err != nil {
		parsed, err = time.Parse("2006-01-02", in.Body.DueDate)
		if err != nil {
			return nil, huma.Error400BadRequest("due_date must be a valid ISO date (YYYY-MM-DD or RFC3339)")
		}
		parsed = parsed.Add(23*time.Hour + 59*time.Minute)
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
	if !dbUser.IsManagerOrAdmin() {
		_ = s.Rollback()
		return nil, huma.Error403Forbidden("only managers or admin can extend due dates")
	}

	task := &models.Task{ID: in.TaskID}
	canRead, _, err := task.CanRead(s, dbUser)
	if err != nil {
		_ = s.Rollback()
		return nil, translateDomainError(err)
	}
	if !canRead {
		_ = s.Rollback()
		return nil, huma.Error403Forbidden("forbidden")
	}

	note := task.ApprovalNote
	if in.Body.Note != "" {
		note = in.Body.Note
	}
	if _, err := s.ID(task.ID).Cols("due_date", "approval_note").Update(&models.Task{
		DueDate:      parsed.UTC(),
		ApprovalNote: note,
	}); err != nil {
		_ = s.Rollback()
		return nil, translateDomainError(err)
	}

	users, _ := loadUsersMap(s)
	assignees, _ := loadTaskAssigneesMap(s, users)
	if err := s.Commit(); err != nil {
		return nil, translateDomainError(err)
	}

	task.DueDate = parsed.UTC()
	task.ApprovalNote = note
	return &workflowTaskBody{Body: toSummary(task, users, assignees, time.Now())}, nil
}

func getTeamOverview(ctx context.Context, _ *struct{}) (*teamOverviewBody, error) {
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
	if !dbUser.IsManagerOrAdmin() {
		_ = s.Rollback()
		return nil, huma.Error403Forbidden("only managers and owner/admin can view team overview")
	}

	users, err := loadUsersMap(s)
	if err != nil {
		_ = s.Rollback()
		return nil, translateDomainError(err)
	}
	assignees, err := loadTaskAssigneesMap(s, users)
	if err != nil {
		_ = s.Rollback()
		return nil, translateDomainError(err)
	}
	var allTasks []*models.Task
	if err := s.Where("deleted_at IS NULL").OrderBy("id").Find(&allTasks); err != nil {
		_ = s.Rollback()
		return nil, translateDomainError(err)
	}
	_ = s.Commit()

	now := time.Now()
	tasksByUser := make(map[int64][]workflowTaskSummary)
	for _, t := range allTasks {
		sum := toSummary(t, users, assignees, now)
		for _, as := range sum.Assignees {
			tasksByUser[as.ID] = append(tasksByUser[as.ID], sum)
		}
	}

	var sortedUsers []*user.User
	for _, u := range users {
		sortedUsers = append(sortedUsers, u)
	}
	sort.Slice(sortedUsers, func(i, j int) bool { return sortedUsers[i].ID < sortedUsers[j].ID })

	out := &teamOverviewBody{}
	out.Body.Role = dbUser.Role

	if dbUser.IsManager() {
		for _, u := range sortedUsers {
			if u.ManagerID == dbUser.ID {
				ts := tasksByUser[u.ID]
				if ts == nil {
					ts = []workflowTaskSummary{}
				}
				out.Body.Employees = append(out.Body.Employees, teamEmployeeGroup{
					Employee: workflowAssignee{ID: u.ID, Username: u.Username, Name: u.Name, Role: u.Role},
					Tasks:    ts,
				})
			}
		}
		if out.Body.Employees == nil {
			out.Body.Employees = []teamEmployeeGroup{}
		}
		return out, nil
	}

	// Owner / Admin view: every Manager with their Employees & tasks + unassigned employees + admin's direct tasks.
	for _, mgr := range sortedUsers {
		if !mgr.IsManager() {
			continue
		}
		mg := teamManagerGroup{
			Manager:   workflowAssignee{ID: mgr.ID, Username: mgr.Username, Name: mgr.Name, Role: mgr.Role},
			Employees: []teamEmployeeGroup{},
			OwnTasks:  tasksByUser[mgr.ID],
		}
		if mg.OwnTasks == nil {
			mg.OwnTasks = []workflowTaskSummary{}
		}
		for _, emp := range sortedUsers {
			if emp.Role == user.RoleStaff && emp.ManagerID == mgr.ID {
				ts := tasksByUser[emp.ID]
				if ts == nil {
					ts = []workflowTaskSummary{}
				}
				mg.Employees = append(mg.Employees, teamEmployeeGroup{
					Employee: workflowAssignee{ID: emp.ID, Username: emp.Username, Name: emp.Name, Role: emp.Role},
					Tasks:    ts,
				})
			}
		}
		out.Body.Managers = append(out.Body.Managers, mg)
	}

	for _, emp := range sortedUsers {
		if emp.Role == user.RoleStaff && (emp.ManagerID == 0 || users[emp.ManagerID] == nil || !users[emp.ManagerID].IsManager()) {
			ts := tasksByUser[emp.ID]
			if ts == nil {
				ts = []workflowTaskSummary{}
			}
			out.Body.UnassignedManager = append(out.Body.UnassignedManager, teamEmployeeGroup{
				Employee: workflowAssignee{ID: emp.ID, Username: emp.Username, Name: emp.Name, Role: emp.Role},
				Tasks:    ts,
			})
		}
	}

	for _, t := range allTasks {
		if t.CreatedByID == dbUser.ID {
			out.Body.AdminDirectTasks = append(out.Body.AdminDirectTasks, toSummary(t, users, assignees, now))
		}
	}
	if out.Body.Managers == nil {
		out.Body.Managers = []teamManagerGroup{}
	}
	if out.Body.UnassignedManager == nil {
		out.Body.UnassignedManager = []teamEmployeeGroup{}
	}
	if out.Body.AdminDirectTasks == nil {
		out.Body.AdminDirectTasks = []workflowTaskSummary{}
	}
	return out, nil
}

func updateStaffManager(ctx context.Context, in *struct {
	UserID int64 `path:"user"`
	Body   struct {
		ManagerID *int64 `json:"manager_id"`
	}
}) (*staffRoleBody, error) {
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
	doer, err := user.GetUserByID(s, authUser.ID)
	if err != nil {
		_ = s.Rollback()
		return nil, translateDomainError(err)
	}
	if !doer.IsOwnerAdmin() {
		_ = s.Rollback()
		return nil, huma.Error403Forbidden("only owner/admin can assign managers to employees")
	}

	target, err := user.GetUserByID(s, in.UserID)
	if err != nil {
		_ = s.Rollback()
		return nil, translateDomainError(err)
	}

	var mgrID int64
	if in.Body.ManagerID != nil && *in.Body.ManagerID > 0 {
		mgr, err := user.GetUserByID(s, *in.Body.ManagerID)
		if err != nil {
			_ = s.Rollback()
			return nil, huma.Error400BadRequest("manager not found")
		}
		if !mgr.IsManager() {
			_ = s.Rollback()
			return nil, huma.Error400BadRequest("selected user is not a manager")
		}
		mgrID = mgr.ID
	}

	if _, err := s.ID(target.ID).Cols("manager_id").Update(&user.User{ManagerID: mgrID}); err != nil {
		_ = s.Rollback()
		return nil, translateDomainError(err)
	}
	if err := s.Commit(); err != nil {
		return nil, translateDomainError(err)
	}

	role := target.Role
	if role == "" {
		role = user.RoleStaff
	}
	return &staffRoleBody{
		Body: &staffMember{
			ID:        target.ID,
			Username:  target.Username,
			Name:      target.Name,
			Role:      role,
			ManagerID: mgrID,
		},
	}, nil
}
