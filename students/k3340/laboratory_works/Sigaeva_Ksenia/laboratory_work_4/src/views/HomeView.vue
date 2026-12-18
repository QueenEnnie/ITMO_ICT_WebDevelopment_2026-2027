<script setup>
import { computed, inject, onMounted, ref } from 'vue'
import { all, apiError, formatDate } from '../api'

const notify = inject('notify')
const issues = ref([])
const papers = ref([])
const houses = ref([])
const demands = ref([])
const runs = ref([])
const allocations = ref([])
const loading = ref(false)

const shortages = computed(() =>
  issues.value
    .map((issue) => {
      const issueDemands = demands.value.filter(
        (demand) => demand.issue_id === issue.id,
      )
      const demandIds = new Set(issueDemands.map((demand) => demand.id))
      const need = issueDemands.reduce((sum, demand) => sum + demand.quantity, 0)
      const assigned = allocations.value
        .filter((item) => item.status !== 'cancelled' && demandIds.has(item.demand_id))
        .reduce((sum, item) => sum + item.quantity, 0)
      return {
        id: issue.id,
        title:
          papers.value.find((paper) => paper.id === issue.newspaper_id)?.title ||
          `Газета № ${issue.newspaper_id}`,
        date: issue.issue_date,
        missing: Math.max(0, need - assigned),
      }
    })
    .filter((issue) => issue.missing > 0),
)
const assignedTotal = computed(() =>
  allocations.value
    .filter((item) => item.status !== 'cancelled')
    .reduce((sum, item) => sum + item.quantity, 0),
)
const missingTotal = computed(() =>
  shortages.value.reduce((sum, issue) => sum + issue.missing, 0),
)
const plannedRuns = computed(
  () => runs.value.filter((run) => run.status === 'planned').length,
)
const closedHouses = computed(
  () => houses.value.filter((house) => house.closed_at).length,
)

onMounted(async () => {
  loading.value = true
  try {
    ;[
      issues.value,
      papers.value,
      houses.value,
      demands.value,
      runs.value,
      allocations.value,
    ] = await Promise.all(
      [
        'issues',
        'newspapers',
        'printing-houses',
        'demands',
        'print-runs',
        'allocations',
      ].map(all),
    )
  } catch (error) {
    notify(apiError(error), 'error')
  } finally {
    loading.value = false
  }
})
</script>

<template>
  <h1 class="page-title mb-6">Главная</h1>
  <v-progress-linear v-if="loading" indeterminate color="primary" class="mb-4" />
  <v-row class="mb-5">
    <v-col
      v-for="metric in [
        { label: 'Выпусков без полного распределения', value: shortages.length },
        { label: 'Тиражей в статусе «План»', value: plannedRuns },
        {
          label: 'Назначено / не распределено',
          value: `${assignedTotal} / ${missingTotal}`,
        },
        { label: 'Закрытых типографий', value: closedHouses },
      ]"
      :key="metric.label"
      cols="12"
      sm="6"
      lg="3"
    >
      <v-card class="surface-card metric-card pa-5 h-100">
        <div class="metric-value">{{ metric.value }}</div>
        <div class="muted metric-label">{{ metric.label }}</div>
      </v-card>
    </v-col>
  </v-row>
  <v-card class="surface-card">
    <div class="pa-5 d-flex justify-space-between align-center">
      <h2 class="section-title">Требуют внимания</h2>
      <v-btn to="/distribution" variant="outlined" color="primary">
        К распределению
      </v-btn>
    </div>
    <div v-if="shortages.length" class="table-scroll">
      <table class="data-table">
        <thead>
          <tr>
            <th>Газета</th>
            <th>Дата выпуска</th>
            <th>Не распределено</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="issue in shortages" :key="issue.id">
            <td>{{ issue.title }}</td>
            <td>{{ formatDate(issue.date) }}</td>
            <td class="shortage">{{ issue.missing }}</td>
          </tr>
        </tbody>
      </table>
    </div>
    <div v-else-if="!loading" class="empty-state">Все потребности распределены</div>
  </v-card>
</template>
