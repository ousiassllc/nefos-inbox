<script setup lang="ts">
import { computed, ref } from 'vue'
import type { LicenseStatus } from '../../../../bindings/github.com/ousiassllc/nefos-inbox/internal/app/dto'
import { parseBindingError } from '../../../lib/api'
import { formatDateTime } from '../../../lib/format'
import { hasPaymentWarning, stateText } from '../../../lib/license/status'
import { license as msg } from '../../../lib/messages'
import { useLicenseStore } from '../../../stores/license'
import { useUiStore } from '../../../stores/ui'
import BaseButton from '../../ui/BaseButton.vue'
import ConfirmDialog from '../../ui/ConfirmDialog.vue'

// ライセンスの状態（L-03）。状態・プラン・契約者・キー（マスク）・オフラインの表示と、操作（マイページ・登録の解除・更新を確認）。
// 状態を知らせるだけで、機能は止めない。
const props = defineProps<{ status: LicenseStatus }>()

const license = useLicenseStore()
const ui = useUiStore()

const text = computed(() => stateText(props.status))
const warn = computed(() => hasPaymentWarning(props.status))
const valid = computed(() => props.status.valid && !warn.value)
const offline = computed(() => {
  const at = props.status.leaseExpiresAt ? Date.parse(props.status.leaseExpiresAt) : Number.NaN
  if (!props.status.offline || Number.isNaN(at)) return ''
  return msg.state.offline(formatDateTime(at))
})
const licensee = computed(() =>
  props.status.seat && props.status.organizationName
    ? msg.state.seatOf(props.status.organizationName)
    : '',
)

const confirmOpen = ref(false)
const deactivating = ref(false)

async function deactivate(): Promise<void> {
  deactivating.value = true
  try {
    await license.deactivate()
    confirmOpen.value = false
  } catch (e) {
    ui.pushAlert(parseBindingError(e).message)
  } finally {
    deactivating.value = false
  }
}
</script>

<template>
  <div class="state" data-testid="license-state">
    <dl class="info">
      <dt>{{ msg.state.labelStatus }}</dt>
      <dd data-testid="license-status-text" :class="{ ok: valid }">{{ text }}</dd>
      <template v-if="status.plan">
        <dt>{{ msg.state.labelPlan }}</dt>
        <dd data-testid="license-plan">
          {{ status.plan }}
          <span v-if="status.prioritySupport" class="badge" data-testid="license-priority">
            {{ msg.state.prioritySupport }}
          </span>
        </dd>
      </template>
      <template v-if="licensee">
        <dt>{{ msg.state.labelLicensee }}</dt>
        <dd data-testid="license-licensee">{{ licensee }}</dd>
      </template>
      <template v-if="status.maskedKey">
        <dt>{{ msg.state.labelKey }}</dt>
        <dd class="mono" data-testid="license-key">{{ status.maskedKey }}</dd>
      </template>
    </dl>
    <p v-if="warn" class="hint" data-testid="license-warning">
      {{ status.seat ? msg.state.contactAdmin : '' }}
      <BaseButton v-if="!status.seat" size="sm" data-testid="license-update-payment" @click="license.open('portal')">
        {{ msg.state.updatePayment }}
      </BaseButton>
    </p>
    <p v-if="offline" class="hint" role="status" data-testid="license-offline">{{ offline }}</p>
    <div class="actions">
      <BaseButton data-testid="license-portal" @click="license.open('portal')">{{ msg.actions.openPortal }}</BaseButton>
      <BaseButton data-testid="license-deactivate" @click="confirmOpen = true">
        {{ msg.actions.deactivate }}
      </BaseButton>
    </div>
    <ConfirmDialog
      v-model:open="confirmOpen"
      :title="msg.actions.deactivateTitle"
      :detail="msg.actions.deactivateDetail"
      :confirm-label="msg.actions.deactivateConfirm"
      :busy="deactivating"
      @confirm="deactivate"
    />
  </div>
</template>

<style scoped>
.state {
  display: flex;
  flex-direction: column;
  gap: var(--s-3);
}

.info {
  display: grid;
  grid-template-columns: max-content 1fr;
  gap: var(--s-1) var(--s-3);
  margin: 0;
}

.info dt {
  color: var(--mute);
}

.info dd {
  margin: 0;
  overflow-wrap: anywhere;
}

.mono {
  font-family: var(--font-mono);
}

.badge {
  margin-left: var(--s-2);
  padding: 0 var(--s-2);
  border: 1px solid var(--border);
  border-radius: var(--r-sm);
  color: var(--mute);
  font-size: var(--font-size-xs);
}

.hint {
  display: flex;
  align-items: center;
  gap: var(--s-2);
  margin: 0;
  color: var(--mute);
  font-size: var(--font-size-sm);
  line-height: var(--line-height-sm);
}

.actions {
  display: flex;
  flex-wrap: wrap;
  gap: var(--s-2);
}
</style>
