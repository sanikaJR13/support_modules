<template>
  <div class="auth-container">
    <div class="auth-card">
      <div class="auth-header">
        <div class="auth-logo">Antigravity</div>
        <h2 class="auth-title">Reset Password</h2>
        <p class="auth-subtitle">Create a secure new password for your account</p>
      </div>

      <form @submit.prevent="handleReset">
        <!-- Password -->
        <div class="form-group">
          <label class="form-label">New Password</label>
          <div class="input-wrapper">
            <input
              v-model="password"
              :type="showPassword ? 'text' : 'password'"
              class="form-input"
              :class="{ 'has-error': passwordError }"
              placeholder="••••••••"
              required
              :disabled="isLoading"
              @input="onPasswordInput"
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
          
          <!-- Realtime rules -->
          <div class="password-rules">
            <div class="password-rules-title">Password requirements:</div>
            <div class="password-rule-item" :class="{ 'valid': rules.length }">
              <span>{{ rules.length ? '✓' : '•' }}</span> At least 8 characters
            </div>
            <div class="password-rule-item" :class="{ 'valid': rules.upper }">
              <span>{{ rules.upper ? '✓' : '•' }}</span> One uppercase letter
            </div>
            <div class="password-rule-item" :class="{ 'valid': rules.lower }">
              <span>{{ rules.lower ? '✓' : '•' }}</span> One lowercase letter
            </div>
            <div class="password-rule-item" :class="{ 'valid': rules.digit }">
              <span>{{ rules.digit ? '✓' : '•' }}</span> One numeric digit
            </div>
            <div class="password-rule-item" :class="{ 'valid': rules.special }">
              <span>{{ rules.special ? '✓' : '•' }}</span> One special character
            </div>
          </div>
        </div>

        <!-- Confirm Password -->
        <div class="form-group">
          <label class="form-label">Confirm New Password</label>
          <div class="input-wrapper">
            <input
              v-model="confirmPassword"
              :type="showConfirmPassword ? 'text' : 'password'"
              class="form-input"
              :class="{ 'has-error': confirmPasswordError }"
              placeholder="••••••••"
              required
              :disabled="isLoading"
              @input="validateConfirmPassword"
            />
            <button
              type="button"
              class="password-toggle"
              @click="showConfirmPassword = !showConfirmPassword"
            >
              <span v-if="showConfirmPassword">👁️</span>
              <span v-else>👁️‍🗨️</span>
            </button>
          </div>
          <div v-if="confirmPasswordError" class="error-message">
            <span>✕</span> {{ confirmPasswordError }}
          </div>
        </div>

        <button type="submit" class="btn btn-primary" :disabled="isLoading || hasErrors">
          <span v-if="isLoading" class="btn-loader"></span>
          {{ isLoading ? 'Updating Password...' : 'Reset Password' }}
        </button>
      </form>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { useAuthStore } from '../store/auth';
import { useToastStore } from '../store/toast';

const route = useRoute();
const router = useRouter();
const authStore = useAuthStore();
const toastStore = useToastStore();

const phone = ref('');
const otp = ref('');

const password = ref('');
const confirmPassword = ref('');
const isLoading = ref(false);

const showPassword = ref(false);
const showConfirmPassword = ref(false);

const passwordError = ref('');
const confirmPasswordError = ref('');

const rules = reactive({
  length: false,
  upper: false,
  lower: false,
  digit: false,
  special: false,
});

const checkPasswordStrength = (pass) => {
  rules.length = pass.length >= 8;
  rules.upper = /[A-Z]/.test(pass);
  rules.lower = /[a-z]/.test(pass);
  rules.digit = /[0-9]/.test(pass);
  rules.special = /[^A-Za-z0-9]/.test(pass);
};

const onPasswordInput = () => {
  checkPasswordStrength(password.value);
  
  const allValid = Object.values(rules).every(Boolean);
  if (password.value && !allValid) {
    passwordError.value = 'Password does not meet complexity requirements.';
  } else {
    passwordError.value = '';
  }
  
  validateConfirmPassword();
};

const validateConfirmPassword = () => {
  if (confirmPassword.value && password.value !== confirmPassword.value) {
    confirmPasswordError.value = 'Passwords do not match.';
  } else {
    confirmPasswordError.value = '';
  }
};

const hasErrors = computed(() => {
  const passwordValid = Object.values(rules).every(Boolean);
  return (
    !!passwordError.value ||
    !!confirmPasswordError.value ||
    !passwordValid ||
    !password.value
  );
});

const handleReset = async () => {
  onPasswordInput();
  validateConfirmPassword();

  if (hasErrors.value) return;

  isLoading.value = true;
  try {
    const payload = {
      phone_number: phone.value,
      otp: otp.value,
      new_password: password.value,
      confirm_password: confirmPassword.value,
    };
    
    const res = await authStore.resetPassword(payload);
    if (res.success) {
      toastStore.success(res.message || 'Password reset successfully!');
      router.push('/login');
    }
  } catch (err) {
    toastStore.error(err.message || 'Failed to reset password.');
  } finally {
    isLoading.value = false;
  }
};

onMounted(() => {
  phone.value = route.query.phone || '';
  otp.value = route.query.otp || '';

  if (!phone.value || !otp.value) {
    toastStore.error('Session parameters missing. Please start again.');
    router.push('/forgot-password');
  }
});
</script>
