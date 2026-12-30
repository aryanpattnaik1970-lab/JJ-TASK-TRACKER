// JJ TaskFlow v2: employee leave requests and Manager/Admin approval APIs.
package apiv2

import (
	"context"
	"net/http"
	"strings"
	"time"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/user"

	"github.com/danielgtaylor/huma/v2"
)

const (
	leaveStatusPending  = "pending"
	leaveStatusApproved = "approved"
	leaveStatusRejected = "rejected"

	leaveTypeCasual   = "casual"
	leaveTypeSick     = "sick"
	leaveTypeHalfDay  = "half_day"
	leaveTypePersonal = "personal"
)

type leaveRequestRow struct {
	ID           int64  `xorm:"'id' pk autoincr"`
	UserID       int64  `xorm:"'user_id' not null"`
	LeaveType    string `xorm:"'leave_type' not null default 'casual'"`
	FromDate     string `xorm:"'from_date' not null"`
	ToDate       string `xorm:"'to_date' not null"`
	Reason       string `xorm:"'reason' not null"`
	Status       string `xorm:"'status' not null default 'pending'"`
	ReviewedByID int64  `xorm:"'reviewed_by_id' null"`
	ReviewNote   string `xorm:"'review_note' null"`
	ReviewedAt   int64  `xorm:"'reviewed_at' null"`
	CreatedAt    int64  `xorm:"'created_at' not null"`
	UpdatedAt    int64  `xorm:"'updated_at' not null"`
}

func (leaveRequestRow) TableName() string {
	return "leave_requests"
}

type leaveRequestDTO struct {
	ID             int64   `json:"id"`
	UserID         int64   `json:"user_id"`
	UserName       string  `json:"user_name"`
	UserRole       string  `json:"user_role"`
	LeaveType      string  `json:"leave_type"`
	FromDate       string  `json:"from_date"`
	ToDate         string  `json:"to_date"`
	Days           float64 `json:"days"`
	Reason         string  `json:"reason"`
	Status         string  `json:"status"`
	ReviewedByID   int64   `json:"reviewed_by_id,omitempty"`
	ReviewedByName string  `json:"reviewed_by_name,omitempty"`
	ReviewNote     string  `json:"review_note,omitempty"`
	ReviewedAt     int64   `json:"reviewed_at,omitempty"`
	CreatedAt      int64   `json:"created_at"`
	CanDecide      bool    `json:"can_decide"`
	CanCancel      bool    `json:"can_cancel"`
}

type leaveListBody struct {
	Body struct {
		Role              string            `json:"role"`
		PendingCount      int               `json:"pending_count"`
		ApprovedCount     int               `json:"approved_count"`
		RejectedCount     int               `json:"rejected_count"`
		TotalApprovedDays float64           `json:"total_approved_days"`
		Leaves            []leaveRequestDTO `json:"leaves"`
	}
}

type leaveSingleBody struct {
	Body leaveRequestDTO
}

type leaveDeleteBody struct {
	Body struct {
		Deleted bool `json:"deleted"`
	}
}

func RegisterLeaveRoutes(api huma.API) {
	Register(api, huma.Operation{
		OperationID: "jj-leaves-list",
		Summary:     "List visible leave requests",
		Method:      http.MethodGet,
		Path:        "/leaves",
		Tags:        []string{"user"},
	}, listLeaves)

	Register(api, huma.Operation{
		OperationID: "jj-leaves-create",
		Summary:     "Submit a new leave request",
		Method:      http.MethodPost,
		Path:        "/leaves",
		Tags:        []string{"user"},
	}, createLeave)

	Register(api, huma.Operation{
		OperationID: "jj-leaves-decision",
		Summary:     "Approve or reject a leave request (Manager/Admin)",
		Method:      http.MethodPost,
		Path:        "/leaves/{leave}/decision",
		Tags:        []string{"user"},
	}, decideLeave)

	Register(api, huma.Operation{
		OperationID: "jj-leaves-delete",
		Summary:     "Cancel a pending leave request",
		Method:      http.MethodDelete,
		Path:        "/leaves/{leave}",
		Tags:        []string{"user"},
	}, deleteLeave)
}

func init() { AddRouteRegistrar(RegisterLeaveRoutes) }

func calcLeaveDays(leaveType, fromDate, toDate string) float64 {
	if leaveType == leaveTypeHalfDay {
		return 0.5
	}
	f, err1 := time.Parse("2006-01-02", fromDate)
	t, err2 := time.Parse("2006-01-02", toDate)
	if err1 != nil || err2 != nil || t.Before(f) {
		return 1
	}
	days := int(t.Sub(f).Hours()/24) + 1
	if days < 1 {
		days = 1
	}
	return float64(days)
}

