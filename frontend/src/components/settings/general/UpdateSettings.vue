<script setup lang="ts">
import { computed, ref } from 'vue'
import { parseBindingError } from '../../../lib/api'
import { settings as msg } from '../../../lib/messages'
import { useLicenseStore } from '../../../stores/license'
import { usePlatformStore } from '../../../stores/platform'
import { useSettingsStore } from '../../../stores/settings'
import { useUiStore } from '../../../stores/ui'
import { useUpdateStore } from '../../../stores/update'
import BaseButton from '../../ui/BaseButton.vue'
import BaseSwitch from '../../ui/BaseSwitch.vue'

// 一般の「更新」の項目（更新確認と自動アップデート）。アプリ内の更新確認を持たない OS（Android）では何も出さない。
const settings = useSettingsStore()
const update = useUpdateStore()
const license = useLicenseStore()
const platform = usePlatformStore()
const ui = useUiStore()

const info = computed(() => settings.appInfo)
/** 更新を確認できない理由（開発版・nightly・更新用の鍵が無いビルド）。空なら使える。 */
const offReason = computed(() => license.status?.updateOff ?? '')
const offText = computed(() => msg.update.off[offReason.value as keyof typeof msg.update.off] ?? '')

async function run(op: () => Promise<void>): Promise<void> {
  try {
    await op()
  } catch (e) {
    ui.pushAlert(parseBindingError(e).message)
  }
}

const restarting = ref(false)
async function restartNow(): Promise<void> {
  if (restarting.value) return
  restarting.value = true
  try {
    await update.restart()
  } finally {
    restarting.value = false
  }
}

/** 自動アップデートの進み（設定画面の表示）。ready／downloading は文面、failed は Go が組んだ文面。 */
const autoStatus = computed(() => {
  const s = update.status
  const v = s.version ?? ''
  if (s.stage === 'downloading') return msg.update.downloading(v)
  if (s.stage === 'ready') return msg.update.ready(v)
  if (s.stage === 'failed') return s.message ?? ''
  return ''
})
</script>

<template>
  <template v-if="platform.supportsAutoUpdate">
    <div class="block" data-testid="update-check">
      <div class="toggle">
        <BaseSwitch
          :model-value="info?.updateCheckEnabled ?? false"
          :ariaLabel="msg.general.updateCheckSwitch"
          @update:model-value="(v: boolean) => run(() => update.setCheckEnabled(v))"
        />
        <strong>{{ msg.general.updateCheck }}</strong>
      </div>
      <p class="body">{{ msg.general.updateCheckHint }}</p>
      <p v-if="offText" class="hint" data-testid="update-off">{{ offText }}</p>
      <div class="check">
        <BaseButton
          :disabled="!info?.updateCheckEnabled || !!offReason"
          :loading="update.checking"
          data-testid="update-check-now"
          @click="update.checkNow()"
        >
          {{ update.checking ? msg.general.checking : msg.general.checkNow }}
        </BaseButton>
      </div>
    </div>

    <!-- 新しい版を先にダウンロードして検証しておける OS（Windows・macOS の正式版）だけ。 -->
    <div v-if="info?.autoUpdateSupported" class="block" data-testid="auto-update">
      <div class="toggle">
        <BaseSwitch
          :model-value="info.autoUpdateEnabled"
          :ariaLabel="msg.general.autoUpdateSwitch"
          @update:model-value="(v: boolean) => run(() => update.setAutoEnabled(v))"
        />
        <strong>{{ msg.general.autoUpdate }}</strong>
      </div>
      <p class="body">{{ msg.general.autoUpdateHint }}</p>
      <p v-if="info.autoUpdateEnabled && !info.updateCheckEnabled" class="hint">
        {{ msg.general.autoUpdateRequiresCheck }}
      </p>
      <p v-if="info.autoUpdateEnabled && autoStatus" class="status" role="status" data-testid="auto-update-status">
        {{ autoStatus }}
      </p>
      <div v-if="info.autoUpdateEnabled && update.status.stage === 'ready'" class="check">
        <BaseButton :loading="restarting" data-testid="restart-to-update" @click="restartNow">
          {{ restarting ? msg.update.restarting : msg.update.restart }}
        </BaseButton>
      </div>
    </div>
  </template>
</template>

<style scoped>
.block {
  display: flex;
  flex-direction: column;
  gap: var(--s-2);
}

.toggle,
.check {
  display: flex;
  align-items: center;
  gap: var(--s-2);
}

.hint,
.body,
.status {
  margin: 0;
  font-size: var(--font-size-sm);
  line-height: var(--line-height-sm);
}

.hint {
  color: var(--mute);
}

.body {
  color: var(--ink);
}
</style>
