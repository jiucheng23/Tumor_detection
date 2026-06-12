<template>
  <div class="forgot-bg">
    <div class="forgot-container">
      <div class="forgot-title">
        <h2>找回密码</h2>
        <p>请输入您的账号信息重置密码</p>
      </div>
      <form @submit.prevent="handleReset">
        <div class="input-group">
          <label class="label">账号</label>
          <input v-model="username" type="text" placeholder="请输入账号" required class="input" />
        </div>
        <div class="input-group">
          <label class="label">新密码</label>
          <input v-model="password" type="password" placeholder="请输入新密码" required class="input" />
        </div>
        <div class="input-group">
          <label class="label">确认密码</label>
          <input v-model="confirmPassword" type="password" placeholder="请再次输入密码" required class="input" />
        </div>
        <div class="input-group">
          <label class="label">邮箱账号</label>
          <input v-model="email" type="email" placeholder="请输入注册邮箱" required class="input" />
        </div>
        <div class="input-group">
          <label class="label">验证码</label>
          <div class="code-group">
            <input v-model="code" type="text" placeholder="请输入验证码" required class="input" />
            <button type="button" class="code-btn" @click="getCode">{{ codeBtnText }}</button>
          </div>
        </div>
        <div class="btn-group">
          <router-link to="/login" class="back-btn">返回登录</router-link>
          <button type="submit" class="reset-btn">重置密码</button>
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
const username = ref('')
const password = ref('')
const confirmPassword = ref('')
const email = ref('')
const code = ref('')
const router = useRouter()

const codeBtnText = ref('获取验证码')
let countdown = 60

async function handleReset() {
  if (!username.value || !password.value || !confirmPassword.value || !email.value || !code.value) {
    ElMessage('请填写所有必填项')
    return
  }
  if (password.value !== confirmPassword.value) {
    ElMessage.warning('两次输入的密码不一致')
    return
  }

  const requestBody = {
    username: username.value,
    email: email.value,
    new_password: password.value,
    confirm_password: confirmPassword.value,
    code: code.value
  }

  console.log('请求参数:', requestBody)

  try {
    const response = await request.post('/user/forgot_password', requestBody)
    const result = response.data

    if (result.code === 200) {
      ElMessage.success(result.message)
      router.push('/login')
    } else {
      ElMessage.error(`请求失败: ${result.message}`)
    }
  } catch (error) {
    console.error('网络错误:', error)
    ElMessage.error('网络请求出现错误，请检查控制台日志')
  }
}

function getCode() {
  if (!email.value) {
    ElMessage.warning('请输入邮箱地址');
    return;
  }

  // 倒计时逻辑
  const timer = setInterval(() => {
    if (countdown > 0) {
      codeBtnText.value = `${countdown}s`;
      countdown--;
    } else {
      clearInterval(timer);
      codeBtnText.value = '获取验证码';
    }
  }, 1000);

  // 发送请求逻辑
  const requestBody = { email: email.value };
  console.log('发送验证码请求参数:', requestBody);

  request.post('/user/send_code', requestBody)
    .then(response => {
      const result = response.data;
      if (result.code !== 200) {
        clearInterval(timer);
        codeBtnText.value = '获取验证码';
        ElMessage.error(`请求失败: ${result.message}`);
      }
    })
    .catch(error => {
      clearInterval(timer);
      codeBtnText.value = '获取验证码';
      console.error('网络错误:', error);
      ElMessage.error('网络请求出现错误，请检查控制台日志');
    });
}
</script>

<style scoped>
/* 样式部分保持不变 */
.forgot-bg {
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
.forgot-container {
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
.forgot-title {
  text-align: center;
}
.forgot-title h2 {
  font-size: 2rem;
  font-weight: 800;
  color: #1f2937;
  margin-bottom: 0.5rem;
}
.forgot-title p {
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
.code-btn:hover {
  background: #e5e7eb;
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
.reset-btn {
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
.reset-btn:hover {
  background: #1d4ed8;
}
</style>