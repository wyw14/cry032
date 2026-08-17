<script setup lang="ts">
import { computed, ref } from 'vue'
import DemandPool from './features/demand/DemandPool.vue'
import DispatchCanvas from './features/planning/DispatchCanvas.vue'
import ExecutionTerminal from './features/execution/ExecutionTerminal.vue'

type ViewKey = 'demand' | 'plan' | 'execution' | 'alerts'

const activeView = ref<ViewKey>('demand')
const clockLabel = new Intl.DateTimeFormat('zh-CN', { hour: '2-digit', minute: '2-digit' })
const lastRefresh = ref(clockLabel.format(new Date()))
const notifications = ref(3)
const viewItems: Array<{ key: ViewKey; label: string; hint: string }> = [
  { key: 'demand', label: '需求池', hint: '待编排的门店订单' },
  { key: 'plan', label: '调度沙盘', hint: '车辆与温区容量' },
  { key: 'execution', label: '履约台账', hint: '事件链与签收' },
  { key: 'alerts', label: '告警中心', hint: '温控和时效风险' },
]

const statusText = computed(() => {
  if (activeView.value === 'demand') return '今日有 2 个需求等待求解'
  if (activeView.value === 'plan') return '草稿方案 v3 尚未下发'
  if (activeView.value === 'execution') return '1 辆车正在返仓确认'
  return '1 条高温告警需要处理'
})

function choose(view: ViewKey) {
  activeView.value = view
  notifications.value = Math.max(0, notifications.value - (view === 'alerts' ? 1 : 0))
}

function refresh() {
  lastRefresh.value = clockLabel.format(new Date())
}
</script>

<template>
  <div class="shell">
    <aside class="rail">
      <div class="brand"><span class="brand-mark">CC</span><span>ColdChain<br />Control</span></div>
      <div class="rail-caption">OPERATIONS</div>
      <button v-for="item in viewItems" :key="item.key" class="rail-item" :class="{ selected: activeView === item.key }" @click="choose(item.key)">
        <span class="rail-dot" />
        <span><strong>{{ item.label }}</strong><small>{{ item.hint }}</small></span>
      </button>
      <div class="rail-spacer" />
      <button class="rail-item muted"><span class="rail-dot" /><span><strong>系统配置</strong><small>仓库、司机与限行</small></span></button>
    </aside>

    <section class="workspace">
      <header class="topbar">
        <div><span class="eyebrow">北区冷链中心 / 2026-08-17</span><h1>运力调度工作台</h1></div>
        <div class="top-actions"><span class="sync">同步于 {{ lastRefresh }}</span><button class="refresh" @click="refresh">↻ 刷新</button><button class="bell" @click="choose('alerts')">◔<i v-if="notifications">{{ notifications }}</i></button><span class="avatar">调</span></div>
      </header>
      <div class="notice"><span class="pulse" />{{ statusText }}<button @click="choose(activeView === 'alerts' ? 'demand' : 'alerts')">查看详情 →</button></div>

      <main class="content">
        <DemandPool v-if="activeView === 'demand'" />
        <DispatchCanvas v-else-if="activeView === 'plan'" />
        <ExecutionTerminal v-else-if="activeView === 'execution'" />
        <section v-else class="panel alert-panel"><div class="panel-heading"><div><span class="eyebrow">RISK MONITOR</span><h2>告警中心</h2></div><span class="counter danger">1 条未处理</span></div><article class="alert-card"><div class="severity">HIGH</div><div><strong>冷藏舱温度偏高</strong><p>trip-executing · demand-chilled · 20 分钟前</p><button class="link-button">打开事件时间线 →</button></div></article></section>
      </main>
    </section>
  </div>
</template>

