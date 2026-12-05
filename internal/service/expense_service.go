package service

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/http"
	"sort"
	"strings"
	"time"

	"gorm.io/gorm"

	"yunshanghua/internal/model"
	"yunshanghua/internal/repository"
)

type ExpenseItemDTO struct {
	ID              uint64   `json:"id"`
	ExpenseDate     string   `json:"expense_date"`
	AmountCents     int64    `json:"amount_cents"`
	AmountYuan      string   `json:"amount_yuan"`
	Category        string   `json:"category"`
	CategoryShort   string   `json:"category_short"`
	Remark          string   `json:"remark"`
	SpenderID       uint64   `json:"spender_id"`
	SpenderName     string   `json:"spender_name"`
	CreatorID       uint64   `json:"creator_id"`
	CreatorName     string   `json:"creator_name"`
	Attachments     []string `json:"attachments"`
	HasAttachment   bool     `json:"has_attachment"`
	AttachmentCount int      `json:"attachment_count"`
	CreatedAt       string   `json:"created_at"`
}

type CategoryStatDTO struct {
	Name        string `json:"name"`
	AmountCents int64  `json:"amount_cents"`
	AmountYuan  string `json:"amount_yuan"`
	Percent     int    `json:"percent"`
}

type ExpenseDayGroupDTO struct {
	Date          string           `json:"date"`
	DateLabel     string           `json:"date_label"`
	DayTotalCents int64            `json:"day_total_cents"`
	DayTotalYuan  string           `json:"day_total_yuan"`
	Items         []ExpenseItemDTO `json:"items"`
}

type MonthlyExpensesResponse struct {
	Month            string               `json:"month"`
	TotalAmountCents int64                `json:"total_amount_cents"`
	TotalAmountYuan  string               `json:"total_amount_yuan"`
	RecordCount      int                  `json:"record_count"`
	Categories       []CategoryStatDTO    `json:"categories"`
	Groups           []ExpenseDayGroupDTO `json:"groups"`
}

type CreateExpenseRequest struct {
	ExpenseDate string   `json:"expense_date"`
	AmountCents int64    `json:"amount_cents"`
	AmountYuan  *float64 `json:"amount_yuan"`
	Category    string   `json:"category" binding:"required"`
	Remark      string   `json:"remark" binding:"required"`
	SpenderID   uint64   `json:"spender_id"`
	Attachments []string `json:"attachments"`
}

type UpdateExpenseRequest struct {
	ExpenseDate string   `json:"expense_date"`
	AmountCents int64    `json:"amount_cents"`
	AmountYuan  *float64 `json:"amount_yuan"`
	Category    string   `json:"category" binding:"required"`
	Remark      string   `json:"remark" binding:"required"`
	SpenderID   uint64   `json:"spender_id"`
	Attachments []string `json:"attachments"`
}

type ExpenseService struct {
	expenseRepo repository.ExpenseRepository
	userRepo    repository.UserRepository
	loc         *time.Location
}

func NewExpenseService(
	expenseRepo repository.ExpenseRepository,
	userRepo repository.UserRepository,
	loc *time.Location,
) *ExpenseService {
	if loc == nil {
		loc = time.Local
	}
	return &ExpenseService{
		expenseRepo: expenseRepo,
		userRepo:    userRepo,
		loc:         loc,
	}
}

