<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import { errorMessage, type Lot, type Request } from './api'

const props = defineProps<{ lot: Lot; request: Request; enabled: boolean }>()
interface Policy { enabled: boolean; minimumWh: number; discountMinutes: number }
const policy = ref<Policy>()
const draft = ref<Policy>()
const busy = ref(false)
const saved = ref(false)
const path = '/lots/' + props.lot.id + '/charging/policy'
const controller = new AbortController()

async function load() {
  if (!props.enabled) return
  busy.value = true
  try {
    policy.value = await props.request<Policy>(path, 'GET', undefined, controller.signal)
    draft.value = { ...policy.value, minimumWh: policy.value.minimumWh || 1000, discountMinutes: policy.value.discountMinutes || 30 }
  } catch (error) {
    if (!controller.signal.aborted) window.alert(errorMessage(error))
  } finally {
    busy.value = false
  }
}
onMounted(load)
onUnmounted(() => controller.abort())

async function save() {
  if (!draft.value) return
  saved.value = false
  busy.value = true
  try {
    policy.value = await props.request<Policy>(path, 'PUT', draft.value)
    draft.value = { ...policy.value }
    saved.value = true
  } catch (error) {
    if (!controller.signal.aborted) window.alert(errorMessage(error))
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <section class="panel">
    <p v-if="!enabled" class="empty-state">此实例尚未启用充电模块。</p>
    <form v-else-if="draft && policy" class="stack config-form" @submit.prevent="save" @input="saved = false">
      <p class="muted">同车场的已结算充电订单满足电量和停车时间条件后，可折抵停车时长。</p>
      <label class="check"><input v-model="draft.enabled" type="checkbox" :disabled="busy">启用当前车场的充电减免</label>
      <label>最低充电电量（Wh）<input v-model.number="draft.minimumWh" type="number" min="1" max="2147483647" required :disabled="busy"></label>
      <label>折抵时长（分钟）<input v-model.number="draft.discountMinutes" type="number" min="1" max="2147483647" required :disabled="busy"></label>
      <div class="actions"><button class="primary" :disabled="busy">{{ busy ? '保存中…' : '保存规则' }}</button><span v-if="saved" role="status" class="tag">已保存</span></div>
    </form>
    <p v-else-if="busy" class="empty-state" role="status">正在读取充电规则…</p>
    <div v-else class="empty-state"><button type="button" @click="load">重试读取</button></div>
  </section>
</template>
