#file: src/components/patientlibrary/SearchInput.vue
<template>
  <div class="search-wrapper">
    <input
      v-model="inputValue"
      class="search-input"
      placeholder="查询患者ID/姓名"
      @input="onInput"
    />
    <button class="search-btn" @click="performSearch">搜索</button>
  </div>
</template>


<script setup>
import { defineModel, ref, defineEmits } from 'vue'
import request from '@/utils/request'
import { ElMessage } from 'element-plus'
const model = defineModel()
const inputValue = model
const searchResults = ref([])

// 定义 emit
const emit = defineEmits(['search-results'])

function onInput(event) {
  const value = event.target.value
  model.value = value
}

async function performSearch() {
  if (!inputValue.value.trim()) {
    ElMessage.warning('请输入搜索内容')
    return
  }

  try {
    const res = await request.get('/do/SearchPatients', {
      params: {
        query: inputValue.value
      },
      timeout: 10000
    })

    if (res.data.code === 200) {
      // 模拟前端过滤
      const keyword = inputValue.value.toLowerCase()
      const filtered = res.data.data.filter(item =>
        item.name.toLowerCase().includes(keyword) ||
        item.sufferer_id.toLowerCase().includes(keyword)
      )
console.log(filtered)
      searchResults.value = filtered
      emit('search-results', searchResults.value)
    } else {
      ElMessage.error(res.data.message || '搜索失败')
    }
  } catch (error) {
    console.error('请求失败:', error)
    ElMessage.error('网络错误，请检查控制台')
  }
}
</script>

<style scoped>
.search-wrapper {
  display: flex;
  gap: 0.5rem;
  align-items: center;
}

.search-input {
  padding: 0.6rem 1rem;
  border: 1px solid #d1d5db;
  border-radius: 0.5rem;
  font-size: 1rem;
  flex-grow: 1;
}

.search-btn {
  background-color: #2563eb;
  color: white;
  border: none;
  border-radius: 0.5rem;
  padding: 0.6rem 1rem;
  cursor: pointer;
  transition: background-color 0.2s ease-in-out;
}

.search-btn:hover {
  background-color: #1d4ed8;
}
</style>