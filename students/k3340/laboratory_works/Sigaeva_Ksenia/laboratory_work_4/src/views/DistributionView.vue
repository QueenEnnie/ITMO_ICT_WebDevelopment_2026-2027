<script setup>
import { computed, inject, onMounted, reactive, ref } from 'vue'
import { all, apiError, auth, create, formatDate, request } from '../api'

const notify = inject('notify')
const issues = ref([])
const papers = ref([])
const houses = ref([])
const offices = ref([])
const demands = ref([])
const runs = ref([])
const allocations = ref([])
const issueId = ref(null)
const loading = ref(false)
const saving = ref(false)
const dialog = ref(false)
const form = reactive({ print_run_id: null, demand_id: null, quantity: null })
const issueOptions = computed(() =>
  issues.value.map((issue) => ({
    title: `${paperName(issue.newspaper_id)} · ${formatDate(issue.issue_date)}`,
    value: issue.id,
  })),
)
const currentDemands = computed(() =>
  demands.value.filter((demand) => demand.issue_id === issueId.value),
)
const currentRuns = computed(() =>
  runs.value.filter(
    (run) => run.issue_id === issueId.value && run.status !== 'cancelled',
  ),
)
const currentAllocations = computed(() =>
  allocations.value.filter(
    (item) =>
      item.status !== 'cancelled' &&
      currentRuns.value.some((run) => run.id === item.print_run_id),
  ),
)
const totalDemand = computed(() =>
  currentDemands.value.reduce((sum, item) => sum + item.quantity, 0),
)
const totalAssigned = computed(() =>
  currentAllocations.value.reduce((sum, item) => sum + item.quantity, 0),
)
const runOptions = computed(() =>
  currentRuns.value
    .filter((run) => run.status === 'planned' && runRemaining(run.id) > 0)
    .map((run) => ({
      title: `${houseName(run.printing_house_id)} · остаток ${runRemaining(run.id)} экз.`,
      value: run.id,
    })),
)
const demandOptions = computed(() =>
  currentDemands.value
    .filter((demand) => demandRemaining(demand.id) > 0)
    .map((demand) => ({
      title: `${officeLabel(demand.post_office_id)} · остаток ${demandRemaining(demand.id)} экз.`,
      value: demand.id,
    })),
)

function paperName(id) {
  return papers.value.find((item) => item.id === id)?.title || `Газета № ${id}`
}
function houseName(id) {
  return houses.value.find((item) => item.id === id)?.name || `Типография № ${id}`
}
function officeNumber(id) {
  return offices.value.find((item) => item.id === id)?.number || id
}
function officeLabel(id) {
  const number = String(officeNumber(id))
  return /^(№|Отделение\b)/i.test(number) ? number : `№ ${number}`
}
function runRemaining(id) {
  return (
    (runs.value.find((item) => item.id === id)?.quantity || 0) -
    allocations.value
      .filter((item) => item.print_run_id === id)
      .reduce((sum, item) => sum + item.quantity, 0)
  )
}
function demandRemaining(id) {
  return (
    (demands.value.find((item) => item.id === id)?.quantity || 0) -
    allocations.value
      .filter((item) => item.demand_id === id)
      .reduce((sum, item) => sum + item.quantity, 0)
  )
}
function demandOffice(id) {
  return officeLabel(demands.value.find((item) => item.id === id)?.post_office_id)
}
function allocationHouse(id) {
  return houseName(runs.value.find((item) => item.id === id)?.printing_house_id)
}

async function load() {
  loading.value = true
  try {
    const [i, p, h, o, d, r, a] = await Promise.all(
      [
        'issues',
        'newspapers',
        'printing-houses',
        'post-offices',
        'demands',
        'print-runs',
        'allocations',
      ].map(all),
    )
    issues.value = i
    papers.value = p
    houses.value = h
    offices.value = o
    demands.value = d
    runs.value = r
    allocations.value = a
    if (!issueId.value && i.length) issueId.value = i[0].id
  } catch (e) {
    notify(apiError(e), 'error')
  } finally {
    loading.value = false
  }
}
onMounted(load)

async function addAllocation() {
  saving.value = true
  try {
    await create('allocations', {
      print_run_id: form.print_run_id,
      demand_id: form.demand_id,
      quantity: Number(form.quantity),
    })
    dialog.value = false
    Object.assign(form, { print_run_id: null, demand_id: null, quantity: null })
    await load()
    notify('Экземпляры назначены отделению')
  } catch (e) {
    notify(apiError(e), 'error')
  } finally {
    saving.value = false
  }
}

async function dispatch(allocation) {
  try {
    await request(`/api/allocations/${allocation.id}/dispatch`, { method: 'POST' })
    await load()
    notify('Отправка зафиксирована')
  } catch (e) {
    notify(apiError(e), 'error')
  }
}
</script>

