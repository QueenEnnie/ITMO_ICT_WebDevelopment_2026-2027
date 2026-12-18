<script setup>
import { computed, inject, nextTick, onMounted, reactive, ref, watch } from 'vue'
import {
  all,
  apiError,
  auth,
  create,
  formatDate,
  formatMoney,
  list,
  request,
  update,
} from '../api'

const notify = inject('notify')
const papers = ref([])
const issues = ref([])
const page = ref(1)
const selected = ref(null)
const detailSection = ref(null)
const certificate = ref(null)
const loading = ref(false)
const dialog = ref(false)
const issueDialog = ref(false)
const editing = ref(false)
const saving = ref(false)
const form = reactive({
  title: '',
  publication_index: '',
  editor_last_name: '',
  editor_first_name: '',
  editor_middle_name: '',
  current_price: 0,
  is_active: true,
})
const issueDate = ref('')
async function selectPaper(paper) {
  selected.value = paper
  certificate.value = null
  await nextTick()
  detailSection.value?.scrollIntoView({ behavior: 'smooth', block: 'start' })
}
const paperIssues = computed(() =>
  issues.value
    .filter((issue) => issue.newspaper_id === selected.value?.id)
    .sort((a, b) => b.issue_date.localeCompare(a.issue_date)),
)

async function load() {
  loading.value = true
  try {
    const [result, issueList] = await Promise.all([
      list('newspapers', page.value),
      all('issues'),
    ])
    papers.value = result.items
    issues.value = issueList
    if (selected.value)
      selected.value =
        papers.value.find((paper) => paper.id === selected.value.id) || selected.value
  } catch (e) {
    notify(apiError(e), 'error')
  } finally {
    loading.value = false
  }
}
watch(page, load)
onMounted(load)

function openPaper(paper = null) {
  editing.value = Boolean(paper)
  Object.assign(
    form,
    paper
      ? {
          title: paper.title,
          publication_index: paper.publication_index,
          editor_last_name: paper.editor_last_name,
          editor_first_name: paper.editor_first_name,
          editor_middle_name: paper.editor_middle_name || '',
          current_price: Number(paper.current_price),
          is_active: paper.is_active,
        }
      : {
          title: '',
          publication_index: '',
          editor_last_name: '',
          editor_first_name: '',
          editor_middle_name: '',
          current_price: 0,
          is_active: true,
        },
  )
  dialog.value = true
}

async function savePaper() {
  saving.value = true
  try {
    const body = {
      ...form,
      editor_middle_name: form.editor_middle_name.trim() || null,
      current_price: Number(form.current_price),
    }
    const result = editing.value
      ? await update('newspapers', selected.value.id, body)
      : await create('newspapers', body)
    selected.value = result
    dialog.value = false
    await load()
    notify(editing.value ? 'Газета обновлена' : 'Газета добавлена')
  } catch (e) {
    notify(apiError(e), 'error')
  } finally {
    saving.value = false
  }
}

async function addIssue() {
  saving.value = true
  try {
    await create('issues', {
      newspaper_id: selected.value.id,
      issue_date: issueDate.value,
    })
    issueDialog.value = false
    issueDate.value = ''
    await load()
    notify('Выпуск добавлен')
  } catch (e) {
    notify(apiError(e), 'error')
  } finally {
    saving.value = false
  }
}

async function showCertificate() {
  try {
    certificate.value = await request(
      `/api/newspapers/${selected.value.id}/certificate`,
    )
  } catch (e) {
    notify(apiError(e), 'error')
  }
}
</script>

