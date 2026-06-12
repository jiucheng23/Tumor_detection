<template>
  <div class="login-bg">
    <div class="login-container">
      <div class="login-title">
        <h2>AI肿瘤影像诊断系统</h2>
        <p>请输入您的账号密码登录系统</p>
      </div>
      <form @submit.prevent="handleLogin">
        <div class="input-group">
          <input
            v-model="username"
            type="text"
            placeholder="请输入账号"
            required
            class="input"
          />
        </div>
        <div class="input-group">
          <input
            v-model="password"
            type="password"
            placeholder="请输入密码"
            required
            class="input"
          />
        </div>
        <div class="options">
          <label>
            <input type="checkbox" v-model="rememberMe" />
            记住我
          </label>
          <router-link class="link" to="/forgot-password">忘记密码?</router-link>
        </div>
        <button type="submit" class="login-btn">登录</button>
        <div class="register-tip">
          <span>还没有账号?</span>
          <router-link class="link" to="/register">立即注册</router-link>
        </div>
      </form>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import request from '@/utils/request'
import { setToken } from '@/utils/auth'
import { ElMessage } from 'element-plus'
const username = ref('')
const password = ref('')
const rememberMe = ref(false)
const router = useRouter()

function handleLogin() {
  if (!username.value || !password.value) {
    ElMessage.warning('请输入账号和密码');
    return;
  }

  const loginData = {
    username: username.value,
    password: password.value
  };

  console.log('请求参数:', loginData);

  // 发送登录请求，增加超时时间
  request.post('/user/login', loginData, { timeout: 60000 }) // 将超时时间增加到 10000 毫秒
    .then(response => {
      console.log('登录成功:', response.data);

      const token = response.data.token;
      if (token) {
        setToken(token); // 统一保存 token
        router.push('/home'); // 跳转首页
      } else {
        ElMessage.error('登录失败：服务器未返回 token');
      }
    })
    .catch(error => {
      console.error('登录失败:', error);

      if (error.code === 'ECONNABORTED') {
        ElMessage.warning('登录请求超时，请检查网络连接或稍后重试');
      } else if (error.response?.data?.message) {
        ElMessage.error(`登录失败: ${error.response.data.message}`);
      } else {
        ElMessage.error('登录失败，请检查网络或账号密码');
      }
    });
}
</script>

<style scoped>
/* 样式部分保持不变 */
.login-bg {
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
.login-container {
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
.login-title {
  text-align: center;
}
.login-title h2 {
  font-size: 2rem;
  font-weight: 800;
  color: #1f2937;
  margin-bottom: 0.5rem;
}
.login-title p {
  color: #4b5563;
  font-size: 0.95rem;
}
.input-group {
  margin-bottom: 1rem;
}
.input {
  width: 100%;
  padding: 0.75rem;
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
.options {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 1rem;
  font-size: 0.95rem;
}
.link {
  color: #2563eb;
  text-decoration: none;
  font-weight: 500;
  transition: color 0.2s;
}
.link:hover {
  color: #1d4ed8;
}
.login-btn {
  width: 100%;
  padding: 0.75rem;
  background: #2563eb;
  color: #fff;
  border: none;
  border-radius: 0.5rem;
  font-size: 1rem;
  font-weight: 500;
  cursor: pointer;
  transition: background 0.2s;
}
.login-btn:hover {
  background: #1d4ed8;
}
.register-tip {
  text-align: center;
  font-size: 0.95rem;
  margin-top: 1rem;
  color: #4b5563;
}
.register-tip .link {
  margin-left: 0.25rem;
}
</style>