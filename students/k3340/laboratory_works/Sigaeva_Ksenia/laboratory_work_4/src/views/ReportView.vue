<script setup>
import { inject, onMounted, ref } from 'vue'
import { apiError, request } from '../api'

const notify = inject('notify')
const report = ref([])
const loading = ref(false)

async function load() {
  loading.value = true
  try {
    report.value = await request('/api/reports/distribution')
  } catch (e) {
    notify(apiError(e), 'error')
  } finally {
    loading.value = false
  }
}
onMounted(load)
</script>

<template>
  <div class="eyebrow">СВОДКА ЗА ВСЁ ВРЕМЯ</div>
  <div class="d-flex justify-space-between align-center flex-wrap ga-3 mb-1">
    <h1 class="page-title">Отчёт по типографиям</h1>
    <v-btn
      color="primary"
      variant="tonal"
      prepend-icon="mdi-refresh"
      :loading="loading"
      @click="load"
    >
      Обновить
    </v-btn>
  </div>
  <p class="page-subtitle">
    Напечатанные экземпляры по названиям газет и фактические отправки в почтовые
    отделения.
  </p>
  <v-progress-linear v-if="loading" indeterminate color="primary" class="mb-4" />
  <v-card v-for="house in report" :key="house.id" class="surface-card pa-6 mb-5">
    <div class="d-flex justify-space-between align-center flex-wrap ga-2 mb-5">
      <div>
        <div class="eyebrow">ТИПОГРАФИЯ № {{ house.id }}</div>
        <h2 class="section-title">{{ house.name }}</h2>
        <div class="muted mt-1">{{ house.address }}</div>
      </div>
      <v-chip size="large" color="primary" variant="tonal">
        Всего напечатано: {{ house.total_printed }}
      </v-chip>
    </div>
    <v-row>
      <v-col cols="12" md="5">
        <h3 class="section-title mb-3" style="font-size: 16px">По газетам</h3>
        <div v-if="house.newspapers?.length" class="table-scroll">
          <table class="data-table">
            <thead>
              <tr>
                <th>Газета</th>
                <th>Экземпляры</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="paper in house.newspapers" :key="paper.newspaper_id">
                <td>{{ paper.title }}</td>
                <td class="mono">{{ paper.quantity }}</td>
              </tr>
            </tbody>
          </table>
        </div>
        <p v-else class="muted">Напечатанных тиражей нет.</p>
      </v-col>
      <v-col cols="12" md="7">
        <h3 class="section-title mb-3" style="font-size: 16px">
          Отправлено по отделениям
        </h3>
        <div v-if="house.deliveries?.length" class="table-scroll">
          <table class="data-table">
            <thead>
              <tr>
                <th>Почта</th>
                <th>Газета</th>
                <th>Экземпляры</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="(delivery, index) in house.deliveries" :key="index">
                <td>
                  № {{ delivery.number }}
                  <div class="muted">{{ delivery.address }}</div>
                </td>
                <td>{{ delivery.title }}</td>
                <td class="mono">{{ delivery.quantity }}</td>
              </tr>
            </tbody>
          </table>
        </div>
        <p v-else class="muted">Отправок пока нет.</p>
      </v-col>
    </v-row>
  </v-card>
  <v-card v-if="!loading && !report.length" class="surface-card empty-state">
    <v-icon icon="mdi-file-chart-outline" size="42" />
    <p>Типографий пока нет, отчёт пуст.</p>
  </v-card>
</template>
