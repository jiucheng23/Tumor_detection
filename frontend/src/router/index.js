import { createRouter, createWebHistory } from 'vue-router'

import Login from '../components/Login.vue'
import Register from '../components/Register.vue'
import ForgotPassword from '../components/ForgotPassword.vue'
import Home from '../components/Home.vue'
import AddPatient from '../components/AddPatient.vue'
import PatientLibrary from '../components/PatientLibrary.vue'
import ImageAnalysis from '../components/ImageAnalysis.vue'
import Profile from '../components/Profile.vue'

const routes = [
  { path: '/', redirect: '/login' },
  { path: '/login', component: Login },
  { path: '/register', component: Register },
  { path: '/forgot-password', component: ForgotPassword },
  { path: '/home', component: Home },
  { path: '/add-patient', component: AddPatient },
  { path: '/patient-library', component: PatientLibrary },
  { path: '/image-analysis', component: ImageAnalysis },
  { path: '/profile', component: Profile },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
})

export default router
