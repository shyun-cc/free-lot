<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import { dateTime, errorMessage, money, type Access, type Request } from './api'

const props = defineProps<{ access: Access; request: Request }>()
defineEmits<{ disconnect: [] }>()

interface Bill {
  sessionId: string; enteredAt: string; quotedAt: string; expiresAt: string; currency: string
  grossMinor: number; dueMinor: number; chargingMinutes: number; chargingWh: number
}
interface Pass { plate: string; validFrom: string; validUntil: string }

const lot = props.access.lots[0]
const base = '/lots/' + lot.id + '/owner'
const tab = ref<'parking' | 'passes'>('parking')
const bill = ref<Bill | null>()
const passes = ref<Pass[]>()
const busy = ref(false)
const confirmation = ref<string>()
const dialog = ref<HTMLDialogElement>()
const controller = new AbortController()

async function select(next: typeof tab.value) {
  tab.value = next
  if (next === 'parking') {
    bill.value = undefined
    confirmation.value = undefined
  } else {
    passes.value = undefined
  }
  busy.value = true
  try {
    if (next === 'parking') bill.value = await props.request<Bill | null>(base + '/parking', 'GET', undefined, controller.signal)
    else passes.value = await props.request<Pass[]>(base + '/monthly-passes', 'GET', undefined, controller.signal)
  } catch (error) {
    if (!controller.signal.aborted) window.alert(errorMessage(error))
  } finally {
    busy.value = false
  }
}

async function confirmPayment() {
  const quote = bill.value
  if (!quote) return
  dialog.value?.close()
  busy.value = true
  try {
    const { sessionId, quotedAt, grossMinor, dueMinor, chargingMinutes, chargingWh } = quote
    const result = await props.request<{ status: 'simulated'; confirmedAt: string }>(base + '/demo-payment', 'POST',
      { sessionId, quotedAt, grossMinor, dueMinor, chargingMinutes, chargingWh }, controller.signal)
    confirmation.value = result.confirmedAt
  } catch (error) {
    if (!controller.signal.aborted) window.alert(errorMessage(error))
  } finally {
    busy.value = false
  }
}

function passStatus(pass: Pass) {
  const now = Date.now()
  if (now < Date.parse(pass.validFrom)) return '待生效'
  return now < Date.parse(pass.validUntil) ? '有效' : '已到期'
}

onMounted(() => select('parking'))
onUnmounted(() => controller.abort())
</script>

<template>
  <main class="owner-page">
    <header class="owner-header">
      <div class="login-brand"><span class="brand-mark" aria-hidden="true">P</span><span>自由泊</span></div>
      <button type="button" class="quiet" @click="$emit('disconnect')">退出查询</button>
    </header>
    <section class="owner-hero">
      <p>{{ lot.name }}</p>
      <h1>{{ access.plate }}</h1>
    </section>
    <div class="owner-body">
      <nav class="owner-nav" aria-label="车主服务">
        <button type="button" :disabled="busy" :aria-current="tab === 'parking' ? 'page' : undefined" @click="select('parking')">临停账单</button>
        <button type="button" :disabled="busy" :aria-current="tab === 'passes' ? 'page' : undefined" @click="select('passes')">我的月卡</button>
      </nav>
      <p v-if="busy && bill === undefined && passes === undefined" class="panel empty-state" role="status">正在查询…</p>
      <template v-else-if="tab === 'parking'">
        <article v-if="bill" class="panel owner-card">
          <div class="bill-total">
            <p>当前应缴</p>
            <strong>{{ money(bill.dueMinor, bill.currency) }}</strong>
          </div>
          <dl class="detail-list">
            <div><dt>入场时间</dt><dd>{{ dateTime(bill.enteredAt, lot.timeZone) }}</dd></div>
            <div><dt>优惠前金额</dt><dd>{{ money(bill.grossMinor, bill.currency) }}</dd></div>
            <div><dt>减免金额</dt><dd>{{ money(bill.grossMinor - bill.dueMinor, bill.currency) }}</dd></div>
            <template v-if="access.chargingEnabled">
              <div><dt>充电折抵</dt><dd>{{ bill.chargingMinutes ? bill.chargingMinutes + ' 分钟' : '暂无可用减免' }}</dd></div>
              <div v-if="bill.chargingWh"><dt>符合条件的充电量</dt><dd>{{ bill.chargingWh }} Wh</dd></div>
            </template>
            <div><dt>报价有效至</dt><dd>{{ dateTime(bill.expiresAt, lot.timeZone) }}</dd></div>
          </dl>
          <div v-if="confirmation" class="success-box" role="status">
            <strong>演示缴费已确认</strong>
            <span>{{ dateTime(confirmation, lot.timeZone) }}</span>
          </div>
          <p class="muted">{{ access.demoPayments ? '演示缴费仅用于体验，实际停车费用请按现场指引支付。' : '实际停车费用请按车场现场指引支付。' }}</p>
          <button v-if="access.demoPayments && !confirmation" type="button" class="primary full" :disabled="busy" @click="dialog?.showModal()">确认演示缴费</button>
          <button type="button" class="full" :disabled="busy" @click="select('parking')">刷新账单</button>
        </article>
        <div v-else class="panel empty-state">
          <strong>{{ busy ? '正在查询…' : bill === null ? '暂无在场账单' : '账单读取失败' }}</strong>
          <button type="button" :disabled="busy" @click="select('parking')">重新查询</button>
        </div>
      </template>
      <template v-else-if="passes?.length">
        <article v-for="(pass, index) in passes" :key="index" class="panel owner-card">
          <div class="toolbar"><h2>停车月卡</h2><span class="tag" :class="{ 'tag-neutral': passStatus(pass) !== '有效' }">{{ passStatus(pass) }}</span></div>
          <dl class="detail-list">
            <div><dt>生效时间</dt><dd>{{ dateTime(pass.validFrom, lot.timeZone) }}</dd></div>
            <div><dt>失效时间</dt><dd>{{ dateTime(pass.validUntil, lot.timeZone) }}</dd></div>
          </dl>
        </article>
      </template>
      <div v-else class="panel empty-state">
        <strong>{{ busy ? '正在查询…' : passes ? '暂无月卡记录' : '月卡读取失败' }}</strong>
        <button v-if="!passes" type="button" :disabled="busy" @click="select('passes')">重新查询</button>
      </div>
    </div>
    <dialog ref="dialog" aria-labelledby="payment-title">
      <h2 id="payment-title">确认演示缴费</h2>
      <p v-if="bill">本次演示金额为 {{ money(bill.dueMinor, bill.currency) }}。使用演示流程体验缴费确认。</p>
      <div class="actions right">
        <button type="button" @click="dialog?.close()">返回</button>
        <button type="button" class="primary" @click="confirmPayment">确认</button>
      </div>
    </dialog>
  </main>
</template>
