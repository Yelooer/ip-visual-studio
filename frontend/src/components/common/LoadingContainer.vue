<template>
  <div class="loading-slot">
    <slot />
  </div>
</template>

<script>
export default {
  name: 'LoadingContainer',
  props: {
    loading: {
      type: Boolean,
      default: false,
    },
  },
};
</script>

<style scoped>
.loading-slot {
  display: contents;
}
</style>
