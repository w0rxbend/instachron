<script setup lang="ts">
import type { Camera } from '~/types/camera'

defineProps<{
  cam: Camera
  focused: boolean
  overlays: boolean
  accent: string
}>()

const emit = defineEmits<{
  focus: [id: string]
  snapshot: [cam: Camera]
}>()

const { streamUrl } = useCameraApi()
</script>

<template>
  <div
    :class="['tile', { 'tile--focused': focused }]"
    @click="emit('focus', cam.id)"
    @mouseenter="($event.currentTarget as HTMLElement).style.borderColor = 'var(--line-hi)'"
    @mouseleave="($event.currentTarget as HTMLElement).style.borderColor = focused ? 'var(--ink-dim)' : 'var(--line)'"
  >
    <!-- Feed area -->
    <div class="feed-area">
      <!-- Live MJPEG -->
      <img
        v-if="cam.online"
        :src="streamUrl(cam.id)"
        :alt="cam.id"
        class="live-img"
      />
      <!-- Offline placeholder -->
      <div v-else class="offline-placeholder">
        <div class="offline-label">NO SIGNAL</div>
        <div class="offline-sub">
          <template v-if="cam.offlineMin != null">LAST FRAME · {{ cam.offlineMin }}m AGO</template>
          <template v-else>INDEX {{ cam.index }}</template>
        </div>
      </div>

      <!-- Scanlines overlay -->
      <div v-if="cam.online && overlays" class="scanlines" style="position: absolute; inset: 0; pointer-events: none;" />

      <!-- Corner reticles -->
      <CameraReticle v-if="overlays" />

      <CameraTileHud :cam="cam" :overlays="overlays" />

      <!-- Crosshair on focused tile -->
      <svg
        v-if="focused"
        class="crosshair"
        width="48"
        height="48"
        viewBox="0 0 48 48"
        :style="{ color: accent }"
      >
        <circle cx="24" cy="24" r="14" fill="none" stroke="currentColor" stroke-width="1" opacity=".7"/>
        <line x1="24" y1="2"  x2="24" y2="14" stroke="currentColor" stroke-width="1"/>
        <line x1="24" y1="34" x2="24" y2="46" stroke="currentColor" stroke-width="1"/>
        <line x1="2"  y1="24" x2="14" y2="24" stroke="currentColor" stroke-width="1"/>
        <line x1="34" y1="24" x2="46" y2="24" stroke="currentColor" stroke-width="1"/>
      </svg>
    </div>

    <!-- Footer strip -->
    <div class="tile-footer">
      <span class="footer-label">{{ cam.id }}</span>
      <span class="footer-loc">INDEX {{ cam.index }}</span>
      <span class="footer-spacer" />
      <button
        class="snap-btn"
        :disabled="!cam.online"
        @click.stop="emit('snapshot', cam)"
      >SNAP ↗</button>
    </div>
  </div>
</template>

<style scoped>
.tile {
  position: relative;
  background: var(--panel);
  border: 1px solid var(--line);
  display: flex;
  flex-direction: column;
  cursor: pointer;
  min-height: 0;
  min-width: 0;
  transition: border-color .15s;
}
.tile--focused { border-color: var(--ink-dim); }

.feed-area {
  position: relative;
  flex: 1 1 auto;
  overflow: hidden;
  background: var(--bg-deep);
  min-height: 0;
}

.live-img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  display: block;
}

.offline-placeholder {
  position: absolute;
  inset: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-direction: column;
  gap: 6px;
  background: repeating-linear-gradient(135deg,
    oklch(0.13 0.005 240) 0 6px,
    oklch(0.155 0.005 240) 6px 12px);
}
.offline-label { font-size: 10px; color: var(--ink-faint); letter-spacing: .2em; }
.offline-sub { font-size: 9px; color: var(--ink-faint); }

.crosshair {
  position: absolute;
  left: 50%;
  top: 50%;
  transform: translate(-50%, -50%);
  pointer-events: none;
}

/* footer strip */
.tile-footer {
  display: flex;
  border-top: 1px solid var(--line);
  font-size: 10px;
  color: var(--ink-dim);
  height: 26px;
  align-items: stretch;
  flex-shrink: 0;
}
.footer-label {
  padding: 6px 8px;
  border-right: 1px solid var(--line);
  color: var(--ink);
  letter-spacing: .06em;
  white-space: nowrap;
}
.footer-loc {
  padding: 6px 8px;
  border-right: 1px solid var(--line);
  color: var(--ink-faint);
  white-space: nowrap;
}
.footer-spacer { flex: 1; }
.snap-btn {
  border: none;
  border-left: 1px solid var(--line);
  background: transparent;
  color: var(--ink-dim);
  font: inherit;
  font-size: 10px;
  letter-spacing: .1em;
  padding: 0 10px;
  cursor: pointer;
  transition: background .12s, color .12s;
}
.snap-btn:hover:not(:disabled) { background: var(--panel-hi); color: var(--ink); }
.snap-btn:disabled { color: var(--ink-faint); cursor: not-allowed; }
</style>
