<script setup lang="ts">
import { common } from '../../lib/messages'
import { vRipple } from '../../lib/ripple'
import BaseTooltip from './BaseTooltip.vue'

// 属性（click・data-testid など）は BaseTooltip ではなくボタンへ渡す
defineOptions({ inheritAttrs: false })

withDefaults(
  defineProps<{
    label: string
    /** ツールチップを `label` と別の文言にする（押せない理由の案内など。読み上げの名前は `label` のまま） */
    tooltip?: string
    /** 指定するとツールチップを「ラベル (キー)」にする（無ければラベルだけ。どちらも `title` は出さない） */
    shortcut?: string
    variant?: 'primary' | 'secondary' | 'danger' | 'ghost'
    disabled?: boolean
    /** 処理中。押せなくするが、中のスピナーを読ませるので opacity は掛けない（BaseButton の loading と同じ） */
    loading?: boolean
    /** 押せない見た目（opacity .4・not-allowed）にするが、本物の disabled にはしない。disabled の要素にはツールチップも、タッチのタップも届かないので、理由の案内（ツールチップ・インラインアラート）を残したいときに使う。`aria-disabled` を付け、ホバーとリップルは出さない */
    blocked?: boolean
  }>(),
  { variant: 'ghost', disabled: false, loading: false, blocked: false },
)
</script>

<template>
  <BaseTooltip :text="tooltip ?? (shortcut ? common.shortcutHint(label, shortcut) : label)">
    <button
      v-bind="$attrs"
      v-ripple
      class="icon-btn"
      :class="`icon-btn-${variant}`"
      type="button"
      :aria-label="label"
      :disabled="disabled || loading"
      :aria-busy="loading || undefined"
      :aria-disabled="blocked || undefined"
    >
      <slot />
    </button>
  </BaseTooltip>
</template>

<style scoped>
.icon-btn {
  flex: none;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: var(--control-h-sm);
  height: var(--control-h-sm);
  padding: 0;
  border: 1px solid transparent;
  border-radius: var(--r-md);
  background: transparent;
  color: var(--ink);
  font-size: var(--font-size-base);
  line-height: 1;
  cursor: pointer;
  /* ホバーは色・背景だけ（180ms） */
  transition: background-color var(--motion-base) var(--ease-out);
}

.icon-btn:hover:not(:disabled):not([aria-disabled='true']) {
  background: var(--accent-soft);
}

.icon-btn:disabled:not([aria-busy='true']) {
  opacity: 0.4;
  cursor: not-allowed;
}

/* blocked: 見た目は disabled と同じ（本物の disabled ではない） */
.icon-btn[aria-disabled='true'] {
  opacity: 0.4;
  cursor: not-allowed;
}

.icon-btn[aria-busy='true'] {
  cursor: progress;
}

.icon-btn-secondary {
  border-color: var(--border);
  background: transparent;
}

.icon-btn-primary {
  background: var(--accent);
  color: var(--bone);
}

/* 主ボタンは地が --accent なので、スピナーは文字色（--bone）で描く（BaseButton の .btn-primary .spinner と同じ。既定の --accent だと溶ける）。Spinner は呼び出し側がスロットへ入れるので :slotted で当てる */
.icon-btn-primary :slotted(.spinner) {
  color: var(--bone);
  border-color: color-mix(in srgb, currentColor 25%, transparent);
  border-top-color: currentColor;
}

.icon-btn-primary:hover:not(:disabled):not([aria-disabled='true']) {
  background: color-mix(in srgb, var(--accent) 85%, var(--bone));
}

.icon-btn-danger {
  color: var(--danger);
}
</style>
