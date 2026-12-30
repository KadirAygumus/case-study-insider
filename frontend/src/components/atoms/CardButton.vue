<!-- A whole card that can be clicked. -->
<template>
  <button
    type="button"
    class="cursor-pointer rounded-lg border border-line bg-surface p-3 text-left transition-colors hover:border-primary hover:bg-surface-soft"
  >
    <slot />
  </button>
</template>
