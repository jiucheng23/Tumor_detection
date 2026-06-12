<template>
  <div v-if="visible" class="modal-overlay">
    <div class="modal-container">
      <div class="modal-content">
        <h3 class="modal-title">患者详细信息</h3>
        <div class="form-sections">
          <!-- 基本信息 -->
          <div class="form-section">
            <h4 class="section-title">基本信息</h4>
            <div class="form-grid">
              <div class="form-group col-span-2">
                <label class="form-label">患者ID</label>
                <div class="input-wrapper">
                  <!-- 确保显示的是字符串 -->
                  <input v-model.number="localPatient.id" type="text" readonly class="form-input bg-gray" />
                </div>
              </div>
              <div class="form-group col-span-2">
                <label class="form-label">姓名</label>
                <div class="input-wrapper">
                  <input
                    v-model="localPatient.name"
                    type="text"
                    class="form-input"
                  />
                </div>
              </div>
              <div class="form-group col-span-1">
                <label class="form-label">性别</label>
                <div class="input-wrapper">
                  <select v-model="localPatient.gender" class="form-input">
                    <option value="男">男</option>
                    <option value="女">女</option>
                  </select>
                </div>
              </div>
              <div class="form-group col-span-1">
                <label class="form-label">年龄</label>
                <div class="input-wrapper">
                  <input
                    v-model="localPatient.age"
                    type="number"
                    class="form-input"
                  />
                </div>
              </div>
              <div class="form-group col-span-2">
                <label class="form-label">出生日期</label>
                <div class="input-wrapper">
                  <input
                    v-model="localPatient.birth"
                    type="date"
                    class="form-input"
                  />
                </div>
              </div>
            </div>
          </div>

          <!-- 联系方式 -->
          <div class="form-section">
            <h4 class="section-title">联系方式</h4>
            <div class="form-grid">
              <div class="form-group col-span-3">
                <label class="form-label">联系电话</label>
                <div class="input-wrapper">
                  <input
                    v-model="localPatient.phone"
                    type="tel"
                    class="form-input"
                  />
                </div>
              </div>
              <div class="form-group col-span-3">
                <label class="form-label">联系地址</label>
                <div class="input-wrapper">
                  <input
                    v-model="localPatient.address"
                    type="text"
                    class="form-input"
                  />
                </div>
              </div>
              <div class="form-group col-span-3">
                <label class="form-label">紧急联系人</label>
                <div class="input-wrapper">
                  <input
                    v-model="localPatient.emergency"
                    type="text"
                    class="form-input"
                  />
                </div>
              </div>
            </div>
          </div>

          <!-- 医疗信息 -->
          <div class="form-section">
            <h4 class="section-title">医疗信息</h4>
            <div class="form-grid">
              <div class="form-group col-span-2">
                <label class="form-label">血型</label>
                <div class="input-wrapper">
                  <select v-model="localPatient.blood" class="form-input">
                    <option value="A">A型</option>
                    <option value="B">B型</option>
                    <option value="AB">AB型</option>
                    <option value="O">O型</option>
                  </select>
                </div>
              </div>
              <div class="form-group col-span-4">
                <label class="form-label">过敏史</label>
                <div class="input-wrapper">
                  <input
                    v-model="localPatient.allergy"
                    type="text"
                    class="form-input"
                  />
                </div>
              </div>
              <div class="form-group col-span-6">
                <label class="form-label">以往病例</label>
                <div class="input-wrapper">
                  <textarea
                    v-model="localPatient.history"
                    rows="3"
                    class="form-textarea"
                  ></textarea>
                </div>
              </div>
            </div>
          </div>
        </div>

        <div class="button-group">
          <button class="submit-button" @click="handleSubmit">提交修改</button>
        </div>

        <!-- CT分析图片 -->
        <div class="ct-section">
          <h4 class="section-title">CT分析图片</h4>
          <div class="ct-grid">
            <!-- 渲染三个图片框 -->
            <div v-for="index in 3" :key="index" class="ct-item">
              <div class="ct-preview improved-ct-preview" @click="triggerFileInput(index - 1)">
                <img v-if="ctImages[index - 1] && ctImages[index - 1].url" :src="ctImages[index - 1].url" :alt="'CT图片' + index" class="ct-image" />
                <!-- 添加提示 -->
                <div v-else class="upload-tip improved-upload-tip">点击上传图片</div>
                <i v-else class="fas fa-image ct-icon improved-ct-icon"></i>
                <input
                  type="file"
                  :ref="el => fileInputs[index - 1] = el"
                  @change="handleFileSelect($event, index - 1)"
                  accept="image/*"
                  class="hidden-input"
                />
              </div>
              <button 
                v-if="ctImages[index - 1] && ctImages[index - 1].url" 
                class="delete-button improved-delete-button"
                @click="deleteImage(index - 1)"
              >
                × <!-- 直接显示 '×' 符号 -->
              </button>
            </div>
          </div>
          <div class="upload-button-wrapper">
            <input
              type="file"
              ref="fileInput"
              class="hidden-input"
              accept="image/*"
              @change="handleFileSelect"
            />
            <button class="upload-button improved-upload-button" @click="triggerFileInput">
              <i class="fas fa-plus"></i>
              上传CT图片
            </button>
          </div>
        </div>

        <div class="modal-footer">
          <button class="close-button" @click="$emit('close')">关闭</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { reactive, ref, watch } from 'vue'
