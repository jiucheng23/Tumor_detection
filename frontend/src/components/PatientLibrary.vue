<template>
  <div class="library-bg">
    <div class="library-container">
      <h3 class="library-title">患者库</h3>
      <p class="library-desc">系统所有患者信息列表</p>

      <!-- 筛选与搜索 -->
      <div class="filter-row">
<SearchInput v-model="searchText" @search-results="handleSearchResults" />
<!-- 性别筛选 -->
<GenderFilter v-model="genderFilter" @gender-results="handleGenderResults" />

<!-- 状态筛选 -->
<StatusFilter v-model="statusFilter" @status-results="handleStatusResults" />
        <button class="add-btn" @click="addPatient">添加患者</button>
      </div>


<!-- 表格 -->
<div class="table-wrapper">
  <el-table :data="allPatients" border style="width: 100%">
    <el-table-column prop="sufferer_id" label="患者ID" align="center" />
    <el-table-column prop="name" label="姓名" align="center" />
    <el-table-column prop="gender" label="性别" align="center" />
    <el-table-column prop="ctCount" label="CT图数量" align="center" />
    <el-table-column label="状态" align="center">
      <template #default="{ row }">
        <span
          :class="row.analyzed ? 'analyzed' : 'pending'"
          style="cursor: pointer"
          @click="row.analyzed && showAnalysisRecord(row)"
          title="点击查看分析记录"
        >
          {{ row.analyzed ? '已分析' : '未分析' }}
        </span>
      </template>
    </el-table-column>
    <el-table-column label="操作" align="center">
      <template #default="{ row }">
        <button class="detail-btn" @click="showDetail(row)">查看详细</button>
       <!-- 删除按钮 -->
        <DeleteButton :patient="row" @delete="deletePatient" />
      </template>
    </el-table-column>
  </el-table>

  <!-- 无数据提示 -->
  <!-- <p v-if="allPatients.length === 0" class="no-data">暂无数据</p> -->
</div>

      <!-- 分页 -->
<div class="pagination-row">
  <el-pagination
    v-model:current-page="page"
    v-model:page-size="pageSize"
    :page-sizes="[5, 10, 20, 50]"
    layout="total, sizes, prev, pager, next, jumper"
    :total="total"
    @size-change="loadData"
    @current-change="loadData"
  />
</div>
    </div>

    <!-- 模态框 -->
    <PatientDetailModal
      v-if="detailVisible"
      :visible="detailVisible"
      :patient="currentPatient"
      @close="detailVisible = false"
      @save="updatePatient"
    />
<AnalysisRecordModal
  :visible="showRecordModal"
  :patient-id="selectedPatient?.id"
  @close="showRecordModal = false"
/>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import request from '@/utils/request'
import PatientDetailModal from './PatientDetailModal.vue'
import AnalysisRecordModal from './AnalysisRecordModal.vue'
import SearchInput from '../components/patientlibrary/SearchInput.vue'
import GenderFilter from '../components/patientlibrary/GenderFilter.vue'
import StatusFilter from '../components/patientlibrary/StatusFilters.vue'
import DeleteButton from '../components/patientlibrary/DeleteButton.vue'
import { ElMessage } from 'element-plus'
// 查询参数
const searchText = ref('')
const genderFilter = ref('')
const statusFilter = ref('')
const page = ref(1)
const pageSize = 10

// 数据源
const allPatients = ref([])
const total = ref(0)
const totalPages = ref(1)

// 控制模态框
const detailVisible = ref(false)
const currentPatient = ref({})


const router = useRouter()

const showRecordModal = ref(false)
const selectedPatient = ref(null)

function showAnalysisRecord(patient) {
  selectedPatient.value = patient
  showRecordModal.value = true
}

async function loadData() {
  try {
    const res = await request.get('/do/etAllPatients', {
      params: {
        page: page.value,
        page_size: pageSize
      }
    });
    console.log(res.data);
    if (res.data.code === 200 && Array.isArray(res.data.data)) {
      allPatients.value = res.data.data.map(item => ({
        id: item.id, // ✅ 用于内部操作（如删除、详情）
        sufferer_id: item.sufferer_id, // 🆕 添加该字段用于显示
        name: item.name,
        gender: item.gender,
        ctCount: item.image_count,
        analyzed: item.is_analyzed
      }))
      total.value = res.data.total;
      totalPages.value = res.data.total_pages || 1;
    } else {
      ElMessage.error('加载失败: 数据异常');
      allPatients.value = [];
    }
  } catch (error) {
    console.error('请求失败:', error);
    ElMessage.error('网络错误，请检查控制台');
  }
}

