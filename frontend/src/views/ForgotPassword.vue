<template>
  <div class="auth-container">
    <div class="auth-card">
      <div class="auth-header">
        <div class="auth-logo">Antigravity</div>
        <h2 class="auth-title">Forgot Password</h2>
        <p class="auth-subtitle">Enter your registered phone number to receive a 6-digit verification code</p>
      </div>

      <form @submit.prevent="handleSubmit">
        <!-- Phone Number -->
        <div class="form-group">
          <label class="form-label">Phone Number</label>
          <input
            v-model="phoneNumber"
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

        <button type="submit" class="btn btn-primary" :disabled="isLoading || !!phoneError || !phoneNumber">
          <span v-if="isLoading" class="btn-loader"></span>
          {{ isLoading ? 'Sending OTP...' : 'Send OTP' }}
        </button>
      </form>

      <div class="auth-footer">
        Remember your password?
        <router-link to="/login" class="auth-link">Back to Login</router-link>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue';
import { useRouter } from 'vue-router';
import { useAuthStore } from '../store/auth';
import { useToastStore } from '../store/toast';

const router = useRouter();
const authStore = useAuthStore();
const toastStore = useToastStore();

const phoneNumber = ref('');
const phoneError = ref('');
const isLoading = ref(false);

const validatePhone = () => {
  let cleanPhone = phoneNumber.value.replace(/^\+91|^91/, '').trim();
  const phonePattern = /^[6-9]\d{9}$/;
  if (phoneNumber.value && !phonePattern.test(cleanPhone)) {
    phoneError.value = 'Must be a valid 10-digit Indian phone number.';
  } else {
    phoneError.value = '';
  }
};

const handleSubmit = async () => {
  validatePhone();
  if (phoneError.value) return;

  isLoading.value = true;
  try {
    const res = await authStore.forgotPassword(phoneNumber.value);
    if (res.success) {
      toastStore.success(res.message || 'OTP sent successfully!');
      // Navigate to OTP verify with query param
      router.push({
        path: '/verify-otp',
        query: { phone: phoneNumber.value },
      });
    }
  } catch (err) {
    toastStore.error(err.message || 'Failed to send OTP.');
  } finally {
    isLoading.value = false;
  }
};
</script>
