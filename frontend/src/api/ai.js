import apiClient from '@/services/apiClient';

export default {
  generateImage(data) {
    return apiClient.post('/ai/images/generations', data);
  },
  getImageTaskStatus(taskId) {
    return apiClient.get(`/ai/images/tasks/${taskId}`);
  },

  generateVideo(data) {
    return apiClient.post('/ai/videos/generations', data);
  },

  getVideoTaskStatus(taskId, params = {}) {
    return apiClient.get(`/ai/videos/tasks/${taskId}`, { params });
  },
};
