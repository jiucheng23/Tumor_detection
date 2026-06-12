<template>
  <div v-if="visible" class="modal-overlay">
    <div class="modal-content">
      <h3 class="modal-title">选择患者</h3>

      <!-- 搜索区域 -->
      <SearchInput @search="handleSearch" />

      <div class="modal-table-wrapper">
        <!-- 使用 Element Plus 的表格组件 -->
        <el-table :data="filteredPatients" style="width: 100%">
          <!-- 姓名列 -->
          <el-table-column prop="name" label="姓名" width="180" />
          
          <!-- 患者ID列 -->
          <el-table-column prop="sufferer_id" label="患者ID" width="180" />
          
          <!-- 是否分析列，自定义模板 -->
          <el-table-column label="是否分析">
            <template #default="{ row }">
              <span :class="row.analyzed ? 'analyzed' : 'pending'">
                {{ row.analyzed ? '已分析' : '未分析' }}
              </span>
            </template>
          </el-table-column>
          
          <!-- 操作列 -->
          <el-table-column label="操作">
            <template #default="{ row }">
              <button class="select-btn" @click="selectPatient(row)">选择</button>
            </template>
          </el-table-column>
        </el-table>

        <!-- 当没有数据时显示 -->
        <div v-if="filteredPatients.length === 0" class="no-data">
          暂无数据
        </div>
      </div>

      <!-- 分页 -->
      <div class="pagination-wrapper">
        <el-pagination
          v-model:current-page="pagination.page"
          v-model:page-size="pagination.page_size"
          :page-sizes="[5, 10]"
          :total="pagination.total"
          layout="sizes, prev, pager, next"
          background
          @size-change="handleSizeChange"
          @current-change="handleCurrentChange"
        />
      </div>

      <button class="close-btn" @click="$emit('close')">关闭</button>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, watch } from 'vue'
import request from '@/utils/request'
import SearchInput from '@/components/image-analysis/SearchInput.vue'

// 定义 props
const props = defineProps({
  visible: Boolean,
  patients: {
    type: Array,
    default: () => []
  }
})

// 定义 emits
const emit = defineEmits(['close', 'select'])

// 分页数据
const pagination = ref({
  page: 1,
  page_size: 5,
  total: 0
})

// 加载状态
const loading = ref(false)

// 患者数据
const patients = ref([])

// 搜索文本
const searchText = ref('')

// 过滤后的患者数据
const filteredPatients = computed(() => {
  if (!searchText.value) return patients.value
  
  return patients.value.filter(
    p => p.name.includes(searchText.value) ||
         p.id.includes(searchText.value)
  )
})

// 获取患者数据
async function fetchPatients() {
  if (!props.visible || loading.value) return
  
  loading.value = true
  
  try {
    let url, params
    
    // 判断是否是搜索状态
    if (searchText.value) {
      // 使用搜索接口
      url = '/do/SearchPatients'
      params = {
        keyword: searchText.value,
        page: pagination.value.page,
        page_size: pagination.value.page_size
      }
    } else {
      // 使用普通获取接口
      url = '/do/etAllPatients'
      params = {
        page: pagination.value.page,
        page_size: pagination.value.page_size
      }
    }

    const response = await request.get(url, { params })
    console.log('获取患者数据成功:', response.data)
    if (response.data.code === 200) {
      // 转换数据格式以匹配前端需求
      patients.value = response.data.data.map(item => ({
        id: item.id,
        sufferer_id:item.sufferer_id,
        name: item.name,
        gender: item.gender,
        age: item.age,
        analyzed: item.is_analyzed
      }))
      
      // 更新分页信息
      pagination.value = {
        page: response.data.page,
        page_size: response.data.page_size,
        total: response.data.total,
        total_pages: response.data.total_pages
      }
    } else {
      console.error('获取患者数据失败:', response.data.message)
      patients.value = []
    }
  } catch (error) {
    console.error('请求失败:', error)
    patients.value = []
  } finally {
    loading.value = false
  }
}

// 监听 visible 属性，当弹窗打开时加载数据
watch(() => props.visible, (newVal) => {
  if (newVal) {
    // 重置分页信息
    pagination.value.page = 1
    patients.value = []
    fetchPatients()
  }
})

