import apiClient from '@/services/apiClient'

export default {
  getVideoProvider() {
    return apiClient.get('/settings/video-provider')
  },

  updateVideoProvider(data) {
    return apiClient.put('/settings/video-provider', data)
  }
}
