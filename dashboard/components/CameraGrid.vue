<script setup lang="ts">
import type { Camera, GridDensity } from '~/types/camera'

const props = defineProps<{
  cameras: Camera[]
  density: GridDensity
  overlays: boolean
  accent: string
  focusedId: string | null
}>()

const emit = defineEmits<{
  density: [value: GridDensity]
  overlays: [value: boolean]
  focus: [id: string]
  snapshot: [cam: Camera]
}>()

const gridCols = computed(() => {
  switch (props.density) {
    case 'compact': return 4
    case 'comfy': return 2
    default: return 3
  }
})

const gridRowMinHeight = computed(() => {
  switch (props.density) {
    case 'compact': return '180px'
    case 'comfy': return '280px'
    default: return '220px'
  }
})
</script>

<template>
  <div class="subbar">
    <span class="subbar-title">LIVE GRID</span>
    <span class="subbar-sep">·</span>
    <span>{{ cameras.filter(c => c.online).length }} STREAMS · {{ cameras.filter(c => !c.online).length }} OFFLINE</span>
    <span class="subbar-spacer" />
    <button
      v-for="d in [['comfy', '1×2'], ['regular', '2×3'], ['compact', '3×4']] as const"
      :key="d[0]"
      :class="['grid-btn', { 'grid-btn--active': density === d[0] }]"
      @click="emit('density', d[0])"
    >{{ d[1] }}</button>
    <span class="subbar-divider" />
    <button
      :class="['grid-btn', { 'grid-btn--active': overlays }]"
      @click="emit('overlays', !overlays)"
    >HUD</button>
  </div>

  <div class="grid-scroll">
    <div
      class="camera-grid"
      :style="{
        gridTemplateColumns: `repeat(${gridCols}, minmax(0, 1fr))`,
        gridAutoRows: `minmax(${gridRowMinHeight}, 1fr)`,
      }"
    >
      <CameraTile
        v-for="cam in cameras"
        :key="cam.id"
        :cam="cam"
        :focused="focusedId === cam.id"
        :overlays="overlays"
        :accent="accent"
        @focus="emit('focus', $event)"
        @snapshot="emit('snapshot', $event)"
      />
    </div>
  </div>
</template>

<style scoped>
.subbar {
  display: flex;
  align-items: center;
  gap: 14px;
  padding: 10px 18px;
  border-bottom: 1px solid var(--line);
  font-size: 10px;
  color: var(--ink-faint);
  letter-spacing: .15em;
  flex-shrink: 0;
}
.subbar-title { color: var(--ink); }
.subbar-sep { color: var(--ink-faint); }
.subbar-spacer { flex: 1; }
.subbar-divider { width: 1px; height: 14px; background: var(--line); }

.grid-btn {
  border: 1px solid var(--line);
  background: transparent;
  color: var(--ink-faint);
  font: inherit;
  font-size: 10px;
  letter-spacing: .12em;
  padding: 3px 8px;
  cursor: pointer;
  transition: background .1s, color .1s, border-color .1s;
}
.grid-btn--active {
  background: var(--panel-hi);
  border-color: var(--ink-dim);
  color: var(--ink);
}
.grid-btn:hover:not(.grid-btn--active) { border-color: var(--line-hi); color: var(--ink-dim); }

.grid-scroll {
  flex: 1;
  min-height: 0;
  padding: 16px;
  overflow: auto;
}
.camera-grid {
  display: grid;
  gap: 12px;
  min-height: 100%;
}
</style>
