<script setup lang="ts">
import { NConfigProvider, NMessageProvider, darkTheme } from 'naive-ui'
import MediaPlayer from './components/MediaPlayer.vue'
</script>

<template>
  <n-config-provider :theme="darkTheme">
    <n-message-provider>
      <media-player />
    </n-message-provider>
  </n-config-provider>
</template>
