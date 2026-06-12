<template>
  <div v-if="visible" class="modal-mask">
    <div class="modal-wrapper">
      <div class="modal-container">
        <h3 class="modal-title">分析记录</h3>
        <div class="record-list">
          <div v-for="(record, idx) in localRecords" :key="idx" class="record-card">
            <div class="record-header">
              <span class="record-index">记录 #{{ idx + 1 }}</span>
              <span class="record-analysis_time">{{ record.analysis_time }}</span>
            </div>
            <div class="record-content">
              <div class="record-section">
                <div class="record-label">影像分析</div>
                <div class="record-text">{{ record.findings }}</div>
              </div>
              <div class="record-section">
                <div class="record-label">诊断意见</div>
                <div class="record-text">{{ record.diagnosis }}</div>
              </div>
              <div class="record-section">
                <div class="record-label">治疗建议</div>
                <div class="record-text">{{ record.treatment_suggestions }}</div>
              </div>
              <div class="record-section">
                <div class="record-label">分析图片</div>
                <div class="record-images">
                  <img
                    v-for="(img, i) in record.images"
                    :key="i"
                    :src="img"
                    class="record-img"
                    @click="openPreview(img)"
                  />
                </div>
              </div>
            </div>
          </div>
        </div>
        <button class="close-btn" @click="$emit('close')">关闭</button>
      </div>
    </div>
  </div>

  <!-- 图片预览遮罩层 -->
  <div v-if="showPreview" class="preview-mask" @click="closePreview">
    <img :src="previewImageUrl" class="preview-img" @click.stop />
    <button class="preview-close" @click="closePreview">×</button>
  </div>
</template>

<script setup>
import { defineProps, onMounted, watch, ref } from 'vue'
import request from '@/utils/request'

const props = defineProps({
  visible: Boolean,
  records: {
    type: Array,
    default: () => []
  },
  patientId: {
    type: [String, Number],
    default: null
  }
})

const localRecords = ref([])
const previewImageUrl = ref('')
const showPreview = ref(false)

function openPreview(url) {
  previewImageUrl.value = url
  showPreview.value = true
}

function closePreview() {
  showPreview.value = false
  previewImageUrl.value = ''
}

async function fetchPatientAnalysis() {
  const patientId = props.patientId

  if (!patientId) {
    console.warn('未提供患者ID')
    return
  }

  try {
    const response = await request.post('/do/GetAnalysisWith', {
      patient_id: patientId  // POST 请求体
    })

    if (response.data.code === 200 && Array.isArray(response.data.data)) {
      const formattedRecords = response.data.data.map(item => ({
        analysis_time: item.analysis_time,
        findings: item.findings,
        diagnosis: item.diagnosis,
        treatment_suggestions: item.treatment_suggestions,
        images: item.images.map(img => img.processed_image)
      }))
      localRecords.value = formattedRecords
    } else {
      console.error('获取分析记录失败:', response.data.message)
      localRecords.value = []
    }
  } catch (error) {
    console.error('请求失败:', error)
    localRecords.value = []
  }
}

onMounted(() => {
  if (props.visible) {
    fetchPatientAnalysis()
  }
})

watch(
  () => props.visible,
  (newVal) => {
    if (newVal && !localRecords.value.length) {
      fetchPatientAnalysis()
    }
  }
)
</script>

<style scoped>
.modal-mask {
  position: fixed;
  z-index: 1000;
  inset: 0;
  background: rgba(107, 114, 128, 0.5);
  display: flex;
  align-items: center;
  justify-content: center;
}
.modal-wrapper {
  width: 100vw;
  height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
}
.modal-container {
  background: #fff;
  border-radius: 1rem;
  box-shadow: 0 6px 16px 0 rgba(0, 0, 0, 0.08), 0 3px 6px -4px rgba(0, 0, 0, 0.12), 0 9px 28px 8px rgba(0, 0, 0, 0.05);
  padding: 2rem;
  min-width: 700px;
  max-width: 900px;
  max-height: 90vh;
  overflow-y: auto;
}
.modal-title {
  font-size: 2rem;
  font-weight: bold;
  margin-bottom: 1.5rem;
  text-align: center;
}
.record-list {
  display: flex;
  flex-direction: column;
  gap: 2rem;
}
.record-card {
  border: 1px solid #e5e7eb;
  border-radius: 0.75rem;
  padding: 1.5rem 1rem 1rem 1rem;
  background: #f9fafb;
}
.record-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 1rem;
}
.record-index {
  font-size: 1.1rem;
  font-weight: 600;
  color: #2563eb;
}
.record-analysis_time {
  color: #6b7280;
  font-size: 1rem;
}
.record-content {
  display: flex;
  flex-wrap: wrap;
  gap: 1.5rem;
}
.record-section {
  flex: 1 1 200px;
  min-width: 200px;
  margin-bottom: 1rem;
}
.record-label {
  font-size: 1rem;
  font-weight: 600;
  color: #374151;
  margin-bottom: 0.5rem;
}
.record-text {
  color: #374151;
  font-size: 1rem;
}
.record-images {
  display: flex;
  gap: 0.5rem;
  flex-wrap: wrap;
}
.record-img {
  width: 100px;
  height: 80px;
  object-fit: contain;
  border-radius: 0.5rem;
  background: #fff;
  border: 1px solid #e5e7eb;
  cursor: pointer;
  transition: transform 0.2s;
}
.record-img:hover {
  transform: scale(1.05);
}
.close-btn {
  margin-top: 1.5rem;
  width: 100%;
  background: #2563eb;
  color: #fff;
  border: none;
  border-radius: 0.5rem;
  padding: 0.8rem 0;
  font-size: 1.1rem;
  font-weight: 500;
  cursor: pointer;
  transition: background 0.2s;
}
.close-btn:hover {
  background: #1d4ed8;
}

/* 图片预览样式 */
.preview-mask {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.7);
  z-index: 2000;
  display: flex;
  align-items: center;
  justify-content: center;
}
.preview-img {
  max-width: 90vw;
  max-height: 90vh;
  border-radius: 0.5rem;
  box-shadow: 0 0 20px rgba(0, 0, 0, 0.3);
}
.preview-close {
  position: fixed;
  top: 2rem;
  right: 2rem;
  font-size: 2rem;
  color: white;
  background: none;
  border: none;
  cursor: pointer;
  z-index: 2001;
}
</style>