import request from '@/utils/request'
import { ElMessage } from 'element-plus';

const props = defineProps({
  visible: Boolean,
  patient: Object
})

const emit = defineEmits(['close', 'save'])

const localPatient = reactive({
  id: '',
  name: '',
  sufferer_id: '',
  gender: '',
  age: '',
  birth: '',
  phone: '',
  address: '',
  emergency: '',
  blood: '',
  allergy: '',
  history: ''
})

const statusRecords = ref([])
const ctImages = ref([
  { url: null },
  { url: null },
  { url: null }
])
const fileInputs = ref([])

// 添加获取图片的方法
async function fetchUploadedImages(patientId) {
  try {
    const res = await request.post('/do/GetPicture', {
      patient_id: String(patientId)
    });
    console.log('获取上传图片结果:', res);
    if (res.data && res.data.message === '查询成功') {
      // 将查询到的图片信息和 id 赋值给 ctImages 数组
      ctImages.value = res.data.data.map(item => ({ 
        id: item.id, 
        url: item.image_url.trim() 
      }));
      ElMessage.success('图片加载成功');
    } else {
      ElMessage.error('未查询到图片信息');
    }
  } catch (error) {
    console.error('获取上传图片时出错:', error);
    ElMessage.error('获取上传图片时出错，请检查网络连接');
  }
}

watch(() => props.patient, async (val) => {
  if (val?.id) {
    await fetchPatientDetail(val.id);
    // 调用获取上传图片的方法
    await fetchUploadedImages(val.id);
  }
}, { immediate: true })

async function fetchPatientDetail(id) {
  try {
    const res = await request.post('/do/etPatientBy', { id })

    if (res.data.code === 200 && res.data.patient_info) {
      const detail = res.data.patient_info
      Object.assign(localPatient, {
        id: detail.id,
        sufferer_id: detail.sufferer_id,
        name: detail.name,
        gender: detail.gender,
        age: detail.age,
        birth: detail.birth_date?.slice(0,10) || '',
        phone: detail.phone,
        address: detail.address,
        emergency: detail.emergency_contact,
        blood: detail.blood_type,
        allergy: detail.allergy_history,
        history: detail.past_medical_history
      })
      statusRecords.value = res.data.status_records || []
      // 移除对 fetchPatientImages 的调用
      // await fetchPatientImages(id)  // 加载患者图片
    } else {
      ElMessage.error(res.data.message || '获取患者详细信息失败');
    }
  } catch (e) {
    console.error(e)
  }
}

