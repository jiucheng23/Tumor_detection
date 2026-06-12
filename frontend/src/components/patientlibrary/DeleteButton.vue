<template>
  <button class="delete-btn" @click="handleClick">
    删除
  </button>
</template>

<script setup>
import { defineProps, defineEmits } from 'vue'
import request from '@/utils/request'
import { ElMessage } from 'element-plus'

const props = defineProps({
  patient: {
    type: Object,
    required: true
  }
})

const emit = defineEmits(['delete'])

async function handleClick() {
  // 检查 props.patient 和 props.patient.id 是否存在
  if (!props.patient || !props.patient.id) {
    ElMessage.error('患者 ID 未定义，请检查数据。');
    return;
  }
  try {
    // 准备请求参数
    const requestData = { 
      id: props.patient.id 
    };
    // 打印请求参数
    console.log('即将发送的删除请求参数:', requestData);

    // 发起删除请求
    const res = await request.delete('/do/DeletePatientWith', { 
      data: requestData 
    });

    if (res.data.code === 200) {
      ElMessage.success('删除成功');
      emit('delete');
      // 刷新页面
      window.location.reload();
    } else {
      ElMessage.error('删除失败: ' + (res.data.message || '未知错误'));
    }
  } catch (error) {
    console.error('请求失败:', error);
    ElMessage.error('网络错误，请检查控制台');
  }
}
</script>

<style scoped>
.delete-btn {
  color: #dc2626;
  background: none;
  border: none;
  font-size: 1rem;
  cursor: pointer;
  transition: color 0.2s;
}

.delete-btn:hover {
  color: #991b1b;
}
</style>