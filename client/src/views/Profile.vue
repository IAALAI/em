<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { userApi, scoreApi, itemApi, type Score, type Item, type GitHubBindInfo } from '../api'
import NavBar from '../components/NavBar.vue'

const router = useRouter()
const activeTab = ref<'scores' | 'items'>('scores')
const scores = ref<Score[]>([])
const items = ref<Item[]>([])
const loading = ref(false)
const username = ref('')
const roleName = ref('')
const canCreateItem = ref(false)
const githubBind = ref<GitHubBindInfo>({ bound: false })

onMounted(() => {
  const user = JSON.parse(localStorage.getItem('user') || '{}')
  username.value = user.name || ''
  roleName.value = user.role_name || ''
  canCreateItem.value = user.role_name === 'advanced' || user.role_name === 'admin'
  fetchScores()
  fetchGitHubBind()
})

const fetchGitHubBind = async () => {
  try {
    const res = await userApi.myGitHub()
    githubBind.value = res.data
  } catch (err) {
    console.error('获取 GitHub 绑定信息失败', err)
  }
}

const handleUnbindGitHub = async () => {
  if (!confirm('确定解除 GitHub 绑定吗？')) return
  try {
    await userApi.unbindGitHub()
    githubBind.value = { bound: false }
    alert('解除绑定成功')
  } catch (err: any) {
    alert(err.response?.data?.error || '解除绑定失败')
  }
}

const handleBindGitHub = () => {
  window.location.href = '/api/oauth/github'
}

const fetchScores = async () => {
  loading.value = true
  try {
    const res = await userApi.myScores()
    scores.value = res.data
  } catch (err) {
    console.error('获取我的评价失败', err)
  } finally {
    loading.value = false
  }
}

const fetchItems = async () => {
  loading.value = true
  try {
    const res = await userApi.myItems()
    items.value = res.data
  } catch (err) {
    console.error('获取我的作品失败', err)
  } finally {
    loading.value = false
  }
}

const switchTab = (tab: 'scores' | 'items') => {
  activeTab.value = tab
  if (tab === 'scores') fetchScores()
  else fetchItems()
}

const toggleScorePublic = async (score: Score) => {
  try {
    await scoreApi.updatePublic(score.id, !score.is_public)
    score.is_public = !score.is_public
  } catch (err: any) {
    alert(err.response?.data?.error || '操作失败')
  }
}

const deleteScore = async (score: Score) => {
  if (!confirm('确定删除这条评价吗？')) return
  try {
    await scoreApi.delete(score.id)
    scores.value = scores.value.filter((s) => s.id !== score.id)
  } catch (err: any) {
    alert(err.response?.data?.error || '删除失败')
  }
}

const deleteItem = async (item: Item) => {
  if (!confirm(`确定删除 "${item.title}" 吗？相关评分也会被删除。`)) return
  try {
    await itemApi.delete(item.id)
    items.value = items.value.filter((i) => i.id !== item.id)
  } catch (err: any) {
    alert(err.response?.data?.error || '删除失败')
  }
}

const goToItem = (id: number) => {
  router.push(`/items/${id}`)
}
</script>

