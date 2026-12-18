<script setup>
import { computed, inject, nextTick, onMounted, reactive, ref, watch } from 'vue'
import { all, apiError, auth, create, formatDate, list, update } from '../api'

const notify = inject('notify')
const offices = ref([])
const demands = ref([])
const issues = ref([])
const papers = ref([])
const selected = ref(null)
const detailSection = ref(null)
const page = ref(1)
const loading = ref(false)
const saving = ref(false)
const officeDialog = ref(false)
const demandDialog = ref(false)
const editing = ref(false)
const officeForm = reactive({ number: '', address: '', is_active: true })
const demandForm = reactive({ issue_id: null, quantity: null })
const officeDemands = computed(() =>
  demands.value.filter((demand) => demand.post_office_id === selected.value?.id),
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
    const [result, demandList, issueList, paperList] = await Promise.all([
      list('post-offices', page.value),
      all('demands'),
      all('issues'),
      all('newspapers'),
    ])
    offices.value = result.items
    demands.value = demandList
    issues.value = issueList
    papers.value = paperList
    if (selected.value)
      selected.value =
        offices.value.find((office) => office.id === selected.value.id) ||
        selected.value
  } catch (e) {
    notify(apiError(e), 'error')
  } finally {
    loading.value = false
  }
}
watch(page, load)
onMounted(load)

function issueName(issueId) {
  const issue = issues.value.find((item) => item.id === issueId)
  if (!issue) return `Выпуск № ${issueId}`
  return `${papers.value.find((paper) => paper.id === issue.newspaper_id)?.title || 'Газета'} · ${formatDate(issue.issue_date)}`
}

async function selectOffice(office) {
  selected.value = office
  await nextTick()
  detailSection.value?.scrollIntoView({ behavior: 'smooth', block: 'start' })
}

function openOffice(office = null) {
  editing.value = Boolean(office)
  Object.assign(
    officeForm,
    office
      ? { number: office.number, address: office.address, is_active: office.is_active }
      : { number: '', address: '', is_active: true },
  )
  officeDialog.value = true
}

async function saveOffice() {
  saving.value = true
  try {
    const result = editing.value
      ? await update('post-offices', selected.value.id, officeForm)
      : await create('post-offices', officeForm)
    selected.value = result
    officeDialog.value = false
    await load()
    notify(editing.value ? 'Отделение обновлено' : 'Отделение добавлено')
  } catch (e) {
    notify(apiError(e), 'error')
  } finally {
    saving.value = false
  }
}

async function addDemand() {
  saving.value = true
  try {
    await create('demands', {
      issue_id: demandForm.issue_id,
      post_office_id: selected.value.id,
      quantity: Number(demandForm.quantity),
    })
    demandDialog.value = false
    demandForm.issue_id = null
    demandForm.quantity = null
    await load()
    notify('Потребность добавлена')
  } catch (e) {
    notify(apiError(e), 'error')
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <div class="d-flex justify-space-between align-center flex-wrap ga-3 mb-1">
    <h1 class="page-title">Почтовые отделения</h1>
    <v-btn
      v-if="auth.user?.role === 'operator'"
      color="primary"
      prepend-icon="mdi-plus"
      @click="openOffice()"
    >
      Добавить отделение
    </v-btn>
  </div>
  <p class="page-subtitle">
    Выберите отделение из списка, чтобы посмотреть адрес и потребность в экземплярах.
  </p>
  <v-row>
    <v-col cols="12">
      <v-card class="surface-card">
        <div class="pa-5"><h2 class="section-title">Отделения</h2></div>
        <v-progress-linear v-if="loading" indeterminate color="primary" />
        <v-list v-if="offices.length" lines="two">
          <v-list-item
            v-for="office in offices"
            :key="office.id"
            :title="`Отделение № ${office.number}`"
            :subtitle="office.address"
            @click="selectOffice(office)"
          >
            <template #append>
              <v-chip
                v-if="!office.is_active"
                color="error"
                variant="tonal"
                size="x-small"
              >
                Неактивно
              </v-chip>
            </template>
          </v-list-item>
        </v-list>
        <div v-else-if="!loading" class="empty-state">Отделений пока нет</div>
        <div class="pa-4 d-flex justify-space-between">
          <v-btn variant="outlined" :disabled="page === 1" @click="page--">Назад</v-btn>
          <v-btn variant="outlined" :disabled="offices.length < 20" @click="page++">
            Далее
          </v-btn>
        </div>
      </v-card>
    </v-col>
    <v-col v-if="selected" cols="12">
      <section ref="detailSection">
        <v-card class="surface-card pa-6">
          <div class="eyebrow">КАРТОЧКА ОТДЕЛЕНИЯ</div>
          <h2 class="section-title">Отделение № {{ selected.number }}</h2>
          <p class="muted mt-2">{{ selected.address }}</p>
          <div v-if="auth.user?.role === 'operator'" class="page-actions my-5">
            <v-btn color="primary" variant="tonal" @click="openOffice(selected)">
              Изменить
            </v-btn>
            <v-btn color="primary" @click="demandDialog = true">
              Задать потребность
            </v-btn>
          </div>
          <v-divider class="mb-4" />
          <h3 class="section-title mb-3" style="font-size: 17px">
            Потребности по выпускам
          </h3>
          <div v-if="officeDemands.length" class="table-scroll">
            <table class="data-table">
              <thead>
                <tr>
                  <th>Выпуск</th>
                  <th>Экземпляры</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="demand in officeDemands" :key="demand.id">
                  <td>{{ issueName(demand.issue_id) }}</td>
                  <td class="mono">{{ demand.quantity }}</td>
                </tr>
              </tbody>
            </table>
          </div>
          <p v-else class="muted">Потребности ещё не заданы.</p>
        </v-card>
      </section>
    </v-col>
  </v-row>
  <v-dialog v-model="officeDialog" max-width="520">
    <v-card class="pa-6">
      <h2 class="section-title mb-5">
        {{ editing ? 'Изменить отделение' : 'Новое отделение' }}
      </h2>
      <v-form @submit.prevent="saveOffice">
        <v-text-field
          v-model="officeForm.number"
          label="Номер"
          variant="outlined"
          required
        />
        <v-text-field
          v-model="officeForm.address"
          label="Адрес"
          variant="outlined"
          required
        />
        <v-switch
          v-model="officeForm.is_active"
          color="primary"
          label="Активное отделение"
        />
        <div class="d-flex justify-end ga-2">
          <v-btn variant="text" @click="officeDialog = false">Отмена</v-btn>
          <v-btn type="submit" color="primary" :loading="saving">Сохранить</v-btn>
        </div>
      </v-form>
    </v-card>
  </v-dialog>
  <v-dialog v-model="demandDialog" max-width="520">
    <v-card class="pa-6">
      <h2 class="section-title mb-5">Потребность отделения</h2>
      <v-form @submit.prevent="addDemand">
        <v-select
          v-model="demandForm.issue_id"
          :items="issueOptions"
          label="Выпуск"
          variant="outlined"
          required
        />
        <v-text-field
          v-model.number="demandForm.quantity"
          label="Количество экземпляров"
          type="number"
          min="1"
          variant="outlined"
          required
        />
        <div class="d-flex justify-end ga-2">
          <v-btn variant="text" @click="demandDialog = false">Отмена</v-btn>
          <v-btn type="submit" color="primary" :loading="saving">Сохранить</v-btn>
        </div>
      </v-form>
    </v-card>
  </v-dialog>
</template>
