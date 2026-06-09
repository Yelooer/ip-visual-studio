import apiClient from './apiClient';

const BASE = '/canvas';

export default {
  listCanvases(params = {}) {
    return apiClient.get(`${BASE}/`, { params });
  },

  createCanvas(name, canvasData, thumbnail = '') {
    return apiClient.post(`${BASE}/`, {
      name,
      canvas_data: canvasData,
      thumbnail,
    });
  },

  getCanvas(id) {
    return apiClient.get(`${BASE}/${id}/`);
  },

  updateCanvas(id, data) {
    return apiClient.patch(`${BASE}/${id}/`, data);
  },

  deleteCanvas(id) {
    return apiClient.delete(`${BASE}/${id}/`);
  },
};
