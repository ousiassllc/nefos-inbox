<script setup lang="ts">
import { computed } from 'vue'
import { keyOf } from '../../lib/inboxItems'
import { common, inboxZero as msg } from '../../lib/messages'
import { useInboxZeroStore } from '../../stores/inboxZero'
import { aiDestination } from '../settings/ai/aiDestination'
import LocalAiWaitNote from '../settings/ai/local/LocalAiWaitNote.vue'
import BaseButton from '../ui/BaseButton.vue'
import BaseCheckbox from '../ui/BaseCheckbox.vue'
import BaseDialog from '../ui/BaseDialog.vue'
import Spinner from '../ui/Spinner.vue'

// Inbox Zero の 3 つのダイアログ（#314）。
//   consent : 初めて使うとき、Inbox Zero に選んだ AI へ送る内容への同意（同意前は送らない）。
//   checking: 判断中（最大 100 通を 1 通ずつ選んだ AI へ問い合わせる間）。「やめる」・× ・Esc（Android の戻るも）で判断を中止し、結果を捨てる（#343）。
//   review : 候補の確認の一覧。「差出人・件名」だけをチェックボックスつきで出し（最初は全部チェック済み）、
//            「アーカイブする」でチェックの入ったものだけをアーカイブする。「やめる」・閉じる・Esc は何も変えない。
//            390px では、見出しの上に小さい「Inbox Zero」のラベルを置き、ボタンは全幅の縦並び（上が「アーカイブする」）にする（#377）。
const zero = useInboxZeroStore()
const t = msg

const consentOpen = computed(() => zero.phase === 'consent')
const checkingOpen = computed(() => zero.phase === 'checking')
const reviewOpen = computed(() => zero.phase === 'review')
const count = computed(() => zero.checkedCandidates.length)
/** 同意を求める送信先（選んだ AI。同意の画面は未選択では開かない）。 */
const dest = computed(() => {
  const t = zero.consentTarget
  return t ? aiDestination(t.provider, t.baseUrl, t.loopback) : undefined
})

function onConsentOpen(open: boolean): void {
  if (!open) zero.cancel()
}

function onCheckingOpen(open: boolean): void {
  if (!open) zero.cancel()
}

function onReviewOpen(open: boolean): void {
  if (!open) zero.cancel()
}
</script>

<template>
  <BaseDialog
    :open="consentOpen"
    size="sm"
    :title="t.consentTitle(dest?.providerLabel ?? '')"
    :body-label="t.consentTitle(dest?.providerLabel ?? '')"
    @update:open="onConsentOpen"
  >
    <p class="body" data-testid="inbox-zero-consent-body">{{ t.consentDescription(dest?.providerLabel ?? '', dest?.url ?? '') }}</p>
    <template #footer>
      <BaseButton data-testid="inbox-zero-consent-cancel" @click="zero.cancel()">{{ common.cancel }}</BaseButton>
      <BaseButton variant="primary" data-testid="inbox-zero-consent-agree" @click="zero.agree()">{{ t.consentAgree }}</BaseButton>
    </template>
  </BaseDialog>

  <BaseDialog
    :open="checkingOpen"
    size="sm"
    :title="t.checkingTitle"
    :body-label="t.checkingTitle"
    @update:open="onCheckingOpen"
  >
    <p class="checking" data-testid="inbox-zero-checking"><Spinner /> {{ t.checking }} <LocalAiWaitNote :provider="zero.needsAI ? zero.selectedAI : undefined" /></p>
    <template #footer>
      <BaseButton data-testid="inbox-zero-checking-cancel" @click="zero.cancel()">{{ t.abort }}</BaseButton>
    </template>
  </BaseDialog>

  <BaseDialog
    :open="reviewOpen"
    size="md"
    :eyebrow="t.dialogEyebrow"
    :title="t.dialogTitle"
    stack-footer
    @update:open="onReviewOpen"
  >
    <p class="body">{{ t.dialogDescription }}</p>
    <p class="count" data-testid="inbox-zero-count" aria-live="polite">
      {{ t.selected(count, zero.candidates.length) }}<template v-if="zero.skipped > 0">　{{ t.skipped(zero.skipped) }}</template>
    </p>
    <ul class="list" :aria-label="t.listLabel" data-testid="inbox-zero-list">
      <li v-for="c in zero.candidates" :key="keyOf(c.ref)">
        <!-- biome-ignore lint/a11y/noLabelWithoutControl: 中の BaseCheckbox の根は <span> で、<input> はその中にある（Biome はコンポーネントの中の入力を見つけられない） -->
        <label class="row">
          <BaseCheckbox
            :model-value="zero.checked.has(keyOf(c.ref))"
            :data-testid="`inbox-zero-item-${keyOf(c.ref)}`"
            @update:model-value="zero.toggle(keyOf(c.ref))"
          />
          <span class="text">
            <span class="from">{{ c.from }}</span>
            <span class="subject">{{ c.subject || t.noSubject }}</span>
          </span>
        </label>
      </li>
    </ul>
    <template #footer>
      <BaseButton data-testid="inbox-zero-no" @click="zero.cancel()">{{ t.no }}</BaseButton>
      <BaseButton variant="primary" :disabled="count === 0" data-testid="inbox-zero-yes" @click="zero.confirm()">{{ t.yes }}</BaseButton>
    </template>
  </BaseDialog>
</template>

<style scoped>
.body {
  margin: 0 0 var(--s-3);
  font-size: var(--font-size-base);
  line-height: var(--line-height-base);
}

.body:last-child {
  margin-bottom: 0;
}

.checking {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--s-3);
  margin: 0;
}

.count {
  margin: 0 0 var(--s-2);
  color: var(--mute);
  font-size: var(--font-size-xs);
  line-height: var(--line-height-xs);
}

.list {
  margin: 0;
  padding: 0;
  list-style: none;
  border: 1px solid var(--border);
  border-radius: var(--r-lg);
  overflow: hidden;
}

.list > li + li {
  border-top: 1px solid var(--border);
}

.row {
  display: flex;
  align-items: flex-start;
  gap: var(--s-3);
  padding: var(--s-2) var(--s-3);
  cursor: pointer;
}

.row:hover {
  background: var(--accent-soft);
}

.row .checkbox {
  margin-top: calc((var(--font-size-sm) * var(--line-height-sm) - 18px) / 2);
}

.text {
  display: flex;
  flex-direction: column;
  gap: var(--list-title-caption-gap);
  min-width: 0;
}

.from {
  overflow: hidden;
  font-size: var(--font-size-sm);
  line-height: var(--line-height-sm);
  text-overflow: ellipsis;
  white-space: nowrap;
}

.subject {
  overflow: hidden;
  color: var(--mute-on-soft);
  font-size: var(--font-size-sm);
  line-height: var(--line-height-sm);
  text-overflow: ellipsis;
  white-space: nowrap;
}
</style>
