import '@fontsource-variable/inter'
import '@/styles/tokens.css'
import '@/styles/base.css'

import { createPinia } from 'pinia'
import { createApp, watch } from 'vue'
import { createWebHistory } from 'vue-router'

import App from '@/App.vue'
import { newRouter } from '@/router'
import { useSession } from '@/stores/session'

const app = createApp(App)
app.use(createPinia())
const router = newRouter(createWebHistory())
app.use(router)

// The session can end at any moment, also because of a logout in another tab.
const session = useSession()
watch(
  () => session.user,
  (user, before) => {
    if (before && !user) void router.push({ name: 'login' })
  },
)

app.mount('#app')
