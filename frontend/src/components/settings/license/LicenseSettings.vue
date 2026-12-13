<script setup lang="ts">
import { computed } from 'vue'
import { needsKey } from '../../../lib/license/status'
import { license as msg, settings } from '../../../lib/messages'
import { useLicenseStore } from '../../../stores/license'
import { usePlatformStore } from '../../../stores/platform'
import { useUpdateStore } from '../../../stores/update'
import BaseButton from '../../ui/BaseButton.vue'
import LicenseKeyForm from './LicenseKeyForm.vue'
import LicenseState from './LicenseState.vue'

// 設定の「ライセンス」タブ（L-01〜L-03）。ライセンスの状態を知らせ、キーの入力と解除をできるようにする。利用の制限はしない。
const license = useLicenseStore()
const update = useUpdateStore()
const platform = usePlatformStore()

const status = computed(() => license.status)
/** 更新を確認できない理由の文言（開発版・nightly・更新用の鍵が無いビルド）。 */
const updateOff = computed(
  () => settings.update.off[(status.value?.updateOff ?? '') as keyof typeof settings.update.off] ?? '',
)
</script>

<template>
  <section class="license" :aria-label="settings.tabs.license">
    <p v-if="!status" class="hint" role="status">{{ msg.state.checking }}</p>
    <p v-else-if="!status.usable" class="body" role="status" data-testid="license-unavailable">
      {{ msg.unavailable }}
    </p>
    <template v-else>
      <p v-if="status.checking" class="hint" role="status">{{ msg.state.checking }}</p>
      <!-- 未有効化はキーの入力だけ。それ以外は状態（停止の理由・オフライン期限切れ・時計のずれなど）を見せ、キーの入れ直しが要るときは入力欄も出す。 -->
      <LicenseState v-if="status.reason !== 'not_activated'" :status="status" />
      <LicenseKeyForm v-if="needsKey(status)" />
    </template>
    <p v-if="updateOff" class="hint" data-testid="license-update-off">{{ updateOff }}</p>
    <div v-if="status?.usable && platform.supportsAutoUpdate" class="actions">
      <BaseButton :loading="update.checking" :disabled="!!status.updateOff" data-testid="license-check-update" @click="update.checkNow()">
        {{ update.checking ? msg.actions.checkingUpdate : msg.actions.checkUpdate }}
      </BaseButton>
    </div>
  </section>
</template>

<style scoped>
.license {
  display: flex;
  flex-direction: column;
  gap: var(--gap-field);
}

.body {
  margin: 0;
  color: var(--ink);
  font-size: var(--font-size-base);
  line-height: var(--line-height-base);
}

.hint {
  margin: 0;
  color: var(--mute);
  font-size: var(--font-size-sm);
  line-height: var(--line-height-sm);
}

.actions {
  display: flex;
  gap: var(--s-2);
}
</style>
