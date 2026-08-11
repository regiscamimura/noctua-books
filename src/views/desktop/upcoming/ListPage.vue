<!-- EXTENSÃO DO FORK (Noctua Books) — arquivo novo, sem alterar nada do upstream.

     Contas a pagar: o que já está comprometido e ainda não venceu. Como uma
     transação agendada só existe no dia em que dispara, esta tela projeta as
     ocorrências a partir dos agendamentos — nada aqui está lançado ainda. -->
<template>
    <v-row class="match-height">
        <v-col cols="12">
            <v-card :title="tt('Upcoming Bills')">
                <template #append>
                    <v-select class="ms-2" density="compact" variant="outlined" hide-details
                              style="min-width: 150px"
                              :items="windowOptions" item-title="label" item-value="days"
                              :disabled="loading" v-model="days" @update:model-value="reload"/>
                    <v-btn density="compact" color="default" variant="text" size="24"
                           class="ms-2" :icon="true" :loading="loading" @click="reload">
                        <template #loader>
                            <v-progress-circular indeterminate size="20"/>
                        </template>
                        <v-icon :icon="mdiRefresh" size="24"/>
                    </v-btn>
                </template>

                <v-card-text>
                    <v-row>
                        <v-col cols="12" md="4">
                            <span class="text-subtitle-2">{{ tt('Total to pay') }}</span>
                            <p class="text-h5 text-expense mt-1">{{ formattedExpense }}</p>
                        </v-col>
                        <v-col cols="12" md="4">
                            <span class="text-subtitle-2">{{ tt('Total to receive') }}</span>
                            <p class="text-h5 text-income mt-1">{{ formattedIncome }}</p>
                        </v-col>
                        <v-col cols="12" md="4">
                            <span class="text-subtitle-2">{{ tt('Net') }}</span>
                            <p class="text-h5 mt-1">{{ formattedNet }}</p>
                        </v-col>
                    </v-row>
                </v-card-text>

                <v-divider/>

                <v-table v-if="!loading && items.length > 0">
                    <thead>
                        <tr>
                            <th class="text-start">{{ tt('Due Date') }}</th>
                            <th class="text-start">{{ tt('Description') }}</th>
                            <th class="text-start">{{ tt('Account') }}</th>
                            <th class="text-end">{{ tt('Amount') }}</th>
                        </tr>
                    </thead>
                    <tbody>
                        <tr :key="item.templateId + item.dueDate" v-for="item in items">
                            <td>
                                {{ item.dueDate }}
                                <!-- O que vence esta semana é a informação que se procura
                                     ao abrir a tela, então ganha destaque. -->
                                <v-chip class="ms-2" size="x-small" label
                                        :color="item.daysAhead <= 7 ? 'warning' : 'default'"
                                        v-if="item.daysAhead <= 14">
                                    {{ item.daysAhead === 0 ? tt('Today') : `${item.daysAhead}d` }}
                                </v-chip>
                            </td>
                            <td>{{ item.name }}</td>
                            <td class="text-medium-emphasis">{{ accountName(item.accountId) }}</td>
                            <td class="text-end" :class="item.type === 2 ? 'text-income' : 'text-expense'">
                                {{ formatAmount(item) }}
                            </td>
                        </tr>
                    </tbody>
                </v-table>

                <v-card-text v-else-if="!loading">
                    <span class="text-medium-emphasis">{{ tt('No upcoming bills') }}</span>
                </v-card-text>

                <v-card-text v-else>
                    <v-skeleton-loader type="table-row@6" :loading="true"/>
                </v-card-text>
            </v-card>
        </v-col>
    </v-row>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue';
import { mdiRefresh } from '@mdi/js';

import { useI18n } from '@/locales/helpers.ts';
import { useAccountsStore } from '@/stores/account.ts';
import { parseBigDecimal } from '@/lib/numeral.ts';
import { getUpcomingTransactions, type UpcomingTransaction } from '@/lib/upcoming.ts';

const { tt, formatAmountToLocalizedNumeralsWithCurrency } = useI18n();
const accountsStore = useAccountsStore();

const TRANSACTION_TYPE_INCOME = 2;

const loading = ref<boolean>(true);
const days = ref<number>(60);
const items = ref<UpcomingTransaction[]>([]);
const totalExpense = ref<number>(0);
const totalIncome = ref<number>(0);

const windowOptions = [
    { days: 7, label: tt('Next 7 days') },
    { days: 30, label: tt('Next 30 days') },
    { days: 60, label: tt('Next 60 days') },
    { days: 180, label: tt('Next 6 months') },
    { days: 365, label: tt('Next 12 months') }
];

const defaultCurrency = computed<string>(() => accountsStore.allAccountsMap ? 'BRL' : 'BRL');

const formattedExpense = computed<string>(() => format(totalExpense.value));
const formattedIncome = computed<string>(() => format(totalIncome.value));
const formattedNet = computed<string>(() => format(totalIncome.value - totalExpense.value));

function format(amount: number): string {
    return formatAmountToLocalizedNumeralsWithCurrency(parseBigDecimal(amount), defaultCurrency.value);
}

function accountName(accountId: string): string {
    const account = accountsStore.allAccountsMap ? accountsStore.allAccountsMap[accountId] : undefined;
    return account ? account.name : '';
}

function formatAmount(item: UpcomingTransaction): string {
    const sign = item.type === TRANSACTION_TYPE_INCOME ? '+' : '-';
    const account = accountsStore.allAccountsMap ? accountsStore.allAccountsMap[item.accountId] : undefined;
    return sign + formatAmountToLocalizedNumeralsWithCurrency(parseBigDecimal(item.amount),
        account ? account.currency : defaultCurrency.value);
}

function reload(): void {
    loading.value = true;

    // O fuso é do cliente: "vence hoje" depende de onde o usuário está.
    const utcOffset = -new Date().getTimezoneOffset();

    accountsStore.loadAllAccounts({ force: false }).finally(() => {
        getUpcomingTransactions(days.value, utcOffset).then(response => {
            const result = response.data.result;
            items.value = result?.items ?? [];
            totalExpense.value = result?.totalExpense ?? 0;
            totalIncome.value = result?.totalIncome ?? 0;
            loading.value = false;
        }).catch(() => {
            items.value = [];
            loading.value = false;
        });
    });
}

reload();
</script>