<template>
  <h1 class="page-title">Распределение выпусков</h1>
  <p class="page-subtitle">
    Выберите выпуск, затем назначьте экземпляры из тиражей отделениям.
  </p>
  <div class="d-flex align-center flex-wrap ga-3 mb-4">
    <v-select
      v-model="issueId"
      :items="issueOptions"
      label="Выпуск газеты"
      variant="outlined"
      density="comfortable"
      style="max-width: 500px; min-width: 260px"
      hide-details
    />
    <v-btn
      v-if="auth.user?.role === 'operator'"
      color="primary"
      prepend-icon="mdi-plus"
      :disabled="!issueId || !runOptions.length || !demandOptions.length"
      @click="dialog = true"
    >
      Назначить экземпляры
    </v-btn>
  </div>
  <v-progress-linear v-if="loading" indeterminate color="primary" class="mb-4" />
  <template v-if="issueId">
    <v-row class="mb-3">
      <v-col cols="12" sm="4">
        <v-card class="surface-card metric-card pa-5">
          <div class="muted">Потребность</div>
          <div class="metric-value mt-3">
            {{ totalDemand }}
            <span style="font-size: 15px">экз.</span>
          </div>
        </v-card>
      </v-col>
      <v-col cols="12" sm="4">
        <v-card class="surface-card metric-card pa-5">
          <div class="muted">Назначено</div>
          <div class="metric-value mt-3">
            {{ totalAssigned }}
            <span style="font-size: 15px">экз.</span>
          </div>
        </v-card>
      </v-col>
      <v-col cols="12" sm="4">
        <v-card class="surface-card metric-card pa-5">
          <div class="muted">Не распределено</div>
          <div
            class="metric-value mt-3"
            :class="{ shortage: totalDemand > totalAssigned }"
          >
            {{ Math.max(0, totalDemand - totalAssigned) }}
            <span style="font-size: 15px">экз.</span>
          </div>
        </v-card>
      </v-col>
    </v-row>
    <v-row>
      <v-col cols="12" lg="6">
        <v-card class="surface-card mb-5">
          <div class="pa-5"><h2 class="section-title">Потребности отделений</h2></div>
          <div v-if="currentDemands.length" class="table-scroll">
            <table class="data-table">
              <thead>
                <tr>
                  <th>Отделение</th>
                  <th>Нужно</th>
                  <th>Не хватает</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="demand in currentDemands" :key="demand.id">
                  <td>{{ officeLabel(demand.post_office_id) }}</td>
                  <td>{{ demand.quantity }}</td>
                  <td :class="{ shortage: demandRemaining(demand.id) > 0 }">
                    {{ demandRemaining(demand.id) }}
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
          <div v-else class="empty-state">Потребностей по выпуску нет</div>
        </v-card>
        <v-card class="surface-card">
          <div class="pa-5"><h2 class="section-title">Тиражи</h2></div>
          <div v-if="currentRuns.length" class="table-scroll">
            <table class="data-table">
              <thead>
                <tr>
                  <th>Типография</th>
                  <th>№ тиража</th>
                  <th>Тираж</th>
                  <th>Свободно</th>
                  <th>Статус</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="run in currentRuns" :key="run.id">
                  <td>{{ houseName(run.printing_house_id) }}</td>
                  <td>{{ run.id }}</td>
                  <td>{{ run.quantity }}</td>
                  <td>{{ runRemaining(run.id) }}</td>
                  <td>
                    <span class="neutral-badge">
                      {{ run.status === 'printed' ? 'Напечатан' : 'План' }}
                    </span>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
          <div v-else class="empty-state">Тиражей по выпуску нет</div>
        </v-card>
      </v-col>
      <v-col cols="12" lg="6">
        <v-card class="surface-card">
          <div class="pa-5"><h2 class="section-title">Назначения и отправка</h2></div>
          <div v-if="currentAllocations.length" class="table-scroll">
            <table class="data-table">
              <thead>
                <tr>
                  <th>Типография</th>
                  <th>Отделение</th>
                  <th>Кол-во</th>
                  <th>Статус</th>
                  <th></th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="allocation in currentAllocations" :key="allocation.id">
                  <td>
                    {{ allocationHouse(allocation.print_run_id) }} · №
                    {{ allocation.print_run_id }}
                  </td>
                  <td>{{ demandOffice(allocation.demand_id) }}</td>
                  <td>{{ allocation.quantity }}</td>
                  <td>
                    <v-chip
                      size="x-small"
                      :class="
                        allocation.status === 'dispatched'
                          ? 'sent-chip'
                          : 'neutral-chip'
                      "
                    >
                      {{ allocation.status === 'dispatched' ? 'Отправлено' : 'План' }}
                    </v-chip>
                  </td>
                  <td>
                    <v-btn
                      v-if="
                        auth.user?.role === 'operator' &&
                        allocation.status === 'planned' &&
                        runs.find((run) => run.id === allocation.print_run_id)
                          ?.status === 'printed'
                      "
                      size="small"
                      variant="text"
                      color="primary"
                      @click="dispatch(allocation)"
                    >
                      Отправить
                    </v-btn>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
          <div v-else class="empty-state">Экземпляры ещё не распределены</div>
        </v-card>
      </v-col>
    </v-row>
  </template>
  <v-card v-else class="surface-card empty-state">
    Сначала создайте выпуск газеты
  </v-card>
  <v-dialog v-model="dialog" max-width="550">
    <v-card class="pa-6">
      <h2 class="section-title mb-2">Назначить экземпляры</h2>
      <p class="muted mb-5">
        Выберите плановый тираж и потребность этого же выпуска. Если направление уже
        запланировано, количество добавится к нему.
      </p>
      <v-form @submit.prevent="addAllocation">
        <v-select
          v-model="form.print_run_id"
          :items="runOptions"
          label="Тираж типографии"
          variant="outlined"
          required
        />
        <v-select
          v-model="form.demand_id"
          :items="demandOptions"
          label="Почтовое отделение"
          variant="outlined"
          required
        />
        <v-text-field
          v-model.number="form.quantity"
          label="Количество экземпляров"
          type="number"
          min="1"
          variant="outlined"
          required
        />
        <div class="d-flex justify-end ga-2">
          <v-btn variant="text" @click="dialog = false">Отмена</v-btn>
          <v-btn type="submit" color="primary" :loading="saving">Назначить</v-btn>
        </div>
      </v-form>
    </v-card>
  </v-dialog>
</template>
