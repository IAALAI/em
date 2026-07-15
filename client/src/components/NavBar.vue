<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { tokenStorage } from '../api'

const router = useRouter()
const isLoggedIn = ref(false)
const username = ref('')
const roleName = ref('')

const checkLoginStatus = () => {
  const token = tokenStorage.getAccessToken()
  if (token) {
    isLoggedIn.value = true
    const user = JSON.parse(localStorage.getItem('user') || '{}')
    username.value = user.name || ''
    roleName.value = user.role_name || ''
  } else {
    isLoggedIn.value = false
    username.value = ''
    roleName.value = ''
  }
}

const logout = () => {
  tokenStorage.clear()
  isLoggedIn.value = false
  username.value = ''
  router.push('/')
}

onMounted(() => {
  checkLoginStatus()
})

// 路由切换时重新检查登录状态
router.afterEach(() => {
  checkLoginStatus()
})
</script>

<template>
  <nav class="bg-white shadow-md">
    <div class="container mx-auto px-4 py-3 flex justify-between items-center">
      <h1
        class="text-xl font-bold text-blue-600 cursor-pointer"
        @click="router.push('/')"
      >
        媒体评分系统
      </h1>
      <div class="flex items-center space-x-4">
        <template v-if="isLoggedIn">
          <span class="text-gray-700">你好，{{ username }}</span>
          <button @click="router.push('/items')" class="text-gray-600 hover:text-blue-600">浏览项目</button>
          <button v-if="roleName === 'advanced' || roleName === 'admin'" @click="router.push('/items/add')" class="px-4 py-1 bg-blue-500 text-white rounded-lg hover:bg-blue-600 transition">添加项目</button>
          <button v-if="roleName === 'admin'" @click="router.push('/admin')" class="px-4 py-1 bg-purple-500 text-white rounded-lg hover:bg-purple-600 transition">管理后台</button>
          <button @click="router.push('/profile')" class="px-4 py-1 bg-gray-100 text-gray-700 rounded-lg hover:bg-gray-200 transition">个人中心</button>
          <button @click="logout" class="text-gray-600 hover:text-red-600">登出</button>
        </template>
        <template v-else>
          <button @click="router.push('/items')" class="text-gray-600 hover:text-blue-600">浏览项目</button>
          <button
            @click="router.push('/login')"
            class="px-4 py-1 bg-blue-500 text-white rounded-lg hover:bg-blue-600 transition"
          >
            登录
          </button>
          <button
            @click="router.push('/register')"
            class="px-4 py-1 border border-blue-500 text-blue-500 rounded-lg hover:bg-blue-50 transition"
          >
            注册
          </button>
        </template>
      </div>
    </div>
  </nav>
</template>
