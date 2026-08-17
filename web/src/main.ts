import { createApp } from 'vue'
import { createPinia } from 'pinia'
import Console from './App.vue'

const application = createApp(Console)
application.use(createPinia())
application.mount('#app')