func normalizeLeaveType(raw string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "", leaveTypeCasual:
		return leaveTypeCasual, true
	case leaveTypeSick:
		return leaveTypeSick, true
	case leaveTypeHalfDay, "half day", "halfday":
		return leaveTypeHalfDay, true
	case leaveTypePersonal:
		return leaveTypePersonal, true
	default:
		return "", false
	}
}

func displayUserName(u *user.User) string {
	if u == nil {
		return "Unknown"
	}
	if strings.TrimSpace(u.Name) != "" {
		return u.Name
	}
	return u.Username
}

func canUserSeeLeave(viewer *user.User, req *leaveRequestRow, users map[int64]*user.User) bool {
	if viewer.IsOwnerAdmin() {
		return true
	}
	if req.UserID == viewer.ID {
		return true
	}
	if viewer.IsManager() {
		if emp, ok := users[req.UserID]; ok && emp.ManagerID == viewer.ID {
			return true
		}
	}
	return false
}

func canUserDecideLeave(viewer *user.User, req *leaveRequestRow, users map[int64]*user.User) bool {
	if req.Status != leaveStatusPending {
		return false
	}
	if viewer.IsOwnerAdmin() {
		return true
	}
	if viewer.IsManager() && req.UserID != viewer.ID {
		if emp, ok := users[req.UserID]; ok && emp.ManagerID == viewer.ID {
			return true
		}
	}
	return false
}

func toLeaveDTO(req *leaveRequestRow, viewer *user.User, users map[int64]*user.User) leaveRequestDTO {
	u := users[req.UserID]
	role := user.RoleStaff
	if u != nil && u.Role != "" {
		role = u.Role
	}
	reviewedByName := ""
	if req.ReviewedByID > 0 {
		reviewedByName = displayUserName(users[req.ReviewedByID])
	}
	return leaveRequestDTO{
		ID:             req.ID,
		UserID:         req.UserID,
		UserName:       displayUserName(u),
		UserRole:       role,
		LeaveType:      req.LeaveType,
		FromDate:       req.FromDate,
		ToDate:         req.ToDate,
		Days:           calcLeaveDays(req.LeaveType, req.FromDate, req.ToDate),
		Reason:         req.Reason,
		Status:         req.Status,
		ReviewedByID:   req.ReviewedByID,
		ReviewedByName: reviewedByName,
		ReviewNote:     req.ReviewNote,
		ReviewedAt:     req.ReviewedAt,
		CreatedAt:      req.CreatedAt,
		CanDecide:      canUserDecideLeave(viewer, req, users),
		CanCancel:      (req.UserID == viewer.ID && req.Status == leaveStatusPending) || viewer.IsOwnerAdmin(),
	}
}

func listLeaves(ctx context.Context, _ *struct{}) (*leaveListBody, error) {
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

	var rows []*leaveRequestRow
	if err := s.OrderBy("created_at DESC, id DESC").Find(&rows); err != nil {
		_ = s.Rollback()
		return nil, translateDomainError(err)
	}
	_ = s.Commit()

	out := &leaveListBody{}
	out.Body.Role = dbUser.Role
	if out.Body.Role == "" {
		out.Body.Role = user.RoleStaff
	}
	out.Body.Leaves = []leaveRequestDTO{}

	for _, r := range rows {
		if !canUserSeeLeave(dbUser, r, users) {
			continue
		}
		dto := toLeaveDTO(r, dbUser, users)
		out.Body.Leaves = append(out.Body.Leaves, dto)
		switch r.Status {
		case leaveStatusPending:
			out.Body.PendingCount++
		case leaveStatusApproved:
			out.Body.ApprovedCount++
			out.Body.TotalApprovedDays += dto.Days
		case leaveStatusRejected:
			out.Body.RejectedCount++
		}
	}
	return out, nil
}

