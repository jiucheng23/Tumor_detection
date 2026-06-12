<template>
  <div class="menu-item" @click="logout">
    <i class="fas fa-sign-out-alt"></i> 退出登录
  </div>
</template>

<script setup>
import { useRouter } from 'vue-router'
import request from '@/utils/request'
import { clearAuthData } from '@/utils/auth'
import { ElMessage } from 'element-plus'

const router = useRouter()

async function logout() {
  const token = import.meta.env.VITE_API_BASE_URL

  if (!token) {
    ElMessage.warning('未检测到登录凭证，可能已登出')
    clearAuthData()
    router.push('/login')
    return
  }

  try {
    const response = await request.post('/user/logout')

    const result = response.data

    if (result.message === '登出成功') {
      console.log('登出成功:', result.message)
      clearAuthData()
      router.push('/login')
    } else {
      ElMessage.error(`登出失败: ${result.message}`)
    }
  } catch (error) {
    if (error.response) {
      console.error('服务器响应错误:', error.response.status, error.response.data)
      ElMessage.error(`服务器错误: ${error.response.data.message || '请稍后再试'}`)
    } else if (error.request) {
      console.error('无响应:', error.request)
      ElMessage.error('无法连接到服务器，请检查网络')
    } else {
      console.error('请求错误:', error.message)
      ElMessage.error('发生未知错误，请查看控制台日志')
    }
  }
}
</script>