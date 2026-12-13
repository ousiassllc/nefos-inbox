<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted } from 'vue'
import { setSendConfirmEnabled } from '../../composables/useSendConfirmSetting'
import { parseBindingError } from '../../lib/api'
import { settings as msg } from '../../lib/messages'
import { useNotificationsStore } from '../../stores/notifications'
import { useSettingsStore } from '../../stores/settings'
import { useUiStore } from '../../stores/ui'
import BaseButton from '../ui/BaseButton.vue'
import BaseSwitch from '../ui/BaseSwitch.vue'
import NotifyScopeField from './general/NotifyScopeField.vue'
import UpdateSettings from './general/UpdateSettings.vue'

const store = useSettingsStore()
const ui = useUiStore()
const notifications = useNotificationsStore()

// 通知の許可は OS の設定画面で変えられるため、設定を開いたとき・アプリへ戻ったときに読み直す。
function refreshPermission(): void {
  void notifications.refresh()
}
onMounted(() => {
  refreshPermission()
  window.addEventListener('focus', refreshPermission)
})
onBeforeUnmount(() => window.removeEventListener('focus', refreshPermission))

const info = computed(() => store.appInfo)
/** 保存先のパスを、区切り（/ と \）の直後で折り返せるように分ける（単語の途中で切れないように。#400）。 */
const dataDirParts = computed(() => (info.value?.dataDir ?? '').split(/(?<=[/\\])/))

async function toggleSendConfirm(enabled: boolean): Promise<void> {
  try {
    await setSendConfirmEnabled(enabled)
  } catch (e) {
    ui.pushAlert(parseBindingError(e).message)
  }
}
</script>

<template>
  <section class="general" :aria-label="msg.tabs.general">
    <!-- 送信前の確認画面（#313）。既定はオン。オフでも、警告が 1 件でもあるときは確認画面を出す（取り違え・空送信を止める。仕様で確定）。 -->
    <div class="block" data-testid="send-confirm">
      <div class="toggle">
        <BaseSwitch
          :model-value="info?.sendConfirmEnabled ?? true"
          :ariaLabel="msg.general.sendConfirmSwitch"
          @update:model-value="toggleSendConfirm"
        />
        <strong>{{ msg.general.sendConfirm }}</strong>
      </div>
      <p class="body">{{ msg.general.sendConfirmHint }}</p>
    </div>

    <!-- 新着通知の対象（#395）。Windows・Android とも出す。 -->
    <NotifyScopeField />

    <!-- 更新確認と自動アップデート。アプリ内の更新確認を持たない OS（Android）では何も出さない。 -->
    <UpdateSettings />

    <!-- 通知の許可を管理する OS（Android）だけ。許可されていないと、閉じているあいだの新着をお知らせできない。 -->
    <div
      v-if="notifications.permission !== 'unsupported'"
      class="block"
      data-testid="notification-permission"
      :data-state="notifications.permission"
    >
      <h3 class="block-title">{{ msg.notifications.heading }}</h3>
      <p v-if="notifications.permission === 'granted'" class="hint" role="status">
        {{ msg.notifications.granted }}
      </p>
      <template v-else>
        <p class="body" role="status">{{ msg.notifications.denied }}</p>
        <p class="hint">{{ msg.notifications.deniedHint }}</p>
        <div class="check">
          <BaseButton @click="notifications.request()">{{ msg.notifications.request }}</BaseButton>
          <BaseButton @click="notifications.openSettings()">
            {{ msg.notifications.openSettings }}
          </BaseButton>
        </div>
      </template>
    </div>

    <dl class="info">
      <dt>{{ msg.general.version }}</dt>
      <dd class="path" data-testid="app-version">{{ info?.version ?? msg.general.unknown }}</dd>
      <dt>{{ msg.general.dataDir }}</dt>
      <dd class="path" data-testid="app-datadir">
        <template v-if="info?.dataDir">
          <template v-for="(part, i) in dataDirParts" :key="i">{{ part }}<wbr /></template>
        </template>
        <template v-else>{{ msg.general.unknown }}</template>
      </dd>
    </dl>
    <p class="hint">{{ msg.general.dataDirHint }}</p>
  </section>
</template>

<style scoped>
.general {
  display: flex;
  flex-direction: column;
  gap: var(--gap-field);
}

.block {
  display: flex;
  flex-direction: column;
  gap: var(--s-2);
}

/* 下位の題（AIApiKey の .sub と同じ sm・600）。 */
.block-title {
  margin: 0;
  color: var(--ink);
  font-size: var(--font-size-sm);
  font-weight: 600;
  line-height: var(--line-height-sm);
}

.toggle,
.check {
  display: flex;
  align-items: center;
  gap: var(--s-2);
}

.hint {
  margin: 0;
  color: var(--mute);
  font-size: var(--font-size-sm);
  line-height: var(--line-height-sm);
}

.body {
  margin: 0;
  color: var(--ink);
  font-size: var(--font-size-sm);
  line-height: var(--line-height-sm);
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
}

.path {
  font-family: var(--font-mono);
  overflow-wrap: anywhere;
}

/* 狭い幅（Android など）は、ラベルの下に値を置く縦並びにする。長いパスに幅を譲り、単語の途中で切れないようにする（#400）。 */
@media (max-width: 640px) {
  .info {
    grid-template-columns: minmax(0, 1fr);
    gap: 0;
  }

  .info dd + dt {
    margin-top: var(--s-3);
  }

  .info dd {
    margin-top: var(--s-1);
  }
}
</style>