<style>
:root { color: #e8eef5; background: #0c1218; font-family: Inter, ui-sans-serif, system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif; }
* { box-sizing: border-box; }
body { margin: 0; min-width: 980px; }
button { font: inherit; cursor: pointer; }
.shell { display: flex; min-height: 100vh; background: #101820; }
.rail { width: 238px; padding: 28px 16px 22px; background: #0a1016; border-right: 1px solid #1d2a35; display: flex; flex-direction: column; }
.brand { display: flex; align-items: center; gap: 11px; color: #f4f8fb; font-weight: 750; letter-spacing: .02em; line-height: 1.05; }
.brand-mark { width: 34px; height: 34px; display: grid; place-items: center; border-radius: 10px; background: #b8f342; color: #14220b; font-size: 12px; }
.rail-caption, .eyebrow { color: #76909f; font-size: 10px; letter-spacing: .18em; font-weight: 700; }
.rail-caption { margin: 54px 12px 12px; }
.rail-item { width: 100%; display: flex; align-items: center; gap: 12px; padding: 12px; margin: 2px 0; border: 0; border-radius: 10px; color: #8799a7; text-align: left; background: transparent; }
.rail-item:hover, .rail-item.selected { color: #eef6fa; background: #17232d; }
.rail-item.selected { box-shadow: inset 3px 0 #b8f342; }
.rail-item strong, .rail-item small { display: block; }
.rail-item strong { font-size: 13px; font-weight: 600; }
.rail-item small { margin-top: 4px; font-size: 10px; color: #607581; }
.rail-dot { width: 7px; height: 7px; border-radius: 50%; background: #48606c; flex: 0 0 auto; }
.selected .rail-dot { background: #b8f342; box-shadow: 0 0 0 4px #b8f34220; }
.rail-spacer { flex: 1; }
.muted { opacity: .75; }
.workspace { flex: 1; min-width: 0; }
.topbar { min-height: 94px; padding: 22px 38px; display: flex; align-items: center; justify-content: space-between; border-bottom: 1px solid #1c2a34; }
h1, h2, p { margin: 0; }
h1 { margin-top: 5px; font-size: 22px; letter-spacing: -.02em; }
h2 { margin-top: 6px; font-size: 24px; }
.top-actions { display: flex; align-items: center; gap: 16px; color: #8397a4; font-size: 12px; }
.refresh, .bell { border: 1px solid #293945; background: #141f28; color: #c5d3dc; border-radius: 8px; padding: 7px 11px; }
.bell { position: relative; width: 34px; padding: 7px 0; }
.bell i { position: absolute; top: -7px; right: -6px; width: 17px; height: 17px; border-radius: 50%; background: #ff735b; color: #fff; font-size: 10px; font-style: normal; display: grid; place-items: center; }
.avatar { width: 30px; height: 30px; border-radius: 50%; display: grid; place-items: center; background: #3c5564; color: #e8f2f6; font-weight: 700; }
.notice { margin: 22px 38px 0; padding: 12px 16px; display: flex; align-items: center; gap: 10px; color: #b9cbd4; background: #16242b; border: 1px solid #27404a; border-radius: 8px; font-size: 12px; }
.notice button { margin-left: auto; border: 0; color: #c8f76d; background: transparent; font-size: 12px; }
.pulse { width: 8px; height: 8px; border-radius: 50%; background: #b8f342; box-shadow: 0 0 0 5px #b8f3421d; }
.content { padding: 28px 38px 50px; }
.panel { border: 1px solid #243540; border-radius: 12px; background: #121d25; padding: 22px; }
.panel-heading { display: flex; align-items: flex-end; justify-content: space-between; margin-bottom: 22px; }
.counter { padding: 6px 10px; border-radius: 99px; background: #223329; color: #b8f342; font-size: 11px; }
.counter.danger { color: #ff987f; background: #3b2728; }
.alert-card { display: flex; gap: 17px; align-items: center; padding: 18px; border: 1px solid #513b37; border-radius: 10px; background: #241d1d; }
.severity { color: #ff987f; border: 1px solid #8f4e44; border-radius: 5px; padding: 5px 7px; font-size: 10px; font-weight: 800; }
.alert-card strong { font-size: 14px; }.alert-card p { color: #8ea0aa; margin-top: 6px; font-size: 12px; }.link-button { margin-top: 12px; padding: 0; border: 0; color: #c8f76d; background: transparent; font-size: 12px; }
</style>
