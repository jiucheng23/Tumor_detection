<template>
  <div class="image-grid">
    <!-- 加载状态 -->
    <div v-if="loading" class="loading">
      <i class="fas fa-spinner fa-spin"></i> 加载影像数据...
    </div>

    <!-- 图像列表 -->
    <div 
      v-for="img in ctImages" 
      :key="img.id" 
      class="image-card"
      @click="toggleSelect(img)"
    >
      <div class="image-card-content">
        <img 
          :src="img.url" 
          :alt="img.alt"
          class="ct-img"
          @click.stop
        />
        
        <div class="image-select">
          <input 
            type="checkbox" 
            :id="'select-' + img.id" 
            v-model="img.selected"
            @click.stop
          />
          <label 
            :for="'select-' + img.id"
            @click.stop
          >选择此影像</label>
        </div>
      </div>
    </div>

    <!-- 无数据提示 -->
    <div v-if="!loading && ctImages.length === 0" class="no-data">
      暂无CT影像数据
    </div>
  </div>
</template>

<script setup>
import { ref, defineProps, defineEmits, onMounted, watch } from 'vue'
import request from '@/utils/request'

// 定义 props
const props = defineProps({
  patientId: {
    type: [String, Number],
    default: null
  },
  ctImages: {
    type: Array,
    required: true,
    default: () => []
  }
})

// 定义 emits
const emit = defineEmits(['update:ct-images'])

// 加载状态
const loading = ref(false)

// 获取CT图像数据
async function fetchCTImages(patientId) {
  if (!patientId) {
    console.warn('缺少患者ID，无法获取影像数据')
    return
  }

  loading.value = true

  try {
    const url = '/do/GetPicture'

    // 将参数移到 body 中
    const data = {
      patient_id: String(patientId)
    }

    console.log('请求地址:', url)
    console.log('请求参数:', data)

    const response = await request.post(url, data)

    console.log('响应数据:', response.data)

    if (response.data.code === 200 || response.data.message === '查询成功') {
      // 转换数据格式以匹配前端需求
      const images = response.data.data.map(item => ({
        id: item.ID,
        url: item.image_url,
        alt: `CT影像-${item.ID}`,
        selected: false
      }))

      emit('update:ct-images', images)
    } else {
      console.error('获取影像失败:', response.data.message)
      emit('update:ct-images', [])
    }
  } catch (error) {
    console.error('请求失败:', error)
    emit('update:ct-images', [])
  } finally {
    loading.value = false
  }
}

// 监听 patientId 变化，当 patientId 改变时重新加载图像
watch(() => props.patientId, (newPatientId) => {
  if (newPatientId) {
    fetchCTImages(newPatientId)
  }
})

// 组件挂载时加载图像（如果已有 patientId）
onMounted(() => {
  if (props.patientId) {
    fetchCTImages(props.patientId)
  }
})
</script>

<style scoped>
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
  cursor: pointer;
  transition: all 0.2s ease;
}

.image-card:hover {
  transform: translateY(-5px);
  box-shadow: 0 4px 8px rgba(0, 0, 0, 0.05);
}

.image-card-content {
  width: 100%;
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
  transition: transform 0.2s;
}

.ct-img:hover {
  transform: scale(1.05);
}

.image-select {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  font-size: 1rem;
}

.loading {
  text-align: center;
  color: #666;
  font-size: 1rem;
  padding: 2rem;
}

.no-data {
  text-align: center;
  color: #999;
  font-size: 1.1rem;
  padding: 2rem;
}
</style>