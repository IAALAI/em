<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { adminApi, type User, type Role } from '../api'
import NavBar from '../components/NavBar.vue'

const users = ref<User[]>([])
const roles = ref<Role[]>([])
const loading = ref(true)
const error = ref('')

const fetchData = async () => {
  loading.value = true
  try {
    const [usersRes, rolesRes] = await Promise.all([
      adminApi.getUsers(),
      adminApi.getRoles(),
    ])
    users.value = usersRes.data
    roles.value = rolesRes.data
  } catch (err: any) {
    error.value = err.response?.data?.error || '加载失败'
  } finally {
    loading.value = false
  }
}

const handleRoleChange = async (userId: number, roleId: number) => {
  try {
    await adminApi.updateUserRole(userId, roleId)
    await fetchData()
  } catch (err: any) {
    error.value = err.response?.data?.error || '更新失败'
  }
}

onMounted(() => {
  fetchData()
})
</script>

<template>
  <div class="min-h-screen bg-gray-100">
    <NavBar />

    <div class="container mx-auto px-4 py-8">
      <h2 class="text-2xl font-bold mb-6">用户权限管理</h2>

      <div v-if="error" class="mb-4 p-3 bg-red-100 text-red-700 rounded-lg">
        {{ error }}
      </div>

      <!-- 角色说明 -->
      <div class="bg-white rounded-lg shadow-md p-6 mb-8">
        <h3 class="text-lg font-semibold mb-4">角色权限说明</h3>
        <div class="grid grid-cols-1 md:grid-cols-3 gap-4">
          <div v-for="role in roles" :key="role.id" class="border rounded-lg p-4">
            <h4 class="font-semibold text-blue-600 mb-2">{{ role.name }}</h4>
            <p class="text-sm text-gray-600 mb-3">{{ role.description }}</p>
            <div class="space-y-1 text-sm">
              <p>评分: {{ role.can_rate ? '✓' : '✗' }}</p>
              <p>新增作品: {{ role.can_create_item ? '✓' : '✗' }}</p>
              <p>公开评论: {{ role.can_publish_comment ? '✓' : '✗' }}</p>
              <p>管理用户: {{ role.can_manage_users ? '✓' : '✗' }}</p>
            </div>
          </div>
        </div>
      </div>

      <!-- 用户列表 -->
      <div class="bg-white rounded-lg shadow-md p-6">
        <h3 class="text-lg font-semibold mb-4">用户列表</h3>
        <div v-if="loading" class="text-center py-8 text-gray-500">加载中...</div>
        <table v-else class="w-full">
          <thead>
            <tr class="border-b text-left text-gray-600">
              <th class="py-2 px-4">ID</th>
              <th class="py-2 px-4">用户名</th>
              <th class="py-2 px-4">当前角色</th>
              <th class="py-2 px-4">最后登录</th>
              <th class="py-2 px-4">操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="user in users" :key="user.id" class="border-b">
              <td class="py-2 px-4">{{ user.id }}</td>
              <td class="py-2 px-4">{{ user.name }}</td>
              <td class="py-2 px-4">
                <span class="inline-block px-2 py-1 bg-blue-100 text-blue-700 rounded text-sm">
                  {{ user.role_name }}
                </span>
              </td>
              <td class="py-2 px-4 text-sm text-gray-500">{{ user.last_login }}</td>
              <td class="py-2 px-4">
                <select
                  :value="user.role_id"
                  @change="handleRoleChange(user.id, Number(($event.target as HTMLSelectElement).value))"
                  class="px-3 py-1 border border-gray-300 rounded-lg text-sm"
                >
                  <option v-for="role in roles" :key="role.id" :value="role.id">
                    {{ role.name }}
                  </option>
                </select>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </div>
</template>
