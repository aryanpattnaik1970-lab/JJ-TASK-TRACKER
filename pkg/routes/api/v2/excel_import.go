// JJ TaskFlow v2: duplicate-proof Excel (.xlsx) & CSV import with preview & merge dialogue.
package apiv2

import (
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/user"

	"github.com/danielgtaylor/huma/v2"
	"github.com/xuri/excelize/v2"
	"xorm.io/xorm"
)

type excelRow struct {
	SL       string `json:"sl"`
	Project  string `json:"project"`
	Task     string `json:"task"`
	Owner    string `json:"owner"`
	Status   string `json:"status"`
	Priority string `json:"priority"`
	Remark   string `json:"remark"`
}

type excelProjectGroup struct {
	SourceName      string `json:"source_name"`
	Count           int    `json:"count"`
	SuggestedTarget string `json:"suggested_target"`
	MatchesExisting bool   `json:"matches_existing"`
}

type excelPreviewBody struct {
	Body struct {
		FileName         string              `json:"file_name"`
		TotalRows        int                 `json:"total_rows"`
		ExistingProjects []string            `json:"existing_projects"`
		ProjectGroups    []excelProjectGroup `json:"project_groups"`
		Rows             []excelRow          `json:"rows"`
	}
}

type excelConfirmInput struct {
	Body struct {
		Rows       []excelRow        `json:"rows"`
		ProjectMap map[string]string `json:"project_map"` // source project name -> final target name
	}
}

type excelConfirmBody struct {
	Body struct {
		ImportedTasks   int      `json:"imported_tasks"`
		UpdatedTasks    int      `json:"updated_tasks"`
		CreatedProjects int      `json:"created_projects"`
		ReusedProjects  int      `json:"reused_projects"`
		SkippedRows     int      `json:"skipped_rows"`
		Projects        []string `json:"projects"`
	}
}

func RegisterExcelImportRoutes(api huma.API) {
	Register(api, huma.Operation{
		OperationID: "jj-excel-import-preview",
		Summary:     "Parse an Excel (.xlsx) or CSV file and suggest project merges",
		Method:      http.MethodPost,
		Path:        "/excel-import/preview",
		Tags:        []string{"migration"},
	}, excelImportPreview)

	Register(api, huma.Operation{
		OperationID: "jj-excel-import-confirm",
		Summary:     "Import reviewed Excel/CSV tasks with merged projects",
		Method:      http.MethodPost,
		Path:        "/excel-import/confirm",
		Tags:        []string{"migration"},
	}, excelImportConfirm)
}

func init() { AddRouteRegistrar(RegisterExcelImportRoutes) }

func normalizeProjectKey(name string) string {
	s := strings.ToLower(strings.TrimSpace(name))
	s = strings.Join(strings.Fields(s), "")
	return s
}

func suggestCanonicalProject(source string, existingByKey map[string]string, existingList []string) (string, bool) {
	trimmed := strings.TrimSpace(source)
	if trimmed == "" {
		if ex, ok := existingByKey["tasks"]; ok {
			return ex, true
		}
		return "Tasks", false
	}
	key := normalizeProjectKey(trimmed)
	if ex, ok := existingByKey[key]; ok {
		return ex, true
	}
	// Strip common suffixes like ".com" / ".in" for smart matching.
	cleanKey := strings.TrimSuffix(strings.TrimSuffix(key, ".com"), ".in")
	if ex, ok := existingByKey[cleanKey]; ok {
		return ex, true
	}
	// Fuzzy match: e.g. EducateSync / Educate Sync / EducateSync ERP / EdycateSync -> EducateSync
	for _, ex := range existingList {
		exKey := normalizeProjectKey(ex)
		if exKey == "" || exKey == "inbox" || exKey == "importedfromcsv" {
			continue
		}
		if strings.HasPrefix(key, exKey) || (len(exKey) >= 5 && strings.Contains(key, exKey)) {
			return ex, true
		}
		if levenshtein(cleanKey, exKey) <= 2 && len(exKey) >= 5 {
			return ex, true
		}
	}
	return trimmed, false
}

