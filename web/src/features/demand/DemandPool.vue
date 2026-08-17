<script setup lang="ts">
import { computed, ref } from 'vue'

const zone = ref('all')
const demands = [
  { id: 'demand-frozen', store: '滨河门店', zone: 'frozen', zoneLabel: '冷冻', weight: '260 kg', window: '10:00 — 12:00', priority: 'P1' },
  { id: 'demand-chilled', store: '湖畔门店', zone: 'chilled', zoneLabel: '冷藏', weight: '320 kg', window: '11:00 — 13:00', priority: 'P2' },
  { id: 'demand-ambient', store: '中央厨房', zone: 'ambient', zoneLabel: '常温', weight: '180 kg', window: '14:00 — 16:00', priority: 'P3' },
]
const visible = computed(() => zone.value === 'all' ? demands : demands.filter(item => item.zone === zone.value))
</script>

<template>
  <section class="demand-panel panel">
    <div class="heading"><div><span class="eyebrow">DEMAND INBOX</span><h2>配送需求池</h2><p>按服务窗口和温区把订单放入同一趟路线。</p></div><button class="primary">＋ 新建需求</button></div>
    <div class="toolbar"><span class="result-count">{{ visible.length }} 条待编排</span><button v-for="item in [['all','全部'],['frozen','冷冻'],['chilled','冷藏'],['ambient','常温']]" :key="item[0]" :class="{ active: zone === item[0] }" @click="zone = item[0]">{{ item[1] }}</button><span class="toolbar-spacer" /><button class="ghost">导出清单 ↓</button></div>
    <div class="demand-list"><article v-for="item in visible" :key="item.id" class="demand-row"><span class="drag">⠿</span><div class="demand-main"><strong>{{ item.store }}</strong><small>{{ item.id }}</small></div><span class="zone-pill" :class="item.zone">{{ item.zoneLabel }}</span><span class="metric">{{ item.weight }}</span><span class="metric window">{{ item.window }}</span><span class="priority">{{ item.priority }}</span><button class="more">···</button></article></div>
  </section>
</template>

<style scoped>
.panel { border: 1px solid #243540; border-radius: 12px; background: #121d25; padding: 22px; }.heading { display: flex; justify-content: space-between; align-items: flex-start; }.eyebrow { color: #76909f; font-size: 10px; letter-spacing: .18em; font-weight: 700; }.heading h2 { margin: 6px 0 4px; font-size: 24px; }.heading p { color: #8297a4; font-size: 12px; }.primary { border: 0; border-radius: 7px; padding: 10px 14px; color: #14220b; background: #b8f342; font-weight: 700; }.toolbar { display: flex; align-items: center; gap: 5px; margin-top: 27px; padding-bottom: 14px; border-bottom: 1px solid #22313b; }.toolbar button { border: 0; border-radius: 5px; padding: 7px 10px; background: transparent; color: #8094a1; font-size: 12px; }.toolbar button.active { color: #d9f9aa; background: #283c27; }.result-count { margin-right: 12px; color: #c7d4da; font-size: 12px; font-weight: 700; }.toolbar-spacer { flex: 1; }.toolbar .ghost { border: 1px solid #2c3e49; }.demand-list { display: grid; gap: 7px; margin-top: 12px; }.demand-row { min-height: 65px; display: flex; align-items: center; gap: 16px; padding: 8px 10px; border: 1px solid transparent; border-radius: 8px; }.demand-row:hover { background: #18252e; border-color: #2b414d; }.drag { color: #506875; font-size: 20px; }.demand-main { flex: 1; }.demand-main strong, .demand-main small { display: block; }.demand-main strong { font-size: 13px; }.demand-main small { margin-top: 4px; color: #647b88; font-size: 10px; }.zone-pill { min-width: 40px; padding: 5px 8px; border-radius: 4px; text-align: center; font-size: 10px; font-weight: 700; }.zone-pill.frozen { color: #9dd9ff; background: #173247; }.zone-pill.chilled { color: #8ce3c2; background: #173a35; }.zone-pill.ambient { color: #e5c57a; background: #3a321d; }.metric { width: 74px; color: #b9c9d1; font-size: 12px; }.window { width: 128px; }.priority { width: 30px; color: #ff9a79; font-size: 11px; font-weight: 800; }.more { border: 0; color: #77909b; background: transparent; font-size: 18px; }
</style>
