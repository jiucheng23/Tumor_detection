<template>
  <nav class="navbar">
    <div class="navbar-left">

      <img src="@/assets/logo.svg" alt="logo" class="navbar-icon">
      <span class="navbar-title">AI肿瘤影像诊断系统</span>
      <router-link to="/home" class="nav-link" active-class="active">
        <img src="@/assets/home.svg" alt="home" class="nav-icon">
        系统首页
      </router-link>
      <router-link to="/add-patient" class="nav-link" active-class="active">
        <img src="@/assets/add.svg" alt="add" class="nav-icon">
        患者信息添加
      </router-link>
      <router-link to="/patient-library" class="nav-link" active-class="active">
        <img src="@/assets/library.svg" alt="library" class="nav-icon">
        患者库
      </router-link>
      <router-link to="/image-analysis" class="nav-link" active-class="active">
        <img src="@/assets/analysis.svg" alt="analysis" class="nav-icon">
        影像分析
      </router-link>
    </div>
    <div class="navbar-right">
      <div class="user-menu" @click="toggleMenu" ref="userBtn">
        <img src="@/assets/user.svg" alt="user" class="nav-icon">
        <span>用户</span>
      </div>
      <div
        v-if="menuVisible"
        class="profile-menu"
        ref="menu"
      >
        <router-link to="/profile" class="menu-item" @click="closeMenu">
          <i class="fas fa-user-circle"></i> 个人信息
        </router-link>
    <LogoutButton />
      </div>
    </div>
  </nav>
</template>

<script setup>
import { ref, onMounted, onBeforeUnmount } from 'vue'
import { useRouter } from 'vue-router'
import LogoutButton from '../components/logout/LogoutButton.vue'

const menuVisible = ref(false)
const userBtn = ref(null)
const menu = ref(null)
const router = useRouter()

function toggleMenu() {
  menuVisible.value = !menuVisible.value
}
function closeMenu() {
  menuVisible.value = false
}


// 点击其他地方关闭菜单
function handleClickOutside(event) {
  if (
    menuVisible.value &&
    menu.value &&
    !menu.value.contains(event.target) &&
    userBtn.value &&
    !userBtn.value.contains(event.target)
  ) {
    closeMenu()
  }
}
onMounted(() => {
  document.addEventListener('click', handleClickOutside)
})
onBeforeUnmount(() => {
  document.removeEventListener('click', handleClickOutside)
})
</script>

<style scoped>
.navbar {
  position: fixed;
  top: 0;
  left: 0;
  width: 100%;
  z-index: 100;
  display: flex;
  justify-content: center;
  align-items: center;
  background: #fff;
  box-shadow: 0 2px 8px 0 #e1e7f3;
  height: 64px;
  font-family: 'PingFang SC', 'Microsoft YaHei', sans-serif;
}

.navbar-left {
  display: flex;
  align-items: center;
  gap: 1.5rem;
  max-width: 1200px;
  width: 100%;
  padding: 0 4rem;
  justify-content: flex-start;
}

.navbar-logo {
  color: #2563eb;
  font-size: 1.75rem;
}
.navbar-title {
  font-size: 1.25rem;
  font-weight: bold;
  color: #1f2937;
  margin-right: 1rem;
}
.nav-link {
  color: #374151;
  text-decoration: none;
  font-size: 1rem;
  padding: 0.5rem 0.8rem;
  border-bottom: 2px solid transparent;
  transition: color 0.2s, border 0.2s;
  display: flex;
  align-items: center;
}
.nav-link.active,
.nav-link.router-link-exact-active {
  color: #2563eb;
  border-bottom: 2px solid #2563eb;
  font-weight: bold;
}
.nav-link:hover {
  color: #1d4ed8;
}
.navbar-right {
  display: flex;
  align-items: center;
  gap: 1.5rem;
  position: relative;
  margin-left: 2rem;
  padding-right: 4rem;
}
.user-menu {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  color: #2563eb;
  font-size: 1rem;
  cursor: pointer;
  user-select: none;
  position: relative;
}
.profile-menu {
  position: absolute;
  right: 0;
  top: 60px;
  background: #fff;
  border-radius: 0.75rem;
  box-shadow: 0 6px 16px 0 rgba(0,0,0,0.08), 0 3px 6px -4px rgba(0,0,0,0.12), 0 9px 28px 8px rgba(0,0,0,0.05);
  min-width: 160px;
  padding: 0.5rem 0;
  z-index: 200;
  display: flex;
  flex-direction: column;
}
.menu-item {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  padding: 0.75rem 1.5rem;
  color: #374151;
  font-size: 0.95rem;
  cursor: pointer;
  text-decoration: none;
  transition: background 0.2s, color 0.2s;
}
.menu-item:hover {
  background: #f3f4f6;
  color: #2563eb;
}
.navbar-icon {
  width: 32px;
  height: 32px;
  margin-right: 0.5rem;
  vertical-align: middle;
}

.nav-icon {
  width: 20px;
  height: 20px;
  margin-right: 0.5rem;
  vertical-align: middle;
}
</style>
