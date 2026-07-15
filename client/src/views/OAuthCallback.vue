<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { tokenStorage, oauthApi } from '../api'

const router = useRouter()
const loading = ref(true)
const error = ref('')

onMounted(async () => {
  const params = new URLSearchParams(window.location.search)
  const code = params.get('code')

  if (!code) {
    error.value = '缺少授权码'
    loading.value = false
    return
  }

  try {
    const response = await oauthApi.exchange(code)

    if (response.data.status === 'success') {
      tokenStorage.setTokens(response.data.access_token, response.data.refresh_token)
      localStorage.setItem('user', JSON.stringify(response.data.user))
      router.push('/items')
    } else if (response.data.status === 'bind_required') {
      router.push({
        path: '/oauth/bind',
        query: {
          github_id: response.data.github_id,
          github_name: response.data.github_name,
        },
      })
    }
  } catch (err: any) {
    error.value = err.response?.data?.error || '登录失败'
    loading.value = false
  }
})
</script>

<template>
  <div class="min-h-screen bg-gray-100 flex items-center justify-center">
    <div class="text-center">
      <div v-if="loading" class="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-500 mx-auto mb-4"></div>
      <p v-if="loading" class="text-gray-600">正在登录...</p>
      <p v-else-if="error" class="text-red-600">{{ error }}</p>
      <button v-if="error" @click="router.push('/login')" class="mt-4 px-4 py-2 bg-blue-500 text-white rounded-lg">
        返回登录页
      </button>
    </div>
  </div>
</template>