<template>
  <div class="auth-container">
    <div class="auth-card">
      <div class="auth-header">
        <div class="auth-logo">Antigravity</div>
        <h2 class="auth-title">Verify OTP</h2>
        <p class="auth-subtitle">We sent a 6-digit verification code to +91 {{ formatPhone(phone) }}</p>
      </div>

      <form @submit.prevent="handleVerify">
        <!-- 6-digit split OTP input -->
        <div class="otp-input-group">
          <input
            v-for="(digit, idx) in otpDigits"
            :key="idx"
            :id="'otp-' + idx"
            v-model="otpDigits[idx]"
            type="text"
            pattern="[0-9]*"
            inputmode="numeric"
            maxlength="1"
            class="otp-box"
            required
            :disabled="isLoading"
            @input="onInput($event, idx)"
            @keydown.backspace="onBackspace($event, idx)"
            @paste="onPaste"
          />
        </div>

        <button type="submit" class="btn btn-primary" :disabled="isLoading || !isOtpComplete">
          <span v-if="isLoading" class="btn-loader"></span>
          {{ isLoading ? 'Verifying...' : 'Verify OTP' }}
        </button>
      </form>

      <!-- Resend Timer/Button -->
      <div class="auth-footer" style="margin-top: 24px">
        <p v-if="cooldown > 0" style="font-size: 14px; color: var(--text-muted)">
          Resend code in <strong style="color: var(--primary)">{{ cooldown }}s</strong>
        </p>
        <button
          v-else
          type="button"
          class="auth-link"
          style="background: none; border: none; font-size: 14px; cursor: pointer"
          :disabled="isLoading"
          @click="handleResend"
        >
          Resend OTP
        </button>
      </div>

      <div class="auth-footer" style="margin-top: 16px; border-top: 1px solid var(--border); padding-top: 16px">
        <router-link to="/forgot-password" class="auth-link" style="font-size: 13px">
          Change Phone Number
        </router-link>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { useAuthStore } from '../store/auth';
import { useToastStore } from '../store/toast';

const route = useRoute();
const router = useRouter();
const authStore = useAuthStore();
const toastStore = useToastStore();

const phone = ref('');
const otpDigits = ref(['', '', '', '', '', '']);
const isLoading = ref(false);
const cooldown = ref(60);
let timer = null;

const formatPhone = (val) => {
  if (!val) return '';
  let clean = val.replace(/^\+91|^91/, '').trim();
  return clean.replace(/(\d{5})(\d{5})/, '$1 $2');
};

const isOtpComplete = computed(() => {
  return otpDigits.value.every((digit) => digit !== '' && /^[0-9]$/.test(digit));
});

const onInput = (event, index) => {
  const value = event.target.value;
  // Enforce numeric only
  if (value && !/^[0-9]$/.test(value)) {
    otpDigits.value[index] = '';
    return;
  }

  // Advance focus
  if (value && index < 5) {
    const nextInput = document.getElementById(`otp-${index + 1}`);
    if (nextInput) nextInput.focus();
  }
};

const onBackspace = (event, index) => {
  // If current box is empty, delete previous and go back
  if (event.key === 'Backspace' && !otpDigits.value[index] && index > 0) {
    otpDigits.value[index - 1] = '';
    const prevInput = document.getElementById(`otp-${index - 1}`);
    if (prevInput) {
      prevInput.focus();
    }
  }
};

const onPaste = (event) => {
  event.preventDefault();
  const pasteData = event.clipboardData.getData('text').trim();
  if (pasteData.length === 6 && /^\d{6}$/.test(pasteData)) {
    for (let i = 0; i < 6; i++) {
      otpDigits.value[i] = pasteData[i];
    }
    // Focus last box
    const lastInput = document.getElementById('otp-5');
    if (lastInput) lastInput.focus();
  }
};

const startTimer = () => {
  cooldown.value = 60;
  if (timer) clearInterval(timer);
  timer = setInterval(() => {
    if (cooldown.value > 0) {
      cooldown.value--;
    } else {
      clearInterval(timer);
    }
  }, 1000);
};

const handleResend = async () => {
  isLoading.value = true;
  try {
    const res = await authStore.forgotPassword(phone.value);
    if (res.success) {
      toastStore.success('New OTP sent successfully!');
      startTimer();
      // Clear inputs
      otpDigits.value = ['', '', '', '', '', ''];
      const firstInput = document.getElementById('otp-0');
      if (firstInput) firstInput.focus();
    }
  } catch (err) {
    toastStore.error(err.message || 'Failed to resend OTP.');
  } finally {
    isLoading.value = false;
  }
};

const handleVerify = async () => {
  if (!isOtpComplete.value) return;

  const otpCode = otpDigits.value.join('');
  isLoading.value = true;
  try {
    const res = await authStore.verifyOtp(phone.value, otpCode);
    if (res.success) {
      toastStore.success(res.message || 'OTP verified!');
      // Navigate to password reset
      router.push({
        path: '/reset-password',
        query: {
          phone: phone.value,
          otp: otpCode,
        },
      });
    }
  } catch (err) {
    toastStore.error(err.message || 'Invalid or expired OTP.');
  } finally {
    isLoading.value = false;
  }
};

onMounted(() => {
  phone.value = route.query.phone || '';
  if (!phone.value) {
    toastStore.error('Phone number missing. Please initiate forgot password first.');
    router.push('/forgot-password');
    return;
  }
  startTimer();
  // Focus first input box
  setTimeout(() => {
    const firstInput = document.getElementById('otp-0');
    if (firstInput) firstInput.focus();
  }, 100);
});

onUnmounted(() => {
  if (timer) clearInterval(timer);
});
</script>
