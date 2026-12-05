<script setup lang="ts">
// <input type="radio"> 1 つ。属性（name・value・checked・disabled・aria-label・data-testid・@change など）はそのまま <input> へ渡る。
</script>

<template>
  <input type="radio" class="radio" />
</template>

<style scoped>
/* ガイドのラジオ（O8）。ブラウザ標準にせず、外枠 --mute・18px・選択時は --accent 地に --bone の点・フォーカスは --accent の outline（3px・offset 2px）。無効は opacity .4（フォームの無効の値）。 */
.radio {
  appearance: none;
  flex: none;
  display: grid;
  place-content: center;
  width: 18px;
  height: 18px;
  margin: 0;
  border: 1px solid var(--mute);
  border-radius: var(--r-full);
  background: var(--surface);
  cursor: pointer;
}

.radio:checked {
  border-color: var(--accent);
  background: var(--accent);
}

.radio:checked::after {
  content: '';
  width: 6px;
  height: 6px;
  border-radius: var(--r-full);
  background: var(--bone);
}

.radio:focus-visible {
  outline: 3px solid var(--accent);
  outline-offset: 2px;
}

.radio:disabled {
  opacity: 0.4;
  cursor: default;
}
</style>
