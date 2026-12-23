import {createApp} from 'vue';
import App from './App.vue';
import './style.css';
// 正式建置由 Vite 移除開發展示入口，不依賴登入或後端。
if (import.meta.env.DEV && location.hash === '#/error-preview') {
  void import('./views/ErrorPreviewView.vue').then(({default:View})=>createApp(View).mount('#app'));
} else if (import.meta.env.DEV && (location.pathname.replace(/\/$/, '') === '/ui-kit' || location.hash === '#/ui-kit')) {
  void import('./views/UiKitView.vue').then(({default:UiKitView})=>createApp(UiKitView).mount('#app'));
} else {
  createApp(App).mount('#app');
}
