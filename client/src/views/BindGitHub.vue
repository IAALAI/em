<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { tokenStorage, oauthApi } from '../api'

const router = useRouter()

const githubID = ref(0)
const githubName = ref('')
const action = ref<'login' | 'register'>('login')

const name = ref('')
const passwd = ref('')
const error = ref('')

onMounted(() => {
  const params = new URLSearchParams(window.location.search)
  githubID.value = parseInt(params.get('github_id') || '0')
  githubName.value = params.get('github_name') || ''
})

const handleBind = async () => {
  if (!name.value || !passwd.value) {
    error.value = '请输入用户名和密码'
    return
  }

  try {
    const response = await oauthApi.bind({
      name: name.value,
      passwd: passwd.value,
      github_id: githubID.value,
      github_name: githubName.value,
      action: action.value,
    })

    tokenStorage.setTokens(response.data.access_token, response.data.refresh_token)
    localStorage.setItem('user', JSON.stringify(response.data.user))
    router.push('/items')
  } catch (err: any) {
    error.value = err.response?.data?.error || '绑定失败'
  }
}

const handleRegister = () => {
  router.push({
    path: '/register',
    query: {
      github_id: githubID.value,
      github_name: githubName.value,
    },
  })
}
</script>

<template>
  <div class="min-h-screen bg-gray-100 flex items-center justify-center">
    <div class="bg-white rounded-lg shadow-xl p-8 w-96">
      <div class="flex items-center justify-center mb-6">
        <svg class="w-12 h-12 text-gray-800" viewBox="0 0 24 24" fill="currentColor">
          <path d="M12 0c-6.626 0-12 5.373-12 12 0 5.302 3.438 9.8 8.207 11.387.599.111.793-.261.793-.577v-2.234c-3.338.726-4.033-1.416-4.033-1.416-.546-1.387-1.333-1.756-1.333-1.756-1.089-.745.083-.729.083-.729 1.205.084 1.839 1.237 1.839 1.237 1.07 1.834 2.807 1.304 3.492.997.107-.775.418-1.305.762-1.604-2.665-.305-5.467-1.334-5.467-5.931 0-1.311.469-2.381 1.236-3.221-.124-.303-.535-1.524.117-3.176 0 0 1.008-.322 3.301 1.23.957-.266 1.983-.399 3.003-.404 1.02.005 2.047.138 3.006.404 2.291-1.552 3.297-1.23 3.297-1.23.653 1.653.242 2.874.118 3.176.77.84 1.235 1.911 1.235 3.221 0 4.609-2.807 5.624-5.479 5.921.43.372.823 1.102.823 2.222v3.293c0 .319.192.694.801.576 4.765-1.589 8.199-6.086 8.199-11.386 0-6.627-5.373-12-12-12z"/>
        </svg>
        <span class="ml-3 text-xl font-bold text-gray-800">{{ githubName }}</span>
      </div>

      <h2 class="text-2xl font-bold text-center mb-6">绑定 GitHub 账户</h2>

      <div v-if="error" class="mb-4 p-3 bg-red-100 text-red-700 rounded-lg">
        {{ error }}
      </div>

      <div class="flex mb-6">
        <button
          @click="action = 'login'"
          :class="[
            'flex-1 py-2 font-semibold rounded-t-lg transition',
            action === 'login' ? 'bg-blue-500 text-white' : 'bg-gray-200 text-gray-600'
          ]"
        >
          绑定已有账户
        </button>
      </div>

      <div class="space-y-4">
        <div>
          <label class="block text-gray-700 mb-2">用户名</label>
          <input
            v-model="name"
            type="text"
            class="w-full px-4 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
            placeholder="请输入用户名"
          />
        </div>
        <div>
          <label class="block text-gray-700 mb-2">密码</label>
          <input
            v-model="passwd"
            type="password"
            class="w-full px-4 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
            placeholder="请输入密码"
          />
        </div>
        <button
          @click="handleBind"
          class="w-full py-3 bg-blue-500 text-white rounded-lg font-semibold hover:bg-blue-600 transition"
        >
          绑定账户
        </button>
        <button
          @click="handleRegister"
          class="w-full py-3 bg-green-500 text-white rounded-lg font-semibold hover:bg-green-600 transition"
        >
          新建账户并绑定
        </button>
      </div>
    </div>
  </div>
</template>