func (s *ExpenseService) GetMonthlyExpenses(
	ctx context.Context,
	teamID uint64,
	monthStr, category string,
	spenderID *uint64,
) (*MonthlyExpensesResponse, error) {
	now := time.Now().In(s.loc)
	if strings.TrimSpace(monthStr) == "" {
		monthStr = now.Format("2006-01")
	}

	firstOfMonth, err := time.ParseInLocation("2006-01", monthStr, s.loc)
	if err != nil {
		return nil, NewAppError(http.StatusBadRequest, "INVALID_PARAM", "月份格式需为 YYYY-MM，例如 2026-12")
	}
	lastOfMonth := firstOfMonth.AddDate(0, 1, -1)

	// 先查全月数据用于顶部汇总和分类占比，再按筛选返回分组明细
	allMonthExpenses, err := s.expenseRepo.ListByDateRange(ctx, teamID, firstOfMonth, lastOfMonth, "", nil)
	if err != nil {
		return nil, err
	}

	var totalCents int64
	catMap := make(map[string]int64)
	for i := range allMonthExpenses {
		e := &allMonthExpenses[i]
		totalCents += e.AmountCents
		catMap[e.Category] += e.AmountCents
	}

	catStats := make([]CategoryStatDTO, 0, len(catMap))
	for name, cents := range catMap {
		pct := 0
		if totalCents > 0 {
			pct = int(math.Round(float64(cents) * 100 / float64(totalCents)))
		}
		catStats = append(catStats, CategoryStatDTO{
			Name:        name,
			AmountCents: cents,
			AmountYuan:  formatCents(cents),
			Percent:     pct,
		})
	}
	sort.Slice(catStats, func(i, j int) bool {
		if catStats[i].AmountCents != catStats[j].AmountCents {
			return catStats[i].AmountCents > catStats[j].AmountCents
		}
		return catStats[i].Name < catStats[j].Name
	})

	// 按筛选条件组织按日分组列表
	groupOrder := make([]string, 0)
	groupMap := make(map[string]*ExpenseDayGroupDTO)
	for i := range allMonthExpenses {
		e := &allMonthExpenses[i]
		if category != "" && category != "全部" && e.Category != category {
			continue
		}
		if spenderID != nil && *spenderID > 0 && e.SpenderID != *spenderID {
			continue
		}

		dateKey := e.ExpenseDate.Format("2006-01-02")
		grp, exists := groupMap[dateKey]
		if !exists {
			grp = &ExpenseDayGroupDTO{
				Date:      dateKey,
				DateLabel: formatChineseDateWithWeekday(e.ExpenseDate),
				Items:     make([]ExpenseItemDTO, 0),
			}
			groupMap[dateKey] = grp
			groupOrder = append(groupOrder, dateKey)
		}
		grp.DayTotalCents += e.AmountCents
		grp.Items = append(grp.Items, s.toExpenseItemDTO(e))
	}

	groups := make([]ExpenseDayGroupDTO, 0, len(groupOrder))
	for _, key := range groupOrder {
		grp := groupMap[key]
		grp.DayTotalYuan = formatCents(grp.DayTotalCents)
		groups = append(groups, *grp)
	}

	return &MonthlyExpensesResponse{
		Month:            firstOfMonth.Format("2006-01"),
		TotalAmountCents: totalCents,
		TotalAmountYuan:  formatCents(totalCents),
		RecordCount:      len(allMonthExpenses),
		Categories:       catStats,
		Groups:           groups,
	}, nil
}

func (s *ExpenseService) GetExpenseDetail(ctx context.Context, teamID, expenseID uint64) (*ExpenseItemDTO, error) {
	expense, err := s.expenseRepo.FindByIDAndTeam(ctx, expenseID, teamID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	dto := s.toExpenseItemDTO(expense)
	return &dto, nil
}

func (s *ExpenseService) CreateExpense(ctx context.Context, teamID, creatorID uint64, req CreateExpenseRequest) (*ExpenseItemDTO, error) {
	cents, err := resolveAmountCents(req.AmountCents, req.AmountYuan)
	if err != nil {
		return nil, err
	}

	category := strings.TrimSpace(req.Category)
	remark := strings.TrimSpace(req.Remark)
	if category == "" || len([]rune(category)) > 50 {
		return nil, NewAppError(http.StatusBadRequest, "INVALID_PARAM", "消费分类不能为空且不超过 50 字")
	}
	if remark == "" || len([]rune(remark)) > 500 {
		return nil, NewAppError(http.StatusBadRequest, "INVALID_PARAM", "消费事由不能为空且不超过 500 字")
	}

	expenseDate, err := s.parseDateOrToday(req.ExpenseDate)
	if err != nil {
		return nil, err
	}

	spenderID := req.SpenderID
	if spenderID == 0 {
		spenderID = creatorID
	} else {
		if _, err := s.userRepo.FindByIDAndTeam(ctx, spenderID, teamID); err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, NewAppError(http.StatusNotFound, "SPENDER_NOT_FOUND", "经办人不存在或不属于当前团队")
			}
			return nil, err
		}
	}

	if len(req.Attachments) > 9 {
		return nil, NewAppError(http.StatusBadRequest, "INVALID_PARAM", "凭证图片最多上传 9 张")
	}

	attachments := model.StringSlice(req.Attachments)
	if attachments == nil {
		attachments = model.StringSlice{}
	}

	expense := &model.Expense{
		TeamID:      teamID,
		CreatorID:   creatorID,
		SpenderID:   spenderID,
		ExpenseDate: expenseDate,
		AmountCents: cents,
		Category:    category,
		Remark:      remark,
		Attachments: attachments,
	}

	if err := s.expenseRepo.Create(ctx, expense); err != nil {
		return nil, err
	}

	loaded, err := s.expenseRepo.FindByIDAndTeam(ctx, expense.ID, teamID)
	if err != nil {
		return nil, err
	}
	dto := s.toExpenseItemDTO(loaded)
	return &dto, nil
}

