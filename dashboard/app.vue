<script setup lang="ts">
import type { Camera, DashboardSettings, EventEntry } from '~/types/camera'

const settings = reactive<DashboardSettings>({
  density: 'regular',
  overlays: true,
  accent: '#7cb9ff',
  showFocus: true,
  scanlines: true,
})

const { cameras } = useCameras()
const { snapshotUrl } = useCameraApi()

const focusedId = ref<string | null>(null)
const focusedCam = computed<Camera | undefined>(() =>
  cameras.value.find(c => c.id === focusedId.value)
)
const showSettings = ref(false)

function handleFocus(id: string) {
  focusedId.value = focusedId.value === id ? null : id
}

function handleSnapshot(cam: Camera) {
  window.open(snapshotUrl(cam.id), '_blank')
}

watch(() => settings.accent, (v) => {
  if (!import.meta.client) return

  document.documentElement.style.setProperty('--accent', v)
}, { immediate: true })

const events: EventEntry[] = []
</script>

<template>
  <div class="dashboard">
    <AppTopBar
      :cameras="cameras"
      :focused-id="focusedId"
      @settings-toggle="showSettings = !showSettings"
    />

    <!-- Settings panel (floating) -->
    <Transition name="settings">
      <AppSettings
        v-if="showSettings"
        :settings="settings"
        @update:settings="Object.assign(settings, $event)"
        @close="showSettings = false"
      />
    </Transition>

    <!-- Main content row -->
    <div class="content-row">
      <AppSidePanel
        :cameras="cameras"
        :focused-id="focusedId"
        @focus="handleFocus"
      />

      <!-- Grid + event log column -->
      <main class="grid-col">
        <CameraGrid
          :cameras="cameras"
          :density="settings.density"
          :overlays="settings.overlays"
          :accent="settings.accent"
          :focused-id="focusedId"
          @density="settings.density = $event"
          @overlays="settings.overlays = $event"
          @focus="handleFocus"
          @snapshot="handleSnapshot"
        />

        <AppEventLog :events="events" />
      </main>

      <!-- Focus pane -->
      <Transition name="focus">
        <AppFocusPane
          v-if="focusedCam && settings.showFocus"
          :cam="focusedCam"
          :accent="settings.accent"
          @close="focusedId = null"
        />
      </Transition>
    </div>
  </div>
</template>

<style>
/* global reset for Nuxt */
#__nuxt { height: 100vh; overflow: hidden; }
</style>

<style scoped>
.dashboard {
  display: flex;
  flex-direction: column;
  height: 100vh;
  position: relative;
  overflow: hidden;
}

.content-row {
  display: flex;
  flex: 1;
  min-height: 0;
  overflow: hidden;
}

.grid-col {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  background: var(--bg-deep);
  overflow: hidden;
}

/* Transitions */
.settings-enter-active,
.settings-leave-active { transition: opacity .15s, transform .15s; }
.settings-enter-from,
.settings-leave-to { opacity: 0; transform: translateY(-8px); }

.focus-enter-active,
.focus-leave-active { transition: opacity .15s, transform .15s; }
.focus-enter-from,
.focus-leave-to { opacity: 0; transform: translateX(16px); }
</style>
