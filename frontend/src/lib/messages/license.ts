// ライセンス（ousiass-license）の画面の文言。項目と文言は ousiass-license の共通仕様（screens.md §4 L-01〜L-03）のまま。
export const license = {
  /** L-01 キーの入力 */
  key: {
    label: 'ライセンスキー',
    hint: '購入時の画面またはメールに記載のキーを入れてください',
    required: 'ライセンスキーを入力してください',
    activate: '有効にする',
    activating: '有効にしています…',
    reissueHint: 'キーを失くした方はマイページから再発行できます。',
    reissue: 'マイページから再発行',
    purchase: '購入する',
    invalid: 'キーが正しくないか、この製品のキーではありません',
    offline: 'サーバーに接続できません。初回の有効化にはインターネット接続が必要です',
  },

  /** L-02 台数の上限 */
  devices: {
    limit: (max: number) =>
      `このキーで使える ${max} 台がすべて使われています。使っていない端末を解除してください`,
    note: '解除すると、その端末で使っていたすべての製品の登録が消えます。',
    listLabel: '登録されている端末',
    lastSeen: (when: string) => `最終確認: ${when}`,
    lastSeenUnknown: '最終確認: 不明',
    release: '選んだ端末を解除して有効にする',
    releasing: '解除しています…',
  },

  /** L-03 ライセンスの状態 */
  state: {
    heading: 'ライセンス',
    valid: '有効',
    paymentPastDue: '有効（お支払いを確認できていません）',
    updatePayment: '支払い方法を更新',
    contactAdmin: '組織の管理者にお問い合わせください',
    notActivated: 'ライセンスキーを入力して有効にしてください',
    offlineExpired:
      '長い間サーバーに接続できていないため、確認が必要です。インターネットに接続してください',
    clockRollback: '端末の時計がずれています。時刻を合わせてから再度お試しください',
    invalidLease: 'ライセンス情報を確認できません。キーを入れ直してください',
    stopped: 'ライセンスが止まっています',
    /** 停止の理由（inactiveReason） */
    stop: {
      canceled: '契約が終了しています',
      payment: 'お支払いを確認できないため停止しています',
      revoked: 'このキーは無効になっています。お問い合わせください',
      unassigned: '組織の管理者が席の割り当てを解除しました',
    },
    labelStatus: '状態',
    labelPlan: 'プラン',
    prioritySupport: '優先サポート',
    labelLicensee: '契約者',
    seatOf: (organization: string) => `${organization} の席`,
    labelKey: 'キー',
    offline: (expiresAt: string) =>
      `オフラインで確認しました。${expiresAt} までに一度インターネットに接続してください`,
    checking: 'ライセンスを確認しています…',
  },

  /** 操作 */
  actions: {
    openPortal: 'マイページを開く',
    deactivate: 'この端末の登録を解除',
    deactivateTitle: 'この端末の登録を解除しますか？',
    deactivateDetail:
      'この端末のライセンスの登録を解除します。メールやアカウントのデータは消えません。もう一度使うにはキーの入力が必要です。',
    deactivateConfirm: '解除する',
    recheck: 'もう一度確認',
    checkUpdate: '更新を確認',
    checkingUpdate: '確認中…',
    openFailed: 'ブラウザを開けませんでした。',
  },

  /** このビルドでは使えないとき */
  unavailable: 'このビルドではライセンスを確認できません',

  /** 上部の帯 */
  banner: {
    open: 'ライセンスを開く',
  },
} as const
