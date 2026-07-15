<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { itemApi, scoreApi, tokenStorage, type Item, type Score } from '../api'
import NavBar from '../components/NavBar.vue'

const route = useRoute()
const router = useRouter()
const itemId = Number(route.params.id)

const item = ref<Item | null>(null)
const scores = ref<Score[]>([])
const loading = ref(true)
const error = ref('')

// 当前用户对这个 item 的评分
const myScore = computed(() => {
  return scores.value.find((s) => s.user_id === currentUserId.value)
})

// 编辑模式表单
const editScoreValue = ref(0)
const editComment = ref('')
const editIsPublic = ref(false)

const currentUserId = ref(0)
const canPublishComment = ref(false)
const isAdmin = ref(false)

const canEditItem = computed(() => {
  if (!item.value) return false
  return item.value.user_id === currentUserId.value || isAdmin.value
})

const showEditModal = ref(false)
const editForm = ref({
  title: '',
  description: '',
  category: '',
  cover: '',
  media: '',
})

const mediaUrls = computed(() => {
  if (!item.value?.media) return []
  return item.value.media.split(';').filter((u) => u.trim())
})

const isLoggedIn = computed(() => !!tokenStorage.getAccessToken())

const sortedScores = computed(() => {
  return [...scores.value].sort((a, b) => {
    const isOwnA = a.user_id === currentUserId.value
    const isOwnB = b.user_id === currentUserId.value
    if (isOwnA && !isOwnB) return -1
    if (!isOwnA && isOwnB) return 1
    return new Date(b.created_at).getTime() - new Date(a.created_at).getTime()
  })
})

onMounted(async () => {
  const user = JSON.parse(localStorage.getItem('user') || '{}')
  currentUserId.value = user.id || 0
  canPublishComment.value = user.role_name === 'advanced' || user.role_name === 'admin'
  isAdmin.value = user.role_name === 'admin'
  editIsPublic.value = canPublishComment.value
  await fetchItem()
  await fetchScores()
  loading.value = false
})

const fetchItem = async () => {
  try {
    const res = await itemApi.getById(itemId)
    item.value = res.data
  } catch (err: any) {
    error.value = err.response?.data?.error || '加载失败'
  }
}

const fetchScores = async () => {
  try {
    const res = await itemApi.getScores(itemId)
    scores.value = res.data
    // 如果有自己的评分，填充编辑表单
    if (myScore.value) {
      editScoreValue.value = myScore.value.score
      editComment.value = myScore.value.comment
      editIsPublic.value = myScore.value.is_public
    }
  } catch (err) {
    console.error('获取评论失败', err)
  }
}

const handleSubmitScore = async () => {
  if (editScoreValue.value === 0) {
    alert('请选择评分')
    return
  }
  try {
    if (myScore.value) {
      await scoreApi.update(myScore.value.id, {
        score: editScoreValue.value,
        comment: editComment.value,
        is_public: editIsPublic.value,
      })
    } else {
      await itemApi.createScore(itemId, {
        score: editScoreValue.value,
        comment: editComment.value,
        is_public: editIsPublic.value,
      })
    }
    editScoreValue.value = 0
    editComment.value = ''
    await fetchItem()
    await fetchScores()
  } catch (err: any) {
    alert(err.response?.data?.error || '操作失败')
  }
}

const stars = (n: number) => '★'.repeat(Math.round(n))

const openEditModal = () => {
  if (!item.value) return
  editForm.value = {
    title: item.value.title,
    description: item.value.description,
    category: item.value.category,
    cover: item.value.cover,
    media: item.value.media,
  }
  showEditModal.value = true
}

const closeEditModal = () => {
  showEditModal.value = false
}

const handleUpdateItem = async () => {
  if (!editForm.value.title || !editForm.value.category) {
    alert('请填写标题和分类')
    return
  }
  try {
    await itemApi.update(itemId, {
      title: editForm.value.title,
      description: editForm.value.description,
      category: editForm.value.category,
      cover: editForm.value.cover,
      media: editForm.value.media,
    })
    await fetchItem()
    closeEditModal()
    alert('修改成功')
  } catch (err: any) {
    alert(err.response?.data?.error || '修改失败')
  }
}