func createLeave(ctx context.Context, in *struct {
	Body struct {
		LeaveType string `json:"leave_type"`
		FromDate  string `json:"from_date"`
		ToDate    string `json:"to_date"`
		Reason    string `json:"reason"`
	}
}) (*leaveSingleBody, error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	leaveType, ok := normalizeLeaveType(in.Body.LeaveType)
	if !ok {
		return nil, huma.Error400BadRequest("leave_type must be casual, sick, half_day, or personal")
	}
	fromStr := strings.TrimSpace(in.Body.FromDate)
	fromTime, err := time.Parse("2006-01-02", fromStr)
	if err != nil {
		return nil, huma.Error400BadRequest("from_date must be in YYYY-MM-DD format")
	}
	toStr := strings.TrimSpace(in.Body.ToDate)
	if toStr == "" || leaveType == leaveTypeHalfDay {
		toStr = fromStr
	}
	toTime, err := time.Parse("2006-01-02", toStr)
	if err != nil {
		return nil, huma.Error400BadRequest("to_date must be in YYYY-MM-DD format")
	}
	if toTime.Before(fromTime) {
		return nil, huma.Error400BadRequest("to_date cannot be before from_date")
	}
	reason := strings.TrimSpace(in.Body.Reason)
	if reason == "" {
		return nil, huma.Error400BadRequest("reason is required")
	}
	if len(reason) > 1000 {
		return nil, huma.Error400BadRequest("reason must be 1000 characters or fewer")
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

	now := time.Now().Unix()
	row := &leaveRequestRow{
		UserID:    dbUser.ID,
		LeaveType: leaveType,
		FromDate:  fromStr,
		ToDate:    toStr,
		Reason:    reason,
		Status:    leaveStatusPending,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if _, err := s.Insert(row); err != nil {
		_ = s.Rollback()
		return nil, translateDomainError(err)
	}
	if err := s.Commit(); err != nil {
		return nil, translateDomainError(err)
	}
	return &leaveSingleBody{Body: toLeaveDTO(row, dbUser, users)}, nil
}

func decideLeave(ctx context.Context, in *struct {
	LeaveID int64 `path:"leave"`
	Body    struct {
		Action string `json:"action"`
		Note   string `json:"note,omitempty"`
	}
}) (*leaveSingleBody, error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	action := strings.ToLower(strings.TrimSpace(in.Body.Action))
	var newStatus string
	switch action {
	case "approve", "approved":
		newStatus = leaveStatusApproved
	case "reject", "rejected":
		newStatus = leaveStatusRejected
	default:
		return nil, huma.Error400BadRequest("action must be approve or reject")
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

	row := &leaveRequestRow{}
	has, err := s.ID(in.LeaveID).Get(row)
	if err != nil {
		_ = s.Rollback()
		return nil, translateDomainError(err)
	}
	if !has {
		_ = s.Rollback()
		return nil, huma.Error404NotFound("leave request not found")
	}
	if !canUserDecideLeave(dbUser, row, users) {
		_ = s.Rollback()
		if row.Status != leaveStatusPending {
			return nil, huma.Error400BadRequest("only pending leave requests can be updated")
		}
		return nil, huma.Error403Forbidden("you do not have permission to decide this leave request")
	}

	now := time.Now().Unix()
	note := strings.TrimSpace(in.Body.Note)
	if len(note) > 500 {
		note = note[:500]
	}
	row.Status = newStatus
	row.ReviewedByID = dbUser.ID
	row.ReviewNote = note
	row.ReviewedAt = now
	row.UpdatedAt = now

	if _, err := s.ID(row.ID).Cols("status", "reviewed_by_id", "review_note", "reviewed_at", "updated_at").Update(row); err != nil {
		_ = s.Rollback()
		return nil, translateDomainError(err)
	}
	if err := s.Commit(); err != nil {
		return nil, translateDomainError(err)
	}
	return &leaveSingleBody{Body: toLeaveDTO(row, dbUser, users)}, nil
}

func deleteLeave(ctx context.Context, in *struct {
	LeaveID int64 `path:"leave"`
}) (*leaveDeleteBody, error) {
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

	row := &leaveRequestRow{}
	has, err := s.ID(in.LeaveID).Get(row)
	if err != nil {
		_ = s.Rollback()
		return nil, translateDomainError(err)
	}
	if !has {
		_ = s.Rollback()
		return nil, huma.Error404NotFound("leave request not found")
	}
	allowed := (row.UserID == dbUser.ID && row.Status == leaveStatusPending) || dbUser.IsOwnerAdmin()
	if !allowed {
		_ = s.Rollback()
		return nil, huma.Error403Forbidden("you can only cancel your own pending leave requests")
	}

	if _, err := s.ID(row.ID).Delete(&leaveRequestRow{}); err != nil {
		_ = s.Rollback()
		return nil, translateDomainError(err)
	}
	if err := s.Commit(); err != nil {
		return nil, translateDomainError(err)
	}
	out := &leaveDeleteBody{}
	out.Body.Deleted = true
	return out, nil
}
