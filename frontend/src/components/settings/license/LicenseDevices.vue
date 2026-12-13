<script lang="ts">
/** キーに登録されている端末（台数の上限のとき、解除する端末を選ばせる）。 */
export interface LicenseDevice {
  id: string
  label: string
  lastSeenAt?: string
}
</script>

<script setup lang="ts">
import { ref } from 'vue'
import { formatDateTime } from '../../../lib/format'
import { license as msg } from '../../../lib/messages'
import BaseButton from '../../ui/BaseButton.vue'
import BaseRadio from '../../ui/BaseRadio.vue'

// 台数の上限（L-02）。端末名と最終確認日時を並べ、選んだ端末を解除して、あらためて有効にしてもらう（呼び出し側）。
defineProps<{ devices: LicenseDevice[]; text: string; releasing: boolean }>()
const emit = defineEmits<{ release: [deviceId: string] }>()

const selected = ref('')

function lastSeen(d: LicenseDevice): string {
  const ms = d.lastSeenAt ? Date.parse(d.lastSeenAt) : Number.NaN
  return Number.isNaN(ms) ? msg.devices.lastSeenUnknown : msg.devices.lastSeen(formatDateTime(ms))
}
</script>

<template>
  <div class="devices" data-testid="license-devices" role="alert">
    <p class="limit">{{ text }}</p>
    <p class="note">{{ msg.devices.note }}</p>
    <ul class="list" :aria-label="msg.devices.listLabel">
      <li v-for="d in devices" :key="d.id">
        <!-- biome-ignore lint/a11y/noLabelWithoutControl: 中の BaseRadio の根は <input> だが、Biome はコンポーネントの中の入力を見つけられない -->
        <label class="row">
          <BaseRadio
            name="license-device"
            :value="d.id"
            :checked="selected === d.id"
            :disabled="releasing"
            @change="selected = d.id"
          />
          <span class="label">{{ d.label }}</span>
          <span class="seen">{{ lastSeen(d) }}</span>
        </label>
      </li>
    </ul>
    <div class="actions">
      <BaseButton
        variant="danger"
        :disabled="selected === ''"
        :loading="releasing"
        data-testid="license-release"
        @click="emit('release', selected)"
      >
        {{ releasing ? msg.devices.releasing : msg.devices.release }}
      </BaseButton>
    </div>
  </div>
</template>

<style scoped>
.devices {
  display: flex;
  flex-direction: column;
  gap: var(--s-2);
}

.limit,
.note {
  margin: 0;
  font-size: var(--font-size-sm);
  line-height: var(--line-height-sm);
}

.note {
  color: var(--mute);
}

.list {
  display: flex;
  flex-direction: column;
  gap: var(--s-2);
  margin: 0;
  padding: 0;
  list-style: none;
}

.row {
  display: flex;
  align-items: center;
  gap: var(--s-3);
  min-height: var(--control-h);
  cursor: pointer;
}

.label {
  font-size: var(--font-size-sm);
  line-height: var(--line-height-sm);
}

.seen {
  margin-left: auto;
  color: var(--mute);
  font-size: var(--font-size-sm);
  line-height: var(--line-height-sm);
}

.actions {
  display: flex;
}
</style>
