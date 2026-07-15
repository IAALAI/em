<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { itemApi } from '../api'
import NavBar from '../components/NavBar.vue'

const router = useRouter()
const form = ref({
  title: '',
  description: '',
  category: '',
  cover: '',
  media: '',
})

const handleSubmit = async () => {
  if (!form.value.title || !form.value.category) {
    alert('请填写标题和分类')
    return
  }
  try {
    await itemApi.create({
      title: form.value.title,
      description: form.value.description,
      category: form.value.category,
      cover: form.value.cover,
      media: form.value.media,
    })
    alert('创建成功')
    router.push('/items')
  } catch (err: any) {
    alert(err.response?.data?.error || '创建失败')
  }
}
</script>

<template>
  <div class="min-h-screen bg-gray-100">
    <NavBar />

    <div class="container mx-auto px-4 py-8 max-w-2xl">
      <div class="bg-white rounded-lg shadow-md p-6">
        <h2 class="text-xl font-semibold mb-6">添加新作品</h2>

        <div class="space-y-4">
          <div>
            <label class="block text-gray-700 mb-1">标题 *</label>
            <input
              v-model="form.title"
              type="text"
              class="w-full px-4 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
              placeholder="请输入标题"
            />
          </div>

          <div>
            <label class="block text-gray-700 mb-1">分类 *</label>
            <input
              v-model="form.category"
              type="text"
              class="w-full px-4 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
              placeholder="例如：电影、游戏、音乐"
            />
          </div>

          <div>
            <label class="block text-gray-700 mb-1">描述</label>
            <textarea
              v-model="form.description"
              class="w-full px-4 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
              rows="3"
              placeholder="请输入描述"
            />
          </div>

          <div>
            <label class="block text-gray-700 mb-1">封面 URL</label>
            <input
              v-model="form.cover"
              type="text"
              class="w-full px-4 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
              placeholder="https://example.com/cover.jpg"
            />
            <p class="text-sm text-gray-400 mt-1">用于列表页展示</p>
          </div>

          <div>
            <label class="block text-gray-700 mb-1">媒体 URL</label>
            <textarea
              v-model="form.media"
              class="w-full px-4 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
              rows="3"
              placeholder="多个 URL 用分号 ; 分隔，支持图片和视频"
            />
            <p class="text-sm text-gray-400 mt-1">多个 URL 用 ; 分隔，例如 https://a.jpg;https://b.mp4</p>
          </div>

          <div class="flex space-x-4 pt-4">
            <button
              @click="router.push('/items')"
              class="flex-1 px-6 py-2 bg-gray-200 text-gray-700 rounded-lg hover:bg-gray-300 transition"
            >
              取消
            </button>
            <button
              @click="handleSubmit"
              class="flex-1 px-6 py-2 bg-blue-500 text-white rounded-lg hover:bg-blue-600 transition"
            >
              创建
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
