<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import {
  NLayout,
  NLayoutContent,
  NLayoutSider,
  NButton,
  NSlider,
  NSelect,
  NSpace,
  NText,
  NScrollbar,
  NTag,
  useMessage,
} from 'naive-ui'
import * as Open from '../../wailsjs/go/main/App'
import {
  WindowFullscreen,
  WindowSetTitle,
  WindowUnfullscreen,
} from '../../wailsjs/runtime/runtime'
import { fileNameFromPath, pathToFileUrl } from '../utils/fileUrl'

const message = useMessage()

const videoRef = ref<HTMLVideoElement | null>(null)
const playlist = ref<string[]>([])
const currentIndex = ref(0)
const isPlaying = ref(false)
const currentTime = ref(0)
const duration = ref(0)
const volume = ref(80)
const muted = ref(false)
const playbackRate = ref(1)
const loopMode = ref<'off' | 'one' | 'all'>('off')
const seeking = ref(false)
const seekValue = ref(0)
const isWindowFullscreen = ref(false)

const currentPath = computed(() => playlist.value[currentIndex.value] ?? '')
const currentTitle = computed(() =>
  currentPath.value ? fileNameFromPath(currentPath.value) : 'No file',
)

const src = computed(() =>
  currentPath.value ? pathToFileUrl(currentPath.value) : '',
)

const rateOptions = [
  { label: '0.5×', value: 0.5 },
  { label: '0.75×', value: 0.75 },
  { label: '1×', value: 1 },
  { label: '1.25×', value: 1.25 },
  { label: '1.5×', value: 1.5 },
  { label: '2×', value: 2 },
]

const loopOptions = [
  { label: 'Loop: off', value: 'off' },
  { label: 'Loop: one', value: 'one' },
  { label: 'Loop: all', value: 'all' },
]

function formatTime(sec: number): string {
  if (!Number.isFinite(sec) || sec < 0) return '0:00'
  const s = Math.floor(sec % 60)
  const m = Math.floor((sec / 60) % 60)
  const h = Math.floor(sec / 3600)
  const pad = (n: number) => n.toString().padStart(2, '0')
  return h > 0 ? `${h}:${pad(m)}:${pad(s)}` : `${m}:${pad(s)}`
}

function applyTitle() {
  const t = currentPath.value ? `${currentTitle.value} — WVP` : 'WVP — Media Player'
  void WindowSetTitle(t)
}

async function loadOpenSingle() {
  try {
    const path = await Open.OpenMediaFile()
    if (!path) return
    playlist.value = [path]
    currentIndex.value = 0
    await nextTick()
    void playFromStart()
    applyTitle()
  } catch (e) {
    message.error(String(e))
  }
}

async function loadOpenMultiple(replace: boolean) {
  try {
    const paths = await Open.OpenMediaFiles()
    if (!paths?.length) return
    if (replace) {
      playlist.value = [...paths]
      currentIndex.value = 0
    } else {
      playlist.value = [...playlist.value, ...paths]
      if (playlist.value.length === paths.length) currentIndex.value = 0
    }
    await nextTick()
    void playFromStart()
    applyTitle()
  } catch (e) {
    message.error(String(e))
  }
}

function selectTrack(i: number) {
  if (i < 0 || i >= playlist.value.length) return
  currentIndex.value = i
  void nextTick().then(() => playFromStart())
  applyTitle()
}

function prevTrack() {
  if (!playlist.value.length) return
  if (currentIndex.value > 0) selectTrack(currentIndex.value - 1)
  else if (loopMode.value === 'all') selectTrack(playlist.value.length - 1)
}

function nextTrack() {
  if (!playlist.value.length) return
  if (currentIndex.value < playlist.value.length - 1) selectTrack(currentIndex.value + 1)
  else if (loopMode.value === 'all') selectTrack(0)
}

async function playFromStart() {
  const el = videoRef.value
  if (!el || !src.value) return
  el.currentTime = 0
  try {
    await el.play()
    isPlaying.value = true
  } catch {
    message.warning('Could not start playback (codec or autoplay).')
    isPlaying.value = false
  }
}

function togglePlay() {
  const el = videoRef.value
  if (!el || !src.value) return
  if (el.paused) {
    void el.play().then(() => {
      isPlaying.value = true
    })
  } else {
    el.pause()
    isPlaying.value = false
  }
}

