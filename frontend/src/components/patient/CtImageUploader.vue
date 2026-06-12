<template>
  <fieldset class="fieldset">
    <legend>CT分析图片上传</legend>
    <div class="ct-upload-grid">
      <div v-for="(item, index) in 3" :key="index" class="ct-upload-item">
        <input
          type="file"
          :id="'ct-upload-' + (index + 1)"
          class="ct-upload-input"
          accept="application/dicom,.dcm,.png,.jpg,.jpeg"
          @change="handleImageUpload($event, index)"
        />
        <div class="ct-upload-preview" :id="`ct-preview-${index + 1}`">
          <template v-if="ctImages[index]">
            <img
              :src="getPreviewUrl(index)"
              alt="CT预览"
              class="ct-preview-image"
            />
            <span class="delete-icon" @click="removeImage(index)">❌</span>
          </template>
          <template v-else>
            <label :for="'ct-upload-' + (index + 1)" class="ct-upload-label">
              <i class="fas fa-cloud-upload-alt"></i>
              <p>点击上传CT图片{{ index + 1 }}</p>
            </label>
          </template>
        </div>
      </div>
    </div>
    <div class="btn-row">
      <button type="button" class="submit-btn" @click="handleCTUpload">上传CT图片</button>
    </div>
  </fieldset>
</template>

<script setup>
import { defineProps, defineEmits, ref } from 'vue'
import request from '@/utils/request'
import { ElMessage } from 'element-plus'
const props = defineProps({
  patientId: {
    type: [String, Number],
    required: true
  }
})

const emit = defineEmits(['upload', 'submit'])
const ctImages = ref([])

function handleImageUpload(event, index) {
  const file = event.target.files[0]
  const allowedExtensions = ['.dcm', '.png', '.jpg', '.jpeg']

  if (!file) return

  const fileName = file.name.toLowerCase()

  if (!allowedExtensions.some(ext => fileName.endsWith(ext))) {
    ElMessage.warning('请选择 .dcm、.png、.jpg 或 .jpeg 格式的文件')
    return
  }

  ctImages.value[index] = file

  emit('upload', { index, file })
}

function getPreviewUrl(index) {
  const file = ctImages.value[index]
  return file ? URL.createObjectURL(file) : null
}

function removeImage(index) {
  ctImages.value[index] = undefined
}

async function handleCTUpload() {
  const files = ctImages.value.filter(f => f)
  if (files.length === 0) {
    // 原 alert 替换为 ElMessage
    ElMessage.warning('请至少选择一个 DICOM/PNG/JPG 文件')
    return
  }

  try {
    // 上传所有图片文件
    const uploadPromises = files.map(file => {
      const formData = new FormData()
      formData.append('file', file)
      return request.post('/do/upload', formData, {
        headers: {
          'Content-Type': 'multipart/form-data'
        },
        timeout: 60000
      })
    })

    const responses = await Promise.all(uploadPromises)
    const urls = responses.map(res => res.data.image_url)

    // 原 alert 替换为 ElMessage
    ElMessage.success('上传成功')

    emit('submit', urls)

    // 把患者ID和图片URL列表提交给后台，保存关联记录
    const recordResponse = await request.post('/do/insert-ct-image-record', {
      patient_id: props.patientId,
      image_urls: urls
    })

    if (recordResponse.data && recordResponse.data.count > 0) {
      // 原 alert 替换为 ElMessage
      ElMessage.success('CT图像记录插入成功')
    } else {
      // 原 alert 替换为 ElMessage
      ElMessage.error('CT图像记录插入失败')
    }
  } catch (error) {
    console.error('上传失败:', error)
    // 原 alert 替换为 ElMessage
    ElMessage.error('上传失败，请查看控制台日志')
  }
}
</script>


<style scoped>
/* 样式保持不变，省略以节省篇幅 */
.ct-upload-grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 1.5rem;
  margin-top: 1rem;
}
.ct-upload-item {
  border: 2px dashed #d1d5db;
  border-radius: 0.5rem;
  overflow: hidden;
  width: 100%;
  height: 200px;
  position: relative; /* 添加：用于定位删除按钮 */
}
.ct-upload-input {
  display: none;
}
.ct-upload-preview {
  width: 100%;
  height: 100%;
  background: #f9fafb;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  position: relative;
}
.ct-upload-label {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  color: #6b7280;
}
.ct-upload-label i {
  font-size: 2rem;
  margin-bottom: 0.5rem;
}
.ct-upload-label p {
  font-size: 0.875rem;
  margin: 0;
}
.ct-preview-image {
  width: 100%;
  height: 100%;
  object-fit: cover;
  border-radius: 0.5rem;
}
.btn-row {
  display: flex;
  justify-content: flex-end;
  gap: 1.5rem;
  margin-top: 1rem;
}
.submit-btn {
  background: #2563eb;
  color: #fff;
  border: none;
  border-radius: 0.5rem;
  padding: 0.7rem 2rem;
  font-size: 1rem;
  font-weight: 500;
  cursor: pointer;
  transition: background 0.2s;
}
.submit-btn:hover {
  background: #1d4ed8;
}

/* ✅ 新增：删除按钮样式 */
.delete-icon {
  position: absolute;
  top: 6px;
  right: 6px;
  background-color: rgba(255, 255, 255, 0.9);
  border-radius: 50%;
  padding: 2px 6px;
  font-size: 14px;
  color: red;
  font-weight: bold;
  cursor: pointer;
  z-index: 2;
  box-shadow: 0 0 2px rgba(0, 0, 0, 0.3);
}
</style>
