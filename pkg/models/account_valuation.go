package models

// EXTENSÃO DO FORK (Noctua Books) — arquivo novo, sem alterar nada do upstream.
//
// O ezBookkeeping calcula o saldo de uma conta como a soma dos lançamentos, o
// que descreve bem dinheiro em conta mas não um investimento: um CDB ou um FII
// vale hoje algo diferente do que custou, sem que nenhum lançamento tenha
// ocorrido. Registrar essa diferença como receita seria mentir no resultado do
// mês — valorização não é renda até ser realizada.
//
// Por isso a avaliação é um registro à parte, e não uma transação: ela nunca
// entra em receitas ou despesas, apenas no patrimônio.

// AccountValuation represents the market value of an account at a point in time
type AccountValuation struct {
	ValuationId     int64  `xorm:"PK"`
	Uid             int64  `xorm:"INDEX(IDX_account_valuation_uid_deleted_account_id_time) NOT NULL"`
	Deleted         bool   `xorm:"INDEX(IDX_account_valuation_uid_deleted_account_id_time) NOT NULL"`
	AccountId       int64  `xorm:"INDEX(IDX_account_valuation_uid_deleted_account_id_time) NOT NULL"`
	ValuationTime   int64  `xorm:"INDEX(IDX_account_valuation_uid_deleted_account_id_time) NOT NULL"`
	MarketValue     int64  `xorm:"NOT NULL"`
	Comment         string `xorm:"VARCHAR(255) NOT NULL"`
	CreatedUnixTime int64
	UpdatedUnixTime int64
	DeletedUnixTime int64
}

// AccountValuationListRequest represents all parameters of account valuation listing request
type AccountValuationListRequest struct {
	AccountId int64 `form:"account_id,string" binding:"required,min=1"`
}

// AccountValuationCreateRequest represents all parameters of account valuation creation request
type AccountValuationCreateRequest struct {
	AccountId     int64  `json:"accountId,string" binding:"required,min=1"`
	ValuationDate string `json:"valuationDate" binding:"required"`
	MarketValue   int64  `json:"marketValue" binding:"min=-99999999999,max=99999999999"`
	UtcOffset     int16  `json:"utcOffset" binding:"min=-720,max=840"`
	Comment       string `json:"comment" binding:"max=255"`
}

// AccountValuationDeleteRequest represents all parameters of account valuation deleting request
type AccountValuationDeleteRequest struct {
	Id int64 `json:"id,string" binding:"required,min=1"`
}

// AccountValuationInfoResponse represents a viewable account valuation
type AccountValuationInfoResponse struct {
	Id            int64  `json:"id,string"`
	AccountId     int64  `json:"accountId,string"`
	ValuationTime int64  `json:"valuationTime"`
	MarketValue   int64  `json:"marketValue"`
	Comment       string `json:"comment"`
}

// AccountValuationSummaryResponse represents the latest valuation of an account
// alongside the cost basis the transactions add up to, so the caller can show
// how much of the balance is money put in and how much is appreciation.
type AccountValuationSummaryResponse struct {
	AccountId      int64 `json:"accountId,string"`
	ValuationTime  int64 `json:"valuationTime"`
	MarketValue    int64 `json:"marketValue"`
	CostBasis      int64 `json:"costBasis"`
	UnrealizedGain int64 `json:"unrealizedGain"`
}

// ToAccountValuationInfoResponse returns a viewable object according to the database model
func (v *AccountValuation) ToAccountValuationInfoResponse() *AccountValuationInfoResponse {
	return &AccountValuationInfoResponse{
		Id:            v.ValuationId,
		AccountId:     v.AccountId,
		ValuationTime: v.ValuationTime,
		MarketValue:   v.MarketValue,
		Comment:       v.Comment,
	}
}

// AccountValuationInfoResponseSlice represents the slice data structure of AccountValuationInfoResponse
type AccountValuationInfoResponseSlice []*AccountValuationInfoResponse

func (s AccountValuationInfoResponseSlice) Len() int      { return len(s) }
func (s AccountValuationInfoResponseSlice) Swap(i, j int) { s[i], s[j] = s[j], s[i] }
func (s AccountValuationInfoResponseSlice) Less(i, j int) bool {
	return s[i].ValuationTime > s[j].ValuationTime
}
