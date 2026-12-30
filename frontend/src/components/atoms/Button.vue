<script setup lang="ts">
const { variant = 'primary', type = 'button' } = defineProps<{
  variant?: 'primary' | 'secondary' | 'danger' | 'quiet' | 'selected'
  type?: 'button' | 'submit'
  disabled?: boolean
  /** With an address it is a link that looks like a button. */
  href?: string
}>()

const looks = {
  primary: 'border-primary bg-primary text-on-primary not-disabled:hover:border-primary-hover not-disabled:hover:bg-primary-hover',
  secondary: 'border-line bg-surface-card text-on-surface not-disabled:hover:bg-surface-soft',
  danger: 'border-error bg-error text-on-error not-disabled:hover:opacity-90',
  // For a choice between several buttons, such as tabs.
  quiet: 'border-transparent text-on-surface-soft not-disabled:hover:bg-surface-soft',
  selected: 'border-transparent bg-primary-container text-on-primary-container',
}
</script>

<template>
  <component
    :is="href ? 'a' : 'button'"
    :href="href"
    :type="href ? undefined : type"
    :disabled="disabled"
    class="inline-flex shrink-0 items-center justify-center gap-2 rounded-md border px-4 py-2 text-action transition-colors not-disabled:cursor-pointer disabled:opacity-50"
    :class="looks[variant]"
  >
    <slot />
  </component>
</template>