<template>
  <div class="min-h-screen bg-gray-100">
    <NavBar />

    <div class="container mx-auto px-4 py-8 max-w-5xl">
      <!-- 用户信息卡片 -->
      <div class="bg-white rounded-lg shadow-md p-6 mb-8">
        <div class="flex items-center space-x-4">
          <div class="w-16 h-16 bg-gradient-to-br from-blue-500 to-purple-600 text-white rounded-full flex items-center justify-center text-2xl font-bold">
            {{ username[0]?.toUpperCase() }}
          </div>
          <div>
            <h1 class="text-2xl font-bold">{{ username }}</h1>
            <p class="text-gray-500">角色：{{ roleName }}</p>
          </div>
        </div>

        <!-- GitHub 绑定状态 -->
        <div class="mt-6 pt-4 border-t">
          <h3 class="font-semibold mb-3">账号绑定</h3>
          <div class="flex items-center justify-between bg-gray-50 rounded-lg p-4">
            <div class="flex items-center space-x-3">
              <svg class="w-6 h-6 text-gray-800" viewBox="0 0 24 24" fill="currentColor">
                <path d="M12 0c-6.626 0-12 5.373-12 12 0 5.302 3.438 9.8 8.207 11.387.599.111.793-.261.793-.577v-2.234c-3.338.726-4.033-1.416-4.033-1.416-.546-1.387-1.333-1.756-1.333-1.756-1.089-.745.083-.729.083-.729 1.205.084 1.839 1.237 1.839 1.237 1.07 1.834 2.807 1.304 3.492.997.107-.775.418-1.305.762-1.604-2.665-.305-5.467-1.334-5.467-5.931 0-1.311.469-2.381 1.236-3.221-.124-.303-.535-1.524.117-3.176 0 0 1.008-.322 3.301 1.23.957-.266 1.983-.399 3.003-.404 1.02.005 2.047.138 3.006.404 2.291-1.552 3.297-1.23 3.297-1.23.653 1.653.242 2.874.118 3.176.77.84 1.235 1.911 1.235 3.221 0 4.609-2.807 5.624-5.479 5.921.43.372.823 1.102.823 2.222v3.293c0 .319.192.694.801.576 4.765-1.589 8.199-6.086 8.199-11.386 0-6.627-5.373-12-12-12z"/>
              </svg>
              <span class="font-medium">GitHub</span>
            </div>
            <div class="flex items-center space-x-2">
              <template v-if="githubBind.bound">
                <span class="text-sm text-gray-500">已绑定: {{ githubBind.github_name }}</span>
                <button
                  @click="handleUnbindGitHub"
                  class="px-3 py-1 bg-red-100 text-red-600 rounded hover:bg-red-200 transition text-sm"
                >
                  解除绑定
                </button>
              </template>
              <template v-else>
                <button
                  @click="handleBindGitHub"
                  class="px-3 py-1 bg-gray-200 text-gray-700 rounded hover:bg-gray-300 transition text-sm"
                >
                  绑定 GitHub
                </button>
              </template>
            </div>
          </div>
        </div>
      </div>

      <!-- Tab 切换 -->
      <div class="bg-white rounded-lg shadow-md mb-8">
        <div class="flex border-b">
          <button
            @click="switchTab('scores')"
            :class="[
              'px-6 py-3 font-medium transition',
              activeTab === 'scores' ? 'border-b-2 border-blue-500 text-blue-600' : 'text-gray-600 hover:text-gray-800'
            ]"
          >
            我的评价
          </button>
          <button
            v-if="canCreateItem"
            @click="switchTab('items')"
            :class="[
              'px-6 py-3 font-medium transition',
              activeTab === 'items' ? 'border-b-2 border-blue-500 text-blue-600' : 'text-gray-600 hover:text-gray-800'
            ]"
          >
            我的作品
          </button>
        </div>

        <div class="p-6">
          <div v-if="loading" class="text-center py-8 text-gray-500">加载中...</div>

          <!-- 我的评价 -->
          <div v-else-if="activeTab === 'scores'">
            <div v-if="scores.length === 0" class="text-center py-8 text-gray-500">
              还没有评价，去给喜欢的作品评分吧~
            </div>
            <div v-else class="space-y-4">
              <div v-for="s in scores" :key="s.id" class="border rounded-lg p-4">
                <div class="flex items-center justify-between mb-2">
                  <div class="flex items-center space-x-2">
                    <span class="text-yellow-500 text-lg">{{ '★'.repeat(Math.round(s.score)) }}</span>
                    <span class="text-sm text-gray-400">{{ new Date(s.created_at).toLocaleString() }}</span>
                  </div>
                  <div class="flex items-center space-x-2">
                    <button
                      @click="toggleScorePublic(s)"
                      :class="[
                        'text-sm px-3 py-1 rounded transition',
                        s.is_public ? 'bg-green-100 text-green-700' : 'bg-gray-100 text-gray-600'
                      ]"
                    >
                      {{ s.is_public ? '公开' : '仅自己可见' }}
                    </button>
                    <button
                      @click="deleteScore(s)"
                      class="text-sm px-3 py-1 bg-red-100 text-red-600 rounded hover:bg-red-200 transition"
                    >
                      删除
                    </button>
                  </div>
                </div>
                <p class="text-gray-700">{{ s.comment || '（无评论）' }}</p>
              </div>
            </div>
          </div>

          <!-- 我的作品 -->
          <div v-else-if="activeTab === 'items'">
            <div class="flex justify-between items-center mb-4">
              <span class="text-gray-600">共 {{ items.length }} 个作品</span>
              <button
                @click="router.push('/items/add')"
                class="px-4 py-2 bg-blue-500 text-white rounded-lg hover:bg-blue-600 transition"
              >
                + 新增作品
              </button>
            </div>
            <div v-if="items.length === 0" class="text-center py-8 text-gray-500">
              还没有创建作品
            </div>
            <div v-else class="grid grid-cols-1 md:grid-cols-2 gap-4">
              <div v-for="it in items" :key="it.id" class="border rounded-lg overflow-hidden hover:shadow-md transition">
                <div v-if="it.cover" class="h-40 bg-gray-200 overflow-hidden">
                  <img :src="it.cover" :alt="it.title" class="w-full h-full object-cover" />
                </div>
                <div v-else class="h-40 bg-gray-100 flex items-center justify-center text-gray-400">
                  无封面
                </div>
                <div class="p-4">
                  <h3 class="font-semibold mb-1">{{ it.title }}</h3>
                  <div class="flex items-center justify-between mb-2">
                    <span class="text-xs bg-blue-100 text-blue-700 px-2 py-0.5 rounded">{{ it.category }}</span>
                    <span class="text-yellow-500 text-sm">★ {{ it.rating.toFixed(1) }} ({{ it.rating_count }})</span>
                  </div>
                  <div class="flex space-x-2">
                    <button
                      @click="goToItem(it.id)"
                      class="flex-1 px-3 py-1 bg-gray-100 text-gray-700 rounded hover:bg-gray-200 transition text-sm"
                    >
                      查看
                    </button>
                    <button
                      @click="deleteItem(it)"
                      class="flex-1 px-3 py-1 bg-red-100 text-red-600 rounded hover:bg-red-200 transition text-sm"
                    >
                      删除
                    </button>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
