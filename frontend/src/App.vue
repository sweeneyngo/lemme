<script setup>
import { ref, onMounted, computed } from 'vue'

const grades = [
  { key: 'forgot', label: 'Forgot' },
  { key: 'hard', label: 'Hard' },
  { key: 'good', label: 'Good' },
  { key: 'easy', label: 'Easy' },
]

const API = import.meta.env.VITE_API_BASE || ''

const cards = ref([])
const loading = ref(true)
const error = ref('')
const pending = ref('')
const resetLabel = ref('8:00 AM PST')
const nextDueAt = ref(null)

const months = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec']

const nextDueText = computed(() => {
  const m = /^(\d{4})-(\d{2})-(\d{2})/.exec(nextDueAt.value || '')
  return m ? `${months[+m[2] - 1]} ${+m[3]}` : ''
})

async function fetchDue() {
  loading.value = true
  error.value = ''
  try {
    const res = await fetch(`${API}/due`)
    if (!res.ok) throw new Error(`GET /due failed (${res.status})`)
    const data = await res.json()
    cards.value = data.problems || []
    resetLabel.value = data.resetLabel || resetLabel.value
    nextDueAt.value = data.nextDueAt || null
  } catch (e) {
    error.value = e.message
  } finally {
    loading.value = false
  }
}

async function review(id, grade) {
  pending.value = id
  error.value = ''
  try {
    const res = await fetch(`${API}/review/${encodeURIComponent(id)}`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ grade }),
    })
    if (!res.ok) throw new Error(`POST /review failed (${res.status})`)
    await fetchDue()
  } catch (e) {
    error.value = e.message
  } finally {
    pending.value = ''
  }
}

onMounted(fetchDue)
</script>

<template>
  <main>
    <header class="masthead">
      <div class="brand">
        <span class="marks" aria-hidden="true">
          <span class="mark mark-a">✦</span>
          <span class="mark mark-b">✦</span>
        </span>
        <h1>lemme</h1>
      </div>
    </header>

    <div class="dither" aria-hidden="true"></div>

    <p v-if="loading" class="status">Loading…</p>
    <p v-else-if="error" class="status error">! {{ error }}</p>
    <div v-else-if="cards.length === 0" class="status caught-up">
      <p>You're all caught up. ✦</p>
      <p class="next">
        <template v-if="nextDueText">Next review {{ nextDueText }} · {{ resetLabel }}</template>
        <template v-else>New problems at {{ resetLabel }}</template>
      </p>
    </div>

    <ul v-else class="cards">
      <li v-for="(card, i) in cards" :key="card.id" class="card" :class="{ busy: pending === card.id }">
        <div class="card-head">
          <span class="idx">{{ String(i + 1).padStart(2, '0') }}</span>
          <span class="difficulty" :class="card.difficulty.toLowerCase()">{{ card.difficulty }}</span>
          <span class="category">{{ card.category }}</span>
        </div>
        <a class="title" :href="card.url" target="_blank" rel="noopener">{{ card.title }}</a>
        <div class="grades">
          <button
            v-for="g in grades"
            :key="g.key"
            :class="g.key"
            :disabled="pending === card.id"
            @click="review(card.id, g.key)"
          >
            {{ g.label }}
          </button>
        </div>
      </li>
    </ul>

    <footer class="colophon">reviews reset · {{ resetLabel }}</footer>
  </main>
</template>
