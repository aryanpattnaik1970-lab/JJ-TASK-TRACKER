// JJ TaskFlow v2: employee leave requests and Manager/Admin approval APIs.
package apiv2

import (
	"context"
	"net/http"
	"sort"
	"strings"
	"time"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/user"

	"github.com/danielgtaylor/huma/v2"
)

const (
	monthlyLeaveQuota = 2.0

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
	OverLimit      bool    `json:"over_limit"`
	CanDecide      bool    `json:"can_decide"`
	CanCancel      bool    `json:"can_cancel"`
}

type leaveTodayDTO struct {
	UserID    int64  `json:"user_id"`
	UserName  string `json:"user_name"`
	UserRole  string `json:"user_role"`
	LeaveType string `json:"leave_type"`
	FromDate  string `json:"from_date"`
	ToDate    string `json:"to_date"`
}

type staffLeaveBalanceDTO struct {
	UserID       int64   `json:"user_id"`
	UserName     string  `json:"user_name"`
	UserRole     string  `json:"user_role"`
	MonthlyQuota float64 `json:"monthly_quota"`
	UsedDays     float64 `json:"used_days"`
	PendingDays  float64 `json:"pending_days"`
	LeftDays     float64 `json:"left_days"`
	ExtraDays    float64 `json:"extra_days"`
}