<template>
  <div class="d-flex justify-space-between align-center flex-wrap ga-3 mb-1">
    <h1 class="page-title">Газеты и выпуски</h1>
    <v-btn
      v-if="auth.user?.role === 'operator'"
      color="primary"
      prepend-icon="mdi-plus"
      @click="openPaper()"
    >
      Добавить газету
    </v-btn>
  </div>
  <p class="page-subtitle">Выберите газету, чтобы увидеть выпуски и цену.</p>
  <v-row>
    <v-col cols="12">
      <v-card class="surface-card">
        <div class="pa-5 d-flex justify-space-between align-center">
          <h2 class="section-title">Издания</h2>
        </div>
        <v-progress-linear v-if="loading" indeterminate color="primary" />
        <div v-if="papers.length" class="table-scroll">
          <table class="data-table">
            <thead>
              <tr>
                <th>Название</th>
                <th>Индекс</th>
                <th class="text-right">Цена</th>
                <th></th>
              </tr>
            </thead>
            <tbody>
              <tr
                v-for="paper in papers"
                :key="paper.id"
                :class="{ 'selected-row': selected?.id === paper.id }"
              >
                <td>
                  {{ paper.title }}
                  <div v-if="!paper.is_active" class="muted">Неактивна</div>
                </td>
                <td class="mono">{{ paper.publication_index }}</td>
                <td class="text-right">{{ formatMoney(paper.current_price) }}</td>
                <td>
                  <v-btn
                    size="small"
                    variant="text"
                    color="primary"
                    @click="selectPaper(paper)"
                  >
                    Открыть
                  </v-btn>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
        <div v-else-if="!loading" class="empty-state">
          <p>Газет пока нет</p>
        </div>
        <div class="pa-4 d-flex justify-space-between align-center">
          <v-btn variant="outlined" :disabled="page === 1" @click="page--">Назад</v-btn>
          <span class="muted">Стр. {{ page }}</span>
          <v-btn variant="outlined" :disabled="papers.length < 20" @click="page++">
            Далее
          </v-btn>
        </div>
      </v-card>
    </v-col>
    <v-col v-if="selected" cols="12">
      <section ref="detailSection">
        <v-card class="surface-card pa-6">
          <div class="eyebrow">КАРТОЧКА ГАЗЕТЫ</div>
          <h2 class="section-title mb-5">{{ selected.title }}</h2>
          <v-row class="mb-1">
            <v-col cols="6">
              <div class="field-label">Индекс издания</div>
              <div class="field-value">{{ selected.publication_index }}</div>
            </v-col>
            <v-col cols="6">
              <div class="field-label">Текущая цена</div>
              <div class="field-value">{{ formatMoney(selected.current_price) }}</div>
            </v-col>
          </v-row>
          <div class="field-label">Редактор</div>
          <div class="field-value mb-5">
            {{
              [
                selected.editor_last_name,
                selected.editor_first_name,
                selected.editor_middle_name,
              ]
                .filter(Boolean)
                .join(' ')
            }}
          </div>
          <div class="page-actions mb-5">
            <v-btn color="primary" variant="tonal" @click="showCertificate">
              Получить справку
            </v-btn>
            <v-btn
              v-if="auth.user?.role === 'operator'"
              color="primary"
              variant="text"
              @click="openPaper(selected)"
            >
              Изменить
            </v-btn>
          </div>
          <v-alert v-if="certificate" color="primary" variant="tonal" class="mb-5">
            <strong>Справка:</strong>
            {{ certificate.title }} · индекс {{ certificate.publication_index }} ·
            {{ formatMoney(certificate.current_price) }} ·
            {{ formatDate(certificate.generated_at) }}
          </v-alert>
          <div class="d-flex justify-space-between align-center mb-3">
            <h3 class="section-title" style="font-size: 16px">Выпуски</h3>
            <v-btn
              v-if="auth.user?.role === 'operator'"
              size="small"
              prepend-icon="mdi-plus"
              variant="tonal"
              @click="issueDialog = true"
            >
              Выпуск
            </v-btn>
          </div>
          <div v-if="paperIssues.length">
            <div
              v-for="issue in paperIssues"
              :key="issue.id"
              class="py-2 d-flex justify-space-between border-t"
            >
              <span>{{ formatDate(issue.issue_date) }}</span>
              <v-chip size="x-small">№ {{ issue.id }}</v-chip>
            </div>
          </div>
          <p v-else class="muted">Выпусков пока нет.</p>
        </v-card>
      </section>
    </v-col>
  </v-row>
  <v-dialog v-model="dialog" max-width="620">
    <v-card class="pa-6">
      <h2 class="section-title mb-5">
        {{ editing ? 'Изменить газету' : 'Новая газета' }}
      </h2>
      <v-form @submit.prevent="savePaper">
        <v-text-field
          v-model="form.title"
          label="Название"
          variant="outlined"
          required
        />
        <v-text-field
          v-model="form.publication_index"
          label="Индекс издания"
          variant="outlined"
          required
        />
        <v-row>
          <v-col cols="12" sm="4">
            <v-text-field
              v-model="form.editor_last_name"
              label="Фамилия редактора"
              variant="outlined"
              required
            />
          </v-col>
          <v-col cols="12" sm="4">
            <v-text-field
              v-model="form.editor_first_name"
              label="Имя"
              variant="outlined"
              required
            />
          </v-col>
          <v-col cols="12" sm="4">
            <v-text-field
              v-model="form.editor_middle_name"
              label="Отчество"
              variant="outlined"
            />
          </v-col>
        </v-row>
        <v-text-field
          v-model.number="form.current_price"
          label="Цена экземпляра"
          type="number"
          min="0"
          step="0.01"
          variant="outlined"
          required
        />
        <v-switch v-model="form.is_active" color="primary" label="Активная газета" />
        <div class="d-flex justify-end ga-2">
          <v-btn variant="text" @click="dialog = false">Отмена</v-btn>
          <v-btn type="submit" color="primary" :loading="saving">Сохранить</v-btn>
        </div>
      </v-form>
    </v-card>
  </v-dialog>
  <v-dialog v-model="issueDialog" max-width="420">
    <v-card class="pa-6">
      <h2 class="section-title mb-5">Новый выпуск</h2>
      <v-form @submit.prevent="addIssue">
        <v-text-field
          v-model="issueDate"
          label="Дата выпуска"
          type="date"
          variant="outlined"
          required
        />
        <div class="d-flex justify-end ga-2">
          <v-btn variant="text" @click="issueDialog = false">Отмена</v-btn>
          <v-btn type="submit" color="primary" :loading="saving">Добавить</v-btn>
        </div>
      </v-form>
    </v-card>
  </v-dialog>
</template>
