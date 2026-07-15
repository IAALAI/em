<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { itemApi, type Item } from '../api'
import NavBar from '../components/NavBar.vue'

const router = useRouter()
const items = ref<Item[]>([])

onMounted(async () => {
  try {
    const response = await itemApi.getAll()
    items.value = response.data
      .sort((a, b) => b.rating - a.rating)
      .slice(0, 5)
  } catch (err) {
    console.error('获取热门项目失败', err)
  }
})
</script>

<template>
  <div class="min-h-screen bg-gradient-to-br from-blue-500 to-purple-600">
    <NavBar />

    <div class="container mx-auto px-8 py-12">
      <h2 class="text-3xl font-bold text-white mb-8 text-center">热门项目</h2>
      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
        <div
          v-for="item in items"
          :key="item.id"
          class="bg-white rounded-lg shadow-xl p-6 cursor-pointer hover:scale-105 transition"
          @click="router.push('/items')"
        >
          <h3 class="text-lg font-semibold mb-2 text-gray-800">{{ item.title }}</h3>
          <p class="text-gray-600 mb-2">{{ item.description }}</p>
          <span class="inline-block px-3 py-1 bg-gray-200 text-gray-700 rounded-full text-sm">
            {{ item.category }}
          </span>
          <div class="mt-4 flex items-center">
            <span class="text-2xl font-bold text-yellow-500">{{ item.rating.toFixed(1) }}</span>
            <span class="text-gray-500 text-sm ml-2">({{ item.rating_count }} 评价)</span>
          </div>
        </div>
      </div>
      <div class="text-center mt-8">
        <button
          @click="router.push('/items')"
          class="px-6 py-3 bg-green-500 text-white rounded-lg font-semibold hover:bg-green-600 transition"
        >
          浏览全部项目
        </button>
      </div>
    </div>
  </div>
</template>
