<template>
  <div class="add-bg">
    <div class="add-container">
      <h3 class="add-title">患者信息采集（请先提交患者信息再提交CT图）</h3>
      <form @submit.prevent="handleSubmit" class="add-form">

        <!-- 基本信息 -->
        <fieldset class="fieldset">
          <legend>基本信息</legend>
          <div class="form-row">
            <div class="form-group">
              <label>患者ID</label>
              <input v-model="form.id" type="text" class="input" />
            </div>
            <div class="form-group">
              <label>姓名</label>
              <input v-model="form.name" type="text" class="input" />
            </div>
            <div class="form-group">
              <label>性别</label>
              <select v-model="form.gender" class="input">
                <option value="男">男</option>
                <option value="女">女</option>
              </select>
            </div>
            <div class="form-group">
              <label>年龄</label>
              <input v-model.number="form.age" type="number" class="input" />
            </div>
            <div class="form-group">
              <label>出生日期</label>
              <input v-model="form.birth" type="date" class="input" />
            </div>
          </div>
        </fieldset>

        <!-- 联系方式 -->
        <fieldset class="fieldset">
          <legend>联系方式</legend>
          <div class="form-row">
            <div class="form-group">
              <label>联系电话</label>
              <input v-model="form.phone" type="tel" class="input" />
            </div>
            <div class="form-group">
              <label>联系地址</label>
              <input v-model="form.address" type="text" class="input" />
            </div>
            <div class="form-group">
              <label>紧急联系人</label>
              <input v-model="form.emergency" type="text" class="input" />
            </div>
          </div>
        </fieldset>

        <!-- 医疗信息 -->
        <fieldset class="fieldset">
          <legend>医疗信息</legend>
          <div class="form-row">
            <div class="form-group">
              <label>血型</label>
              <select v-model="form.blood" class="input">
                <option value="A">A型</option>
                <option value="B">B型</option>
                <option value="AB">AB型</option>
                <option value="O">O型</option>
              </select>
            </div>
            <div class="form-group">
              <label>过敏史</label>
              <input v-model="form.allergy" type="text" class="input" />
            </div>
            <div class="form-group form-group-full">
              <label>以往病例</label>
              <textarea v-model="form.history" rows="3" class="input"></textarea>
            </div>
          </div>
        </fieldset>

        <!-- 按钮 -->
        <div class="btn-row">
          <button type="button" class="reset-btn" @click="handleReset">重置</button>
          <button type="submit" class="submit-btn">提交基本信息</button>
        </div>

        <!-- CT图片上传，传入 patientId -->
        <ct-image-uploader
          v-model:images="form.ctImages"
          :patientId="patientId"
          @submit="onCTUploadSuccess"
        />
      </form>
    </div>
  </div>
</template>

<script setup>
import { reactive, ref } from 'vue'
import request from '@/utils/request'
import CtImageUploader from '@/components/patient/CtImageUploader.vue'
import { ElMessage } from 'element-plus'
// 表单默认值
const defaultForm = {
  id: '',
  name: '',
  gender: '',
  age: '',
  birth: '',
  phone: '',
  address: '',
  emergency: '',
  blood: '',
  allergy: '',
  history: '',
  ctImages: Array(3).fill(null)
}
const form = reactive({ ...defaultForm })
const patientId = ref(null)  // 保存成功后患者ID

// 表单校验
function validateForm() {
  if (!form.name.trim()) {
    // 替换 alert 为 ElMessage.warning
    ElMessage.warning('请输入患者姓名')
    return false
  }
  if (!/^\d{11}$/.test(form.phone)) {
    // 替换 alert 为 ElMessage.warning
    ElMessage.warning('请输入有效的11位手机号')
    return false
  }
  if (!form.age || isNaN(Number(form.age)) || Number(form.age) <= 0) {
    // 替换 alert 为 ElMessage.warning
    ElMessage.warning('请输入合法的年龄')
    return false
  }
  if (!form.id) {
    // 替换 alert 为 ElMessage.warning
    ElMessage.warning('请输入患者ID')
    return false
  }
  if (!form.birth) {
    // 替换 alert 为 ElMessage.warning
    ElMessage.warning('请选择出生日期')
    return false
  }
  return true
}