type leaveListBody struct {
	Body struct {
		Role              string                 `json:"role"`
		MonthlyQuota      float64                `json:"monthly_quota"`
		CurrentMonth      string                 `json:"current_month"`
		MyUsedDays        float64                `json:"my_used_days"`
		MyPendingDays     float64                `json:"my_pending_days"`
		MyLeftDays        float64                `json:"my_left_days"`
		PendingCount      int                    `json:"pending_count"`
		ApprovedCount     int                    `json:"approved_count"`
		RejectedCount     int                    `json:"rejected_count"`
		TotalApprovedDays float64                `json:"total_approved_days"`
		OnLeaveToday      []leaveTodayDTO        `json:"on_leave_today"`
		StaffBalances     []staffLeaveBalanceDTO `json:"staff_balances"`
		Leaves            []leaveRequestDTO      `json:"leaves"`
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

func leaveDaysInMonth(r *leaveRequestRow, monthPrefix string) float64 {
	if len(monthPrefix) != 7 {
		return 0
	}
	if r.LeaveType == leaveTypeHalfDay {
		if strings.HasPrefix(r.FromDate, monthPrefix) {
			return 0.5
		}
		return 0
	}
	f, err1 := time.Parse("2006-01-02", r.FromDate)
	t, err2 := time.Parse("2006-01-02", r.ToDate)
	if err1 != nil || err2 != nil || t.Before(f) {
		return 0
	}
	count := 0.0
	for d := f; !d.After(t); d = d.AddDate(0, 0, 1) {
		if d.Format("2006-01") == monthPrefix {
			count += 1.0
		}
	}
	return count
}

func listLeaves(ctx context.Context, in *struct {
	Month string `query:"month" doc:"Optional YYYY-MM month for balance calculations"`
}) (*leaveListBody, error) {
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

	now := time.Now()
	todayISO := now.Format("2006-01-02")
	activeMonth := strings.TrimSpace(in.Month)
	if len(activeMonth) != 7 {
		activeMonth = now.Format("2006-01")
	}

	// Calculate running monthly usage chronologically to flag over-limit requests (>2 days/month).
	chronological := make([]*leaveRequestRow, len(rows))
	copy(chronological, rows)
	sort.Slice(chronological, func(i, j int) bool {
		if chronological[i].CreatedAt != chronological[j].CreatedAt {
			return chronological[i].CreatedAt < chronological[j].CreatedAt
		}
		return chronological[i].ID < chronological[j].ID
	})
	overLimitByID := make(map[int64]bool)
	// Clean per-user-month accumulator using int64 key + month string.
	type umKey struct {
		uid   int64
		month string
	}
	runningMap := make(map[umKey]float64)
	for _, r := range chronological {
		if r.Status == leaveStatusRejected || len(r.FromDate) < 7 {
			continue
		}
		// Check each month spanned by this request.
		f, err1 := time.Parse("2006-01-02", r.FromDate)
		t, err2 := time.Parse("2006-01-02", r.ToDate)
		if err1 != nil || err2 != nil || t.Before(f) {
			continue
		}
		seenMonths := make(map[string]bool)
		for d := f; !d.After(t); d = d.AddDate(0, 0, 1) {
			mk := d.Format("2006-01")
			if seenMonths[mk] {
				continue
			}
			seenMonths[mk] = true
			days := leaveDaysInMonth(r, mk)
			key := umKey{uid: r.UserID, month: mk}
			runningMap[key] += days
			if runningMap[key] > monthlyLeaveQuota {
				overLimitByID[r.ID] = true
			}
		}
	}

	// Accumulate approved/pending days for activeMonth per user.
	usedInMonth := make(map[int64]float64)
	pendingInMonth := make(map[int64]float64)
	onLeaveToday := []leaveTodayDTO{}
	seenToday := make(map[int64]bool)

	for _, r := range rows {
		if r.Status == leaveStatusApproved && r.FromDate <= todayISO && r.ToDate >= todayISO {
			if !seenToday[r.UserID] {
				seenToday[r.UserID] = true
				u := users[r.UserID]
				role := user.RoleStaff
				if u != nil && u.Role != "" {
					role = u.Role
				}
				onLeaveToday = append(onLeaveToday, leaveTodayDTO{
					UserID:    r.UserID,
					UserName:  displayUserName(u),
					UserRole:  role,
					LeaveType: r.LeaveType,
					FromDate:  r.FromDate,
					ToDate:    r.ToDate,
				})
			}
		}
		days := leaveDaysInMonth(r, activeMonth)
		if days <= 0 {
			continue
		}
		if r.Status == leaveStatusApproved {
			usedInMonth[r.UserID] += days
		} else if r.Status == leaveStatusPending {
			pendingInMonth[r.UserID] += days
		}
	}
	sort.Slice(onLeaveToday, func(i, j int) bool {
		return strings.ToLower(onLeaveToday[i].UserName) < strings.ToLower(onLeaveToday[j].UserName)
	})

	out := &leaveListBody{}
	out.Body.Role = dbUser.Role
	if out.Body.Role == "" {
		out.Body.Role = user.RoleStaff
	}
	out.Body.MonthlyQuota = monthlyLeaveQuota
	out.Body.CurrentMonth = activeMonth
	out.Body.MyUsedDays = usedInMonth[dbUser.ID]
	out.Body.MyPendingDays = pendingInMonth[dbUser.ID]
	if left := monthlyLeaveQuota - out.Body.MyUsedDays; left > 0 {
		out.Body.MyLeftDays = left
	}
	out.Body.OnLeaveToday = onLeaveToday
	out.Body.StaffBalances = []staffLeaveBalanceDTO{}
	out.Body.Leaves = []leaveRequestDTO{}

	// Owner / Admin sees remaining monthly leaves for every Employee and Manager.
	if dbUser.IsOwnerAdmin() {
		for _, u := range users {
			role := u.Role
			if role == "" {
				role = user.RoleStaff
			}
			if role == user.RoleOwnerAdmin {
				continue
			}
			used := usedInMonth[u.ID]
			pend := pendingInMonth[u.ID]
			left := monthlyLeaveQuota - used
			extra := 0.0
			if left < 0 {
				extra = -left
				left = 0
			}
			out.Body.StaffBalances = append(out.Body.StaffBalances, staffLeaveBalanceDTO{
				UserID:       u.ID,
				UserName:     displayUserName(u),
				UserRole:     role,
				MonthlyQuota: monthlyLeaveQuota,
				UsedDays:     used,
				PendingDays:  pend,
				LeftDays:     left,
				ExtraDays:    extra,
			})
		}
		sort.Slice(out.Body.StaffBalances, func(i, j int) bool {
			return strings.ToLower(out.Body.StaffBalances[i].UserName) < strings.ToLower(out.Body.StaffBalances[j].UserName)
		})
	}

	for _, r := range rows {
		if !canUserSeeLeave(dbUser, r, users) {
			continue
		}
		dto := toLeaveDTO(r, dbUser, users)
		dto.OverLimit = overLimitByID[r.ID]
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