async function handleSubmit() {
  const updateData = { 
    id: Number(localPatient.id), 
    name: String(localPatient.name || ''), 
    phone: String(localPatient.phone || ''), 
    age: Number(localPatient.age) || null, 
    sufferer_id: String(localPatient.sufferer_id || localPatient.id || ''), 
    gender: String(localPatient.gender || ''), 
    birth_date: String(localPatient.birth || ''), 
    address: String(localPatient.address || ''), 
    emergency_contact: String(localPatient.emergency || ''), 
    blood_type: String(localPatient.blood || ''), 
    allergy_history: String(localPatient.allergy || ''), 
    past_medical_history: String(localPatient.history || '') 
  } 

  console.log('即将发送的更新请求参数:', updateData) 

  try { 
    const res = await request.post('/do/Update', updateData) 

    console.log('接口响应:', res.data) 

    if (res.data.code === 200) { 
      // 替换 alert 为 ElMessage.success
      ElMessage.success('更新成功') 
      emit('save', { ...localPatient }) 
      emit('close') 
    } else { 
      // 替换 alert 为 ElMessage.error
      ElMessage.error(res.data.error || res.data.message || '更新失败') 
    } 
  } catch (error) { 
    console.error('请求失败:', error) 

    if (error.response) { 
      const { status, data } = error.response 
      // 替换 alert 为 ElMessage.error
      ElMessage.error(`请求失败：${status} - ${data.error || '未知错误'}`) 
    } else { 
      // 替换 alert 为 ElMessage.error
      ElMessage.error('网络错误，请检查控制台') 
    } 
  } 
}

async function deleteImage(index) {
    try {
        // 从 ctImages 中获取对应的图片 id
        const imageId = ctImages.value[index]?.id;
        if (!imageId) {
            ElMessage.error('未找到有效的图片 ID，请重试');
            return;
        }
        // 使用 imageId 作为请求参数
        const response = await request.delete('/do/Delete', {
            data: { id: imageId },
            timeout: 10000
        });
        if (response.data.message === '图片删除成功') {
            ctImages.value.splice(index, 1);
            ElMessage.success('图片删除成功');
        } else {
            ElMessage.error('图片删除失败，请重试');
        }
    } catch (error) {
        console.error('删除图片时出错:', error);
        if (error.code === 'ECONNABORTED') {
            ElMessage.error('请求超时，请检查网络或稍后再试');
        } else {
            ElMessage.error('删除图片时出错，请检查网络连接');
        }
    }
}

async function uploadCTFile(file) {
  try {
    const formData = new FormData();
    formData.append('file', file);
    const uploadResponse = await request.post('/do/upload', formData);
    console.log('上传成功:', uploadResponse.data);
    if (uploadResponse.data.message === '上传成功') {
      // 显示上传成功提示
      ElMessage.success('文件上传成功');
      const imageUrl = uploadResponse.data.image_url;
      // 调用新接口
      const insertResponse = await request.post('/do/insert-ct-image-record', {
        "patient_id": 1,
        "image_urls": [imageUrl]
      });
      console.log('记录插入响应:', insertResponse.data);
      if (insertResponse.data.message === '记录插入成功') {
        // 显示记录插入成功提示
        ElMessage.success('记录插入成功');
        // 将图片 URL 添加到 ctImages 数组
        ctImages.value.push({ url: imageUrl });
        // 保存到本地存储，确保刷新后仍显示
        localStorage.setItem('ctImages', JSON.stringify(ctImages.value));
        return imageUrl;
      } else {
        // 替换 alert 为 ElMessage.error
        ElMessage.error('记录插入失败，请重试');
        return null;
      }
    }
    return null;
  } catch (error) {
    console.error('上传失败:', error);
    // 替换 alert 为 ElMessage.error
    ElMessage.error('文件上传失败，请重试');
    return null;
  }
}

async function handleFileSelect(event, index) {
  const file = event.target.files[0];
  if (file) {
    const imageUrl = await uploadCTFile(file);
    if (imageUrl) {
      // 检查 ctImages 数组中对应索引的项是否存在，如果不存在则初始化
      if (!ctImages.value[index]) {
        ctImages.value[index] = { url: '' };
      }
      ctImages.value[index].url = imageUrl;
    }
    // 清空输入框，以便下次选择相同文件时也能触发事件 
    event.target.value = '';
  }
}

