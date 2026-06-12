<template>
  <div class="analysis-bg">
    <div class="analysis-container">
      <div class="analysis-main">
        <!-- 左侧：影像选择与分析 -->
<!-- CT影像选择与分析 -->
<CTAnalysisSection
  v-model:ct-images="ctImages"
  :result-images="resultImages"
  :selected-patient-id="selectedPatient?.id"
  @update:ct-images="handleCTImagesUpdate"
  @analyze="onAnalyze"
/>
        <!-- 右侧：分析报告 -->
        <div class="analysis-right">
          <div class="section-title">分析报告</div>
          <div class="mb-2">
            <button class="choose-patient-btn" @click="showModal = true">
 选择分析对象
            </button>
          </div>
          <div class="report-section">
            <div class="report-label">患者信息</div>
            <div class="report-info-grid">
              <div>
                <div class="info-label">患者ID</div>
               <div class="info-value">{{ selectedPatient?.sufferer_id || '未选择' }}</div>
              </div>
              <div>
                <div class="info-label">患者姓名</div>
                <div class="info-value">{{ selectedPatient?.name || '未选择' }}</div>
              </div>
              <div>
                <div class="info-label">性别</div>
                <div class="info-value">{{ selectedPatient?.gender || '未选择' }}</div>
              </div>
              <div>
                <div class="info-label">年龄</div>
                <div class="info-value">{{ selectedPatient?.age || '未选择' }}</div>
              </div>
            </div>
          </div>
          <div class="report-section">
            <div class="report-label">影像分析结果</div>
            <textarea class="report-textarea" :value="diagnosis" readonly placeholder="等待分析结果..."></textarea>
          </div>
          <div class="report-section">
            <div class="report-label">诊断意见</div>
            <textarea class="report-textarea" :value="findings" readonly placeholder="等待诊断意见..."></textarea>
          </div>
          <div class="report-section">
            <div class="report-label">治疗建议</div>
            <textarea class="report-textarea" :value="treatment_suggestions" readonly placeholder="等待治疗建议..."></textarea>
          </div>
        </div>
      </div>
    </div>
    
    <!-- 选择患者弹窗 -->
    <SelectPatientModal
      :visible="showModal"
      :patients="patients"
      @close="showModal = false"
      @select="onSelectPatient"
    />
  </div>
</template>

<script setup>
import { ref } from 'vue'
import SelectPatientModal from './SelectPatientModal.vue'
import CTAnalysisSection from '../components/image-analysis/analysis/CTAnalysisSection.vue'
import { ElMessage } from 'element-plus'
// ✅ 添加 missing 变量
const ctImages = ref([

])

const showModal = ref(false)
const selectedPatient = ref(null)

function handleCTImagesUpdate(updatedImages) {
  ctImages.value = updatedImages
}

const resultImages = ref([null, null])
const findings = ref('')
const diagnosis = ref('')
const treatment_suggestions = ref('')

function onAnalyze(data) {
  findings.value = data.findings
  diagnosis.value = data.diagnosis
  treatment_suggestions.value = data.treatment_suggestions
  resultImages.value = [data.processed_image_url, data.processed_image_url]
}
function onSelectPatient(patient) {
  selectedPatient.value = patient
  showModal.value = false
  // 清空分析结果
  findings.value = ''
 diagnosis.value = ''
  treatment_suggestions.value = ''
  
}

function startAnalysis() {
  const selected = ctImages.value.filter(img => img.selected)
  if (selected.length === 0) {
    ElMessage.warning('请至少选择一张CT影像');
    return
  }
}
</script>

<style scoped>
.analysis-bg {
  position: fixed;
  top: 64px;
  left: 0;
  right: 0;
  bottom: 0;
  background: #f9fafb;
  /* background-image: url('../assets/background/1.jpg');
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

.analysis-container {
  max-width: 1200px;
  width: 100%;
  margin: 0 auto;
  display: flex;
  flex-direction: column;
}

.analysis-main {
  display: flex;
  gap: 2rem;
  width: 100%;
  position: relative;
  z-index: 1;
}

.analysis-left {
  flex: 1.1;
  background: #fff;
  border-radius: 1rem;
  box-shadow: 0px 0px 10px 0px #e1e7f3;
  padding: 2rem 1.5rem;
  display: flex;
  flex-direction: column;
  gap: 1.5rem;
}

.analysis-right {
  flex: 1;
  background: #fff;
  border-radius: 1rem;
  box-shadow: 0px 0px 10px 0px #e1e7f3;
  padding: 2rem 1.5rem;
  display: flex;
  flex-direction: column;
  gap: 1.5rem;
}

.section-title {
  font-size: 1.2rem;
  font-weight: 700;
  color: #2563eb;
  margin-bottom: 1rem;
}

.image-grid {
  display: flex;
  gap: 1.5rem;
  margin-bottom: 1rem;
}

.image-card {
  flex: 1;
  background: #f3f4f6;
  border-radius: 0.75rem;
  padding: 1rem;
  display: flex;
  flex-direction: column;
  align-items: center;
}

.ct-img {
  width: 100%;
  max-width: 180px;
  height: 140px;
  object-fit: contain;
  border-radius: 0.5rem;
  background: #fff;
  margin-bottom: 0.5rem;
}

.image-select {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  font-size: 1rem;
}

.analyze-btn-row {
  display: flex;
  justify-content: center;
  margin-bottom: 1rem;
}

.analyze-btn {
  background: #2563eb;
  color: #fff;
  border: none;
  border-radius: 0.5rem;
  padding: 0.8rem 2.5rem;
  font-size: 1.1rem;
  font-weight: 500;
  cursor: pointer;
  transition: background 0.2s;
  display: flex;
  align-items: center;
  gap: 0.5rem;
}

.analyze-btn:hover {
  background: #1d4ed8;
}

.result-grid {
  display: flex;
  gap: 1.5rem;
}

.result-img-card {
  flex: 1;
  background: #f3f4f6;
  border-radius: 0.75rem;
  height: 140px;
  display: flex;
  align-items: center;
  justify-content: center;
}

.result-img-placeholder {
  color: #d1d5db;
  font-size: 2.5rem;
}

.result-img {
  width: 100%;
  max-width: 180px;
  height: 140px;
  object-fit: contain;
  border-radius: 0.5rem;
  background: #fff;
}

.analysis-right .mb-2 {
  margin-bottom: 1rem;
}

.choose-patient-btn {
  background: #2563eb;
  color: #fff;
  border: none;
  border-radius: 0.5rem;
  padding: 0.6rem 1.5rem;
  font-size: 1rem;
  font-weight: 500;
  cursor: pointer;
  transition: background 0.2s;
  display: flex;
  align-items: center;
  gap: 0.5rem;
}

.choose-patient-btn:hover {
  background: #1d4ed8;
}

.report-section {
  margin-bottom: 1rem;
}

.report-label {
  font-size: 1rem;
  font-weight: 600;
  color: #374151;
  margin-bottom: 0.5rem;
}

.report-info-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 1rem 2rem;
  margin-bottom: 1rem;
}

.info-label {
  color: #6b7280;
  font-size: 0.95rem;
}

.info-value {
  color: #1f2937;
  font-size: 1rem;
  font-weight: 500;
}

.report-textarea {
  width: 100%;
  min-height: 60px;
  border: 1px solid #d1d5db;
  border-radius: 0.5rem;
  padding: 0.7rem 0.9rem;
  font-size: 1rem;
  color: #111827;
  background: #f9fafb;
  resize: none;
  margin-bottom: 0.5rem;
}

.report-textarea:focus {
  border-color: #2563eb;
  background: #fff;
}
</style>
