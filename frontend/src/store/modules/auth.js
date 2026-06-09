const internalUser = {
  id: 1,
  username: 'internal-admin',
  email: 'internal-admin@local',
  first_name: 'Internal',
  last_name: 'Admin',
  is_staff: true,
  is_superuser: true,
}

const state = {
  accessToken: null,
  refreshToken: null,
  user: internalUser,
  isAuthenticated: true,
  initialized: true,
}

const getters = {
  accessToken: state => state.accessToken,
  refreshToken: state => state.refreshToken,
  user: state => state.user,
  isAuthenticated: state => state.isAuthenticated,
  initialized: state => state.initialized,
  username: state => state.user?.username || '',
  userEmail: state => state.user?.email || '',
  isAdmin: state => !!(state.user?.is_staff || state.user?.is_superuser),
}

const mutations = {
  SET_USER(state, user) {
    state.user = { ...state.user, ...(user || {}) }
  },
  SET_INITIALIZED(state, initialized) {
    state.initialized = initialized
  },
}

const actions = {
  async getUserProfile({ commit }) {
    commit('SET_USER', internalUser)
    return internalUser
  },
  async updateUserProfile({ commit }, userData) {
    commit('SET_USER', userData)
    return { ...internalUser, ...(userData || {}) }
  },
  async changePassword() {
    return { success: true }
  },
  async initAuth({ commit }) {
    commit('SET_USER', internalUser)
    commit('SET_INITIALIZED', true)
    return internalUser
  },
}

export default {
  namespaced: true,
  state,
  getters,
  mutations,
  actions,
}
