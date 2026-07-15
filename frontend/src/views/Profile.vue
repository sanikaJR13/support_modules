<template>
  <div class="dashboard-container">
    <div v-if="isLoading" class="dashboard-card" style="text-align: center; padding: 60px;">
      <div class="btn-loader" style="margin: 0 auto 16px; width: 32px; height: 32px; border-width: 3px;"></div>
      <p style="color: var(--text-muted)">Loading user profile...</p>
    </div>

    <div v-else-if="user" class="dashboard-card">
      <div class="dashboard-header">
        <div style="display: flex; align-items: center; gap: 16px;">
          <div class="user-avatar">{{ getInitials(user.full_name) }}</div>
          <div>
            <h2 class="auth-title" style="margin-bottom: 0">{{ user.full_name }}</h2>
            <p style="color: var(--text-muted); font-size: 14px;">Member Account</p>
          </div>
        </div>
        <button class="btn btn-primary" style="width: auto; padding: 8px 16px; font-size: 13px;" @click="handleLogout">
          Logout
        </button>
      </div>

      <div class="profile-grid">
        <!-- UUID -->
        <div class="profile-item">
          <div class="profile-label">User ID (UUID)</div>
          <div class="profile-value" style="font-family: monospace; font-size: 14px;">{{ user.uuid }}</div>
        </div>

        <!-- Status -->
        <div class="profile-item">
          <div class="profile-label">Account Status</div>
          <div class="profile-value">
            <span class="status-badge" :class="user.status">{{ user.status }}</span>
          </div>
        </div>

        <!-- Phone Number -->
        <div class="profile-item">
          <div class="profile-label">Phone Number</div>
          <div class="profile-value">+91 {{ formatPhone(user.phone_number) }}</div>
        </div>

        <!-- Email -->
        <div class="profile-item">
          <div class="profile-label">Email Address</div>
          <div class="profile-value">{{ user.email }}</div>
        </div>
      </div>

      <div style="text-align: center; color: var(--text-muted); font-size: 13px; border-top: 1px solid var(--border); padding-top: 24px;">
        Authentication & User Management Module • Production Ready
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue';
import { useRouter } from 'vue-router';
import { useAuthStore } from '../store/auth';
import { useToastStore } from '../store/toast';

const router = useRouter();
const authStore = useAuthStore();
const toastStore = useToastStore();

const isLoading = ref(true);
const user = computed(() => authStore.user);

const getInitials = (name) => {
  if (!name) return 'U';
  return name.split(' ').map(n => n[0]).join('').toUpperCase().slice(0, 2);
};

const formatPhone = (phone) => {
  if (!phone) return '';
  return phone.replace(/(\d{5})(\d{5})/, '$1 $2');
};

const handleLogout = async () => {
  try {
    await authStore.logout();
    toastStore.success('Logged out successfully.');
    router.push('/login');
  } catch (err) {
    toastStore.error('Logout failed.');
  }
};

onMounted(async () => {
  try {
    await authStore.fetchProfile();
  } catch (err) {
    toastStore.error(err.message || 'Failed to fetch user details.');
    // If unauthorized, clear and login
    if (err.message && err.message.includes('expired')) {
      router.push('/login');
    }
  } finally {
    isLoading.value = false;
  }
});
</script>
