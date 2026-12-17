<template>
  <form @submit.prevent="createWarrior">
    <h2>Создание воина</h2>
    <label>
      Имя
      <input v-model.trim="warrior.name" required maxlength="120" />
    </label>
    <label>
      Раса
      <select v-model="warrior.race" required>
        <option disabled value="">Выберите расу</option>
        <option value="s">student</option>
        <option value="d">developer</option>
        <option value="t">teamlead</option>
      </select>
    </label>
    <button type="submit" :disabled="saving">{{ saving ? 'Сохранение…' : 'Создать' }}</button>
    <p v-if="error" role="alert">{{ error }}</p>
  </form>
</template>

<script>
import { createWarrior } from '../api.js'

export default {
  emits: ['created'],
  data() {
    return {
      warrior: { name: '', race: '' },
      saving: false,
      error: '',
    }
  },
  methods: {
    async createWarrior() {
      if (this.saving) return
      this.saving = true
      this.error = ''
      try {
        await createWarrior(this.warrior)
        this.warrior = { name: '', race: '' }
        this.$emit('created')
      } catch (error) {
        this.error = error.response
          ? `Ошибка ${error.response.status}: ${JSON.stringify(error.response.data)}`
          : 'Учебный сервер недоступен.'
      } finally {
        this.saving = false
      }
    },
  },
}
</script>
