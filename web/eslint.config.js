import vue from 'eslint-plugin-vue'
import { defineConfigWithVueTs, vueTsConfigs } from '@vue/eslint-config-typescript'

export default defineConfigWithVueTs(
  { ignores: ['dist/', 'package-lock.json'] },
  vue.configs['flat/essential'],
  vueTsConfigs.recommended,
)
