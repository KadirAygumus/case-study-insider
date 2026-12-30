<script setup lang="ts">
import { splitAtVariable } from './texts'

/** With a name, shows the text as that person gets it. Without one, marks where the name goes. */
defineProps<{ text: string; name: string }>()
</script>

<template>
  <span class="wrap-anywhere whitespace-pre-line" lang="tr"
    ><template v-for="(piece, i) in splitAtVariable(text)" :key="i"
      ><template v-if="!piece.isName">{{ piece.text }}</template
      ><strong v-else-if="name" class="font-semibold text-primary">{{ name }}</strong
      ><mark v-else class="rounded-sm bg-primary-container px-1 font-mono text-label text-on-primary-container">{{ piece.text }}</mark></template
    ></span
  >
</template>