function triggerFileInput(index) {
  if (fileInputs.value && fileInputs.value[index]) {
    fileInputs.value[index].click();
  }
}
</script>


<style>
.modal-overlay {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background-color: rgba(0, 0, 0, 0.5);
  display: flex;
  align-items: flex-start;
  justify-content: center;
  z-index: 1000;
  padding: 5rem 1rem 1rem;
  overflow-y: auto;
}

.modal-overlay::-webkit-scrollbar {
  display: none;
}

.modal-container {
  width: 100%;
  max-width: 800px;
  margin: auto;
  position: relative;
  max-height: calc(100vh - 6rem);
}

.modal-content {
  background-color: white;
  border-radius: 8px;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1);
  overflow: hidden;
}

.modal-title {
  font-size: 1.5rem;
  font-weight: 600;
  color: #333;
  margin-bottom: 1.5rem;
  padding: 1.5rem;
  border-bottom: 1px solid #eee;
}

.form-sections {
  padding: 0 1.5rem;
}

.form-section {
  padding: 1.5rem 0;
  border-bottom: 1px solid #eee;
}

.form-section:last-child {
  border-bottom: none;
  padding-bottom: 0;
}

.section-title {
  font-size: 1.1rem;
  font-weight: 500;
  color: #333;
  margin-bottom: 1rem;
  padding: 0 2rem;
}

.form-grid {
  display: grid;
  grid-template-columns: repeat(6, 1fr);
  gap: 1.5rem;
  margin-bottom: 1rem;
}

.form-group {
  display: flex;
  flex-direction: column;
}

.col-span-1 { grid-column: span 1; }
.col-span-2 { grid-column: span 2; }
.col-span-3 { grid-column: span 3; }
.col-span-4 { grid-column: span 4; }
.col-span-6 { grid-column: span 6; }

.form-label {
  font-size: 0.9rem;
  font-weight: 500;
  color: #666;
  margin-bottom: 0.5rem;
}

.input-wrapper {
  margin-top: 0.25rem;
}

.form-input {
  width: 100%;
  padding: 0.75rem;
  border: 1px solid #ddd;
  border-radius: 4px;
  font-size: 0.9rem;
  color: #333;
  background-color: white;
  transition: all 0.2s;
}

.form-input:focus {
  outline: none;
  border-color: #4a90e2;
  box-shadow: 0 0 0 2px rgba(74, 144, 226, 0.1);
}

.form-input.bg-gray {
  background-color: #f5f5f5;
}

.form-textarea {
  width: 100%;
  padding: 0.75rem;
  border: 1px solid #ddd;
  border-radius: 4px;
  font-size: 0.9rem;
  color: #333;
  resize: vertical;
  min-height: 100px;
}

.form-textarea:focus {
  outline: none;
  border-color: #4a90e2;
  box-shadow: 0 0 0 2px rgba(74, 144, 226, 0.1);
}

.button-group {
  padding: 1.5rem;
  display: flex;
  justify-content: flex-end;
  border-top: 1px solid #eee;
}

.submit-button {
  padding: 0.75rem 1.5rem;
  background-color: #2563eb;
  color: white;
  border: none;
  border-radius: 4px;
  font-size: 0.9rem;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.2s;
}

.submit-button:hover {
  background-color: #1d4ed8;
}

.ct-section {
  padding: 1.5rem 0;
  border-top: 1px solid #eee;
  margin-top: 1rem;
}

.ct-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(160px, 1fr));
  gap: 1rem;
  margin-bottom: 1rem;
  padding: 0 2rem;
}

.ct-item {
  position: relative;
  border: 1px solid #ddd;
  border-radius: 4px;
  overflow: hidden;
  transition: all 0.2s;
  aspect-ratio: 1;
  width:13vw;
  flex-shrink: 0;
}

.ct-image {
  width: 100%;
  height: 100%;
  object-fit: cover;
  padding: 0.5rem;
  max-width: 13vw;
  max-height: 23vh;
}



.ct-icon {
  font-size: 2rem;
  color: #999;
}

.hidden-input {
  display: none;
}

