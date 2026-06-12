#file: src/components/patientlibrary/GenderFilter.vue
<template>
  <select v-model="selectedGender" class="filter-select" @change="fetchPatientsByGender">
    <option value="">全部性别</option>
    <option value="男">男</option>
    <option value="女">女</option>
  </select>
</template>

<script setup>
import { defineModel } from 'vue'
import request from '@/utils/request'
import { ElMessage } from 'element-plus'
const model = defineModel()
const selectedGender = model
const emit = defineEmits(['gender-results'])

function fetchPatientsByGender() {
  const gender = selectedGender.value

  // 发起请求
  request.get('/do/GetPatientsByGender', {
    params: {
      gender: gender
    }
  }).then(res => {
    if (res.data.code === 200) {
      emit('gender-results', res.data.data)
    } else {
      // 替换 alert 为 ElMessage
      ElMessage.error(res.data.message || '获取数据失败')
    }
  }).catch(error => {
    console.error('请求失败:', error)
    // 替换 alert 为 ElMessage
    ElMessage.error('网络错误，请检查控制台')
  })
}
</script>

<style scoped>
.filter-select {
  padding: 0.6rem 1rem;
  border: 1px solid #d1d5db;
  border-radius: 0.5rem;
  font-size: 1rem;
}
</style>