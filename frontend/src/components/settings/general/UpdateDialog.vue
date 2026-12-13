<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { settings as msg } from '../../../lib/messages'
import { useSettingsStore } from '../../../stores/settings'
import { type ManualCheck, useUpdateStore } from '../../../stores/update'
import LinkedText from '../../thread/LinkedText.vue'
import BaseButton from '../../ui/BaseButton.vue'
import BaseDialog from '../../ui/BaseDialog.vue'

// 手動の更新確認（設定の「今すぐ確認」・ライセンスの「更新を確認」）の結果（L-04）。新しい版があるときは、リリースノートと大きさを見せて
// 「今すぐ更新」「あとで」を選ばせる。リリースノートはテキストとして表示し（HTML にしない）、リンクは外部ブラウザで開く。
const update = useUpdateStore()
const settings = useSettingsStore()
const t = msg.update.dialog

// 閉じる間のフェード中も中身が変わらないよう、最後の結果を保つ（開閉は manual の有無）。
const shown = ref<ManualCheck>()
watch(
  () => update.manual,
  (m) => {
    if (m) shown.value = m
  },
  { immediate: true },
)

const info = computed(() => (shown.value?.kind === 'available' ? shown.value.info : undefined))
const title = computed(() =>
  info.value ? t.heading(info.value.version ?? '', info.value.currentVersion ?? '') : t.title,
)
const message = computed(() => {
  const s = shown.value
  if (s?.kind === 'latest') return t.latest
  return s?.kind === 'failed' ? s.message : ''
})
</script>

<template>
  <BaseDialog
    :open="!!update.manual"
    :title="title"
    :busy="update.installing"
    :body-label="info ? t.notesLabel : undefined"
    size="md"
    @update:open="(v) => !v && update.closeManual()"
  >
    <template v-if="info">
      <p v-if="info.size" class="size" data-testid="update-size">{{ t.size(info.size) }}</p>
      <pre class="notes" data-testid="update-notes"><LinkedText v-if="info.notes" :text="info.notes" @link="settings.openExternal($event)" /><template v-else>{{ t.noNotes }}</template></pre>
    </template>
    <p v-else class="message" role="status" data-testid="update-message">{{ message }}</p>
    <template #footer>
      <template v-if="info">
        <BaseButton :disabled="update.installing" data-testid="update-later" @click="update.skipManual(info.version ?? '')">
          {{ msg.update.later }}
        </BaseButton>
        <BaseButton variant="primary" :loading="update.installing" data-testid="update-install" @click="update.install()">
          {{ msg.update.installNow }}
        </BaseButton>
      </template>
      <BaseButton v-else data-testid="update-close" @click="update.closeManual()">{{ t.close }}</BaseButton>
    </template>
  </BaseDialog>
</template>

<style scoped>
.size,
.message {
  margin: 0 0 var(--s-3);
  font-size: var(--font-size-base);
  line-height: var(--line-height-base);
}

.message {
  margin: 0;
}

/* リリースノート。長いときはダイアログの本文がスクロールする（本文は Tab で入れる領域。bodyLabel）。 */
.notes {
  margin: 0;
  padding: var(--s-3);
  background: var(--bone);
  border: 1px solid var(--border);
  border-radius: var(--r-md);
  font-family: var(--font-sans);
  font-size: var(--font-size-sm);
  line-height: var(--line-height-sm);
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}
</style>