func levenshtein(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	la, lb := len(ra), len(rb)
	if la == 0 {
		return lb
	}
	if lb == 0 {
		return la
	}
	dp := make([]int, lb+1)
	for j := 0; j <= lb; j++ {
		dp[j] = j
	}
	for i := 1; i <= la; i++ {
		prev := dp[0]
		dp[0] = i
		for j := 1; j <= lb; j++ {
			tmp := dp[j]
			cost := 0
			if ra[i-1] != rb[j-1] {
				cost = 1
			}
			v := dp[j] + 1
			if dp[j-1]+1 < v {
				v = dp[j-1] + 1
			}
			if prev+cost < v {
				v = prev + cost
			}
			dp[j] = v
			prev = tmp
		}
	}
	return dp[lb]
}

func readSpreadsheetRows(fileName string, raw []byte) ([][]string, error) {
	ext := strings.ToLower(filepath.Ext(fileName))
	if ext == ".csv" {
		r := csv.NewReader(bytes.NewReader(raw))
		r.FieldsPerRecord = -1
		return r.ReadAll()
	}
	f, err := excelize.OpenReader(bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("could not read Excel file: %w", err)
	}
	defer func() { _ = f.Close() }()
	sheets := f.GetSheetList()
	if len(sheets) == 0 {
		return nil, fmt.Errorf("the spreadsheet has no sheets")
	}
	return f.GetRows(sheets[0])
}

func mapHeaders(header []string) map[string]int {
	cols := map[string]int{
		"sl": -1, "project": -1, "task": -1, "owner": -1,
		"status": -1, "priority": -1, "remark": -1,
	}
	for i, h := range header {
		key := strings.ToLower(strings.TrimSpace(h))
		switch {
		case key == "sl#" || key == "sl" || key == "sr" || key == "sr#" || key == "s.no" || key == "no":
			cols["sl"] = i
		case strings.Contains(key, "project"):
			cols["project"] = i
		case strings.Contains(key, "task") || strings.Contains(key, "title") || strings.Contains(key, "item"):
			if cols["task"] == -1 {
				cols["task"] = i
			}
		case strings.Contains(key, "owner") || strings.Contains(key, "assignee") || strings.Contains(key, "assigned"):
			cols["owner"] = i
		case strings.Contains(key, "status"):
			cols["status"] = i
		case strings.Contains(key, "priority"):
			cols["priority"] = i
		case strings.Contains(key, "remark") || strings.Contains(key, "note") || strings.Contains(key, "comment") || strings.Contains(key, "description"):
			cols["remark"] = i
		}
	}
	return cols
}

func cell(row []string, idx int) string {
	if idx < 0 || idx >= len(row) {
		return ""
	}
	return strings.TrimSpace(row[idx])
}

func loadExistingProjectNames(s *xorm.Session) (map[string]string, []string, error) {
	var projects []*models.Project
	if err := s.Where("is_archived = ?", false).OrderBy("id").Find(&projects); err != nil {
		return nil, nil, err
	}
	byKey := make(map[string]string)
	names := []string{}
	seen := make(map[string]bool)
	for _, p := range projects {
		if strings.EqualFold(p.Title, "Inbox") || strings.EqualFold(p.Title, "Imported from CSV") {
			continue
		}
		k := normalizeProjectKey(p.Title)
		if _, exists := byKey[k]; !exists {
			byKey[k] = p.Title
		}
		if !seen[k] {
			seen[k] = true
			names = append(names, p.Title)
		}
	}
	sort.Slice(names, func(i, j int) bool { return strings.ToLower(names[i]) < strings.ToLower(names[j]) })
	return byKey, names, nil
}

