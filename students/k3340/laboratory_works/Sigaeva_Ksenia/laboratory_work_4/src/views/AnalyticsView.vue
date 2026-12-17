<script setup>
import { computed, inject, onMounted, reactive, ref } from 'vue'
import { all, apiError, request } from '../api'

const notify = inject('notify')
const papers = ref([])
const houses = ref([])
const active = ref('printing-addresses')
const values = reactive({
  newspaper_id: null,
  printing_house_id: null,
  min_price: null,
  max_quantity: null,
  printing_address: '',
})
const results = ref(null)
const loading = ref(false)
const queries = [
  {
    id: 'printing-addresses',
    title: 'Адреса печати газеты',
    hint: 'Где напечатана выбранная газета?',
    icon: 'mdi-map-marker-radius-outline',
  },
  {
    id: 'largest-circulation',
    title: 'Наибольший тираж',
    hint: 'Редактор газеты с максимальным отдельным тиражом в типографии.',
    icon: 'mdi-chart-bar',
  },
  {
    id: 'post-offices',
    title: 'Дороже указанной цены',
    hint: 'Адреса отделений, получивших дорогие газеты.',
    icon: 'mdi-currency-rub',
  },
  {
    id: 'small-deliveries',
    title: 'Малые поставки',
    hint: 'Какие газеты поступили в отделения в количестве меньше порога?',
    icon: 'mdi-package-variant',
  },
  {
    id: 'destinations',
    title: 'Направления газеты',
    hint: 'Куда поступила газета, напечатанная по указанному адресу?',
    icon: 'mdi-truck-outline',
  },
]
const paperOptions = computed(() =>
  papers.value.map((item) => ({ title: item.title, value: item.id })),
)
const houseOptions = computed(() =>
  houses.value.map((item) => ({
    title: `${item.name} · ${item.address}`,
    value: item.id,
  })),
)
const selectedQuery = computed(() => queries.find((item) => item.id === active.value))
const columns = computed(() =>
  results.value?.length ? Object.keys(results.value[0]) : [],
)
const labels = {
  id: 'ID',
  title: 'Газета',
  name: 'Типография',
  address: 'Адрес',
  editor_last_name: 'Фамилия редактора',
  quantity: 'Экземпляры',
  number: 'Номер почты',
}

onMounted(async () => {
  try {
    ;[papers.value, houses.value] = await Promise.all([
      all('newspapers'),
      all('printing-houses'),
    ])
  } catch (e) {
    notify(apiError(e), 'error')
  }
})

function selectQuery(id) {
  active.value = id
  results.value = null
}

async function runQuery() {
  const params = new URLSearchParams()
  if (active.value === 'printing-addresses')
    params.set('newspaper_id', values.newspaper_id)
  if (active.value === 'largest-circulation')
    params.set('printing_house_id', values.printing_house_id)
  if (active.value === 'post-offices') params.set('min_price', values.min_price)
  if (active.value === 'small-deliveries')
    params.set('max_quantity', values.max_quantity)
  if (active.value === 'destinations') {
    params.set('newspaper_id', values.newspaper_id)
    params.set('printing_address', values.printing_address)
  }
  loading.value = true
  try {
    results.value = await request(`/api/analytics/${active.value}?${params}`)
  } catch (e) {
    notify(apiError(e), 'error')
    results.value = null
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="eyebrow">ЗАПРОСЫ ПО ВАРИАНТУ 6</div>
  <h1 class="page-title">Аналитические запросы</h1>
  <p class="page-subtitle">
    Пять запросов по распределению газет. Выберите вопрос, задайте параметры и получите
    ответ из PostgreSQL.
  </p>
  <v-row>
    <v-col cols="12" md="4">
      <v-card class="surface-card pa-3">
        <v-list nav>
          <v-list-item
            v-for="(query, index) in queries"
            :key="query.id"
            :active="active === query.id"
            :prepend-icon="query.icon"
            :title="`${index + 1}. ${query.title}`"
            rounded="lg"
            @click="selectQuery(query.id)"
          />
        </v-list>
      </v-card>
    </v-col>
    <v-col cols="12" md="8">
      <v-card class="surface-card pa-6">
        <div class="eyebrow">
          ВОПРОС {{ queries.findIndex((query) => query.id === active) + 1 }} ИЗ 5
        </div>
        <h2 class="section-title mb-2">{{ selectedQuery.title }}</h2>
        <p class="muted mb-5">{{ selectedQuery.hint }}</p>
        <v-form @submit.prevent="runQuery">
          <v-select
            v-if="['printing-addresses', 'destinations'].includes(active)"
            v-model="values.newspaper_id"
            :items="paperOptions"
            label="Газета"
            variant="outlined"
            required
          />
          <v-select
            v-if="active === 'largest-circulation'"
            v-model="values.printing_house_id"
            :items="houseOptions"
            label="Типография"
            variant="outlined"
            required
          />
          <v-text-field
            v-if="active === 'post-offices'"
            v-model.number="values.min_price"
            label="Цена больше"
            type="number"
            min="0"
            step="0.01"
            variant="outlined"
            required
          />
          <v-text-field
            v-if="active === 'small-deliveries'"
            v-model.number="values.max_quantity"
            label="Количество меньше"
            type="number"
            min="1"
            variant="outlined"
            required
          />
          <v-select
            v-if="active === 'destinations'"
            v-model="values.printing_address"
            :items="[...new Set(houses.map((house) => house.address))]"
            label="Адрес типографии"
            variant="outlined"
            required
          />
          <v-btn
            type="submit"
            color="primary"
            :loading="loading"
            prepend-icon="mdi-magnify"
          >
            Выполнить запрос
          </v-btn>
        </v-form>
        <v-divider class="my-6" />
        <h3 class="section-title mb-4" style="font-size: 17px">Результат</h3>
        <div v-if="results?.length" class="table-scroll">
          <table class="data-table">
            <thead>
              <tr>
                <th v-for="column in columns" :key="column">
                  {{ labels[column] || column }}
                </th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="(row, index) in results" :key="index">
                <td v-for="column in columns" :key="column">{{ row[column] }}</td>
              </tr>
            </tbody>
          </table>
        </div>
        <div v-else-if="results" class="empty-state">
          <v-icon icon="mdi-database-search-outline" size="42" />
          <p>По выбранным условиям записей нет</p>
        </div>
        <div v-else class="empty-state">
          <v-icon icon="mdi-chart-box-outline" size="42" />
          <p>Результат появится после выполнения запроса</p>
        </div>
      </v-card>
    </v-col>
  </v-row>
</template>
