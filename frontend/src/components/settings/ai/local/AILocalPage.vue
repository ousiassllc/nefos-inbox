<script setup lang="ts">
import { computed, onMounted, ref, useId, watch } from 'vue'
import { parseBindingError } from '../../../../lib/api'
import { settings as msg } from '../../../../lib/messages'
import { useLocalAiStore } from '../../../../stores/localAi'
import { useSettingsStore } from '../../../../stores/settings'
import { useUiStore } from '../../../../stores/ui'
import BaseRadio from '../../../ui/BaseRadio.vue'
import AILocalExternalSection from './AILocalExternalSection.vue'
import AILocalManagedSection from './AILocalManagedSection.vue'

// ローカルAI（Ollama。#458。Windows のみ）のページ（「AI のつなぎ先」の一覧の行から開く）。ここで行うのは、つなぎ方の選択と、そのつなぎ方の準備
// （managed = Ollama の導入・モデルの取得、external = Base URL・接続テスト・任意の API キー・同意）。使うモデルは「機能ごとに使う AI」で選ぶ。
// つなぎ方のラジオ: managed を選ぶとすぐ保存する。external は Base URL が要るので、選ぶと入力欄を出し、「保存」で SetAILocalConnection を呼ぶ。
const store = useSettingsStore()
const local = useLocalAiStore()
const ui = useUiStore()
const t = msg.ai.local

const savedMode = computed<'managed' | 'external'>(() => (store.aiConfig?.local?.mode === 'external' ? 'external' : 'managed'))
const mode = ref<'managed' | 'external'>(savedMode.value)
const error = ref<string>()
/** external の Base URL の入力中の値。managed に切り替えて戻っても（このページを開いている間は）消さない。 */
const externalDraft = ref<string>()
// 設定の読み込みが遅れて保存済みのつなぎ方が分かったとき・保存で変わったときは、それに合わせる。
watch(savedMode, (m) => (mode.value = m))
const labelId = useId()

async function choose(next: 'managed' | 'external'): Promise<void> {
  error.value = undefined
  mode.value = next
  if (next === 'external' || next === savedMode.value) return
  try {
    await local.setConnection('managed', '')
  } catch (e) {
    mode.value = savedMode.value
    error.value = parseBindingError(e).message
  }
}

// 「ログイン」「API キーを追加」から来た印（takeAiConnectStart）は、このページでは使わない。消しておく（次に開くページで効かないように）。
onMounted(() => {
  ui.takeAiConnectStart()
})
</script>

<template>
  <section class="ai" :aria-label="t.name" data-testid="ai-local-page">
    <div class="group">
      <h3 class="heading">{{ t.name }}</h3>
      <p class="intro">{{ t.pageIntro }}</p>
    </div>

    <div class="modes">
      <h4 :id="labelId" class="sub">{{ t.modeLabel }}</h4>
      <div class="radios" role="radiogroup" :aria-labelledby="labelId" data-testid="local-ai-mode">
        <!-- biome-ignore lint/a11y/noLabelWithoutControl: 中の BaseRadio の根は <input> だが、Biome はコンポーネントの中の入力を見つけられない -->
        <label class="choice">
          <BaseRadio
            name="local-ai-mode"
            value="managed"
            :checked="mode === 'managed'"
            data-testid="local-ai-mode-managed"
            @change="choose('managed')"
          />
          <span>{{ t.modeManaged }}</span>
        </label>
        <!-- biome-ignore lint/a11y/noLabelWithoutControl: 中の BaseRadio の根は <input> だが、Biome はコンポーネントの中の入力を見つけられない -->
        <label class="choice">
          <BaseRadio
            name="local-ai-mode"
            value="external"
            :checked="mode === 'external'"
            data-testid="local-ai-mode-external"
            @change="choose('external')"
          />
          <span>{{ t.modeExternal }}</span>
        </label>
      </div>
      <p v-if="error" class="error" role="alert">{{ error }}</p>
    </div>

    <template v-if="mode === 'managed'">
      <p v-if="local.status?.supported" class="note" data-testid="local-ai-note">{{ t.noKeyNote }}</p>
      <AILocalManagedSection @connect-external="choose('external')" />
    </template>
    <template v-else>
      <p v-if="savedMode !== 'external'" class="note" data-testid="local-ai-external-save-note">{{ t.externalSaveNote }}</p>
      <AILocalExternalSection v-model:draft="externalDraft" />
    </template>
  </section>
</template>

<style scoped>
.ai {
  display: flex;
  flex-direction: column;
  gap: var(--gap-field);
}

.group,
.modes {
  display: flex;
  flex-direction: column;
  gap: var(--s-2);
}

.heading {
  margin: 0;
  font-weight: 600;
  font-size: var(--font-size-base);
}

.sub {
  margin: 0;
  font-weight: 600;
  font-size: var(--font-size-sm);
  line-height: var(--line-height-sm);
}

.intro,
.note {
  margin: 0;
  font-size: var(--font-size-sm);
  line-height: var(--line-height-sm);
}

.radios {
  display: flex;
  flex-direction: column;
  gap: var(--s-2);
}

.choice {
  display: flex;
  align-items: center;
  gap: var(--s-2);
  min-height: var(--control-h);
  font-size: var(--font-size-sm);
  line-height: var(--line-height-sm);
  cursor: pointer;
}

.error {
  margin: 0;
  color: var(--danger);
  font-size: var(--font-size-sm);
  line-height: var(--line-height-sm);
}
</style>
