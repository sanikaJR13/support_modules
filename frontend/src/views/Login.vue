<template>
  <div class="auth-container">
    <div class="auth-card">
      <div class="auth-header">
        <div class="auth-logo">Antigravity</div>
        <h2 class="auth-title">Welcome Back</h2>
        <p class="auth-subtitle">Login to access your dashboard</p>
      </div>

      <form @submit.prevent="handleLogin">
        <!-- Phone Number -->
        <div class="form-group">
          <label class="form-label">Phone Number</label>
          <input
            v-model="form.phoneNumber"
            type="tel"
            class="form-input"
            :class="{ 'has-error': phoneError }"
            placeholder="9876543210"
            required
            :disabled="isLoading"
            @input="validatePhone"
          />
          <div v-if="phoneError" class="error-message">
            <span>✕</span> {{ phoneError }}
          </div>
        </div>

        <!-- Password -->
        <div class="form-group">
          <div class="flex-between">
            <label class="form-label">Password</label>
            <router-link to="/forgot-password" class="auth-link" style="font-size: 13px">
              Forgot Password?
            </router-link>
          </div>
          
          <div class="input-wrapper">
            <input
              v-model="form.password"
              :type="showPassword ? 'text' : 'password'"
              class="form-input"
              placeholder="••••••••"
              required
              :disabled="isLoading"
            />
            <button
              type="button"
              class="password-toggle"
              @click="showPassword = !showPassword"
            >
              <span v-if="showPassword">👁️</span>
              <span v-else>👁️‍🗨️</span>
            </button>
          </div>
        </div>

        <button type="submit" class="btn btn-primary" :disabled="isLoading || !!phoneError">
          <span v-if="isLoading" class="btn-loader"></span>
          {{ isLoading ? 'Logging in...' : 'Login' }}
        </button>
      </form>

      <div class="auth-footer">
        Don't have an account?
        <router-link to="/register" class="auth-link">Register here</router-link>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive } from 'vue';
import { useRouter } from 'vue-router';
import { useAuthStore } from '../store/auth';
import { useToastStore } from '../store/toast';

const router = useRouter();
const authStore = useAuthStore();
const toastStore = useToastStore();

const isLoading = ref(false);
const showPassword = ref(false);
const phoneError = ref('');

const form = reactive({
  phoneNumber: '',
  password: '',
});

const validatePhone = () => {
  let cleanPhone = form.phoneNumber.replace(/^\+91|^91/, '').trim();
  const phonePattern = /^[6-9]\d{9}$/;
  if (form.phoneNumber && !phonePattern.test(cleanPhone)) {
    phoneError.value = 'Must be a valid 10-digit Indian phone number.';
  } else {
    phoneError.value = '';
  }
};

const handleLogin = async () => {
  validatePhone();
  if (phoneError.value) return;

  isLoading.value = true;
  try {
    const res = await authStore.login({
      phone_number: form.phoneNumber,
      password: form.password,
    });
    
    if (res.success) {
      toastStore.success('Login successful!');
      router.push('/profile');
    }
  } catch (err) {
    toastStore.error(err.message || 'Invalid credentials or login failed.');
  } finally {
    isLoading.value = false;
  }
};
</script>
