// EXTENSÃO DO FORK (Noctua Books) — arquivo novo, sem alterar nada do upstream.
//
// O saldo de uma conta no ezBookkeeping é a soma dos lançamentos, o que
// descreve dinheiro em conta mas não um investimento: um CDB ou um FII vale
// hoje algo diferente do que custou, sem que nenhum lançamento tenha ocorrido.
// A avaliação registra esse valor de mercado sem virar receita.
//
// Usa o axios global já configurado em services.ts (baseURL, timeout,
// interceptors de autenticação), por isso importa 'axios' direto.

import axios from 'axios';

import type { ApiResponse } from '@/core/api.ts';
import type { ApiResponsePromise } from '@/lib/services.ts';

export interface AccountValuationSummary {
    accountId: string;
    valuationTime: number;
    marketValue: number;
    costBasis: number;
    unrealizedGain: number;
}

export interface AccountValuationInfo {
    id: string;
    accountId: string;
    valuationTime: number;
    marketValue: number;
    comment: string;
}

export interface AccountValuationCreateRequest {
    accountId: string;
    valuationDate: string;
    marketValue: number;
    utcOffset: number;
    comment?: string;
}

export function getAccountValuationSummary(): ApiResponsePromise<AccountValuationSummary[]> {
    return axios.get<ApiResponse<AccountValuationSummary[]>>('v1/accounts/valuations/summary.json');
}

export function getAccountValuations(accountId: string): ApiResponsePromise<AccountValuationInfo[]> {
    return axios.get<ApiResponse<AccountValuationInfo[]>>('v1/accounts/valuations/list.json?account_id=' + accountId);
}

export function addAccountValuation(req: AccountValuationCreateRequest): ApiResponsePromise<AccountValuationInfo> {
    return axios.post<ApiResponse<AccountValuationInfo>>('v1/accounts/valuations/add.json', req);
}

export function deleteAccountValuation(id: string): ApiResponsePromise<boolean> {
    return axios.post<ApiResponse<boolean>>('v1/accounts/valuations/delete.json', { id });
}
