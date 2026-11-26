<script setup lang="ts">
import { defineAsyncComponent, ref, shallowRef } from 'vue'
import { client, errorMessage, type Access, type Request } from './api'

const Admin = defineAsyncComponent(() => import('./AdminPanel.vue'))
const Owner = defineAsyncComponent(() => import('./OwnerPanel.vue'))

const isOwner = window.location.pathname.startsWith('/owner')
const access = ref<Access>()
const request = shallowRef<Request>()
const token = ref('')
const plate = ref('')
const invalid = ref('')
const busy = ref(false)

async function connect() {
  invalid.value = ''
  if (token.value.trim().length < 32) {
    invalid.value = '请输入至少 32 位的访问凭据。'
    return
  }
  if (isOwner && !plate.value.trim()) {
    invalid.value = '请输入运营方登记的车牌。'
    return
  }
  busy.value = true
  try {
    const next = client(token.value.trim())
    const identity = await next<Access>('/access/me')
    if (isOwner && (identity.role !== 'owner' || identity.plate?.toUpperCase() !== plate.value.trim().toUpperCase() || !identity.lots.length)) {
      window.alert('车牌、凭据或车场无法匹配，请核对运营方提供的信息。')
      return
    }
    if (!isOwner && identity.role === 'owner') {
      window.alert('请使用管理端凭据，或从车主服务入口连接。')
      return
    }
    request.value = next
    access.value = identity
    token.value = ''
    plate.value = ''
  } catch (error) {
    window.alert(errorMessage(error))
  } finally {
    busy.value = false
  }
}

function disconnect() {
  request.value = undefined
  access.value = undefined
}
</script>

<template>
  <Owner v-if="access && request && isOwner" :access="access" :request="request" @disconnect="disconnect" />
  <Admin v-else-if="access && request" :access="access" :request="request" @disconnect="disconnect" />
  <main v-else class="login-page" :class="{ 'owner-login': isOwner }">
    <div class="login-brand">
      <span class="brand-mark" aria-hidden="true">P</span><span>自由泊</span>
    </div>
    <section class="login-card">
      <p class="overline">{{ isOwner ? '车主服务' : '车场运营平台' }}</p>
      <h1>{{ isOwner ? '停车缴费' : '登录管理后台' }}</h1>
      <form class="stack" @submit.prevent="connect">
        <label v-if="isOwner">车牌号码<input v-model="plate" placeholder="例如 粤B12345" required maxlength="32" autocapitalize="characters"></label>
        <label>访问凭据<input v-model="token" type="password" autocomplete="off" placeholder="请输入运营方提供的凭据" required></label>
        <p v-if="invalid" class="field-error" role="alert">{{ invalid }}</p>
        <button class="primary" :disabled="busy">{{ busy ? '连接中…' : isOwner ? '查询停车信息' : '连接管理后台' }}</button>
      </form>
      <a class="switch-link" :href="isOwner ? '/admin/' : '/owner/'">{{ isOwner ? '前往管理后台' : '前往车主服务' }} <span aria-hidden="true">↗</span></a>
    </section>
  </main>
</template>