func (s *ExpenseService) UpdateExpense(ctx context.Context, teamID, userID, expenseID uint64, req UpdateExpenseRequest) (*ExpenseItemDTO, error) {
	expense, err := s.expenseRepo.FindByIDAndTeam(ctx, expenseID, teamID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if expense.CreatorID != userID && expense.SpenderID != userID {
		return nil, ErrForbidden
	}

	cents, err := resolveAmountCents(req.AmountCents, req.AmountYuan)
	if err != nil {
		return nil, err
	}

	category := strings.TrimSpace(req.Category)
	remark := strings.TrimSpace(req.Remark)
	if category == "" || len([]rune(category)) > 50 {
		return nil, NewAppError(http.StatusBadRequest, "INVALID_PARAM", "消费分类不能为空且不超过 50 字")
	}
	if remark == "" || len([]rune(remark)) > 500 {
		return nil, NewAppError(http.StatusBadRequest, "INVALID_PARAM", "消费事由不能为空且不超过 500 字")
	}

	if strings.TrimSpace(req.ExpenseDate) != "" {
		parsedDate, err := s.parseDateOrToday(req.ExpenseDate)
		if err != nil {
			return nil, err
		}
		expense.ExpenseDate = parsedDate
	}

	if req.SpenderID > 0 {
		if _, err := s.userRepo.FindByIDAndTeam(ctx, req.SpenderID, teamID); err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, NewAppError(http.StatusNotFound, "SPENDER_NOT_FOUND", "经办人不存在或不属于当前团队")
			}
			return nil, err
		}
		expense.SpenderID = req.SpenderID
	}

	if req.Attachments != nil {
		if len(req.Attachments) > 9 {
			return nil, NewAppError(http.StatusBadRequest, "INVALID_PARAM", "凭证图片最多上传 9 张")
		}
		expense.Attachments = model.StringSlice(req.Attachments)
	}

	expense.AmountCents = cents
	expense.Category = category
	expense.Remark = remark

	if err := s.expenseRepo.Update(ctx, expense); err != nil {
		return nil, err
	}

	loaded, err := s.expenseRepo.FindByIDAndTeam(ctx, expense.ID, teamID)
	if err != nil {
		return nil, err
	}
	dto := s.toExpenseItemDTO(loaded)
	return &dto, nil
}

func (s *ExpenseService) DeleteExpense(ctx context.Context, teamID, userID, expenseID uint64) error {
	expense, err := s.expenseRepo.FindByIDAndTeam(ctx, expenseID, teamID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		return err
	}
	if expense.CreatorID != userID && expense.SpenderID != userID {
		return ErrForbidden
	}
	return s.expenseRepo.Delete(ctx, expenseID, teamID)
}

func (s *ExpenseService) parseDateOrToday(dateStr string) (time.Time, error) {
	trimmed := strings.TrimSpace(dateStr)
	if trimmed == "" {
		now := time.Now().In(s.loc)
		return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, s.loc), nil
	}
	parsed, err := time.ParseInLocation("2006-01-02", trimmed, s.loc)
	if err != nil {
		return time.Time{}, NewAppError(http.StatusBadRequest, "INVALID_PARAM", "消费日期格式需为 YYYY-MM-DD")
	}
	return parsed, nil
}

func (s *ExpenseService) toExpenseItemDTO(e *model.Expense) ExpenseItemDTO {
	spenderName := ""
	if e.Spender != nil {
		spenderName = e.Spender.Name
	}
	creatorName := ""
	if e.Creator != nil {
		creatorName = e.Creator.Name
	}

	catShort := "消"
	if runes := []rune(e.Category); len(runes) > 0 {
		catShort = string(runes[0])
	}

	attachments := []string(e.Attachments)
	if attachments == nil {
		attachments = []string{}
	}

	return ExpenseItemDTO{
		ID:              e.ID,
		ExpenseDate:     e.ExpenseDate.Format("2006-01-02"),
		AmountCents:     e.AmountCents,
		AmountYuan:      formatCents(e.AmountCents),
		Category:        e.Category,
		CategoryShort:   catShort,
		Remark:          e.Remark,
		SpenderID:       e.SpenderID,
		SpenderName:     spenderName,
		CreatorID:       e.CreatorID,
		CreatorName:     creatorName,
		Attachments:     attachments,
		HasAttachment:   len(attachments) > 0,
		AttachmentCount: len(attachments),
		CreatedAt:       e.CreatedAt.In(s.loc).Format("2006-01-02 15:04"),
	}
}

func resolveAmountCents(amountCents int64, amountYuan *float64) (int64, error) {
	if amountCents > 0 {
		return amountCents, nil
	}
	if amountYuan != nil && *amountYuan > 0 {
		cents := int64(math.Round(*amountYuan * 100))
		if cents > 0 {
			return cents, nil
		}
	}
	return 0, NewAppError(http.StatusBadRequest, "INVALID_PARAM", "消费金额必须大于 0")
}

func formatCents(cents int64) string {
	return fmt.Sprintf("%.2f", float64(cents)/100.0)
}

var chineseWeekdays = [...]string{"周日", "周一", "周二", "周三", "周四", "周五", "周六"}

func formatChineseDateWithWeekday(d time.Time) string {
	return fmt.Sprintf("%d月%d日 · %s", int(d.Month()), d.Day(), chineseWeekdays[d.Weekday()])
}
