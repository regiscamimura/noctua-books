package api

// EXTENSÃO DO FORK (Noctua Books) — arquivo novo, sem alterar nada do upstream.

import (
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/log"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/services"
	"github.com/mayswind/ezbookkeeping/pkg/utils"
)

const defaultUpcomingDays = 60

// UpcomingTransactionsApi represents the upcoming (scheduled but not yet
// created) transactions api
type UpcomingTransactionsApi struct {
	templates *services.TransactionTemplateService
}

// Initialize an upcoming transactions api singleton instance
var (
	UpcomingTransactions = &UpcomingTransactionsApi{
		templates: services.TransactionTemplates,
	}
)

// UpcomingTransactionListHandler projects scheduled transactions forward
func (a *UpcomingTransactionsApi) UpcomingTransactionListHandler(c *core.WebContext) (any, *errs.Error) {
	var req models.UpcomingTransactionsRequest
	err := c.ShouldBindQuery(&req)

	if err != nil {
		log.Warnf(c, "[upcoming_transactions.UpcomingTransactionListHandler] parse request failed, because %s", err.Error())
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	days := req.Days

	if days <= 0 {
		days = defaultUpcomingDays
	}

	uid := c.GetCurrentUid()
	templates, err := a.templates.GetAllTemplatesByUid(c, uid, models.TRANSACTION_TEMPLATE_TYPE_SCHEDULE)

	if err != nil {
		log.Errorf(c, "[upcoming_transactions.UpcomingTransactionListHandler] failed to get scheduled templates for user \"uid:%d\", because %s", uid, err.Error())
		return nil, errs.Or(err, errs.ErrOperationFailed)
	}

	timezone := time.FixedZone("Client Timezone", int(req.UtcOffset)*60)
	today := time.Now().In(timezone)
	today = time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, timezone)
	limit := today.AddDate(0, 0, days)

	response := &models.UpcomingTransactionsResponse{
		Items: make([]*models.UpcomingTransactionResponse, 0),
	}

	for i := 0; i < len(templates); i++ {
		template := templates[i]

		if template.Hidden || template.ScheduledFrequencyType == models.TRANSACTION_SCHEDULE_FREQUENCY_TYPE_DISABLED {
			continue
		}

		for _, due := range expandSchedule(template, today, limit, timezone) {
			response.Items = append(response.Items, &models.UpcomingTransactionResponse{
				TemplateId: utils.Int64ToString(template.TemplateId),
				Name:       template.Name,
				Type:       template.Type,
				CategoryId: utils.Int64ToString(template.CategoryId),
				AccountId:  utils.Int64ToString(template.AccountId),
				Amount:     template.Amount,
				DueDate:    due.Format("2006-01-02"),
				DaysAhead:  int(due.Sub(today).Hours() / 24),
			})

			if template.Type == models.TRANSACTION_TYPE_INCOME {
				response.TotalIncome += template.Amount
			} else if template.Type == models.TRANSACTION_TYPE_EXPENSE {
				response.TotalExpense += template.Amount
			}
		}
	}

	sort.Slice(response.Items, func(i, j int) bool {
		if response.Items[i].DueDate != response.Items[j].DueDate {
			return response.Items[i].DueDate < response.Items[j].DueDate
		}

		return response.Items[i].Amount > response.Items[j].Amount
	})

	return response, nil
}

// expandSchedule lists the dates a template is due within [from, to).
//
// Mirrors what the scheduler itself does (pkg/services/transactions.go): match
// the weekday or the day of month, and respect the start/end window. A day of
// month beyond the length of a short month simply does not occur, exactly as
// the scheduler behaves.
func expandSchedule(template *models.TransactionTemplate, from time.Time, to time.Time, timezone *time.Location) []time.Time {
	values := make(map[int]bool)

	for _, part := range strings.Split(template.ScheduledFrequency, ",") {
		value, err := strconv.Atoi(strings.TrimSpace(part))

		if err == nil {
			values[value] = true
		}
	}

	if len(values) < 1 {
		return nil
	}

	var start, end time.Time

	if template.ScheduledStartTime != nil {
		start = time.Unix(*template.ScheduledStartTime, 0).In(timezone)
	}

	if template.ScheduledEndTime != nil {
		end = time.Unix(*template.ScheduledEndTime, 0).In(timezone)
	}

	dates := make([]time.Time, 0)

	for day := from; day.Before(to); day = day.AddDate(0, 0, 1) {
		if !start.IsZero() && day.Before(start) {
			continue
		}

		if !end.IsZero() && day.After(end) {
			continue
		}

		matched := false

		if template.ScheduledFrequencyType == models.TRANSACTION_SCHEDULE_FREQUENCY_TYPE_WEEKLY {
			matched = values[int(day.Weekday())]
		} else if template.ScheduledFrequencyType == models.TRANSACTION_SCHEDULE_FREQUENCY_TYPE_MONTHLY {
			matched = values[day.Day()]
		}

		if matched {
			dates = append(dates, day)
		}
	}

	return dates
}
