<template><section class="panel terminal"><div class="eyebrow">LIVE FULFILMENT</div><div class="terminal-head"><div><h2>履约台账</h2><p>trip-executing · truck-01 · 李师傅</p></div><span class="live"><i /> 实时</span></div><div class="timeline"><div v-for="(event, index) in events" :key="event.title" class="event"><span class="event-line" :class="{ done: index < 2 }" /><span class="event-dot" :class="{ done: index < 2 }">{{ index < 2 ? '✓' : '•' }}</span><div><strong>{{ event.title }}</strong><small>{{ event.time }} · {{ event.note }}</small></div></div></div><button class="event-button">＋ 记录下一事件</button></section></template>

<script setup lang="ts">
const events = [
  { title: '已发车', time: '09:12', note: '北区冷链中心' },
  { title: '到达滨河门店', time: '10:06', note: '冷冻货已交接' },
  { title: '前往湖畔门店', time: '10:24', note: '预计 10:51 到店' },
  { title: '完成签收 / 返仓', time: '待记录', note: '等待司机上报' },
]
</script>

<style scoped>
.panel { border: 1px solid #243540; border-radius: 12px; background: #121d25; padding: 22px; }.eyebrow { color: #76909f; font-size: 10px; letter-spacing: .18em; font-weight: 700; }.terminal-head { display: flex; align-items: flex-start; justify-content: space-between; margin-top: 6px; }.terminal h2 { margin: 0 0 4px; font-size: 24px; }.terminal p { color: #8297a4; font-size: 12px; }.live { color: #b8f342; font-size: 11px; }.live i { display: inline-block; width: 7px; height: 7px; margin-right: 5px; border-radius: 50%; background: #b8f342; }.timeline { position: relative; margin: 27px 0 22px 8px; }.event { position: relative; display: flex; gap: 14px; min-height: 60px; }.event-line { position: absolute; left: 8px; top: 18px; bottom: -2px; width: 1px; background: #31434c; }.event-line.done { background: #719d4e; }.event:last-child .event-line { display: none; }.event-dot { z-index: 1; width: 17px; height: 17px; border: 1px solid #4c616a; border-radius: 50%; display: grid; place-items: center; color: #8499a3; background: #15212a; font-size: 10px; }.event-dot.done { border-color: #91c85d; color: #152308; background: #b8f342; }.event strong, .event small { display: block; }.event strong { font-size: 12px; }.event small { margin-top: 5px; color: #78909b; font-size: 10px; }.event-button { border: 1px solid #3c5960; border-radius: 6px; padding: 8px 12px; color: #b8d4d6; background: #17282c; font-size: 11px; }
</style>
