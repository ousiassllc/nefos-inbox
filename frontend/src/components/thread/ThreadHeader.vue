<script setup lang="ts">
import { Archive, Label, MagicWand, Mail, MailOpen, ShieldAlert, ShieldCheck, Trash } from '@iconoir/vue'
import { computed } from 'vue'
import type { ThreadDetail } from '../../../bindings/github.com/ousiassllc/nefos-inbox/internal/app/dto'
import { thread as msg } from '../../lib/messages'
import { SHORTCUT_KEYS } from '../../lib/shortcuts'
import { useThreadStore } from '../../stores/thread'
import AccountChip from '../account/AccountChip.vue'
import BackToListButton from '../shell/BackToListButton.vue'
import BaseIconButton from '../ui/BaseIconButton.vue'
import BaseMenu from '../ui/BaseMenu.vue'

const props = defineProps<{
  detail: ThreadDetail
  /** 「AI で要約」を押せない（生成中・API キー未設定）。 */
  summarizeDisabled?: boolean
  summarizeHint?: string
}>()
const emit = defineEmits<{ summarize: [] }>()
const store = useThreadStore()

const labelItems = computed(() => {
  const owned = new Set((props.detail.labels ?? []).map((l) => l.id))
  const items = store.accountLabels.map((l) => ({ key: l.id, label: l.name, checked: owned.has(l.id) }))
  if (items.length > 0) return items
  return [{ key: '', label: store.labelsLoading ? msg.labelsLoading : msg.labelsEmpty, disabled: true }]
})

/** メニューが開いた経路によらず、開いた時点でアカウントのラベルを取得する。 */
function onLabelsOpen(open: boolean): void {
  if (open) void store.loadLabels()
}

function onLabel(key: string): void {
  if (key) void store.toggleLabel(key)
}

const subject = computed(() => props.detail.subject || msg.noSubject)
</script>

<template>
  <header class="thread-header" data-testid="thread-header">
    <div class="title-row">
      <BackToListButton />
      <h2 class="subject" data-testid="thread-subject">{{ subject }}</h2>
      <!-- 操作は一括操作バー（ListToolbar）と同じアイコン＋ツールチップ。文字ラベルだと幅によって 2〜3 段に折り返すため。
           おもな操作（アーカイブか「迷惑メールではない」・ゴミ箱・報告）、その右に補助（AI 要約・ラベル・既読/未読） -->
      <div class="actions" role="toolbar" :aria-label="msg.actions">
        <!-- 迷惑メールのスレッドは INBOX が無いのでアーカイブは意味がない。代わりに「迷惑メールではない」（受信箱へ戻す）を出す -->
        <BaseIconButton v-if="detail.inSpam" :label="msg.notSpam" variant="primary" data-testid="act-not-spam" @click="store.notSpam()">
          <ShieldCheck class="icon" aria-hidden="true" />
        </BaseIconButton>
        <BaseIconButton v-else :label="msg.archive" :shortcut="SHORTCUT_KEYS.archive" data-testid="act-archive" @click="store.archive()">
          <Archive class="icon" aria-hidden="true" />
        </BaseIconButton>
        <BaseIconButton :label="msg.trash" :shortcut="SHORTCUT_KEYS.trash" data-testid="act-trash" @click="store.trash()">
          <Trash class="icon" aria-hidden="true" />
        </BaseIconButton>
        <BaseIconButton v-if="!detail.inSpam" :label="msg.reportSpam" data-testid="act-report-spam" @click="store.reportSpam()">
          <ShieldAlert class="icon" aria-hidden="true" />
        </BaseIconButton>
        <span class="sep" aria-hidden="true" />
        <BaseIconButton :label="msg.aiSummarize" :tooltip="summarizeHint" :disabled="summarizeDisabled" data-testid="act-ai-summarize" @click="emit('summarize')">
          <MagicWand class="icon" aria-hidden="true" />
        </BaseIconButton>
        <BaseMenu :items="labelItems" @select="onLabel" @open="onLabelsOpen">
          <template #trigger>
            <BaseIconButton :label="msg.label" data-testid="act-label">
              <Label class="icon" aria-hidden="true" />
            </BaseIconButton>
          </template>
        </BaseMenu>
        <BaseIconButton
          :label="store.unread ? msg.markRead : msg.markUnread"
          :shortcut="store.unread ? SHORTCUT_KEYS.markRead : SHORTCUT_KEYS.markUnread"
          data-testid="act-toggle-read"
          @click="store.toggleRead()"
        >
          <MailOpen v-if="store.unread" class="icon" aria-hidden="true" />
          <Mail v-else class="icon" aria-hidden="true" />
        </BaseIconButton>
      </div>
    </div>
    <div class="meta-row">
      <span class="meta-label">{{ msg.receivedAt }}</span>
      <AccountChip :account="detail.account" show-email />
      <span class="count">{{ msg.messageCount((detail.messages ?? []).length) }}</span>
    </div>
  </header>
</template>

<style scoped>
.thread-header {
  display: flex;
  flex-direction: column;
  gap: var(--s-2);
  padding: var(--s-3) var(--s-4);
  border-bottom: 1px solid var(--border);
  background: var(--surface);
}

.title-row {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-start;
  justify-content: space-between;
  gap: var(--s-3);
}

.subject {
  flex: 1 1 10rem;
  min-width: min(10rem, 100%);
  margin: 0;
  font-weight: 600;
  font-size: var(--font-size-lg);
  line-height: var(--line-height-lg);
  overflow-wrap: anywhere;
  color: var(--ink);
}

/* 操作は 1 段のまま折り返さない。件名と並べて収まらない幅では、操作の列ごと件名の下へ回る */
.actions {
  display: flex;
  flex: none;
  align-items: center;
  gap: var(--s-1);
  margin-left: auto;
}

.sep {
  width: 1px;
  height: var(--icon-md);
  margin: 0 var(--s-1);
  background: var(--border);
}

.meta-row {
  display: flex;
  align-items: center;
  gap: var(--s-2);
  font-size: var(--font-size-sm);
  line-height: var(--line-height-sm);
  color: var(--mute);
}

.count {
  margin-left: auto;
}
</style>