// 搜索处理
async function handleSearch(query) {
  searchText.value = query
  
  if (!props.visible) return
  
  // 如果查询为空，则加载所有数据
  if (!query) {
    pagination.value.page = 1
    fetchPatients()
    return
  }
  
  loading.value = true
  
  try {
    const response = await request.get('/do/SearchPatients', {
      params: {
        keyword: query,
        page: 1,
        page_size: pagination.value.page_size
      }
    })
    
    if (response.data.code === 200) {
      // 转换数据格式以匹配前端需求
      patients.value = response.data.data.map(item => ({
        sufferer_id: item.sufferer_id,
        name: item.name,
        analyzed: item.is_analyzed
      }))
      
      // 更新分页信息
      pagination.value = {
        page: response.data.page,
        page_size: response.data.page_size,
        total: response.data.total,
        total_pages: response.data.total_pages
      }
    } else {
      console.error('搜索失败:', response.data.message)
      patients.value = []
    }
  } catch (error) {
    console.error('请求失败:', error)
    patients.value = []
  } finally {
    loading.value = false
  }
}

// 分页大小改变
function handleSizeChange(newSize) {
  pagination.value.page_size = newSize
  fetchPatients()
}

// 当前页码改变
function handleCurrentChange(newPage) {
  pagination.value.page = newPage
  fetchPatients()
}

// ✅ 添加缺失的 selectPatient 方法
function selectPatient(p) {
  emit('select', {
    sufferer_id: p.sufferer_id,
    id: p.id,
    name: p.name,
    gender: p.gender,
    age: p.age,
    analyzed: p.analyzed
  })
}
</script>

<style scoped>
.modal-overlay {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0, 0, 0, 0.5);
  display: flex;
  justify-content: center;
  align-items: flex-start;
  z-index: 1000;
  overflow-y: auto;
  scrollbar-width: none; /* Firefox */
  -ms-overflow-style: none; /* IE and Edge */
}

.modal-overlay::-webkit-scrollbar {
  display: none; /* Chrome, Safari, Opera */
}

.modal-content {
  background: #fff;
  border-radius: 1rem;
  width: 90%;
  max-width: 800px;
  height: 60vh;
  overflow-y: auto;
  position: relative;
  z-index: 1001;
  scrollbar-width: none; /* Firefox */
  -ms-overflow-style: none; /* IE and Edge */
}

.modal-content::-webkit-scrollbar {
  display: none; /* Chrome, Safari, Opera */
}

.modal-title {
  font-size: 2rem;
  font-weight: bold;
  margin-bottom: 1.5rem;
  text-align: center;
}

.modal-search {
  display: flex;
  gap: 1rem;
  margin-bottom: 1.5rem;
  padding: 0 1rem;
}

.modal-search-input {
  flex: 1;
  padding: 0.5rem 0.8rem;
  border: 1px solid #d1d5db;
  border-radius: 0.4rem;
  font-size: 0.95rem;
  height: 36px;
}

.modal-search-btn {
  padding: 0.5rem 1.5rem;
  background: #2563eb;
  color: #fff;
  border: none;
  border-radius: 0.4rem;
  font-size: 0.95rem;
  font-weight: 500;
  cursor: pointer;
  transition: background 0.2s;
  height: 36px;
}

.modal-search-btn:hover {
  background: #1d4ed8;
}

.modal-table-wrapper {
  max-height: 400px;
  overflow-y: auto;
  margin-bottom: 1.5rem;
  scrollbar-width: none; /* Firefox */
  -ms-overflow-style: none; /* IE and Edge */
  padding: 10px;
}

.modal-table-wrapper::-webkit-scrollbar {
  display: none; /* Chrome, Safari, Opera */
}

/* 自定义分析状态样式 */
.analyzed {
  color: #059669;
  background: #d1fae5;
  border-radius: 0.5rem;
  padding: 0.2rem 0.7rem;
  font-size: 1rem;
}

.pending {
  color: #b45309;
  background: #fef3c7;
  border-radius: 0.5rem;
  padding: 0.2rem 0.7rem;
  font-size: 1rem;
}

/* 选择按钮样式 */
.select-btn {
  background: #2563eb;
  color: #fff;
  border: none;
  border-radius: 0.5rem;
  padding: 0.4rem 1.2rem;
  font-size: 1rem;
  cursor: pointer;
  transition: background 0.2s;
}

.select-btn:hover {
  background: #1d4ed8;
}

/* 关闭按钮样式 */
.close-btn {
  margin: 1rem auto 0;
  width: 200px;
  background: #2563eb;
  color: #fff;
  border: none;
  border-radius: 6px;
  padding: 0.5rem 0;
  font-size: 0.95rem;
  font-weight: 500;
  cursor: pointer;
  transition: background 0.2s;
  height: 36px;
  display: block;
  margin-bottom: 2px;
}

.close-btn:hover {
  background: #1d4ed8;
}

/* 无数据提示样式 */
.no-data {
  color: #999;
  font-size: 1.1rem;
  text-align: center;
  padding: 1rem;
}
</style>
