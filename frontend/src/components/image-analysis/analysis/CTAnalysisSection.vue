<template>
  <div class="analysis-left">
    <!-- 影像选择部分 -->
    <CTImageGrid
      :patient-id="selectedPatientId"
      v-model:ct-images="ctImagesInternal"
      @update:ct-images="handleCTImagesUpdate"
    />

<!-- 分析按钮 -->
<div class="analyze-btn-row">
  <button class="analyze-btn" @click="startAnalysis" :disabled="loading">
    <!-- 移除所有图标元素 -->
    {{ loading ? '分析中...' : '开始分析' }}
  </button>
</div>

    <!-- 分析结果部分 -->
    <div class="section-title">分析结果</div>
    <div class="result-grid">
      <div class="result-img-card">
        <div v-if="!resultImages[0]" class="result-img-placeholder">
          <i class="fas fa-image"></i>
        </div>
        <img v-else :src="resultImages[0]" class="result-img" @click="showImageModal = true; selectedImage = resultImages[0]" />
      </div>
    </div>
    <!-- 图片放大模态框 -->
    <el-dialog v-model="showImageModal" title="放大图片" :width="'90%'" :modal-height="'90vh'">
      <img :src="selectedImage" style="max-width: 100%; max-height: 100%;" />
    </el-dialog>
</div>
</template>

<script setup>
import { ref, watch } from 'vue'
import CTImageGrid from './CTImageGrid.vue'
import request from '@/utils/request'
import { ElMessage } from 'element-plus';
// 定义响应式变量
const showImageModal = ref(false)
const selectedImage = ref('')

// 接收 props
const props = defineProps({
  ctImages: {
    type: Array,
    required: true,
    default: () => []
  },
  resultImages: {
    type: Array,
    required: true,
    default: () => [null, null]
  },
  selectedPatientId: {
    type: [String, Number],
    default: null
  }
})

// 定义 emits
const emit = defineEmits(['update:ct-images', 'analyze'])

// 内部响应式副本
const ctImagesInternal = ref([...props.ctImages])
const resultImages = ref([...props.resultImages])

// 加载状态
const loading = ref(false)

// 监听外部 ctImages 变化
watch(() => props.ctImages, (newVal) => {
  ctImagesInternal.value = [...newVal]
}, { deep: true })

// 处理 CT 图像更新
function handleCTImagesUpdate(updatedImages) {
  ctImagesInternal.value = updatedImages
  emit('update:ct-images', updatedImages)
}

// 开始分析按钮点击处理
async function startAnalysis() {
  const selected = ctImagesInternal.value.filter(img => img.selected)

  if (selected.length === 0) {
    // 原代码：alert('请至少选择一张CT影像')

    ElMessage.warning('请至少选择一张CT影像');
    return
  }

  const MAX_RETRIES = 3; // 最大重试次数

  for (const img of selected) {
    const params = {
      image_url: img.url,
      patient_id: props.selectedPatientId ? Number(props.selectedPatientId) : undefined
    }

    let retries = 0;
    let success = false;

    while (retries < MAX_RETRIES && !success) {
      try {
        loading.value = true;

        const response = await request.get('/do/analyze', {
          params,
          timeout: 100000 // 增加超时时间到 100 秒
        });

        console.log('响应数据:', response.data);

        if (response.data.code === 200 || response.data.message === '分析成功') {
          const analysisData = response.data.data;

          // 👇 提取字段，包括图像 URL
          const { findings, diagnosis, treatment_suggestions, processed_image_url } = analysisData;

          // 👇 更新 resultImages
          resultImages.value[0] = processed_image_url;

          // 触发父组件更新
          emit('analyze', {
            findings,
            diagnosis,
            treatment_suggestions,
            // 👇 同样可以传递图像 URL 给父组件
            processed_image_url
          });

          success = true;
        } else {
          alert(`分析失败: ${response.data.message}`);
        }
      } catch (error) {
        console.error(`请求失败 (第 ${retries + 1} 次尝试):`, error);
        if (retries === MAX_RETRIES - 1) {
          alert('网络错误，请检查控制台');
        }
        retries++;
      } finally {
        loading.value = false;
      }
    }
  }
}



// 使用 ref 暴露给父组件
defineExpose({
  startAnalysis
})
</script>

<style scoped>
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

.section-title {
  font-size: 1.2rem;
  font-weight: 700;
  color: #2563eb;
  margin-bottom: 1rem;
}

.result-grid {
  display: flex;
  gap: 1.5rem;
}

.result-img-card {
  flex: 1;
  background: #f3f4f6;
  border-radius: 0.75rem;
  height: 340px;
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
  max-width:45vw;
  height:40vh;
  object-fit: contain;
  border-radius: 0.5rem;
  background: #fff;
}
</style>
export default {
  data() {
    return {
      showImageModal: false,
      selectedImage: '',
    };
  },
};