func excelImportPreview(ctx context.Context, in *struct {
	RawBody huma.MultipartFormFiles[struct {
		File huma.FormFile `form:"file" required:"true" doc:"Excel (.xlsx) or CSV (.csv) file."`
	}]
}) (*excelPreviewBody, error) {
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
		return nil, huma.Error403Forbidden("only owner/admin and managers can import Excel/CSV files")
	}

	existingByKey, existingList, err := loadExistingProjectNames(s)
	if err != nil {
		_ = s.Rollback()
		return nil, translateDomainError(err)
	}
	_ = s.Commit()

	form := in.RawBody.Data()
	data, err := io.ReadAll(form.File)
	if err != nil {
		return nil, huma.Error400BadRequest("could not read uploaded file")
	}
	rawRows, err := readSpreadsheetRows(form.File.Filename, data)
	if err != nil {
		return nil, huma.Error400BadRequest(err.Error())
	}
	if len(rawRows) < 2 {
		return nil, huma.Error400BadRequest("spreadsheet must contain a header row and at least one task row")
	}

	headerIdx := 0
	cols := mapHeaders(rawRows[0])
	if cols["task"] == -1 {
		limit := len(rawRows)
		if limit > 5 {
			limit = 5
		}
		for i := 1; i < limit; i++ {
			cand := mapHeaders(rawRows[i])
			if cand["task"] != -1 {
				cols = cand
				headerIdx = i
				break
			}
		}
	}
	if cols["task"] == -1 {
		return nil, huma.Error400BadRequest("could not find a 'Task' column in the header row")
	}

	rows := []excelRow{}
	counts := make(map[string]int)
	order := []string{}
	for idx, r := range rawRows[headerIdx+1:] {
		title := cell(r, cols["task"])
		if title == "" {
			continue
		}
		proj := cell(r, cols["project"])
		if proj == "" {
			proj = "Tasks"
		}
		sl := cell(r, cols["sl"])
		if sl == "" {
			sl = fmt.Sprintf("%d", idx+1)
		}
		rows = append(rows, excelRow{
			SL:       sl,
			Project:  proj,
			Task:     title,
			Owner:    cell(r, cols["owner"]),
			Status:   cell(r, cols["status"]),
			Priority: cell(r, cols["priority"]),
			Remark:   cell(r, cols["remark"]),
		})
		if _, ok := counts[proj]; !ok {
			order = append(order, proj)
		}
		counts[proj]++
	}

	groups := make([]excelProjectGroup, 0, len(order))
	for _, src := range order {
		target, matched := suggestCanonicalProject(src, existingByKey, existingList)
		groups = append(groups, excelProjectGroup{
			SourceName:      src,
			Count:           counts[src],
			SuggestedTarget: target,
			MatchesExisting: matched,
		})
	}
	sort.Slice(groups, func(i, j int) bool {
		return strings.ToLower(groups[i].SourceName) < strings.ToLower(groups[j].SourceName)
	})

	out := &excelPreviewBody{}
	out.Body.FileName = form.File.Filename
	out.Body.TotalRows = len(rows)
	out.Body.ExistingProjects = existingList
	out.Body.ProjectGroups = groups
	out.Body.Rows = rows
	return out, nil
}

func parseExcelStatus(raw string) (string, bool) {
	s := strings.ToLower(strings.TrimSpace(raw))
	switch {
	case strings.Contains(s, "complete") || strings.Contains(s, "closed") || s == "done":
		return models.WorkflowCompleted, true
	case strings.Contains(s, "progress") || strings.Contains(s, "wip") || strings.Contains(s, "started"):
		return models.WorkflowInProgress, false
	case strings.Contains(s, "hold") || strings.Contains(s, "paused"):
		return models.WorkflowOnHold, false
	case strings.Contains(s, "approval"):
		return models.WorkflowPendingApproval, false
	default:
		return models.WorkflowPending, false
	}
}

func parseExcelPriority(raw string) int64 {
	s := strings.ToLower(strings.TrimSpace(raw))
	switch {
	case strings.Contains(s, "urgent") || strings.Contains(s, "critical"):
		return 4
	case strings.Contains(s, "high"):
		return 3
	case strings.Contains(s, "med"):
		return 2
	case strings.Contains(s, "low"):
		return 1
	default:
		return 0
	}
}

