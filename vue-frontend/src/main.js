import { createApp } from 'vue'
import App from './App.vue'
import router from './router'
import {
  ElButton,
  ElCard,
  ElCol,
  ElForm,
  ElFormItem,
  ElHeader,
  ElIcon,
  ElInput,
  ElMain,
  ElRow
} from 'element-plus'
import 'element-plus/es/components/button/style/css'
import 'element-plus/es/components/card/style/css'
import 'element-plus/es/components/col/style/css'
import 'element-plus/es/components/form/style/css'
import 'element-plus/es/components/form-item/style/css'
import 'element-plus/es/components/header/style/css'
import 'element-plus/es/components/icon/style/css'
import 'element-plus/es/components/input/style/css'
import 'element-plus/es/components/main/style/css'
import 'element-plus/es/components/message/style/css'
import 'element-plus/es/components/message-box/style/css'
import 'element-plus/es/components/row/style/css'

const app = createApp(App)
app.use(router)
app.component('ElButton', ElButton)
app.component('ElCard', ElCard)
app.component('ElCol', ElCol)
app.component('ElForm', ElForm)
app.component('ElFormItem', ElFormItem)
app.component('ElHeader', ElHeader)
app.component('ElIcon', ElIcon)
app.component('ElInput', ElInput)
app.component('ElMain', ElMain)
app.component('ElRow', ElRow)
app.mount('#app')
