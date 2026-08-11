package models

// EXTENSÃO DO FORK (Noctua Books) — arquivo novo, sem alterar nada do upstream.
//
// O ezBookkeeping materializa uma transação agendada só no dia em que ela
// dispara, então não existe nada para listar como "contas a pagar": a linha
// ainda não foi criada. Isso deixa o usuário sem saber o que vence na semana,
// que é justamente a pergunta que se faz olhando as finanças.
//
// Aqui as ocorrências futuras são calculadas a partir dos próprios
// agendamentos, sem gravar nada — é uma projeção, não um lançamento.

// UpcomingTransactionsRequest represents the window to project
type UpcomingTransactionsRequest struct {
	Days      int   `form:"days" binding:"min=0,max=1095"`
	UtcOffset int16 `form:"utcOffset" binding:"min=-720,max=840"`
}

// UpcomingTransactionResponse represents one projected occurrence
type UpcomingTransactionResponse struct {
	TemplateId string          `json:"templateId"`
	Name       string          `json:"name"`
	Type       TransactionType `json:"type"`
	CategoryId string          `json:"categoryId"`
	AccountId  string          `json:"accountId"`
	Amount     int64           `json:"amount"`
	DueDate    string          `json:"dueDate"`
	DaysAhead  int             `json:"daysAhead"`
}

// UpcomingTransactionsResponse groups the projection with its totals
type UpcomingTransactionsResponse struct {
	Items        []*UpcomingTransactionResponse `json:"items"`
	TotalExpense int64                          `json:"totalExpense"`
	TotalIncome  int64                          `json:"totalIncome"`
}
