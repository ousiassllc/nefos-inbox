<script setup lang="ts">
import { computed, ref } from 'vue'
import { type AppError, parseBindingError } from '../../../lib/api'
import { stopReasonText } from '../../../lib/license/status'
import { license as msg } from '../../../lib/messages'
import { useLicenseStore } from '../../../stores/license'
import BaseButton from '../../ui/BaseButton.vue'
import SettingsInput from '../SettingsInput.vue'
import LicenseDevices, { type LicenseDevice } from './LicenseDevices.vue'

// キーの入力（L-01）と、台数の上限のときの端末の選択（L-02）。有効にできたら、状態の表示（L-03）に切り替わる（ストアの状態から）。
// キーは画面の入力欄にだけ持ち、保存・ログ出力はしない。
const license = useLicenseStore()

const key = ref('')
const busy = ref(false)
const releasing = ref(false)
const error = ref('')
const devices = ref<LicenseDevice[]>()
const maxDevices = ref(0)

/** 失敗の文言（L-01 の表）。通信できない・キーが正しくない・停止は決まった文言、それ以外は Go の文面。 */
function errorText(e: AppError): string {
  switch (e.code) {
    case 'LICENSE_INVALID_KEY':
      return msg.key.invalid
    case 'LICENSE_INACTIVE':
      return stopReasonText(e.details?.inactiveReason as string | undefined)
    case 'OFFLINE':
      return msg.key.offline
    default:
      return e.message
  }
}

function showDevices(e: AppError): boolean {
  if (e.code !== 'LICENSE_DEVICE_LIMIT') return false
  const list = (e.details?.devices ?? []) as LicenseDevice[]
  devices.value = list
  const max = e.details?.maxDevices
  maxDevices.value = typeof max === 'number' && max > 0 ? max : list.length
  return true
}

async function run(op: () => Promise<unknown>): Promise<boolean> {
  error.value = ''
  try {
    await op()
    key.value = ''
    devices.value = undefined
    return true
  } catch (e) {
    const err = parseBindingError(e)
    if (!showDevices(err)) {
      devices.value = undefined
      error.value = errorText(err)
    }
    return false
  }
}

async function activate(): Promise<void> {
  if (busy.value) return
  if (key.value.trim() === '') {
    error.value = msg.key.required
    return
  }
  busy.value = true
  try {
    await run(() => license.activate(key.value))
  } finally {
    busy.value = false
  }
}

async function release(deviceId: string): Promise<void> {
  releasing.value = true
  try {
    await run(() => license.deactivateDevice(key.value, deviceId))
  } finally {
    releasing.value = false
  }
}

const limitText = computed(() => msg.devices.limit(maxDevices.value))
</script>

<template>
  <div class="form" data-testid="license-key-form">
    <SettingsInput
      v-model="key"
      :label="msg.key.label"
      :hint="msg.key.hint"
      :error="error"
      :disabled="busy || releasing"
      mono
      @enter="activate"
    />
    <div class="actions">
      <BaseButton variant="primary" :loading="busy" :disabled="releasing" data-testid="license-activate" @click="activate">
        {{ busy ? msg.key.activating : msg.key.activate }}
      </BaseButton>
    </div>
    <LicenseDevices
      v-if="devices"
      :devices="devices"
      :text="limitText"
      :releasing="releasing"
      @release="release"
    />
    <div class="help">
      <p class="hint">{{ msg.key.reissueHint }}</p>
      <div class="actions">
        <BaseButton size="sm" variant="ghost" data-testid="license-reissue" @click="license.open('portal')">
          {{ msg.key.reissue }}
        </BaseButton>
        <BaseButton size="sm" variant="ghost" data-testid="license-purchase" @click="license.open('purchase')">
          {{ msg.key.purchase }}
        </BaseButton>
      </div>
    </div>
  </div>
</template>

<style scoped>
.form {
  display: flex;
  flex-direction: column;
  gap: var(--gap-field);
}

.actions {
  display: flex;
  align-items: center;
  gap: var(--s-2);
}

.help {
  display: flex;
  flex-direction: column;
  gap: var(--s-2);
}

.hint {
  margin: 0;
  color: var(--mute);
  font-size: var(--font-size-sm);
  line-height: var(--line-height-sm);
}
</style>
