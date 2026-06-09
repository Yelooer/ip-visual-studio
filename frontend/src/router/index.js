import Vue from 'vue'
import VueRouter from 'vue-router'

Vue.use(VueRouter)

const routes = [
  {
    path: '/',
    redirect: '/series',
  },
  {
    path: '/series',
    component: () => import('@/views/Layout.vue'),
    children: [
      {
        path: '',
        name: 'SeriesList',
        component: () => import('@/views/projects/SeriesList.vue'),
        meta: { title: '作品列表' },
      },
      {
        path: ':id',
        name: 'SeriesDetail',
        component: () => import('@/views/projects/SeriesDetail.vue'),
        meta: { title: '作品详情' },
      },
    ],
  },
  {
    path: '/projects',
    component: () => import('@/views/Layout.vue'),
    children: [
      {
        path: '',
        name: 'ProjectList',
        component: () => import('@/views/projects/ProjectList.vue'),
        meta: { title: '脚本分镜' },
      },
      {
        path: 'create',
        name: 'ProjectCreate',
        component: () => import('@/views/projects/ProjectCreate.vue'),
        meta: { title: '创建镜头' },
      },
      {
        path: ':id',
        name: 'ProjectDetail',
        component: () => import('@/views/projects/ProjectDetail.vue'),
        meta: { title: '镜头详情' },
      },
      {
        path: ':id/edit',
        name: 'ProjectEdit',
        component: () => import('@/views/projects/ProjectEdit.vue'),
        meta: { title: '编辑镜头' },
      },
    ],
  },
  {
    path: '/assets',
    component: () => import('@/views/Layout.vue'),
    children: [
      {
        path: '',
        name: 'AssetList',
        component: () => import('@/views/assets/AssetList.vue'),
        meta: { title: '资产管理' },
      },
      {
        path: 'new',
        name: 'AssetCreate',
        component: () => import('@/views/assets/AssetForm.vue'),
        meta: { title: '新建资产' },
      },
      {
        path: ':id',
        name: 'AssetDetail',
        component: () => import('@/views/assets/AssetForm.vue'),
        meta: { title: '编辑资产' },
      },
    ],
  },
  {
    path: '/settings',
    component: () => import('@/views/Layout.vue'),
    children: [
      {
        path: 'video-provider',
        name: 'VideoProviderSettings',
        component: () => import('@/views/settings/VideoProviderSettings.vue'),
        meta: { title: '视频设置' },
      },
    ],
  },
  {
    path: '/404',
    name: 'NotFound',
    component: () => import('@/views/NotFound.vue'),
    meta: { title: '页面不存在' },
  },
  {
    path: '*',
    redirect: '/404',
  },
]

const router = new VueRouter({
  mode: 'history',
  base: process.env.BASE_URL,
  routes,
  scrollBehavior(to, from, savedPosition) {
    if (savedPosition) {
      return savedPosition
    }
    return { x: 0, y: 0 }
  },
})

router.beforeEach((to, from, next) => {
  if (to.meta.title) {
    document.title = `${to.meta.title} - 企业活动视频生成系统`
  }
  next()
})

export default router