func excelImportConfirm(ctx context.Context, in *excelConfirmInput) (*excelConfirmBody, error) {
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
		return nil, huma.Error403Forbidden("only owner/admin and managers can import Excel/CSV files")
	}

	// Load existing projects by normalized key so we NEVER create duplicates.
	var existing []*models.Project
	if err := s.OrderBy("id").Find(&existing); err != nil {
		_ = s.Rollback()
		return nil, translateDomainError(err)
	}
	projectsByKey := make(map[string]*models.Project)
	var parentFolderID int64
	for _, p := range existing {
		if strings.EqualFold(p.Title, "Imported from CSV") && parentFolderID == 0 {
			parentFolderID = p.ID
			continue
		}
		if strings.EqualFold(p.Title, "Inbox") {
			continue
		}
		k := normalizeProjectKey(p.Title)
		if _, ok := projectsByKey[k]; !ok {
			projectsByKey[k] = p
		}
	}

	// Load users by lowercase username/name for automatic owner matching.
	var allUsers []*user.User
	_ = s.Where("bot_owner_id IS NULL OR bot_owner_id = 0").Find(&allUsers)
	usersByName := make(map[string]*user.User)
	for _, u := range allUsers {
		usersByName[strings.ToLower(strings.TrimSpace(u.Username))] = u
		if u.Name != "" {
			usersByName[strings.ToLower(strings.TrimSpace(u.Name))] = u
		}
	}

	out := &excelConfirmBody{}
	out.Body.Projects = []string{}
	usedProjects := make(map[string]bool)
	reusedKeys := make(map[string]bool)
	createdKeys := make(map[string]bool)
	now := time.Now()

	// Ensure a shared "Imported from CSV" root folder always exists for team visibility.
	if parentFolderID == 0 && len(in.Body.Rows) > 0 {
		folder := &models.Project{Title: "Imported from CSV"}
		if err := folder.Create(s, dbUser); err != nil {
			_ = s.Rollback()
			return nil, translateDomainError(err)
		}
		parentFolderID = folder.ID
	}

	// Cache existing non-deleted tasks by (projectID, normalizedTitle) so re-uploading
	// an Excel/CSV sheet UPDATES remarks, owners, status, and priority instead of duplicating!
	var existingTasks []*models.Task
	_ = s.Where("deleted_at IS NULL").OrderBy("id").Find(&existingTasks)
	taskByProjTitle := make(map[string]*models.Task, len(existingTasks))
	for _, et := range existingTasks {
		tk := fmt.Sprintf("%d::%s", et.ProjectID, normalizeProjectKey(et.Title))
		if _, ok := taskByProjTitle[tk]; !ok {
			taskByProjTitle[tk] = et
		}
	}
	var existingAssignees []models.TaskAssginee
	_ = s.Find(&existingAssignees)
	taskAssignedSet := make(map[int64]map[int64]bool)
	for _, ea := range existingAssignees {
		if taskAssignedSet[ea.TaskID] == nil {
			taskAssignedSet[ea.TaskID] = make(map[int64]bool)
		}
		taskAssignedSet[ea.TaskID][ea.UserID] = true
	}

	for _, row := range in.Body.Rows {
		title := strings.TrimSpace(row.Task)
		if title == "" {
			out.Body.SkippedRows++
			continue
		}
		srcProj := strings.TrimSpace(row.Project)
		if srcProj == "" {
			srcProj = "Tasks"
		}
		finalName := strings.TrimSpace(in.Body.ProjectMap[srcProj])
		if finalName == "" {
			finalName = srcProj
		}
		key := normalizeProjectKey(finalName)
		proj, exists := projectsByKey[key]
		if exists {
			reusedKeys[key] = true
		} else {
			var parentPtr *int64
			if parentFolderID > 0 {
				idCopy := parentFolderID
				parentPtr = &idCopy
			}
			newProj := &models.Project{
				Title:           finalName,
				ParentProjectID: parentPtr,
			}
			if err := newProj.Create(s, dbUser); err != nil {
				_ = s.Rollback()
				return nil, translateDomainError(err)
			}
			proj = newProj
			projectsByKey[key] = proj
			createdKeys[key] = true
		}
		usedProjects[proj.Title] = true

		status, done := parseExcelStatus(row.Status)
		priority := parseExcelPriority(row.Priority)
		remark := strings.TrimSpace(row.Remark)

		// Match assignees if owner names correspond to JJ TaskFlow users (supports , / & ; separators).
		var matchedAssignees []*user.User
		var unmatchedOwners []string
		seenUID := make(map[int64]bool)
		if ownerStr := strings.TrimSpace(row.Owner); ownerStr != "" {
			parts := strings.FieldsFunc(ownerStr, func(r rune) bool {
				return r == ',' || r == '/' || r == '&' || r == ';'
			})
			for _, part := range parts {
				clean := strings.TrimSpace(part)
				if clean == "" {
					continue
				}
				nm := strings.ToLower(clean)
				if u, ok := usersByName[nm]; ok && !seenUID[u.ID] {
					seenUID[u.ID] = true
					matchedAssignees = append(matchedAssignees, u)
				} else if _, ok := usersByName[nm]; !ok {
					unmatchedOwners = append(unmatchedOwners, clean)
				}
			}
			// Preserve unmatched owner text inside remark so nothing is ever lost.
			if len(matchedAssignees) == 0 {
				if remark != "" {
					remark = fmt.Sprintf("Owner: %s | %s", ownerStr, remark)
				} else {
					remark = fmt.Sprintf("Owner: %s", ownerStr)
				}
			} else if len(unmatchedOwners) > 0 {
				other := strings.Join(unmatchedOwners, ", ")
				if remark != "" {
					remark = fmt.Sprintf("%s | Other owners: %s", remark, other)
				} else {
					remark = fmt.Sprintf("Other owners: %s", other)
				}
			}
		}

		// Update existing task if the same title already exists inside this project.
		tk := fmt.Sprintf("%d::%s", proj.ID, normalizeProjectKey(title))
		if existingTask, found := taskByProjTitle[tk]; found {
			existingTask.WorkflowStatus = status
			existingTask.Done = done
			if done && existingTask.DoneAt.IsZero() {
				existingTask.DoneAt = now
			}
			if priority > 0 {
				existingTask.Priority = priority
			}
			if remark != "" {
				existingTask.Description = remark
				existingTask.ApprovalNote = remark
			}
			if _, err := s.ID(existingTask.ID).Cols("workflow_status", "done", "done_at", "priority", "description", "approval_note").Update(existingTask); err != nil {
				_ = s.Rollback()
				return nil, translateDomainError(err)
			}
			if taskAssignedSet[existingTask.ID] == nil {
				taskAssignedSet[existingTask.ID] = make(map[int64]bool)
			}
			for _, u := range matchedAssignees {
				if !taskAssignedSet[existingTask.ID][u.ID] {
					if _, err := s.Insert(&models.TaskAssginee{TaskID: existingTask.ID, UserID: u.ID}); err != nil {
						_ = s.Rollback()
						return nil, translateDomainError(err)
					}
					taskAssignedSet[existingTask.ID][u.ID] = true
				}
			}
			out.Body.UpdatedTasks++
			continue
		}

		var doneAt time.Time
		if done {
			doneAt = now
		}
		t := &models.Task{
			Title:          title,
			Description:    remark,
			ProjectID:      proj.ID,
			Done:           done,
			DoneAt:         doneAt,
			Priority:       priority,
			WorkflowStatus: status,
			ApprovalNote:   remark,
			Assignees:      matchedAssignees,
		}
		if err := t.Create(s, dbUser); err != nil {
			_ = s.Rollback()
			return nil, translateDomainError(err)
		}
		taskByProjTitle[tk] = t
		out.Body.ImportedTasks++
	}

	if err := s.Commit(); err != nil {
		return nil, translateDomainError(err)
	}

	out.Body.CreatedProjects = len(createdKeys)
	out.Body.ReusedProjects = len(reusedKeys)
	for p := range usedProjects {
		out.Body.Projects = append(out.Body.Projects, p)
	}
	sort.Strings(out.Body.Projects)
	return out, nil
}