function stop() {
  const el = videoRef.value
  if (!el) return
  el.pause()
  el.currentTime = 0
  isPlaying.value = false
}

function onTimeUpdate() {
  const el = videoRef.value
  if (!el || seeking.value) return
  currentTime.value = el.currentTime
  seekValue.value = el.currentTime
}

function onLoadedMeta() {
  const el = videoRef.value
  if (!el) return
  duration.value = el.duration || 0
}

function onPlay() {
  isPlaying.value = true
}
function onPause() {
  isPlaying.value = false
}

function onEnded() {
  if (loopMode.value === 'one') {
    const el = videoRef.value
    if (el) {
      el.currentTime = 0
      void el.play()
    }
    return
  }
  if (loopMode.value === 'all' && playlist.value.length) {
    if (currentIndex.value < playlist.value.length - 1) nextTrack()
    else selectTrack(0)
    return
  }
  stop()
}

function onVideoError() {
  message.error('Playback error — format may be unsupported in this engine (not full VLC codecs).')
  isPlaying.value = false
}

function onSeekStart() {
  seeking.value = true
}

function onSeekEnd(v: number) {
  const el = videoRef.value
  if (el) {
    el.currentTime = v
    currentTime.value = v
  }
  seeking.value = false
}

function toggleMute() {
  muted.value = !muted.value
  const el = videoRef.value
  if (el) el.muted = muted.value
}

function toggleFullscreen() {
  const el = videoRef.value
  if (!el) return
  if (!document.fullscreenElement) {
    void el.requestFullscreen?.()
  } else {
    void document.exitFullscreen()
  }
}

function toggleWindowFullscreen() {
  if (isWindowFullscreen.value) {
    WindowUnfullscreen()
    isWindowFullscreen.value = false
  } else {
    WindowFullscreen()
    isWindowFullscreen.value = true
  }
}

function seekRelative(delta: number) {
  const el = videoRef.value
  if (!el || !duration.value) return
  el.currentTime = Math.min(duration.value, Math.max(0, el.currentTime + delta))
}

function onKeydown(e: KeyboardEvent) {
  const t = e.target as HTMLElement | null
  if (t?.tagName === 'INPUT' || t?.isContentEditable) return

  switch (e.code) {
    case 'Space':
      e.preventDefault()
      togglePlay()
      break
    case 'ArrowLeft':
      e.preventDefault()
      seekRelative(-5)
      break
    case 'ArrowRight':
      e.preventDefault()
      seekRelative(5)
      break
    case 'ArrowUp':
      e.preventDefault()
      volume.value = Math.min(100, volume.value + 5)
      break
    case 'ArrowDown':
      e.preventDefault()
      volume.value = Math.max(0, volume.value - 5)
      break
    case 'KeyF':
      e.preventDefault()
      toggleFullscreen()
      break
    case 'KeyM':
      e.preventDefault()
      toggleMute()
      break
    default:
      break
  }
}

watch(volume, (v) => {
  const el = videoRef.value
  if (el) el.volume = Math.min(1, Math.max(0, v / 100))
})

watch(muted, (m) => {
  const el = videoRef.value
  if (el) el.muted = m
})

watch(playbackRate, (r) => {
  const el = videoRef.value
  if (el) el.playbackRate = r
})

watch(currentPath, () => {
  applyTitle()
  void nextTick(() => {
    const el = videoRef.value
    if (el) {
      el.playbackRate = playbackRate.value
      el.volume = volume.value / 100
      el.muted = muted.value
    }
  })
})

onMounted(() => {
  window.addEventListener('keydown', onKeydown)
  applyTitle()
})

onUnmounted(() => {
  window.removeEventListener('keydown', onKeydown)
})
</script>

