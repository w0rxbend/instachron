<script setup lang="ts">
import type { Camera } from '~/types/camera'

const props = defineProps<{
  cam: Camera
  overlays: boolean
}>()

const pulse = ref(0)
let pulseId: ReturnType<typeof setInterval> | null = null

watch(() => props.cam.online, (online) => {
  if (pulseId) { clearInterval(pulseId); pulseId = null }
  if (!import.meta.client) return

  if (online) pulseId = setInterval(() => pulse.value++, 1000)
}, { immediate: true })
onUnmounted(() => { if (pulseId) clearInterval(pulseId) })

const fps = computed(() =>
  props.cam.online && props.cam.targetFps
    ? props.cam.targetFps - (pulse.value % 3 === 0 ? 1 : 0)
    : 0
)

const ts = computed(() => {
  const base = props.cam.online ? Date.now() : Date.now() - 1000 * 60 * (props.cam.offlineMin ?? 0)
  return new Date(base).toISOString().slice(11, 19) + 'Z'
})
</script>

<template>
  <!-- Static root so the absolute HUD boxes stay positioned on the tile feed. -->
  <div class="tile-hud">
    <div v-if="overlays" class="hud hud-tl">
      <template v-if="cam.online">
        <span class="live-dot blink" />
        <span class="live-text">LIVE</span>
      </template>
      <template v-else>
        <span class="offline-dot" />
        <span class="offline-text">OFFLINE</span>
      </template>
      <span class="hud-sep">·</span>
      <span class="hud-id">{{ cam.id.toUpperCase() }}</span>
    </div>

    <div v-if="overlays && cam.online" class="hud hud-tr">
      <CameraSignalBars :strength="cam.signal" />
      <span>{{ cam.res ?? 'MJPEG' }}</span>
    </div>

    <div v-if="overlays && cam.online" class="hud-bottom">
      <div class="hud hud-bl">
        <span class="hud-key">TS</span>
        <span>{{ ts }}</span>
      </div>
      <div class="hud hud-br">
        <span class="hud-key">FPS</span>
        <span>{{ cam.targetFps ? String(fps).padStart(2, '0') : '—' }}</span>
        <span class="hud-sep">·</span>
        <span class="hud-key">BR</span>
        <span>{{ cam.bitrate != null ? `${cam.bitrate}k` : '—' }}</span>
      </div>
    </div>
  </div>
</template>

<style scoped>
.tile-hud { position: static; }

.hud {
  position: absolute;
  display: flex;
  gap: 6px;
  align-items: center;
  font-size: 10px;
  color: var(--ink);
  background: oklch(0.10 0.005 240 / .55);
  padding: 3px 6px;
  border: 1px solid var(--line);
  letter-spacing: .04em;
}
.hud-tl { top: 10px; left: 10px; }
.hud-tr { top: 10px; right: 10px; color: var(--ink-dim); }
.hud-bottom {
  position: absolute;
  left: 10px;
  right: 10px;
  bottom: 10px;
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 8px;
}
.hud-bl, .hud-br { position: static; }

.hud-key { color: var(--ink-faint); }
.hud-sep { color: var(--ink-faint); }
.live-dot { width: 6px; height: 6px; border-radius: 50%; background: var(--live); flex-shrink: 0; }
.live-text { color: var(--live); font-weight: 600; letter-spacing: .12em; }
.offline-dot { width: 6px; height: 6px; border-radius: 50%; background: var(--accent-2); flex-shrink: 0; }
.offline-text { color: var(--accent-2); font-weight: 600; letter-spacing: .12em; }
.hud-id { color: var(--ink-dim); }
</style>
