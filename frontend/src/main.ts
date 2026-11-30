import { createPinia } from 'pinia'
import { createApp } from 'vue'
import App from './App.vue'
import { guardPageZoom } from './composables/pageZoomGuard'
import { createErrorReporter } from './lib/errorReporter'

const app = createApp(App)
// マウント前に取り付ける（起動時のエラーも拾う）。
createErrorReporter().install(app)
// トラックパッドのピンチで画面全体が拡大・ずれないようにする（#477）。
guardPageZoom(document)
app.use(createPinia()).mount('#app')
