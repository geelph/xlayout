<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue';
import { Events, Window } from '@wailsio/runtime';
import { $t } from '@/locales';

defineOptions({ name: 'WindowTitlebar' });

/** The titlebar only makes sense inside a Wails window, not in a plain browser tab. */
const inWailsWindow = ref(false);
const isMaximised = ref(false);
const isPinned = ref(false);

let offEvents: (() => void)[] = [];

function probeMaximised() {
  return new Promise<boolean | null>(resolve => {
    const timer = setTimeout(() => resolve(null), 800);
    const done = (value: boolean | null) => {
      clearTimeout(timer);
      resolve(value);
    };
    try {
      Window.IsMaximised().then(maximised => done(maximised), () => done(null));
    } catch {
      done(null);
    }
  });
}

onMounted(async () => {
  const maximised = await probeMaximised();
  if (maximised === null) return;

  isMaximised.value = maximised;
  inWailsWindow.value = true;
  // Wails sets this flag while creating the window, before this runtime is loaded, so the
  // frameless edge-resize handlers stay disabled unless it is applied again here.
  Window.SetResizable(true);
  offEvents = [
    Events.On('common:WindowMaximise', () => {
      isMaximised.value = true;
    }),
    Events.On('common:WindowUnMaximise', () => {
      isMaximised.value = false;
    }),
    Events.On('common:WindowRestore', () => {
      isMaximised.value = false;
    })
  ];
});

onBeforeUnmount(() => {
  offEvents.forEach(off => off());
  offEvents = [];
});

function handleMinimise() {
  Window.Minimise();
}

function handleToggleMaximise() {
  Window.ToggleMaximise();
}

function handleClose() {
  Window.Close();
}

function handleTogglePin() {
  isPinned.value = !isPinned.value;
  Window.SetAlwaysOnTop(isPinned.value);
}
</script>

<template>
  <div
    v-if="inWailsWindow"
    class="window-titlebar i-flex-y-center h-36px shrink-0 bg-container px-6px"
    :class="{ 'is-pinned': isPinned }"
  >
    <div class="titlebar-drag h-full flex-y-center flex-1-hidden gap-8px px-6px" @dblclick="handleToggleMaximise">
      <SystemLogo class="size-18px shrink-0" />
      <span class="ellipsis-text text-13px opacity-75">{{ $t('system.title') }}</span>
    </div>
    <div class="h-full flex-y-center">
      <IconTooltip :desc="isPinned ? $t('system.titlebar.unpin') : $t('system.titlebar.pin')">
        <template #trigger>
          <button type="button" class="titlebar-btn" :class="{ 'is-active': isPinned }" @click="handleTogglePin">
            <SvgIcon :icon="isPinned ? 'mdi:pin' : 'mdi:pin-outline'" />
          </button>
        </template>
      </IconTooltip>
      <IconTooltip :desc="$t('system.titlebar.minimise')">
        <template #trigger>
          <button type="button" class="titlebar-btn" @click="handleMinimise">
            <SvgIcon icon="mdi:window-minimize" />
          </button>
        </template>
      </IconTooltip>
      <IconTooltip :desc="isMaximised ? $t('system.titlebar.restore') : $t('system.titlebar.maximise')">
        <template #trigger>
          <button type="button" class="titlebar-btn" @click="handleToggleMaximise">
            <SvgIcon :icon="isMaximised ? 'mdi:window-restore' : 'mdi:window-maximize'" />
          </button>
        </template>
      </IconTooltip>
      <IconTooltip :desc="$t('system.titlebar.close')">
        <template #trigger>
          <button type="button" class="titlebar-btn is-close" @click="handleClose">
            <SvgIcon icon="mdi:window-close" />
          </button>
        </template>
      </IconTooltip>
    </div>
  </div>
</template>

<style scoped>
.window-titlebar {
  --wails-draggable: no-drag;

  position: relative;
  border-bottom: 1px solid rgb(0 0 0 / 6%);
}

.window-titlebar::after {
  position: absolute;
  right: 0;
  bottom: -1px;
  left: 0;
  height: 1px;
  content: '';
  background-image: linear-gradient(
    90deg,
    rgb(var(--primary-600-color)),
    rgb(var(--primary-400-color)) 35%,
    transparent 90%
  );
  opacity: 0;
  transition: opacity 0.3s ease;
}

.window-titlebar.is-pinned::after,
.window-titlebar:hover::after {
  opacity: 1;
}

.titlebar-drag {
  --wails-draggable: drag;
}

.titlebar-btn {
  --wails-draggable: no-drag;

  display: flex;
  align-items: center;
  justify-content: center;
  width: 40px;
  height: 28px;
  margin-inline: 1px;
  border: 0;
  border-radius: 6px;
  background-color: transparent;
  color: inherit;
  font-size: 16px;
  cursor: default;
  opacity: 0.75;
  transition:
    background-color 0.2s ease,
    color 0.2s ease,
    opacity 0.2s ease;
}

.titlebar-btn:hover {
  background-color: rgb(128 128 128 / 18%);
  opacity: 1;
}

.titlebar-btn.is-active {
  color: rgb(var(--primary-600-color));
  opacity: 1;
}

.titlebar-btn.is-close:hover {
  background-color: #e5484d;
  color: #fff;
}

html.dark .window-titlebar {
  border-bottom-color: rgb(255 255 255 / 12%);
}
</style>
