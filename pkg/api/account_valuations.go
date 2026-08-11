package api

// EXTENSÃO DO FORK (Noctua Books) — arquivo novo, sem alterar nada do upstream.

import (
	"sort"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/log"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/services"
	"github.com/mayswind/ezbookkeeping/pkg/utils"
)

// AccountValuationsApi represents account valuation api
type AccountValuationsApi struct {
	valuations *services.AccountValuationService
	accounts   *services.AccountService
}

// Initialize an account valuation api singleton instance
var (
	AccountValuations = &AccountValuationsApi{
		valuations: services.AccountValuations,
		accounts:   services.Accounts,
	}
)

// ValuationListHandler returns every valuation recorded for one account
func (a *AccountValuationsApi) ValuationListHandler(c *core.WebContext) (any, *errs.Error) {
	var listReq models.AccountValuationListRequest
	err := c.ShouldBindQuery(&listReq)

	if err != nil {
		log.Warnf(c, "[account_valuations.ValuationListHandler] parse request failed, because %s", err.Error())
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	uid := c.GetCurrentUid()
	valuations, err := a.valuations.GetAllValuationsByAccountId(c, uid, listReq.AccountId)

	if err != nil {
		log.Errorf(c, "[account_valuations.ValuationListHandler] failed to get valuations for account \"id:%d\" of user \"uid:%d\", because %s", listReq.AccountId, uid, err.Error())
		return nil, errs.Or(err, errs.ErrOperationFailed)
	}

	resps := make(models.AccountValuationInfoResponseSlice, len(valuations))

	for i := 0; i < len(valuations); i++ {
		resps[i] = valuations[i].ToAccountValuationInfoResponse()
	}

	sort.Sort(resps)

	return resps, nil
}

// ValuationSummaryHandler returns, for every account that has been valued, its
// latest market value next to the cost basis its transactions add up to.
func (a *AccountValuationsApi) ValuationSummaryHandler(c *core.WebContext) (any, *errs.Error) {
	uid := c.GetCurrentUid()
	latest, err := a.valuations.GetLatestValuations(c, uid)

	if err != nil {
		log.Errorf(c, "[account_valuations.ValuationSummaryHandler] failed to get valuations for user \"uid:%d\", because %s", uid, err.Error())
		return nil, errs.Or(err, errs.ErrOperationFailed)
	}

	accounts, err := a.accounts.GetAllAccountsByUid(c, uid)

	if err != nil {
		log.Errorf(c, "[account_valuations.ValuationSummaryHandler] failed to get accounts for user \"uid:%d\", because %s", uid, err.Error())
		return nil, errs.Or(err, errs.ErrOperationFailed)
	}

	balances := make(map[int64]int64, len(accounts))

	for i := 0; i < len(accounts); i++ {
		balances[accounts[i].AccountId] = accounts[i].Balance
	}

	resps := make([]*models.AccountValuationSummaryResponse, 0, len(latest))

	for accountId, valuation := range latest {
		costBasis := balances[accountId]
		resps = append(resps, &models.AccountValuationSummaryResponse{
			AccountId:      accountId,
			ValuationTime:  valuation.ValuationTime,
			MarketValue:    valuation.MarketValue,
			CostBasis:      costBasis,
			UnrealizedGain: valuation.MarketValue - costBasis,
		})
	}

	sort.Slice(resps, func(i, j int) bool {
		return resps[i].AccountId < resps[j].AccountId
	})

	return resps, nil
}

// ValuationCreateHandler records a new valuation of an account
func (a *AccountValuationsApi) ValuationCreateHandler(c *core.WebContext) (any, *errs.Error) {
	var createReq models.AccountValuationCreateRequest
	err := c.ShouldBindJSON(&createReq)

	if err != nil {
		log.Warnf(c, "[account_valuations.ValuationCreateHandler] parse request failed, because %s", err.Error())
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	uid := c.GetCurrentUid()

	// The account has to belong to the caller; without this check any account
	// id could be valued by anyone.
	account, err := a.accounts.GetAccountByAccountId(c, uid, createReq.AccountId)

	if err != nil {
		log.Errorf(c, "[account_valuations.ValuationCreateHandler] failed to get account \"id:%d\" for user \"uid:%d\", because %s", createReq.AccountId, uid, err.Error())
		return nil, errs.Or(err, errs.ErrOperationFailed)
	}

	valuationTime, err := utils.ParseFromLongDateFirstTime(createReq.ValuationDate, createReq.UtcOffset)

	if err != nil {
		log.Warnf(c, "[account_valuations.ValuationCreateHandler] invalid valuation date \"%s\", because %s", createReq.ValuationDate, err.Error())
		return nil, errs.ErrParameterInvalid
	}

	valuation := &models.AccountValuation{
		Uid:           uid,
		AccountId:     account.AccountId,
		ValuationTime: valuationTime.Unix(),
		MarketValue:   createReq.MarketValue,
		Comment:       createReq.Comment,
	}

	err = a.valuations.CreateValuation(c, valuation)

	if err != nil {
		log.Errorf(c, "[account_valuations.ValuationCreateHandler] failed to create valuation for account \"id:%d\" of user \"uid:%d\", because %s", createReq.AccountId, uid, err.Error())
		return nil, errs.Or(err, errs.ErrOperationFailed)
	}

	log.Infof(c, "[account_valuations.ValuationCreateHandler] user \"uid:%d\" has valued account \"id:%d\" at %d", uid, account.AccountId, valuation.MarketValue)

	return valuation.ToAccountValuationInfoResponse(), nil
}

// ValuationDeleteHandler removes an existing valuation
func (a *AccountValuationsApi) ValuationDeleteHandler(c *core.WebContext) (any, *errs.Error) {
	var deleteReq models.AccountValuationDeleteRequest
	err := c.ShouldBindJSON(&deleteReq)

	if err != nil {
		log.Warnf(c, "[account_valuations.ValuationDeleteHandler] parse request failed, because %s", err.Error())
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	uid := c.GetCurrentUid()
	err = a.valuations.DeleteValuation(c, uid, deleteReq.Id)

	if err != nil {
		log.Errorf(c, "[account_valuations.ValuationDeleteHandler] failed to delete valuation \"id:%d\" for user \"uid:%d\", because %s", deleteReq.Id, uid, err.Error())
		return nil, errs.Or(err, errs.ErrOperationFailed)
	}

	return true, nil
}
