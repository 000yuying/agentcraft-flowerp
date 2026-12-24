<script setup lang="ts">
import { ArrowRight, Check, Menu, Moon, Plus, Sun, X } from '@lucide/vue';
import {computed,nextTick,onMounted,onUnmounted,ref,watch} from 'vue';
import {request,describeLoginError,type Session} from './api';
import {workspace as w,refresh,fail,api,can,readPending} from './workspace';
import NetworkNotice from './components/NetworkNotice.vue';
import ListSkeleton from './components/ListSkeleton.vue';
import BrandLogo from './components/BrandLogo.vue';
import ErrorPage from './components/ErrorPage.vue';
import DashboardView from './views/DashboardView.vue';
import InventoryView from './views/InventoryView.vue';
import InventoryOverviewView from './views/InventoryOverviewView.vue';
import OrdersView from './views/OrdersView.vue';
import CreateOrderView from './views/CreateOrderView.vue';
import ReceivingView from './views/ReceivingView.vue';
import DetailView from './views/DetailView.vue';
import PurchasesView from './views/PurchasesView.vue';
import PurchaseView from './views/PurchaseView.vue';
import UiState from './components/ui/UiState.vue';
import {loadDemo,demoNotice,type DemoInfo} from './lib/demo';
const route=ref(location.hash.slice(1)||'/dashboard');
const menu=ref(false),menuButton=ref<HTMLButtonElement|null>(null),drawer=ref<HTMLElement|null>(null);
const email=ref(''),password=ref(''),showPassword=ref(false);
const search=ref('');
const demo=ref<DemoInfo|null>(null);
const recovery=ref<'order'|'receive'|null>(null);
const theme=ref(localStorage.getItem('flowerp.theme')||(matchMedia('(prefers-color-scheme: dark)').matches?'dark':'light'));
const nav = [
  { path: '/dashboard', title: '儀表板', permission: 'dashboard.view' },
  { path: '/inventory', title: '庫存', permission: 'inventory.view' },
  { path: '/purchases', title: '採購單', permission: 'purchase_orders.view' },
  { path: '/receipts', title: '入庫單', permission: 'receipts.view' },
  { path: '/receiving', title: '點收入庫', permission: 'receipts.view' },
  { path: '/products', title: '商品', permission: 'inventory.view' },
];
const visibleNav=computed(()=>nav.filter(n=>can(n.permission)));
const home=()=>visibleNav.value[0]?.path??'/dashboard';
const allowed=computed(()=>can(nav.find(n=>page.value.startsWith(n.path))?.permission??''));
const page=computed(()=>route.value.split('?')[0]??'/dashboard');
const knownPage=computed(()=>['/','/login',...nav.map(n=>n.path),'/receipts/new','/purchases/new'].includes(page.value)||/^\/purchases\/[1-9]\d*$/.test(page.value)||/^\/receipts\/[1-9]\d*$/.test(page.value)||/^\/receiving\/[^/]+$/.test(page.value));
watch(()=>w.session,session=>{if(!session&&knownPage.value){history.replaceState(null,'',location.pathname+'#/login');route.value='/login'}else if(route.value==='/login'||!location.hash){route.value=home();history.replaceState(null,'',location.pathname+'#'+route.value)}},{immediate:true});
// 這些頁面自行載入並提供重試，不必等初始資料；其餘頁面直接使用 workspace 的商品、供應商、儲位或儀表板。
const needsWorkspace=computed(()=>!['/inventory','/receipts','/purchases'].includes(page.value)&&!/^\/receipts\/[1-9]\d*$/.test(page.value));
const title=computed(()=>page.value==='/receipts/new'?'建立預計入庫單':page.value.startsWith('/receipts/')?'入庫單明細':nav.find(n=>page.value.startsWith(n.path))?.title??'找不到頁面');
const inventoryQuery=computed(()=>new URLSearchParams(route.value.split('?')[1]).get('q')??'');
function changed(){route.value=location.hash.slice(1)||'/dashboard';if(route.value==='/'||route.value==='/login'&&w.session){route.value=w.session?home():'/login';history.replaceState(null,'',location.pathname+'#'+route.value)};menu.value=false;if(w.session&&!w.refreshFailure)w.error='';w.refreshFailure=null;document.getElementById('main')?.focus()}
function toggleTheme(){theme.value=theme.value==='light'?'dark':'light';document.documentElement.dataset.theme=theme.value;localStorage.setItem('flowerp.theme',theme.value)}
function closeMenu(){menu.value=false;menuButton.value?.focus()}
function keyboard(e:KeyboardEvent){if(!menu.value)return;if(e.key==='Escape')closeMenu();if(e.key==='Tab'){const items=drawer.value?.querySelectorAll<HTMLElement>('a,button');if(!items?.length)return;const first=items[0]!,last=items[items.length-1]!;if(e.shiftKey&&document.activeElement===first){e.preventDefault();last.focus()}else if(!e.shiftKey&&document.activeElement===last){e.preventDefault();first.focus()}}}
async function retryLoad(){await refresh();if(w.session&&!w.refreshFailure){await nextTick();document.getElementById('main')?.focus()}}
async function openMenu(){menu.value=true;setTimeout(()=>drawer.value?.querySelector('button')?.focus(),0)}
async function login(){if(w.busy)return;w.error='';w.busy=true;try{const login=await request<Session>('/session',null,'POST',{email:email.value,password:password.value});const me=await request<{data:Pick<Session,'user'|'permissions'>}>('/session',login.token);w.session={...login,...me.data};password.value='';try{recovery.value=readPending('order')?'order':readPending('receive')?'receive':null}catch{recovery.value=null}if(!location.hash||location.hash==='#main')location.hash=home();await refresh()}catch(e){w.error=describeLoginError(e)}finally{w.busy=false}}
async function logout(){w.error='';try{await api('/session','DELETE');w.session=null;w.products=[];w.dashboard=null;w.ready=false}catch(e){fail(e)}}
function fillDemo(account:string){email.value=account;password.value=demo.value?.password??''}
const roleText:Record<string,string>={operator:'建立採購單與預計入庫單，並點收入庫。',purchaser:'依庫存建立採購單，送主管核准。',manager:'核准或退回採購單，也能建單與點收。',viewer:'只能查詢，不能建單或確認入庫。'};
const selectedRole=computed(()=>demo.value?.accounts.find(a=>a.email===email.value)??null);
const copied=ref(false);
async function copyDemoPassword(){if(!demo.value?.password)return;try{await navigator.clipboard.writeText(demo.value.password);copied.value=true;setTimeout(()=>copied.value=false,2000)}catch{copied.value=false}}
function skipMain(){document.getElementById('main')?.focus()}
function submitSearch(){location.hash='/inventory?q='+encodeURIComponent(search.value)}
onMounted(()=>{document.documentElement.dataset.theme=theme.value;void loadDemo().then(info=>{demo.value=info;if(info?.password&&!email.value&&info.accounts[0])fillDemo(info.accounts[0].email)});if(w.session)void refresh();window.addEventListener('hashchange',changed);window.addEventListener('keydown',keyboard)});
onUnmounted(()=>{window.removeEventListener('hashchange',changed);window.removeEventListener('keydown',keyboard)});
</script>
<template>
 <NetworkNotice/>
 <a class="skip" href="#main" @click.prevent="skipMain">跳至主要內容</a>
 <p v-if="demo&&w.session" class="demo-banner warning" role="note">{{demoNotice(demo.reset_minutes)}}</p>
 <ErrorPage v-if="!knownPage" kind="404"/>
 <ErrorPage v-else-if="w.session&&allowed&&needsWorkspace&&!w.ready&&w.refreshFailure" :kind="w.refreshFailure" :retrying="w.busy" @retry="retryLoad"/>
 <div v-else-if="!w.session" class="login-page"><main id="main" tabindex="-1" class="card login-card stack" :class="{'login-wide':demo}">
  <div class="row between"><BrandLogo :size="44"/><button class="icon-button" aria-label="切換深淺色模式" @click="toggleTheme"><component :is="theme==='light'?Moon:Sun" :stroke-width="1.8" aria-hidden="true"/></button></div>
  <div class="login-layout"><div class="stack login-intro"><div><h1>FlowERP 倉儲進銷存</h1><p class="muted">{{demo?'選一個角色，就能直接登入試用':'請使用管理人員建立的帳號登入'}}</p></div><section v-if="demo" class="stack demo-accounts" aria-label="示範帳號"><div class="demo-roles" role="radiogroup" aria-label="選擇示範角色"><button v-for="a in demo.accounts" :key="a.email" type="button" role="radio" class="demo-role" :class="{'is-selected':selectedRole?.email===a.email}" :aria-checked="selectedRole?.email===a.email" :disabled="!demo.password||w.busy" @click="fillDemo(a.email)"><span class="demo-role-head"><strong>{{a.label}}</strong><span v-if="selectedRole?.email===a.email" class="demo-role-check"><Check :stroke-width="1.8" aria-hidden="true" /> 已選擇</span></span><span class="demo-role-desc">{{roleText[a.role]}}</span></button></div><p v-if="selectedRole" class="demo-role-current small">{{roleText[selectedRole.role]}}</p><details class="small muted demo-manual"><summary>改用帳號密碼登入</summary><p>帳號：<template v-for="(a,i) in demo.accounts" :key="a.email"><span v-if="i">、</span><code>{{a.email}}</code></template>（{{demo.accounts.map(a=>a.label).join('、')}}），各角色共用同一組密碼。</p><button type="button" class="small-button" :disabled="!demo.password" @click="copyDemoPassword">{{copied?'已複製密碼':'複製示範密碼'}}</button></details></section></div><div class="stack login-form"><p v-if="w.error" class="notice danger" role="alert">{{w.error}}</p><p v-if="demo" class="demo-hint" role="note">{{demoNotice(demo.reset_minutes)}}</p><form class="stack" :aria-busy="w.busy" @submit.prevent="login"><label>電子郵件<input v-model="email" type="email" placeholder="請輸入帳號電子郵件" autocomplete="username" required maxlength="255"></label><label for="login-password">密碼</label><div class="row"><input id="login-password" class="grow" v-model="password" :type="showPassword?'text':'password'" placeholder="請輸入密碼" autocomplete="current-password" required><button type="button" :aria-label="showPassword?'隱藏密碼':'顯示密碼'" @click="showPassword=!showPassword">{{showPassword?'隱藏':'顯示'}}</button></div><button class="primary" :disabled="w.busy">{{w.busy?'登入中…':'登入'}}</button></form>
  <details class="small muted"><summary>關於此示範</summary>所有商品、供應商與單據皆為虛構的示範資料</details>
 </div></div></main></div>
 <div v-else class="shell">
  <div v-if="menu" class="drawer-backdrop" @click="closeMenu"></div>
  <aside id="navigation" ref="drawer" class="sidebar" :class="{open:menu}" :aria-label="menu?'主要導覽抽屜':'主要導覽'">
   <button class="drawer-close" aria-label="關閉導覽選單" @click="closeMenu">關閉 <X :stroke-width="1.8" aria-hidden="true" /></button>
   <a class="brand" href="#/dashboard"><BrandLogo class="desktop-logo" tone="onDark" :wordmark="false"/><BrandLogo class="mobile-logo" tone="onDark"/></a>
   <nav><a v-for="n in visibleNav" :key="n.path" :href="'#'+n.path" :aria-label="n.path==='/purchases'&&w.pendingPurchases?`${n.title}，${w.pendingPurchases} 張待核准`:n.title" :aria-current="page.startsWith(n.path)?'page':undefined"><span class="nav-label">{{n.title}}</span><span v-if="n.path==='/purchases'&&w.pendingPurchases" class="nav-count">{{w.pendingPurchases}}</span></a><span v-for="n in ['供應商','報表']" :key="n" class="nav-disabled" aria-disabled="true">{{n}}<small>規劃中</small></span></nav>
   <div class="sidebar-foot"><p>庫存與到貨作業</p><small>每筆數量，以實際點收為準。</small></div>
  </aside>
  <div class="content">
   <header class="topbar">
    <button ref="menuButton" class="mobile-menu icon-button" aria-label="開啟導覽選單" aria-controls="navigation" :aria-expanded="menu" @click="openMenu"><Menu :stroke-width="1.8" aria-hidden="true" /></button><h1>{{title}}</h1>
    <form class="top-search" role="search" @submit.prevent="submitSearch"><label class="sr-only" for="global-search">搜尋商品名稱或編號</label><input id="global-search" v-model="search" type="search" placeholder="搜尋商品名稱、編號…"></form>
    <a v-if="can('receipts.edit')" href="#/receipts/new" class="button primary new-order"><Plus :stroke-width="1.8" aria-hidden="true" /> 新增入庫單</a>
    <div class="identity"><span class="avatar" aria-hidden="true">{{w.session.user.name.slice(0,1)}}</span><div><p>{{w.session.user.name}}</p><small>{{w.session.user.role_name}}</small></div><button @click="logout">登出</button></div>
    <button class="icon-button" aria-label="切換深淺色模式" @click="toggleTheme"><component :is="theme==='light'?Moon:Sun" :stroke-width="1.8" aria-hidden="true"/></button>
   </header>
   <main id="main" tabindex="-1" class="main-content" :aria-busy="w.busy">
    <div v-if="w.error" role="alert" class="notice danger row between"><p>{{w.error}}</p><button :disabled="w.busy" @click="refresh">重新載入</button></div>
    <p v-if="recovery" class="notice warning">先前有一筆結果待確認。<a :href="recovery==='order'?'#/receipts/new':'#/receiving'" @click="recovery=null">前往原內容重試 <ArrowRight :stroke-width="1.8" aria-hidden="true" /></a></p>
    <UiState v-if="!allowed" kind="403" title="目前職位不能使用這個功能" description="請從選單選擇其他功能，或向管理人員確認職位。"/>
    <ListSkeleton v-else-if="needsWorkspace&&w.busy&&!w.ready" :cards="page==='/products'"/>
    <div v-else-if="needsWorkspace&&!w.ready" class="card row between"><p>{{w.error?'尚未取得資料，請使用上方「重新載入」重試。':'尚未取得資料，請重新載入後再試。'}}</p><button v-if="!w.error" @click="refresh">重新載入</button></div>
    <DashboardView v-else-if="page==='/dashboard'"/>
    <InventoryOverviewView v-else-if="page==='/inventory'" :query="inventoryQuery" :low="route.includes('low=1')"/>
    <InventoryView v-else-if="page==='/products'" :key="page" :cards="page==='/products'" :query="inventoryQuery" :low="route.includes('low=1')"/>
    <PurchasesView v-else-if="page==='/purchases'"/>
    <PurchaseView v-else-if="page.startsWith('/purchases/')" :key="route" :id="Number(page.split('/')[2])||0" :query="route.split('?')[1]??''"/>
    <CreateOrderView v-else-if="page==='/receipts/new'"/>
    <OrdersView v-else-if="page==='/receipts'" :pending="route.includes('status=pending')"/>
    <DetailView v-else-if="page.startsWith('/receipts/')" :key="page" :id="Number(page.split('/')[2])"/>
    <ReceivingView v-else-if="page.startsWith('/receiving')" :key="page" :number="decodeURIComponent(page.split('/')[2]??'')"/>
    <div v-else class="card empty">找不到此頁面。<a href="#/dashboard">返回儀表板</a></div>
   </main>
   <footer class="footer"><details><summary>關於此示範</summary><p>所有商品、供應商與單據皆為虛構的示範資料，非真實交易。儲位只記錄入庫位置，尚未提供分儲位庫存與容量管理。</p></details></footer>
  </div>
 </div>
</template>