.delete-button { 
  position: absolute; 
  top: 0.5rem; 
  right: 0.5rem; 
  width: 24px; 
  height: 24px; 
  background-color: rgba(255, 255, 255, 0.9); 
  color: #666; 
  border: 1px solid #ddd; 
  border-radius: 50%; 
  display: flex; 
  align-items: center; 
  justify-content: center; 
  cursor: pointer; 
  transition: all 0.2s; 
}

.delete-button:hover {
  background-color: #ff4d4f;
  color: white;
  border-color: #ff4d4f;
}

.upload-button-wrapper {
  margin-top: 1rem;
  padding: 0 2rem;
  display: flex;
  justify-content: center;
}

.upload-button {
  min-width: 120px;
  padding: 0.75rem 1.5rem;
  background-color: #2563eb;
  color: white;
  border: none;
  border-radius: 4px;
  font-size: 0.9rem;
  font-weight: 500;
  cursor: pointer;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 0.5rem;
  transition: all 0.2s;
}

.upload-button:hover {
  background-color: #1d4ed8;
}

.modal-footer {
  background-color: #f9f9f9;
  padding: 1rem 1.5rem;
  display: flex;
  justify-content: flex-end;
  border-top: 1px solid #eee;
  flex-shrink: 0;
}

.close-button {
  padding: 0.75rem 1.5rem;
  background-color: #2563eb;
  color: white;
  border: none;
  border-radius: 4px;
  font-size: 0.9rem;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.2s;
}

.close-button:hover {
  background-color: #1d4ed8;
}

@media (max-width: 768px) {
  .form-grid {
    grid-template-columns: repeat(2, 1fr);
  }
  
  .ct-grid {
    padding: 0 1.5rem;
  }
  
  .col-span-3 {
    grid-column: span 2;
  }
  
  .col-span-4 {
    grid-column: span 2;
  }
  
  .upload-button-wrapper {
    padding: 0 1.5rem;
  }
  
  .section-title {
    padding: 0 1.5rem;
  }
}

@media (max-width: 480px) {
  .form-grid {
    grid-template-columns: 1fr;
  }
  
  .ct-grid {
    padding: 0 1rem;
  }
  
  .col-span-2,
  .col-span-3,
  .col-span-4 {
    grid-column: span 1;
  }
  
  .upload-button-wrapper {
    padding: 0 1rem;
  }
  
  .section-title {
    padding: 0 1rem;
  }
}
</style>

<style scoped>
.improved-ct-preview {
  max-width:13vw;
  min-height: 26.1vh;
  border: 2px dashed #ccc;
  border-radius: 8px;
  display: flex;
  flex-direction: column;
  justify-content: center;
  align-items: center;
  transition: border-color 0.3s ease;
}

.improved-ct-preview:hover {
  border-color: #007bff;
}

.improved-upload-tip {
  color: #666;
  font-size: 14px;
  margin-top: 8px;
}

.improved-ct-icon {
  color: #999;
  font-size: 32px;
}

.improved-delete-button {
  background-color: #ff4444;
  color: white;
  border: none;
  border-radius: 50%;
  width: 24px;
  height: 24px;
  display: flex;
  justify-content: center;
  align-items: center;
  margin-left: auto;
  cursor: pointer;
  transition: background-color 0.3s ease;
}

.improved-delete-button:hover {
  background-color: #cc0000;
}

.improved-upload-button {
  background-color: #007bff;
  color: white;
  border: none;
  border-radius: 4px;
  padding: 8px 16px;
  display: flex;
  align-items: center;
  cursor: pointer;
  transition: background-color 0.3s ease;
}

.improved-upload-button:hover {
  background-color: #0056b3;
}

.improved-upload-button i {
  margin-right: 8px;
}
</style>

<style>
.upload-tip {
  position: absolute;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  color: #666;
  font-size: 0.9rem;
  text-align: center;
}
</style>

// 在组件创建时加载本地存储的图片
function setup() { 
  const savedImages = localStorage.getItem('ctImages');
  if (savedImages) { 
    ctImages.value = JSON.parse(savedImages);
  }
}
