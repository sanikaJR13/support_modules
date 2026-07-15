import { defineStore } from 'pinia';
import axios from 'axios';

// Configure Axios defaults
axios.defaults.baseURL = 'http://localhost:8080';

export const useAuthStore = defineStore('auth', {
  state: () => ({
    user: JSON.parse(localStorage.getItem('user')) || null,
    accessToken: localStorage.getItem('access_token') || '',
    refreshToken: localStorage.getItem('refresh_token') || '',
  }),

  getters: {
    isAuthenticated: (state) => !!state.accessToken,
  },

  actions: {
    setSession(data) {
      this.user = data.user;
      this.accessToken = data.access_token;
      this.refreshToken = data.refresh_token;

      localStorage.setItem('user', JSON.stringify(data.user));
      localStorage.setItem('access_token', data.access_token);
      localStorage.setItem('refresh_token', data.refresh_token);

      // Set default header
      axios.defaults.headers.common['Authorization'] = `Bearer ${data.access_token}`;
    },

    clearSession() {
      this.user = null;
      this.accessToken = '';
      this.refreshToken = '';

      localStorage.removeItem('user');
      localStorage.removeItem('access_token');
      localStorage.removeItem('refresh_token');

      delete axios.defaults.headers.common['Authorization'];
    },

    async register(payload) {
      try {
        const response = await axios.post('/api/auth/register', payload);
        return response.data;
      } catch (error) {
        throw error.response?.data || { message: 'Registration failed.' };
      }
    },

    async login(payload) {
      try {
        const response = await axios.post('/api/auth/login', payload);
        if (response.data.success) {
          this.setSession(response.data.data);
        }
        return response.data;
      } catch (error) {
        throw error.response?.data || { message: 'Login failed.' };
      }
    },

    async forgotPassword(phone) {
      try {
        const response = await axios.post('/api/auth/forgot-password', { phone_number: phone });
        return response.data;
      } catch (error) {
        throw error.response?.data || { message: 'Forgot password request failed.' };
      }
    },

    async verifyOtp(phone, otp) {
      try {
        const response = await axios.post('/api/auth/verify-otp', { phone_number: phone, otp });
        return response.data;
      } catch (error) {
        throw error.response?.data || { message: 'OTP verification failed.' };
      }
    },

    async resetPassword(payload) {
      try {
        const response = await axios.post('/api/auth/reset-password', payload);
        return response.data;
      } catch (error) {
        throw error.response?.data || { message: 'Password reset failed.' };
      }
    },

    async refreshSession() {
      if (!this.refreshToken) {
        this.clearSession();
        return false;
      }

      try {
        const response = await axios.post('/api/auth/refresh-token', {
          refresh_token: this.refreshToken,
        });

        if (response.data.success) {
          this.setSession(response.data.data);
          return true;
        }
        this.clearSession();
        return false;
      } catch (error) {
        this.clearSession();
        return false;
      }
    },

    async logout() {
      const tokenToRevoke = this.refreshToken;
      this.clearSession();
      try {
        if (tokenToRevoke) {
          await axios.post('/api/auth/logout', { refresh_token: tokenToRevoke });
        }
      } catch (e) {
        console.error('Logout API call failed, session cleared locally:', e);
      }
    },

    async fetchProfile() {
      try {
        const response = await axios.get('/api/auth/profile');
        if (response.data.success) {
          this.user = response.data.data;
          localStorage.setItem('user', JSON.stringify(this.user));
        }
        return response.data;
      } catch (error) {
        throw error.response?.data || { message: 'Failed to fetch profile.' };
      }
    },
  },
});

// Setup Axios HTTP Interceptor for Automatic Access Token Refresh
axios.interceptors.response.use(
  (response) => response,
  async (error) => {
    const originalRequest = error.config;
    const authStore = useAuthStore();

    if (error.response?.status === 401 && !originalRequest._retry) {
      originalRequest._retry = true;
      const refreshed = await authStore.refreshSession();
      if (refreshed) {
        originalRequest.headers['Authorization'] = `Bearer ${authStore.accessToken}`;
        return axios(originalRequest);
      }
    }
    return Promise.reject(error);
  }
);

// If token exists on load, inject it into Axios common headers
const token = localStorage.getItem('access_token');
if (token) {
  axios.defaults.headers.common['Authorization'] = `Bearer ${token}`;
}
