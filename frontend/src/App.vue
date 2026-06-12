<script setup>
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import NavBar from './components/NavBar.vue'

const route = useRoute()
const hideNavRoutes = ['/login', '/register', '/forgot-password']
const showNav = computed(() => !hideNavRoutes.includes(route.path))
</script>

<template>
  <div class="app-container">
    <NavBar v-if="showNav" />
    <main :class="{ 'with-navbar': showNav }">
      <RouterView v-slot="{ Component }">
        <transition name="fade" mode="out-in">
          <component :is="Component" />
        </transition>
      </RouterView>
    </main>
  </div>
</template>

<style>
* {
  margin: 0;
  padding: 0;
  box-sizing: border-box;
}

.app-container {
  width: 100%;
  min-height: 100vh;
  display: flex;
  flex-direction: column;
  position: relative;
}

.with-navbar {
  padding-top: 64px;
  min-height: calc(100vh - 64px);
  background: #f9fafb;
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
}

main {
  flex: 1;
  width: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
}

/* 确保导航栏在最上层 */
:deep(.navbar) {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  z-index: 100;
}

/* 页面过渡动画 */
.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.3s ease;
}

.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}

/* 统一内容容器样式 */
:deep(.home-container),
:deep(.library-container),
:deep(.analysis-container),
:deep(.add-container) {
  max-width: 1200px;
  width: 100%;
  margin: 0 auto;
  padding: 2rem;
  background: #fff;
  border-radius: 1.25rem;
  box-shadow: 0px 0px 10px 0px #e1e7f3;
  display: flex;
  flex-direction: column;
  gap: 2rem;
}

/* 统一标题样式 */
:deep(.home-title),
:deep(.library-title),
:deep(.analysis-title),
:deep(.add-title) {
  font-size: 1.5rem;
  font-weight: 700;
  color: #1f2937;
  margin-bottom: 0.5rem;
}

/* 统一表单样式 */
:deep(.add-form) {
  width: 100%;
  max-width: 1200px;
  margin: 0 auto;
}

:deep(.form-row) {
  display: flex;
  flex-wrap: wrap;
  gap: 1.5rem;
  width: 100%;
}

:deep(.form-group) {
  flex: 1 1 200px;
  min-width: 200px;
}
</style>