// 提交患者信息
async function handleSubmit() {
  if (!validateForm()) return

  const requestData = {
    name: form.name,
    phone: form.phone,
    age: Number(form.age),
    sufferer_id: form.id,
    gender: form.gender,
    birth_date: form.birth,
    address: form.address,
    emergency_contact: form.emergency,
    blood_type: form.blood,
    allergy_history: form.allergy,
    past_medical_history: form.history
  }

  try {
    const response = await request.post('/do/create', requestData)
    const result = response.data

    if (result.code === 200) {
      ElMessage.success('患者信息提交成功')
      patientId.value = result.id  // 保存后台返回的患者ID
    } else {
      ElMessage.error(`提交失败: ${result.message}`)
    }
  } catch (error) {
    console.error('请求失败:', error)
    ElMessage.error('网络错误，请检查控制台')
  }
}

// 重置表单和预览
function handleReset() {
  Object.assign(form, defaultForm)
  patientId.value = null
  for (let i = 1; i <= 3; i++) {
    const preview = document.getElementById(`ct-preview-${i}`)
    if (preview) {
      preview.innerHTML = `
        <label for="ct-upload-${i}" class="ct-upload-label">
          <i class="fas fa-cloud-upload-alt"></i>
          <p>点击上传CT图片${i}</p>
        </label>
      `
    }
  }
}

// CT图片上传成功回调
function onCTUploadSuccess(imageUrls) {
  console.log('上传成功，图片地址:', imageUrls)
  ElMessage.success('CT图片已上传至服务器')
}
</script>


<style scoped>
.add-bg {
  position: fixed;
  top: 64px;
  left: 0;
  right: 0;
  bottom: 0;
  background: #f9fafb;
  /* background-image: url('../assets/background/3.jpg');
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

.add-container {
  max-width: 900px;
  width: 100%;
  margin: 0 auto;
  padding: 2rem;
  background: #fff;
  border-radius: 1.25rem;
  box-shadow: 0px 0px 10px 0px #e1e7f3;
  display: flex;
  flex-direction: column;
}
.add-title {
  font-size: 1.5rem;
  font-weight: 700;
  color: #1f2937;
  margin-bottom: 2rem;
}
.add-form {
  display: flex;
  flex-direction: column;
  gap: 2rem;
}
.fieldset {
  border: 1px solid #e5e7eb;
  border-radius: 0.75rem;
  padding: 1.5rem 1rem 1rem 1rem;
  margin-bottom: 1rem;
}
.fieldset legend {
  font-size: 1.1rem;
  font-weight: 600;
  color: #2563eb;
  padding: 0 0.5rem;
}
.form-row {
  display: flex;
  flex-wrap: wrap;
  gap: 1.5rem;
}
.form-group {
  flex: 1 1 180px;
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
  min-width: 180px;
}
.form-group-full {
  flex: 2 1 100%;
}
.input {
  padding: 0.7rem 0.9rem;
  border: 1px solid #d1d5db;
  border-radius: 0.5rem;
  font-size: 1rem;
  color: #111827;
  outline: none;
  transition: border 0.2s;
  background: #f9fafb;
  resize: none;
}
.input:focus {
  border-color: #2563eb;
  background: #fff;
}
.btn-row {
  display: flex;
  justify-content: flex-end;
  gap: 1.5rem;
  margin-top: 1rem;
}
.reset-btn {
  background: #fff;
  color: #374151;
  border: 1px solid #d1d5db;
  border-radius: 0.5rem;
  padding: 0.7rem 2rem;
  font-size: 1rem;
  font-weight: 500;
  cursor: pointer;
  transition: background 0.2s, color 0.2s;
}
.reset-btn:hover {
  background: #f3f4f6;
  color: #2563eb;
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
</style>