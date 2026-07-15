<template>
  <div class="toast-container">
    <div
      v-for="toast in toastStore.toasts"
      :key="toast.id"
      :class="['toast', toast.type]"
      @click="toastStore.remove(toast.id)"
    >
      <span class="toast-icon">
        <span v-if="toast.type === 'success'">✓</span>
        <span v-else-if="toast.type === 'error'">✕</span>
        <span v-else-if="toast.type === 'warning'">⚠</span>
        <span v-else>ℹ</span>
      </span>
      <div class="toast-message">{{ toast.message }}</div>
    </div>
  </div>
</template>

<script setup>
import { useToastStore } from '../store/toast';

const toastStore = useToastStore();
</script>

<style scoped>
.toast-icon {
  margin-right: 12px;
  font-weight: 700;
  font-size: 16px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
}
.toast-message {
  flex: 1;
  word-break: break-word;
}
.toast {
  cursor: pointer;
  user-select: none;
  transition: transform 0.2s ease, opacity 0.2s ease;
}
.toast:hover {
  transform: scale(1.02);
  opacity: 0.95;
}
</style>
