<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { itemApi, type Item } from '../api'
import NavBar from '../components/NavBar.vue'

const router = useRouter()
const items = ref<Item[]>([])

onMounted(async () => {
  await fetchItems()
})

const fetchItems = async () => {
  try {
    const response = await itemApi.getAll()
    items.value = response.data
  } catch (err) {
    console.error('获取项目失败', err)
  }
}

const goToDetail = (id: number) => {
  router.push(`/items/${id}`)
}
</script>

<template>
  <div class="min-h-screen bg-gray-100">
    <NavBar />

    <div class="container mx-auto px-4 py-8">
      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
        <div
          v-for="item in items"
          :key="item.id"
          class="bg-white rounded-lg shadow-md overflow-hidden cursor-pointer hover:shadow-lg transition"
          @click="goToDetail(item.id)"
        >
          <div v-if="item.cover" class="h-48 bg-gray-200 overflow-hidden">
            <img :src="item.cover" :alt="item.title" class="w-full h-full object-cover" />
          </div>
          <div v-else class="h-48 bg-gradient-to-br from-blue-400 to-purple-500 flex items-center justify-center">
            <span class="text-white text-lg font-semibold">{{ item.title }}</span>
          </div>
          <div class="p-4">
            <h3 class="text-lg font-semibold mb-2">{{ item.title }}</h3>
            <p class="text-gray-600 mb-2 line-clamp-2">{{ item.description }}</p>
            <span class="inline-block px-3 py-1 bg-gray-200 text-gray-700 rounded-full text-sm">
              {{ item.category }}
            </span>
            <div class="mt-3 flex items-center justify-between">
              <div class="flex items-center">
                <span class="text-xl font-bold text-yellow-500">★ {{ item.rating.toFixed(1) }}</span>
                <span class="text-gray-500 text-sm ml-2">({{ item.rating_count }})</span>
              </div>
              <span class="text-blue-500 text-sm">查看详情 →</span>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
