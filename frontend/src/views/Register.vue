<template>
  <div class="auth-container">
    <div class="auth-card">
      <div class="auth-header">
        <div class="auth-logo">Antigravity</div>
        <h2 class="auth-title">Create an Account</h2>
        <p class="auth-subtitle">Join us and manage your SaaS services seamlessly</p>
      </div>

      <form @submit.prevent="handleRegister">
        <!-- Full Name -->
        <div class="form-group">
          <label class="form-label">Full Name</label>
          <input
            v-model="form.fullName"
            type="text"
            class="form-input"
            placeholder="John Doe"
            required
            :disabled="isLoading"
          />
        </div>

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

        <!-- Email -->
        <div class="form-group">
          <label class="form-label">Email Address</label>
          <input
            v-model="form.email"
            type="email"
            class="form-input"
            :class="{ 'has-error': emailError }"
            placeholder="john@example.com"
            required
            :disabled="isLoading"
            @input="validateEmail"
          />
          <div v-if="emailError" class="error-message">
            <span>✕</span> {{ emailError }}
          </div>
        </div>

        <!-- Password -->
        <div class="form-group">
          <label class="form-label">Password</label>
          <div class="input-wrapper">
            <input
              v-model="form.password"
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
          
          <!-- Password Rules Indicator -->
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
          <label class="form-label">Confirm Password</label>
          <div class="input-wrapper">
            <input
              v-model="form.confirmPassword"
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
          {{ isLoading ? 'Creating Account...' : 'Register' }}
        </button>
      </form>

      <div class="auth-footer">
        Already have an account?
        <router-link to="/login" class="auth-link">Login here</router-link>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, computed } from 'vue';
import { useRouter } from 'vue-router';
import { useAuthStore } from '../store/auth';
import { useToastStore } from '../store/toast';

const router = useRouter();
const authStore = useAuthStore();
const toastStore = useToastStore();

const isLoading = ref(false);
const showPassword = ref(false);
const showConfirmPassword = ref(false);

const form = reactive({
  fullName: '',
  phoneNumber: '',
  email: '',
  password: '',
  confirmPassword: '',
});

// Validation states
const phoneError = ref('');
const emailError = ref('');
const passwordError = ref('');
const confirmPasswordError = ref('');

// Password rule states
const rules = reactive({
  length: false,
  upper: false,
  lower: false,
  digit: false,
  special: false,
});

const validatePhone = () => {
  // Normalize phone number prefix check
  let cleanPhone = form.phoneNumber.replace(/^\+91|^91/, '').trim();
  const phonePattern = /^[6-9]\d{9}$/;
  if (form.phoneNumber && !phonePattern.test(cleanPhone)) {
    phoneError.value = 'Must be a valid 10-digit Indian phone number.';
  } else {
    phoneError.value = '';
  }
};

const validateEmail = () => {
  const emailPattern = /^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$/;
  if (form.email && !emailPattern.test(form.email)) {
    emailError.value = 'Invalid email address format.';
  } else {
    emailError.value = '';
  }
};

const checkPasswordStrength = (pass) => {
  rules.length = pass.length >= 8;
  rules.upper = /[A-Z]/.test(pass);
  rules.lower = /[a-z]/.test(pass);
  rules.digit = /[0-9]/.test(pass);
  rules.special = /[^A-Za-z0-9]/.test(pass);
};

const onPasswordInput = () => {
  checkPasswordStrength(form.password);
  
  const allValid = Object.values(rules).every(Boolean);
  if (form.password && !allValid) {
    passwordError.value = 'Password does not meet complexity requirements.';
  } else {
    passwordError.value = '';
  }
  
  validateConfirmPassword();
};

const validateConfirmPassword = () => {
  if (form.confirmPassword && form.password !== form.confirmPassword) {
    confirmPasswordError.value = 'Passwords do not match.';
  } else {
    confirmPasswordError.value = '';
  }
};

const hasErrors = computed(() => {
  const passwordValid = Object.values(rules).every(Boolean);
  return (
    !!phoneError.value ||
    !!emailError.value ||
    !!passwordError.value ||
    !!confirmPasswordError.value ||
    !passwordValid ||
    !form.fullName
  );
});

const handleRegister = async () => {
  // Trigger final validation
  validatePhone();
  validateEmail();
  onPasswordInput();
  validateConfirmPassword();

  if (hasErrors.value) {
    toastStore.error('Please resolve all validation errors before proceeding.');
    return;
  }

  isLoading.value = true;
  try {
    const payload = {
      full_name: form.fullName,
      phone_number: form.phoneNumber,
      email: form.email,
      password: form.password,
      confirm_password: form.confirmPassword,
    };
    
    const res = await authStore.register(payload);
    if (res.success) {
      toastStore.success(res.message || 'Account created successfully!');
      router.push('/login');
    } else {
      toastStore.error(res.message || 'Registration failed.');
    }
  } catch (err) {
    toastStore.error(err.message || 'An error occurred during registration.');
  } finally {
    isLoading.value = false;
  }
};
</script>
