<template>
  <div :class="{ 'light': isLight }">
    <router-view />
    <Toast />
    
    <!-- Theme Toggle Button -->
    <button class="theme-toggle" @click="toggleTheme" title="Toggle Theme">
      <span v-if="isLight">🌙</span>
      <span v-else>☀️</span>
    </button>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue';
import Toast from './components/Toast.vue';

const isLight = ref(false);

const toggleTheme = () => {
  isLight.value = !isLight.value;
  localStorage.setItem('theme', isLight.value ? 'light' : 'dark');
  applyTheme();
};

const applyTheme = () => {
  if (isLight.value) {
    document.documentElement.classList.add('light');
  } else {
    document.documentElement.classList.remove('light');
  }
};

onMounted(() => {
  const savedTheme = localStorage.getItem('theme');
  if (savedTheme === 'light') {
    isLight.value = true;
  } else {
    // Default to dark mode (matches SaaS premium theme)
    isLight.value = false;
  }
  applyTheme();
});
</script>
