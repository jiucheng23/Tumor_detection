<template>
  <div class="register-bg">
    <div class="register-container">
      <div class="register-title">
        <h2>用户注册</h2>
        <p>创建您的系统账号</p>
      </div>
      <form @submit.prevent="handleRegister">
        <!-- 账号 -->
        <div class="input-group">
          <label class="label">账号</label>
          <input v-model="username" type="text" placeholder="请输入账号" required class="input" />
        </div>

        <!-- 密码 -->
        <div class="input-group">
          <label class="label">密码</label>
          <input v-model="password" type="password" placeholder="请输入密码" required class="input" />
        </div>

        <!-- 用户名 -->
        <div class="input-group">
          <label class="label">用户名</label>
          <input v-model="name" type="text" placeholder="请输入用户名" required class="input" />
        </div>

        <!-- 手机号 -->
        <div class="input-group">
          <label class="label">手机号</label>
          <input v-model="phone" type="tel" placeholder="请输入手机号" required class="input" />
        </div>

        <!-- 邮箱 -->
        <div class="input-group">
          <label class="label">邮箱账号</label>
          <input v-model="email" type="email" placeholder="请输入邮箱" required class="input" />
        </div>

        <!-- 验证码 -->
        <div class="input-group">
          <label class="label">验证码</label>
          <div class="code-group">
            <input v-model="code" type="text" placeholder="请输入验证码" required class="input" />
            <button type="button" class="code-btn" @click="getCode">获取验证码</button>
          </div>
        </div>

        <!-- 按钮 -->
        <div class="btn-group">
          <router-link to="/login" class="back-btn">返回登录</router-link>
          <button type="submit" class="register-btn">注册</button>
        </div>
      </form>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import request from '@/utils/request'
import { ElMessage } from 'element-plus'
// 表单数据
const username = ref('')
const password = ref('')
const name = ref('')
const phone = ref('')
const email = ref('')
const code = ref('')

const router = useRouter()

// 注册逻辑
function handleRegister() {
  if (!username.value || !password.value || !name.value || !phone.value || !email.value || !code.value) {
    ElMessage.warning('请填写所有必填项');
    return;
  }

  const registerData = {
    username: username.value,
    password: password.value,
    name: name.value,
    phone: phone.value,
    email: email.value,
    code: code.value
  }

  console.log('请求参数:', registerData);

  // 发起注册请求
  request.post('/user/register', registerData)
    .then(response => {
      console.log('注册成功:', response.data);
      ElMessage.success('注册成功，请登录');
      router.push('/login');
    })
    .catch(error => {
      console.error('注册失败:', error);
      ElMessage.error('注册失败，请重试');
    });
}

// 获取验证码逻辑
function getCode() {
  if (!email.value) {
    ElMessage.warning('请输入邮箱地址')
    return
  }

  const sendCodeData = {
    email: email.value
  }

  console.log('发送验证码请求参数:', sendCodeData)

  // 发起发送验证码请求
  request.post('/user/send_code', sendCodeData)
    .then(response => {
      console.log('验证码发送成功:', response.data)
      ElMessage.success('验证码已发送')
    })
    .catch(error => {
      console.error('发送验证码失败:', error)
      ElMessage.error('验证码发送失败，请重试')
    })
}
</script>

<style scoped>
.register-bg {
  min-height: 100vh;
  width: 100vw;
  position: fixed;
  top: 0;
  left: 0;
  background: linear-gradient(to right, #eff6ff, #e0e7ff);
  background-image: url('../assets/background/5.png');
  background-repeat: no-repeat;
  background-size: cover;
  background-position: center;
  display: flex;
  align-items: center;
  justify-content: center;
  font-family: 'PingFang SC', 'Microsoft YaHei', sans-serif;
}

.register-container {
  width: 100%;
  max-width: 400px;
  padding: 2rem;
  background: #fff;
  border-radius: 1.25rem;
  box-shadow: 0px 0px 10px 0px #e1e7f3;
  display: flex;
  flex-direction: column;
  gap: 1.5rem;
  margin: 0 auto;
}

.register-title {
  text-align: center;
}

.register-title h2 {
  font-size: 2rem;
  font-weight: 800;
  color: #1f2937;
  margin-bottom: 0.5rem;
}

.register-title p {
  color: #4b5563;
  font-size: 0.95rem;
}

.input-group {
  margin-bottom: 1rem;
  display: flex;
  flex-direction: column;
}

.label {
  font-size: 0.95rem;
  color: #374151;
  margin-bottom: 0.25rem;
  font-weight: 500;
}

.input {
  width: 100%;
  padding: 0.6rem 0.75rem;
  border: 1px solid #d1d5db;
  border-radius: 0.5rem;
  font-size: 1rem;
  color: #111827;
  outline: none;
  transition: border 0.2s;
}

.input:focus {
  border-color: #2563eb;
}

.code-group {
  display: flex;
  gap: 0.5rem;
  align-items: center;
}

.code-btn {
  height: 2.5rem;
  padding: 0 1.2rem;
  background: #f3f4f6;
  color: #374151;
  border: none;
  border-radius: 0.5rem;
  font-size: 0.95rem;
  font-weight: 500;
  cursor: pointer;
  transition: background 0.2s;
  white-space: nowrap;
}

.btn-group {
  display: flex;
  gap: 1rem;
  margin-top: 1rem;
}

.back-btn {
  flex: 1;
  padding: 0.6rem 0;
  background: #fff;
  color: #374151;
  border: 1px solid #d1d5db;
  border-radius: 0.5rem;
  text-align: center;
  font-size: 1rem;
  font-weight: 500;
  text-decoration: none;
  transition: background 0.2s, color 0.2s;
}

.back-btn:hover {
  background: #f3f4f6;
  color: #2563eb;
}

.register-btn {
  flex: 1;
  padding: 0.6rem 0;
  background: #2563eb;
  color: #fff;
  border: none;
  border-radius: 0.5rem;
  font-size: 1rem;
  font-weight: 500;
  cursor: pointer;
  transition: background 0.2s;
}

.register-btn:hover {
  background: #1d4ed8;
}
</style>