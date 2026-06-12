<template>
  <div class="home-bg">
    <div class="home-container">
      <h3 class="home-title">系统概览</h3>

      <!-- 医生信息 -->
      <div class="doctor-info">
        <p><strong>医生姓名：</strong>{{ doctor.name }}</p>
        <p><strong>账号：</strong>{{ doctor.username }}</p>
        <p><strong>邮箱：</strong>{{ doctor.email }}</p>
        <p><strong>电话：</strong>{{ doctor.phone }}</p>
      </div>

      <!-- 概览卡片 -->
      <div class="card-row">
        <div class="card card-blue">
          <div>
            <div class="card-label">当前系统患者数量</div>
            <div class="card-value">{{ patientCount }} <span class="card-unit">人</span></div>
          </div>
        </div>
        <div class="card card-green">
          <div>
            <div class="card-label">已分析患者</div>
            <div class="card-value">{{ analyzedCount }} <span class="card-unit">人</span></div>
          </div>
        </div>
        <div class="card card-yellow">
          <div>
            <div class="card-label">待分析患者</div>
            <div class="card-value">{{ pendingCount }} <span class="card-unit">人</span></div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import request from '@/utils/request'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'

const router = useRouter()

// 医生信息和统计数据
const doctor = ref({})
const patientCount = ref(0)
const analyzedCount = ref(0)
const pendingCount = ref(0)

async function fetchDoctorInfo() {
  try {
    const response = await request.get('/do/GetDoctorInfo')
    const data = response.data

    // ✅ 打印完整响应数据
    console.log('响应数据:', data)

    if (data.code === 200) {
      doctor.value = data.doctor_info
      analyzedCount.value = data.analyzed_count
      pendingCount.value = data.unanalyzed_count
      patientCount.value = data.patient_count
    } else {
      ElMessage.error(`获取数据失败: ${data.message}`)
    }
  } catch (error) {
    console.error('请求失败:', error)

    if (error.response?.status === 401) {
      ElMessage.warning('登录已过期，请重新登录')
      router.push('/login')
    } else {
      ElMessage.error('无法连接服务器，请检查网络')
    }
  }
}

// 在组件挂载时请求数据
onMounted(() => {
  fetchDoctorInfo()
})
</script>

<style scoped>
/* 样式保持不变 */
.home-bg {
  position: fixed;
  top: 64px;
  left: 0;
  right: 0;
  bottom: 0;
  background: #f9fafb;
  /* background-image: url('../assets/background/2.jpg');
  background-size: cover;
  background-position: center;
  background-repeat: no-repeat; */
  font-family: 'PingFang SC', 'Microsoft YaHei', sans-serif;
  padding: 2rem;
  box-sizing: border-box;
  display: flex;
  flex-direction: column;
  overflow-y: auto;
}
.home-container {
  max-width: 1200px;
  width: 100%;
  margin: 0 auto;
  display: flex;
  flex-direction: column;
}
.home-title {
  font-size: 1.5rem;
  font-weight: 700;
  color: #1f2937;
  margin-bottom: 2rem;
  margin-top: 5rem;
}
.doctor-info {
  margin-bottom: 2rem;
  padding: 1rem;
  background: #ffffff;
  border-radius: 0.75rem;
  box-shadow: 0px 0px 8px rgba(0, 0, 0, 0.05);
}
.doctor-info p {
  margin: 0.5rem 0;
  color: #4b5563;
}
.card-row {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 1.5rem;
}
.card {
  background: #fff;
  border-radius: 1rem;
  box-shadow: 0px 0px 10px 0px #e1e7f3;
  display: flex;
  align-items: center;
  padding: 1.5rem;
  transition: transform 0.2s, box-shadow 0.2s;
}
.card:hover {
  transform: translateY(-2px);
  box-shadow: 0 6px 16px 0 rgba(0, 0, 0, 0.08), 0 3px 6px -4px rgba(0, 0, 0, 0.12), 0 9px 28px 8px rgba(0, 0, 0, 0.05);
}
.card-blue {
  background: #eff6ff;
}
.card-green {
  background: #ecfdf5;
}
.card-yellow {
  background: #fefce8;
}
.card-label {
  color: #6b7280;
  font-size: 0.95rem;
  margin-bottom: 0.5rem;
  font-weight: 500;
}
.card-value {
  font-size: 1.75rem;
  font-weight: 700;
  color: #1f2937;
  line-height: 1.2;
}
.card-unit {
  font-size: 0.95rem;
  color: #6b7280;
  margin-left: 0.25rem;
  font-weight: 500;
}
</style>