function handleSearchResults(results) {
  allPatients.value = results.map(item => ({
    id: item.id, // 或者 item.sufferer_id，根据业务逻辑选择主键
    sufferer_id: item.sufferer_id, // ✅ 新增这一行以支持表格显示患者ID
    name: item.name,
    gender: item.gender,
    ctCount: item.image_count,
    analyzed: item.is_analyzed
  }))
}
function handleGenderResults(results) {
  if (!Array.isArray(results)) {
    allPatients.value = []
    return
  }

  allPatients.value = results.map(item => ({
    id: item.id,
    sufferer_id: item.sufferer_id,
    name: item.name,
    gender: item.gender,
    ctCount: item.image_count,
    analyzed: item.is_analyzed
  }))
}

function handleStatusResults(results) {
  if (!statusFilter.value) {
    loadData() // 如果是“全部状态”，重新加载所有数据
  } else {
    allPatients.value = results.map(item => ({
    id: item.id, // 或者 item.sufferer_id，根据业务逻辑选择主键
    sufferer_id: item.sufferer_id, // ✅ 新增这一行以支持表格显示患者ID
      name: item.name,
      gender: item.gender,
      ctCount: item.image_count,
      analyzed: item.is_analyzed
    }))
  }
}

// 初始化加载
onMounted(() => {
  loadData()
})


// 跳转到添加页面
function addPatient() {
  router.push('/add-patient')
}

// 显示详情
function showDetail(patient) {
  currentPatient.value = { ...patient }
  detailVisible.value = true
}

async function updatePatient(updated) {
  detailVisible.value = false // 关闭详情弹窗
  await loadData()            // 重新请求最新数据刷新列表
}





</script>

<style scoped>
.pagination-row {
  display: flex;
  justify-content: center;
  margin-top: 2rem;
}
.library-bg {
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

.library-container {
  max-width: 1200px;
  width: 100%;
  margin: 0 auto;
  padding: 2rem;
  background: #fff;
  border-radius: 1.25rem;
  box-shadow: 0px 0px 10px 0px #e1e7f3;
  display: flex;
  flex-direction: column;
}

.library-title {
  font-size: 1.5rem;
  font-weight: 700;
  color: #1f2937;
}

.library-desc {
  color: #6b7280;
  margin-bottom: 2rem;
}

.filter-row {
  display: flex;
  gap: 1rem;
  margin-bottom: 1.5rem;
  align-items: center;
}

.search-input, .filter-select {
  padding: 0.6rem 1rem;
  border: 1px solid #d1d5db;
  border-radius: 0.5rem;
  font-size: 1rem;
}

.search-btn, .add-btn {
  background: #2563eb;
  color: #fff;
  border: none;
  border-radius: 0.5rem;
  padding: 0.6rem 1.5rem;
  font-size: 1rem;
  font-weight: 500;
  cursor: pointer;
  transition: background 0.2s;
}

.search-btn:hover,
.add-btn:hover {
  background: #1d4ed8;
}

.add-btn {
  margin-left: auto;
}

.table-wrapper {
  overflow-x: auto;
  margin-bottom: 1.5rem;
}

.patient-table {
  width: 100%;
  border-collapse: collapse;
  background: #fff;
}

.patient-table th,
.patient-table td {
  border: 1px solid #e5e7eb;
  padding: 0.75rem;
  text-align: center;
}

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

.detail-btn {
  color: #2563eb;
  background: none;
  border: none;
  font-size: 1rem;
  margin-right: 1rem;
  cursor: pointer;
  transition: color 0.2s;
}

.detail-btn:hover {
  color: #1d4ed8;
}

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

.no-data {
  color: #999;
  font-size: 1.1rem;
  text-align: center;
}

.pagination-row {
  display: flex;
  align-items: center;
  gap: 1.5rem;
  justify-content: flex-end;
}

.pagination-row button {
  background: #2563eb;
  color: #fff;
  border: none;
  border-radius: 0.5rem;
  padding: 0.5rem 1.2rem;
  font-size: 1rem;
  font-weight: 500;
  cursor: pointer;
  transition: background 0.2s;
}

.pagination-row button:disabled {
  background: #d1d5db;
  color: #fff;
  cursor: not-allowed;
}
</style>