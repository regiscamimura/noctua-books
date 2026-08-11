package services

// EXTENSÃO DO FORK (Noctua Books) — arquivo novo, sem alterar nada do upstream.

import (
	"time"

	"xorm.io/xorm"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/datastore"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/uuid"
)

// AccountValuationService represents account valuation service
type AccountValuationService struct {
	ServiceUsingDB
	ServiceUsingUuid
}

// Initialize an account valuation service singleton instance
var (
	AccountValuations = &AccountValuationService{
		ServiceUsingDB: ServiceUsingDB{
			container: datastore.Container,
		},
		ServiceUsingUuid: ServiceUsingUuid{
			container: uuid.Container,
		},
	}
)

// GetAllValuationsByAccountId returns all valuations of an account, newest first
func (s *AccountValuationService) GetAllValuationsByAccountId(c core.Context, uid int64, accountId int64) ([]*models.AccountValuation, error) {
	if uid <= 0 {
		return nil, errs.ErrUserIdInvalid
	}

	if accountId <= 0 {
		return nil, errs.ErrAccountIdInvalid
	}

	var valuations []*models.AccountValuation
	err := s.UserDataDB(uid).NewSession(c).
		Where("uid=? AND deleted=? AND account_id=?", uid, false, accountId).
		OrderBy("valuation_time desc").
		Find(&valuations)

	return valuations, err
}

// GetLatestValuations returns the most recent valuation of every account of the user
func (s *AccountValuationService) GetLatestValuations(c core.Context, uid int64) (map[int64]*models.AccountValuation, error) {
	if uid <= 0 {
		return nil, errs.ErrUserIdInvalid
	}

	var valuations []*models.AccountValuation
	err := s.UserDataDB(uid).NewSession(c).
		Where("uid=? AND deleted=?", uid, false).
		OrderBy("valuation_time asc").
		Find(&valuations)

	if err != nil {
		return nil, err
	}

	// Ascending order means the last write per account wins, which is the
	// newest valuation - no window function needed, and the row count here is
	// tiny (one per account per update).
	latest := make(map[int64]*models.AccountValuation, len(valuations))

	for i := 0; i < len(valuations); i++ {
		latest[valuations[i].AccountId] = valuations[i]
	}

	return latest, nil
}

// CreateValuation saves a new valuation of an account
func (s *AccountValuationService) CreateValuation(c core.Context, valuation *models.AccountValuation) error {
	if valuation.Uid <= 0 {
		return errs.ErrUserIdInvalid
	}

	if valuation.AccountId <= 0 {
		return errs.ErrAccountIdInvalid
	}

	valuation.ValuationId = s.GenerateUuid(uuid.UUID_TYPE_DEFAULT)

	if valuation.ValuationId < 1 {
		return errs.ErrSystemIsBusy
	}

	valuation.Deleted = false
	valuation.CreatedUnixTime = time.Now().Unix()
	valuation.UpdatedUnixTime = time.Now().Unix()

	return s.UserDataDB(valuation.Uid).DoTransaction(c, func(sess *xorm.Session) error {
		_, err := sess.Insert(valuation)
		return err
	})
}

// DeleteValuation soft-deletes an existing valuation
func (s *AccountValuationService) DeleteValuation(c core.Context, uid int64, valuationId int64) error {
	if uid <= 0 {
		return errs.ErrUserIdInvalid
	}

	now := time.Now().Unix()
	updateModel := &models.AccountValuation{
		Deleted:         true,
		DeletedUnixTime: now,
	}

	return s.UserDataDB(uid).DoTransaction(c, func(sess *xorm.Session) error {
		deletedRows, err := sess.ID(valuationId).
			Cols("deleted", "deleted_unix_time").
			Where("uid=? AND deleted=?", uid, false).
			Update(updateModel)

		if err != nil {
			return err
		} else if deletedRows < 1 {
			return errs.ErrAccountNotFound
		}

		return err
	})
}
