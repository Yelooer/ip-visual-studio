import axios from 'axios'
import store from '@/store'

const showMessage = (message, type = 'error') => {
  console[type === 'error' ? 'error' : 'log'](`[${type.toUpperCase()}]`, message)
}

const apiClient = axios.create({
  baseURL: process.env.VUE_APP_API_BASE_URL || '/api/v1',
  timeout: 3000000,
  headers: {
    'Content-Type': 'application/json',
  },
})

apiClient.interceptors.request.use(
  (config) => {
    const token = store.getters['auth/accessToken']
    if (token) {
      config.headers.Authorization = `Bearer ${token}`
    }
    return config
  },
  (error) => {
    console.error('Request error:', error)
    return Promise.reject(error)
  }
)

apiClient.interceptors.response.use(
  (response) => response.data,
  async (error) => {
    const { response } = error

    if (response) {
      switch (response.status) {
        case 400:
          showMessage('请求参数错误')
          break
        case 401:
          showMessage('请求未授权')
          break
        case 403:
          showMessage('没有权限')
          break
        case 404:
          showMessage('请求的资源不存在')
          break
        case 500:
          showMessage('服务器内部错误')
          break
        default:
          showMessage(response.data?.message || '请求失败')
      }
    } else if (error.request) {
      showMessage('网络错误, 请检查网络连接')
    } else {
      showMessage(error.message || '请求失败')
    }

    return Promise.reject(error)
  }
)

export default apiClient