const handleDeleteItem = async () => {
  if (!confirm('确定删除这个作品吗？相关评分也会被删除。')) return
  try {
    await itemApi.delete(itemId)
    router.push('/items')
  } catch (err: any) {
    alert(err.response?.data?.error || '删除失败')
  }
}
</script>

<template>
  <div class="min-h-screen bg-gray-100">
    <NavBar />

    <div class="container mx-auto px-4 py-8">
      <div v-if="loading" class="text-center py-16 text-gray-500">加载中...</div>
      <div v-else-if="error" class="text-center py-16 text-red-500">{{ error }}</div>
      <div v-else-if="item" class="max-w-5xl mx-auto">
        <!-- 封面和标题 -->
        <div class="bg-white rounded-lg shadow-md overflow-hidden mb-8">
          <div v-if="item.cover" class="w-full h-64 bg-gray-200 overflow-hidden">
            <img :src="item.cover" :alt="item.title" class="w-full h-full object-cover" />
          </div>
          <div class="p-6">
            <div class="flex items-start justify-between">
              <div>
                <h1 class="text-3xl font-bold mb-2">{{ item.title }}</h1>
                <span class="inline-block px-3 py-1 bg-blue-100 text-blue-700 rounded-full text-sm mb-4">
                  {{ item.category }}
                </span>
                <p class="text-gray-600 mb-4">{{ item.description }}</p>
              </div>
              <div class="text-right">
                <div class="text-4xl font-bold text-yellow-500">{{ item.rating.toFixed(1) }}</div>
                <div class="text-gray-500 text-sm">{{ item.rating_count }} 评价</div>
                <div v-if="canEditItem" class="flex space-x-2 mt-4">
                  <button
                    @click="openEditModal"
                    class="px-4 py-2 bg-blue-500 text-white rounded-lg hover:bg-blue-600 transition text-sm"
                  >
                    编辑
                  </button>
                  <button
                    @click="handleDeleteItem"
                    class="px-4 py-2 bg-red-500 text-white rounded-lg hover:bg-red-600 transition text-sm"
                  >
                    删除
                  </button>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- 媒体展示 -->
        <div v-if="mediaUrls.length > 0" class="bg-white rounded-lg shadow-md p-6 mb-8">
          <h2 class="text-xl font-semibold mb-4">媒体内容</h2>
          <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
            <div v-for="(url, idx) in mediaUrls" :key="idx" class="aspect-video bg-gray-100 rounded-lg overflow-hidden">
              <video v-if="url.match(/\.(mp4|webm|ogg)$/i)" :src="url" controls class="w-full h-full object-cover"></video>
              <img v-else :src="url" alt="media" class="w-full h-full object-cover cursor-pointer hover:opacity-90 transition" />
            </div>
          </div>
        </div>

        <!-- 评价表单（已有评分时显示编辑模式） -->
        <div v-if="isLoggedIn" class="bg-white rounded-lg shadow-md p-6 mb-8">
          <h2 class="text-xl font-semibold mb-4">{{ myScore ? '编辑你的评价' : '写下你的评价' }}</h2>
          <div class="mb-4">
            <label class="block text-gray-700 mb-2">评分</label>
            <div class="flex space-x-2">
              <button
                v-for="i in 5"
                :key="i"
                @click="editScoreValue = i"
                :class="[
                  'w-10 h-10 rounded-full text-xl',
                  editScoreValue >= i ? 'bg-yellow-400 text-white' : 'bg-gray-200 text-gray-600'
                ]"
              >
                ★
              </button>
            </div>
          </div>
          <div class="mb-4">
            <label class="block text-gray-700 mb-2">评论</label>
            <textarea
              v-model="editComment"
              class="w-full px-4 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
              rows="3"
              placeholder="分享你的看法..."
            />
          </div>
          <div class="mb-4 flex items-center justify-between">
            <div class="flex items-center space-x-2">
              <template v-if="canPublishComment">
                <button
                  @click="editIsPublic = !editIsPublic"
                  :class="[
                    'px-3 py-1 rounded-full text-sm font-medium transition',
                    editIsPublic ? 'bg-green-100 text-green-700' : 'bg-gray-100 text-gray-600'
                  ]"
                >
                  {{ editIsPublic ? '公开' : '私有' }}
                </button>
              </template>
              <template v-else>
                <span class="px-3 py-1 bg-gray-100 text-gray-500 rounded-full text-sm font-medium cursor-not-allowed">
                  私有（仅自己可见）
                </span>
              </template>
            </div>
            <button
              @click="handleSubmitScore"
              class="px-6 py-2 bg-blue-500 text-white rounded-lg hover:bg-blue-600 transition"
            >
              {{ myScore ? '保存修改' : '提交评价' }}
            </button>
          </div>
        </div>

        <!-- 评论列表 -->
        <div class="bg-white rounded-lg shadow-md p-6">
          <h2 class="text-xl font-semibold mb-4">全部评论 ({{ scores.length }})</h2>
          <div v-if="scores.length === 0" class="text-center py-8 text-gray-500">
            暂无评论，来写第一条评价吧~
          </div>
          <div v-else class="space-y-4">
            <div v-for="s in sortedScores" :key="s.id" class="border-b pb-4 last:border-b-0">
              <div class="flex items-center justify-between mb-2">
                <div class="flex items-center space-x-2">
                  <div class="w-8 h-8 bg-blue-500 text-white rounded-full flex items-center justify-center text-sm font-semibold">
                    {{ s.user_name[0]?.toUpperCase() }}
                  </div>
                  <span class="font-medium">{{ s.user_name }}</span>
                  <span v-if="s.user_id === currentUserId" class="text-xs bg-blue-100 text-blue-600 px-2 py-0.5 rounded">我</span>
                  <span class="text-yellow-500">{{ stars(s.score) }}</span>
                </div>
                <div class="text-sm text-gray-400">
                  {{ new Date(s.created_at).toLocaleString() }}
                </div>
              </div>
              <p class="text-gray-700 ml-10">{{ s.comment || '（无评论）' }}</p>
              <p v-if="!s.is_public" class="text-xs text-gray-400 ml-10 mt-1">仅自己可见</p>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- 编辑弹窗 -->
    <div v-if="showEditModal" class="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center z-50">
      <div class="bg-white rounded-lg shadow-xl p-6 w-full max-w-2xl max-h-[90vh] overflow-y-auto">
        <div class="flex items-center justify-between mb-6">
          <h2 class="text-xl font-semibold">编辑作品</h2>
          <button @click="closeEditModal" class="text-gray-400 hover:text-gray-600 text-2xl">&times;</button>
        </div>

        <div class="space-y-4">
          <div>
            <label class="block text-gray-700 mb-1">标题 *</label>
            <input
              v-model="editForm.title"
              type="text"
              class="w-full px-4 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
              placeholder="请输入标题"
            />
          </div>

          <div>
            <label class="block text-gray-700 mb-1">分类 *</label>
            <input
              v-model="editForm.category"
              type="text"
              class="w-full px-4 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
              placeholder="例如：电影、游戏、音乐"
            />
          </div>

          <div>
            <label class="block text-gray-700 mb-1">描述</label>
            <textarea
              v-model="editForm.description"
              class="w-full px-4 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
              rows="3"
              placeholder="请输入描述"
            />
          </div>

          <div>
            <label class="block text-gray-700 mb-1">封面 URL</label>
            <input
              v-model="editForm.cover"
              type="text"
              class="w-full px-4 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
              placeholder="https://example.com/cover.jpg"
            />
          </div>

          <div>
            <label class="block text-gray-700 mb-1">媒体 URL</label>
            <textarea
              v-model="editForm.media"
              class="w-full px-4 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
              rows="3"
              placeholder="多个 URL 用分号 ; 分隔"
            />
          </div>

          <div class="flex space-x-4 pt-4">
            <button
              @click="closeEditModal"
              class="flex-1 px-6 py-2 bg-gray-200 text-gray-700 rounded-lg hover:bg-gray-300 transition"
            >
              取消
            </button>
            <button
              @click="handleUpdateItem"
              class="flex-1 px-6 py-2 bg-blue-500 text-white rounded-lg hover:bg-blue-600 transition"
            >
              保存修改
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
