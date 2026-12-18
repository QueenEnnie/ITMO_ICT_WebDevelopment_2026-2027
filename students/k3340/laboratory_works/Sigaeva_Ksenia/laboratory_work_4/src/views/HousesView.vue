<script setup>
import { computed, inject, nextTick, onMounted, reactive, ref, watch } from 'vue'
import { all, apiError, auth, create, formatDate, list, request, update } from '../api'

const notify = inject('notify')
const houses = ref([])
const allHouses = ref([])
const issues = ref([])
const papers = ref([])
const selected = ref(null)
const detail = ref(null)
const detailSection = ref(null)
const page = ref(1)
const loading = ref(false)
const saving = ref(false)
const houseDialog = ref(false)
const runDialog = ref(false)
const closeDialog = ref(false)
const editing = ref(false)
const plan = ref(null)
const targetId = ref(null)
const houseForm = reactive({ name: '', address: '' })
const runForm = reactive({ issue_id: null, quantity: null })
const activeTargets = computed(() =>
  allHouses.value
    .filter((house) => !house.closed_at && house.id !== selected.value?.id)
    .map((house) => ({ title: `${house.name} · ${house.address}`, value: house.id })),
)
const issueOptions = computed(() =>
  issues.value.map((issue) => ({
    title: `${papers.value.find((paper) => paper.id === issue.newspaper_id)?.title || 'Газета'} · ${formatDate(issue.issue_date)}`,
    value: issue.id,
  })),
)

async function load() {
  loading.value = true
  try {
    const [result, everyHouse, issueList, paperList] = await Promise.all([
      list('printing-houses', page.value),
      all('printing-houses'),
      all('issues'),
      all('newspapers'),
    ])
    houses.value = result.items
    allHouses.value = everyHouse
    issues.value = issueList
    papers.value = paperList
    if (selected.value) await selectHouse(selected.value.id)
  } catch (e) {
    notify(apiError(e), 'error')
  } finally {
    loading.value = false
  }
}
watch(page, load)
onMounted(load)

async function selectHouse(id, scrollToDetail = false) {
  try {
    detail.value = await request(`/api/printing-houses/${id}/details`)
    selected.value = detail.value
    if (scrollToDetail) {
      await nextTick()
      detailSection.value?.scrollIntoView({ behavior: 'smooth', block: 'start' })
    }
  } catch (e) {
    notify(apiError(e), 'error')
  }
}

function openHouse(house = null) {
  editing.value = Boolean(house)
  Object.assign(
    houseForm,
    house ? { name: house.name, address: house.address } : { name: '', address: '' },
  )
  houseDialog.value = true
}

async function saveHouse() {
  saving.value = true
  try {
    const result = editing.value
      ? await update('printing-houses', selected.value.id, houseForm)
      : await create('printing-houses', houseForm)
    houseDialog.value = false
    await load()
    await selectHouse(result.id)
    notify(editing.value ? 'Типография обновлена' : 'Типография добавлена')
  } catch (e) {
    notify(apiError(e), 'error')
  } finally {
    saving.value = false
  }
}

async function addRun() {
  saving.value = true
  try {
    await create('print-runs', {
      issue_id: runForm.issue_id,
      printing_house_id: selected.value.id,
      quantity: Number(runForm.quantity),
    })
    runDialog.value = false
    runForm.issue_id = null
    runForm.quantity = null
    await selectHouse(selected.value.id)
    notify('Тираж запланирован')
  } catch (e) {
    notify(apiError(e), 'error')
  } finally {
    saving.value = false
  }
}

async function complete(run) {
  try {
    await request(`/api/print-runs/${run.id}/complete`, { method: 'POST' })
    await selectHouse(selected.value.id)
    notify('Тираж напечатан')
  } catch (e) {
    notify(apiError(e), 'error')
  }
}

async function openClosure() {
  try {
    plan.value = await request(`/api/printing-houses/${selected.value.id}/closure-plan`)
    targetId.value = null
    closeDialog.value = true
  } catch (e) {
    notify(apiError(e), 'error')
  }
}

