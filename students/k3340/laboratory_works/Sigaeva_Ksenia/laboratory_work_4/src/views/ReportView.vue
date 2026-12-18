<script setup>
import { inject, onMounted, ref } from 'vue'
import { apiError, request } from '../api'

const notify = inject('notify')
const report = ref([])
const loading = ref(false)
const expanded = ref(null)

async function load() {
  loading.value = true
  try {
    report.value = await request('/api/reports/distribution')
  } catch (error) {
    notify(apiError(error), 'error')
  } finally {
    loading.value = false
  }
}
function sentTotal(house) {
  return (house.deliveries || []).reduce((sum, delivery) => sum + delivery.quantity, 0)
}
onMounted(load)
</script>

<template>
  <div class="d-flex justify-space-between align-center flex-wrap ga-3 mb-1">
    <h1 class="page-title">Отчёт по типографиям</h1>
    <v-btn variant="outlined" color="primary" :loading="loading" @click="load">
      Обновить
    </v-btn>
  </div>
  <p class="page-subtitle">
    Напечатано и отправлено по каждой типографии за всё время.
  </p>
  <v-progress-linear v-if="loading" indeterminate color="primary" class="mb-4" />
  <v-card class="surface-card">
    <div v-if="report.length" class="table-scroll">
      <table class="data-table">
        <thead>
          <tr>
            <th>Типография</th>
            <th>Адрес</th>
            <th>Напечатано</th>
            <th>Отправлено</th>
            <th></th>
          </tr>
        </thead>
        <tbody>
          <template v-for="house in report" :key="house.id">
            <tr>
              <td>{{ house.name }}</td>
              <td>{{ house.address }}</td>
              <td>{{ house.total_printed || 0 }}</td>
              <td>{{ sentTotal(house) }}</td>
              <td>
                <v-btn
                  v-if="house.newspapers?.length || house.deliveries?.length"
                  size="small"
                  variant="text"
                  color="primary"
                  @click="expanded = expanded === house.id ? null : house.id"
                >
                  {{ expanded === house.id ? 'Свернуть' : 'Подробнее' }}
                </v-btn>
              </td>
            </tr>
            <tr v-if="expanded === house.id">
              <td colspan="5" class="report-details">
                <v-row>
                  <v-col v-if="house.newspapers?.length" cols="12" md="5">
                    <h2 class="section-title mb-3">По газетам</h2>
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
                          <td>{{ paper.quantity }}</td>
                        </tr>
                      </tbody>
                    </table>
                  </v-col>
                  <v-col v-if="house.deliveries?.length" cols="12" md="7">
                    <h2 class="section-title mb-3">Отправлено по отделениям</h2>
                    <table class="data-table">
                      <thead>
                        <tr>
                          <th>Отделение</th>
                          <th>Газета</th>
                          <th>Экземпляры</th>
                        </tr>
                      </thead>
                      <tbody>
                        <tr v-for="(delivery, index) in house.deliveries" :key="index">
                          <td>№ {{ delivery.number }} · {{ delivery.address }}</td>
                          <td>{{ delivery.title }}</td>
                          <td>{{ delivery.quantity }}</td>
                        </tr>
                      </tbody>
                    </table>
                  </v-col>
                </v-row>
              </td>
            </tr>
          </template>
        </tbody>
      </table>
    </div>
    <div v-else-if="!loading" class="empty-state">Типографий пока нет</div>
  </v-card>
</template>
