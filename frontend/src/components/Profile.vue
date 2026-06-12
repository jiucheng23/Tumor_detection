<template>
  <div class="profile-bg">
    <div class="profile-container">
      <h3 class="profile-title">个人信息</h3>
      <p class="profile-desc">在这里您可以查看您的个人信息</p>
      
      <div class="profile-card">
        <h4 class="profile-card-title">基本信息</h4>
        <div class="profile-form">
          <div class="form-row">
            <div class="form-group">
              <label class="form-label">用户名</label>
              <div class="form-value">{{ form.username }}</div>
            </div>
            <div class="form-group">
              <label class="form-label">姓名</label>
              <div class="form-value">{{ form.name }}</div>
            </div>
          </div>
          
          <div class="form-row">
            <div class="form-group">
              <label class="form-label">邮箱</label>
              <div class="form-value">{{ form.email }}</div>
            </div>
            <div class="form-group">
              <label class="form-label">手机号</label>
              <div class="form-value">{{ form.phone }}</div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { reactive } from 'vue'

const form = reactive({
  username: '',
  name: '',
  email: '',
  phone: ''
})
</script>

<style scoped>
.profile-bg {
  position: fixed;
  top: 64px;
  left: 0;
  right: 0;
  bottom: 0;
  background: #f9fafb;
  /* background-image: url('../assets/background/4.png');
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

.profile-container {
  max-width: 1200px;
  width: 100%;
  margin: 0 auto;
  display: flex;
  flex-direction: column;
}

.profile-title {
  font-size: 1.5rem;
  font-weight: 700;
  color: #1f2937;
  margin-bottom: 2rem;
}

.profile-card {
  background: #fff;
  border-radius: 1rem;
  box-shadow: 0px 0px 10px 0px #e1e7f3;
  padding: 2rem;
  margin-bottom: 2rem;
}

.profile-card-title {
  font-size: 1.25rem;
  font-weight: 600;
  color: #1f2937;
  margin-bottom: 1.5rem;
  padding-bottom: 1rem;
  border-bottom: 1px solid #e5e7eb;
}

.profile-form {
  display: flex;
  flex-direction: column;
  gap: 1.5rem;
}

.form-row {
  display: flex;
  gap: 2rem;
}

.form-group {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
}

.form-label {
  color: #4b5563;
  font-size: 0.95rem;
  font-weight: 500;
}

.form-value {
  padding: 0.75rem 1rem;
  font-size: 1rem;
  color: #1f2937;
  background: #f9fafb;
  border-radius: 0.5rem;
}

.profile-desc {
  color: #6b7280;
  margin-bottom: 2rem;
}
</style>
