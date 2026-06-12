<template>
  <div class="modal-search">
    <input
      v-model="searchText"
      class="modal-search-input"
      placeholder="输入患者ID或姓名搜索"
      @keyup.enter="handleKeyup"
    />
    <button class="modal-search-btn" @click="handleSearch">
      搜索
    </button>
  </div>
</template>

<script setup>
import { ref } from 'vue'

const searchText = ref('')
const emit = defineEmits(['search'])

// 搜索按钮点击处理
function handleSearch() {
  emit('search', searchText.value)
}

// 回车键处理
function handleKeyup(event) {
  if (event.key === 'Enter') {
    emit('search', searchText.value)
  }
}
</script>

<style scoped>
.modal-search {
  display: flex;
  gap: 1rem;
  margin-bottom: 1.5rem;
  padding: 0 1rem;
}

.modal-search-input {
  flex: 1;
  padding: 0.5rem 0.8rem;
  border: 1px solid #d1d5db;
  border-radius: 0.4rem;
  font-size: 0.95rem;
  height: 36px;
}

.modal-search-btn {
  padding: 0.5rem 1.5rem;
  background: #2563eb;
  color: #fff;
  border: none;
  border-radius: 0.4rem;
  font-size: 0.95rem;
  font-weight: 500;
  cursor: pointer;
  transition: background 0.2s;
  height: 36px;
}

.modal-search-btn:hover {
  background: #1d4ed8;
}
</style>