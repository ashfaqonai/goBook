<script setup lang="ts">
import { computed, ref } from "vue";

const count = ref(0);
const price = ref(100);
const quantity = ref(2);

const total = computed(() => price.value * quantity.value);

function increment() {
  count.value++;
}
</script>

<template>
  <section>
    <h2>Reactive state</h2>
    <p>Count: {{ count }}</p>
    <button type="button" @click="increment">Increment</button>
    <p>Total ({{ price }} × {{ quantity }}): {{ total }}</p>
  </section>
</template>
