import { createRouter, createWebHistory } from 'vue-router'
import Home from '../views/Home.vue'
import Login from '../views/Login.vue'
import Register from '../views/Register.vue'
import Items from '../views/Items.vue'
import AddItem from '../views/AddItem.vue'
import ItemDetail from '../views/ItemDetail.vue'
import Profile from '../views/Profile.vue'
import Admin from '../views/Admin.vue'
import OAuthCallback from '../views/OAuthCallback.vue'
import BindGitHub from '../views/BindGitHub.vue'

const routes = [
  {
    path: '/',
    name: 'Home',
    component: Home,
  },
  {
    path: '/login',
    name: 'Login',
    component: Login,
  },
  {
    path: '/register',
    name: 'Register',
    component: Register,
  },
  {
    path: '/items',
    name: 'Items',
    component: Items,
  },
  {
    path: '/items/:id',
    name: 'ItemDetail',
    component: ItemDetail,
  },
  {
    path: '/items/add',
    name: 'AddItem',
    component: AddItem,
  },
  {
    path: '/profile',
    name: 'Profile',
    component: Profile,
  },
  {
    path: '/admin',
    name: 'Admin',
    component: Admin,
  },
  {
    path: '/OAuth/github',
    name: 'OAuthCallback',
    component: OAuthCallback,
  },
  {
    path: '/oauth/bind',
    name: 'BindGitHub',
    component: BindGitHub,
  },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
})

export default router
