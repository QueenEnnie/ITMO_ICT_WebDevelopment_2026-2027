<template>
  <section>
    <h1>Портал информации о воинах</h1>
    <p>Практика 4.2: компоненты, маршруты и запросы к API.</p>
    <button type="button" @click="fetchWarriors">Получить список воинов</button>
    <p v-if="error" role="alert">{{ error }}</p>
    <WarriorForm @created="fetchWarriors" />
    <p v-if="loading">Загрузка…</p>
    <WarriorList v-else :warriors="warriors" />
  </section>
</template>

<script>
import { getWarriors } from '../api.js'
import WarriorForm from '../components/WarriorForm.vue'
import WarriorList from '../components/WarriorList.vue'

export default {
  components: { WarriorForm, WarriorList },
  data() {
    return { warriors: [], error: '', loading: false }
  },
  methods: {
    async fetchWarriors() {
      this.error = ''
      this.loading = true
      try {
        this.warriors = await getWarriors()
      } catch {
        this.error = 'Не удалось получить список воинов. Проверьте учебный сервер.'
      } finally {
        this.loading = false
      }
    },
  },
  mounted() {
    this.fetchWarriors()
  },
}
</script>