async function closeHouse() {
  saving.value = true
  try {
    await request(`/api/printing-houses/${selected.value.id}/close`, {
      method: 'POST',
      body: { target_id: targetId.value },
    })
    closeDialog.value = false
    await load()
    notify('Типография закрыта, плановые тиражи перенесены')
  } catch (e) {
    notify(apiError(e), 'error')
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <div class="d-flex justify-space-between align-center flex-wrap ga-3 mb-1">
    <h1 class="page-title">Типографии и тиражи</h1>
    <v-btn
      v-if="auth.user?.role === 'operator'"
      color="primary"
      prepend-icon="mdi-plus"
      @click="openHouse()"
    >
      Добавить типографию
    </v-btn>
  </div>
  <p class="page-subtitle">
    Выберите типографию из списка для просмотра тиражей, планирования печати и переноса
    при закрытии.
  </p>
  <v-row>
    <v-col cols="12">
      <v-card class="surface-card">
        <div class="pa-5"><h2 class="section-title">Типографии</h2></div>
        <v-progress-linear v-if="loading" indeterminate color="primary" />
        <v-list v-if="houses.length" lines="two">
          <v-list-item
            v-for="house in houses"
            :key="house.id"
            :title="house.name"
            :subtitle="house.address"
            @click="selectHouse(house.id, true)"
          >
            <template #append>
              <v-chip
                size="x-small"
                :class="house.closed_at ? 'closed-chip' : 'neutral-chip'"
              >
                {{ house.closed_at ? 'Закрыта' : 'Работает' }}
              </v-chip>
            </template>
          </v-list-item>
        </v-list>
        <div v-else-if="!loading" class="empty-state">Типографий пока нет</div>
        <div class="pa-4 d-flex justify-space-between">
          <v-btn variant="outlined" :disabled="page === 1" @click="page--">Назад</v-btn>
          <v-btn variant="outlined" :disabled="houses.length < 20" @click="page++">
            Далее
          </v-btn>
        </div>
      </v-card>
    </v-col>
    <v-col v-if="detail" cols="12">
      <section ref="detailSection">
        <v-card class="surface-card pa-6">
          <div class="eyebrow">КАРТОЧКА ТИПОГРАФИИ</div>
          <div class="d-flex justify-space-between flex-wrap ga-2">
            <h2 class="section-title">{{ detail.name }}</h2>
            <v-chip :class="detail.closed_at ? 'closed-chip' : 'neutral-chip'">
              {{ detail.closed_at ? 'Закрыта' : 'Действует' }}
            </v-chip>
          </div>
          <p class="muted mt-2">{{ detail.address }}</p>
          <div v-if="auth.user?.role === 'operator'" class="page-actions my-5">
            <v-btn
              size="small"
              variant="tonal"
              color="primary"
              @click="openHouse(detail)"
            >
              Изменить
            </v-btn>
            <v-btn
              v-if="!detail.closed_at"
              size="small"
              color="primary"
              @click="runDialog = true"
            >
              Запланировать тираж
            </v-btn>
            <v-btn
              v-if="!detail.closed_at"
              size="small"
              color="error"
              variant="tonal"
              @click="openClosure"
            >
              Закрыть
            </v-btn>
          </div>
          <v-divider class="mb-4" />
          <h3 class="section-title mb-3" style="font-size: 17px">Тиражи</h3>
          <div v-if="detail.print_runs?.length" class="table-scroll">
            <table class="data-table">
              <thead>
                <tr>
                  <th>Газета и дата</th>
                  <th>Экземпляры</th>
                  <th>Статус</th>
                  <th></th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="run in detail.print_runs" :key="run.id">
                  <td>
                    <strong>{{ run.newspaper }}</strong>
                    <div class="muted">{{ formatDate(run.issue_date) }}</div>
                  </td>
                  <td class="mono">{{ run.quantity }}</td>
                  <td>
                    <v-chip
                      size="x-small"
                      :color="
                        run.status === 'printed'
                          ? 'primary'
                          : run.status === 'cancelled'
                            ? 'error'
                            : 'secondary'
                      "
                      variant="tonal"
                    >
                      {{
                        run.status === 'printed'
                          ? 'Напечатан'
                          : run.status === 'cancelled'
                            ? 'Отменён'
                            : 'План'
                      }}
                    </v-chip>
                  </td>
                  <td>
                    <v-btn
                      v-if="
                        auth.user?.role === 'operator' &&
                        run.status === 'planned' &&
                        !detail.closed_at
                      "
                      size="small"
                      variant="text"
                      color="primary"
                      @click="complete(run)"
                    >
                      Готово
                    </v-btn>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
          <p v-else class="muted">Тиражей пока нет.</p>
        </v-card>
      </section>
    </v-col>
  </v-row>
  <v-dialog v-model="houseDialog" max-width="520">
    <v-card class="pa-6">
      <h2 class="section-title mb-5">
        {{ editing ? 'Изменить типографию' : 'Новая типография' }}
      </h2>
      <v-form @submit.prevent="saveHouse">
        <v-text-field
          v-model="houseForm.name"
          label="Название"
          variant="outlined"
          required
        />
        <v-text-field
          v-model="houseForm.address"
          label="Адрес"
          variant="outlined"
          required
        />
        <div class="d-flex justify-end ga-2">
          <v-btn variant="text" @click="houseDialog = false">Отмена</v-btn>
          <v-btn type="submit" color="primary" :loading="saving">Сохранить</v-btn>
        </div>
      </v-form>
    </v-card>
  </v-dialog>
  <v-dialog v-model="runDialog" max-width="520">
    <v-card class="pa-6">
      <h2 class="section-title mb-5">Запланировать тираж</h2>
      <v-form @submit.prevent="addRun">
        <v-select
          v-model="runForm.issue_id"
          :items="issueOptions"
          label="Выпуск"
          variant="outlined"
          required
        />
        <v-text-field
          v-model.number="runForm.quantity"
          label="Количество экземпляров"
          type="number"
          min="1"
          variant="outlined"
          required
        />
        <div class="d-flex justify-end ga-2">
          <v-btn variant="text" @click="runDialog = false">Отмена</v-btn>
          <v-btn type="submit" color="primary" :loading="saving">Создать тираж</v-btn>
        </div>
      </v-form>
    </v-card>
  </v-dialog>
  <v-dialog v-model="closeDialog" max-width="570">
    <v-card class="pa-6">
      <div class="eyebrow">ПЕРЕНОС ТИРАЖЕЙ</div>
      <h2 class="section-title mb-4">Закрыть «{{ selected?.name }}»</h2>
      <p class="muted">
        Плановые тиражи будут перенесены в одну действующую типографию. Напечатанные
        тиражи и история отправок сохранятся.
      </p>
      <v-alert
        v-if="plan?.pending_deliveries"
        type="warning"
        variant="tonal"
        class="mb-4"
      >
        Есть {{ plan.pending_deliveries }} неотправленных распределений напечатанных
        тиражей. Сначала завершите их отправку.
      </v-alert>
      <div v-if="plan?.planned_runs?.length" class="mb-4">
        <strong>К переносу:</strong>
        <div v-for="run in plan.planned_runs" :key="run.id" class="py-2 border-b">
          {{ run.newspaper }} · {{ run.quantity }} экз.
        </div>
      </div>
      <p v-else class="muted">Плановых тиражей нет.</p>
      <v-select
        v-model="targetId"
        :items="activeTargets"
        label="Типография для переноса"
        variant="outlined"
      />
      <div class="d-flex justify-end ga-2">
        <v-btn variant="text" @click="closeDialog = false">Отмена</v-btn>
        <v-btn
          color="error"
          :disabled="!targetId || plan?.pending_deliveries > 0"
          :loading="saving"
          @click="closeHouse"
        >
          Подтвердить закрытие
        </v-btn>
      </div>
    </v-card>
  </v-dialog>
</template>
