// EXTENSÃO DO FORK (Noctua Books) — arquivo novo, sem alterar nada do upstream.
//
// Uma transação agendada só passa a existir no dia em que dispara, então não há
// como listar "o que vence" a partir dos lançamentos. O backend projeta as
// ocorrências a partir dos próprios agendamentos, sem gravar nada.

import axios from 'axios';

import type { ApiResponse } from '@/core/api.ts';
import type { ApiResponsePromise } from '@/lib/services.ts';

export interface UpcomingTransaction {
    templateId: string;
    name: string;
    type: number;
    categoryId: string;
    accountId: string;
    amount: number;
    dueDate: string;
    daysAhead: number;
}

export interface UpcomingTransactions {
    items: UpcomingTransaction[];
    totalExpense: number;
    totalIncome: number;
}

export function getUpcomingTransactions(days: number, utcOffset: number): ApiResponsePromise<UpcomingTransactions> {
    return axios.get<ApiResponse<UpcomingTransactions>>(
        `v1/transactions/upcoming.json?days=${days}&utcOffset=${utcOffset}`);
}
