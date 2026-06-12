#file: src/components/patientlibrary/StatusFilter.vue
<template>
  <select v-model="selectedStatus" class="filter-select" @change="fetchPatientsByStatus">
    <option value="">全部状态</option>
    <option value="analyzed">已分析</option>
    <!-- <option value="pending">未分析</option> -->
  </select>
</template>

<script setup>
import { defineModel } from 'vue'
import request from '@/utils/request'
import { ElMessage } from 'element-plus'
const model = defineModel()
const selectedStatus = model
const emit = defineEmits(['status-results'])

function fetchPatientsByStatus() {
  const isAnalyzed = selectedStatus.value === 'analyzed' ? 'true' : selectedStatus.value === 'pending' ? 'false' : ''

  // 发起请求
  request.get('/do/GetPatientsBy', {
    params: {
      is_analyzed: isAnalyzed
    }
  }).then(res => {
    if (res.data.code === 200) {
      emit('status-results', res.data.data)
    } else {
      ElMessage.error(res.data.message || '获取数据失败')
    }
  }).catch(error => {
    console.error('请求失败:', error)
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