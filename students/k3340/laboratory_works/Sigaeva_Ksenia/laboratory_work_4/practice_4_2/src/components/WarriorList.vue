<template>
  <section>
    <h2>Список воинов</h2>
    <p v-if="!warriors.length">Список пока пуст.</p>
    <ul v-else>
      <li v-for="warrior in warriors" :key="warrior.id">
        {{ warrior.name }} — {{ warrior.race }}
      </li>
    </ul>
  </section>
</template>

<script>
export default {
  props: {
    warriors: { type: Array, required: true },
  },
}
</script>
