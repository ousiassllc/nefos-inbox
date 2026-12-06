<script setup lang="ts">
import { DoubleCheck } from '@iconoir/vue'
import { computed, onMounted } from 'vue'
import { inboxZero as msg } from '../../lib/messages'
import { useInboxZeroStore } from '../../stores/inboxZero'
import { usePlatformStore } from '../../stores/platform'
import BaseIconButton from '../ui/BaseIconButton.vue'
import Spinner from '../ui/Spinner.vue'

// Inbox Zero ボタン（#314）。「すべて」タブの左に置く、アイコンだけの控えめな二次ボタン。
// 押せないとき（一覧が空・Inbox Zero に選んだ AI が無い／つながっていない・理由がすべてオフ）は、BaseIconButton の blocked で見た目だけ無効にし、
// 本物の disabled にはしない（disabled の要素にはツールチップも、タッチのタップも届かない）。ツールチップとタップ時のインラインアラート（ui.pushNotice）で理由を出す。
// 判断中は loading（スピナー・aria-busy）で、二度押しできない。
const zero = useInboxZeroStore()
const platform = usePlatformStore()
onMounted(() => void zero.loadReasons())

const checking = computed(() => zero.phase === 'checking')
const blocked = computed(() => zero.blockedReason)
const label = computed(() =>
  blocked.value ? `${msg.label}（${blocked.value}）` : msg.label,
)

function onClick(): void {
  void zero.start()
}
</script>

<template>
  <BaseIconButton
    variant="secondary"
    :label="label"
    :tooltip="blocked ?? msg.label"
    :blocked="!!blocked && !checking"
    :loading="checking"
    data-testid="inbox-zero"
    @click="onClick"
  >
    <Spinner v-if="checking" />
    <DoubleCheck v-else :class="platform.touchUi ? 'icon icon-lg' : 'icon'" aria-hidden="true" />
  </BaseIconButton>
</template>