<template>
  <n-layout has-sider style="height: 100vh; background: #0d0d0d">
    <n-layout-content
      content-style="padding: 12px; display: flex; flex-direction: column; gap: 10px; min-height: 0;"
    >
      <div
        style="
          flex: 1;
          min-height: 0;
          background: #000;
          border-radius: 8px;
          overflow: hidden;
          display: flex;
          align-items: center;
          justify-content: center;
        "
      >
        <video
          v-show="src"
          ref="videoRef"
          :key="src"
          :src="src"
          style="max-width: 100%; max-height: 100%; width: 100%; height: 100%; object-fit: contain"
          @click="togglePlay"
          @dblclick="toggleFullscreen"
          @timeupdate="onTimeUpdate"
          @loadedmetadata="onLoadedMeta"
          @play="onPlay"
          @pause="onPause"
          @ended="onEnded"
          @error="onVideoError"
        />
        <n-text v-if="!src" depth="3" style="user-select: none">
          Open a file to play (WebView2 supports common formats; not all VLC codecs).
        </n-text>
      </div>

      <div style="flex-shrink: 0">
        <n-space vertical :size="8">
          <n-slider
            :value="seekValue"
            :max="duration || 1"
            :min="0"
            :step="0.1"
            :disabled="!duration"
            @update:value="(v: number) => (seekValue = v)"
            @dragstart="onSeekStart"
            @dragend="onSeekEnd(seekValue)"
          />
          <n-space justify="space-between" align="center" style="width: 100%">
            <n-text>{{ formatTime(currentTime) }} / {{ formatTime(duration) }}</n-text>
            <n-space align="center" :size="6" wrap>
              <n-button size="small" @click="loadOpenSingle">Open file</n-button>
              <n-button size="small" secondary @click="() => loadOpenMultiple(true)">Open playlist…</n-button>
              <n-button size="small" quaternary @click="() => loadOpenMultiple(false)">Add to playlist…</n-button>
            </n-space>
          </n-space>

          <n-space align="center" wrap :size="10">
            <n-button type="primary" size="small" :disabled="!src" @click="prevTrack">Prev</n-button>
            <n-button type="primary" size="small" :disabled="!src" @click="togglePlay">
              {{ isPlaying ? 'Pause' : 'Play' }}
            </n-button>
            <n-button size="small" :disabled="!src" @click="stop">Stop</n-button>
            <n-button size="small" :disabled="!src" @click="nextTrack">Next</n-button>

            <n-select
              v-model:value="playbackRate"
              :options="rateOptions"
              size="small"
              style="width: 100px"
              :disabled="!src"
            />
            <n-select
              v-model:value="loopMode"
              :options="loopOptions"
              size="small"
              style="width: 130px"
            />

            <n-space align="center" :size="6" style="min-width: 160px">
              <n-text depth="2" style="white-space: nowrap">Vol</n-text>
              <n-slider v-model:value="volume" :max="100" :min="0" style="width: 120px" />
              <n-button size="tiny" quaternary @click="toggleMute">{{ muted ? 'Unmute' : 'Mute' }}</n-button>
            </n-space>

            <n-button size="small" quaternary :disabled="!src" @click="toggleFullscreen">Fullscreen (video)</n-button>
            <n-button size="small" quaternary @click="toggleWindowFullscreen">
              {{ isWindowFullscreen ? 'Exit win fullscreen' : 'Window fullscreen' }}
            </n-button>
          </n-space>
        </n-space>
      </div>
    </n-layout-content>

    <n-layout-sider
      bordered
      collapse-mode="width"
      :collapsed-width="0"
      :width="260"
      show-trigger="arrow-circle"
      content-style="padding: 8px; background: #141414;"
      style="background: #141414"
    >
      <n-text strong style="display: block; margin-bottom: 8px">Playlist</n-text>
      <n-scrollbar style="max-height: calc(100vh - 120px)">
        <n-space vertical :size="6" style="width: 100%">
          <n-button
            v-for="(p, i) in playlist"
            :key="p + i"
            quaternary
            block
            style="justify-content: flex-start; height: auto; padding: 8px 10px"
            :type="i === currentIndex ? 'primary' : 'default'"
            @click="selectTrack(i)"
          >
            <n-space vertical :size="2" align="start" style="width: 100%; text-align: left">
              <n-tag v-if="i === currentIndex" size="tiny" type="success">Now</n-tag>
              <n-text style="word-break: break-all; font-size: 12px">{{ fileNameFromPath(p) }}</n-text>
            </n-space>
          </n-button>
        </n-space>
      </n-scrollbar>
    </n-layout-sider>
  </n-layout>
</template>
