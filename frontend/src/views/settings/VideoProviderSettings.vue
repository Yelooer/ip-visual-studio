<template>
  <div class="page-shell video-provider-settings">
    <div class="page-header">
      <div class="page-header-main">
        <h1 class="page-title">视频设置</h1>
        <p class="page-subtitle">管理当前视频生成接口配置。保存后，下次生成视频会实时读取最新数据库配置。</p>
      </div>
    </div>

    <LoadingContainer :loading="loading">
      <form class="settings-layout" @submit.prevent="handleSubmit">
        <section class="content-card intro-card">
          <div class="card-top">
            <div>
              <h2 class="card-title">当前说明</h2>
              <p class="card-desc">
                这里保存的是当前图生视频代理使用的火山 Visual 接口、签名密钥和生成参数。
                保存后，提交任务和查询任务都会按火山固定接口发起请求。
              </p>
            </div>
            <span class="status-pill">实时生效</span>
          </div>

          <div class="meta-grid">
            <div class="meta-item">
              <span class="meta-label">配置键</span>
              <span class="meta-value">{{ form.config_key || 'default' }}</span>
            </div>
            <div class="meta-item">
              <span class="meta-label">最后更新</span>
              <span class="meta-value">{{ formatDateTime(form.updated_at) }}</span>
            </div>
          </div>
        </section>

        <section class="content-card">
          <div class="card-top">
            <div>
              <h2 class="card-title">视频接口配置</h2>
              <p class="card-desc">这些参数会在每次调用视频生成接口和查询视频任务状态时实时读取，不做常驻内存缓存。</p>
            </div>
          </div>

          <div class="field-grid">
            <label class="field-block field-block-wide">
              <span class="field-label">API URL <em>*</em></span>
              <input
                v-model.trim="form.api_url"
                type="url"
                class="field-input"
                placeholder="https://visual.volcengineapi.com"
                required
              >
            </label>

            <label class="field-block">
              <span class="field-label">Access Key <em>*</em></span>
              <input
                v-model.trim="form.access_key"
                type="text"
                class="field-input"
                autocomplete="off"
                required
              >
            </label>

            <label class="field-block">
              <span class="field-label">Secret Key <em>*</em></span>
              <input
                v-model.trim="form.secret_key"
                type="text"
                class="field-input"
                autocomplete="off"
                required
              >
            </label>

            <label class="field-block field-block-wide">
              <span class="field-label">req_key <em>*</em></span>
              <input
                v-model.trim="form.request_key"
                list="volc-req-key-options"
                type="text"
                class="field-input"
                placeholder="pippit_iv2v_v20_cvtob_with_vinput"
                required
              >
              <datalist id="volc-req-key-options">
                <option value="pippit_iv2v_v20_cvtob_with_vinput" />
                <option value="pippit_iv2v_v20_cvtob" />
              </datalist>
            </label>

            <label class="field-block">
              <span class="field-label">画幅</span>
              <select v-model="form.ratio" class="field-input">
                <option value="9:16">9:16 竖屏</option>
                <option value="16:9">16:9 横屏</option>
                <option value="4:3">4:3 横屏</option>
                <option value="3:4">3:4 竖屏</option>
              </select>
            </label>

            <label class="field-block">
              <span class="field-label">输出时长</span>
              <select v-model="form.duration_mode" class="field-input">
                <option value="～15s">～15s</option>
                <option value="～30s">～30s</option>
                <option value="40～60s">40～60s</option>
              </select>
            </label>

            <label class="field-block">
              <span class="field-label">语言</span>
              <select v-model="form.language" class="field-input">
                <option v-for="option in languageOptions" :key="option.value" :value="option.value">
                  {{ option.label }}
                </option>
              </select>
            </label>

            <label class="field-block">
              <span class="field-label">明水印</span>
              <select v-model="form.enable_watermark" class="field-input">
                <option :value="false">关闭</option>
                <option :value="true">开启</option>
              </select>
            </label>

            <label class="field-block">
              <span class="field-label">请求超时(秒)</span>
              <input
                v-model.number="form.request_timeout_seconds"
                type="number"
                min="1"
                max="600"
                class="field-input"
              >
            </label>
          </div>
        </section>

        <section class="content-card footer-card">
          <div class="footer-copy">
            <h2 class="card-title">保存说明</h2>
            <p class="card-desc">保存成功后，不需要重启前端。后端在下一次生成视频和查询视频任务时会直接读取这份最新配置。</p>
          </div>

          <div class="form-actions">
            <button type="submit" class="primary-action" :disabled="submitting">
              <span v-if="submitting" class="loading loading-spinner loading-sm" />
              <span>{{ submitting ? '保存中...' : '保存配置' }}</span>
            </button>
          </div>
        </section>
      </form>
    </LoadingContainer>
  </div>
</template>

<script>
import LoadingContainer from '@/components/common/LoadingContainer.vue'
import settingsApi from '@/api/settings'

export default {
  name: 'VideoProviderSettings',
  components: {
    LoadingContainer
  },
  data() {
    return {
      loading: false,
      submitting: false,
      languageOptions: [
        { value: 'Chinese', label: '中文' },
        { value: 'English', label: '英文' },
        { value: 'Japanese', label: '日语' },
        { value: 'Thai', label: '泰语' },
        { value: 'French', label: '法语' },
        { value: 'German', label: '德语' },
        { value: 'Korean', label: '韩语' },
        { value: 'Russian', label: '俄语' },
        { value: 'Spanish', label: '西班牙语' },
        { value: 'Portuguese', label: '葡萄牙语' },
        { value: 'Arabic', label: '阿拉伯语' },
        { value: 'Vietnamese', label: '越南语' },
      ],
      form: {
        config_key: 'default',
        api_url: '',
        access_key: '',
        secret_key: '',
        request_key: 'pippit_iv2v_v20_cvtob_with_vinput',
        ratio: '9:16',
        duration_mode: '～15s',
        language: 'Chinese',
        enable_watermark: false,
        request_timeout_seconds: 600,
        updated_at: ''
      }
    }
  },
  created() {
    this.loadConfig()
  },
  methods: {
    async loadConfig() {
      this.loading = true
      try {
        const response = await settingsApi.getVideoProvider()
        this.form = {
          config_key: response.config_key || 'default',
          api_url: response.api_url || '',
          access_key: response.access_key || '',
          secret_key: response.secret_key || '',
          request_key: response.request_key || 'pippit_iv2v_v20_cvtob_with_vinput',
          ratio: response.ratio || '9:16',
          duration_mode: response.duration_mode || '～15s',
          language: response.language || 'Chinese',
          enable_watermark: Boolean(response.enable_watermark),
          request_timeout_seconds: Number(response.request_timeout_seconds) || 600,
          updated_at: response.updated_at || ''
        }
      } catch (error) {
        console.error('加载视频配置失败:', error)
        this.$message?.error(error?.response?.data?.error || '加载视频配置失败')
      } finally {
        this.loading = false
      }
    },

    async handleSubmit() {
      this.submitting = true
      try {
        const response = await settingsApi.updateVideoProvider({
          api_url: this.form.api_url,
          access_key: this.form.access_key,
          secret_key: this.form.secret_key,
          request_key: this.form.request_key,
          ratio: this.form.ratio,
          duration_mode: this.form.duration_mode,
          language: this.form.language,
          enable_watermark: this.form.enable_watermark,
          request_timeout_seconds: Number(this.form.request_timeout_seconds) || 600
        })

        this.form.updated_at = response.updated_at || this.form.updated_at
        this.$message?.success('视频配置已保存')
      } catch (error) {
        console.error('保存视频配置失败:', error)
        this.$message?.error(error?.response?.data?.error || '保存视频配置失败')
      } finally {
        this.submitting = false
      }
    },

    formatDateTime(value) {
      if (!value) {
        return '--'
      }
      const date = new Date(value)
      if (Number.isNaN(date.getTime())) {
        return '--'
      }
      return `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, '0')}-${String(date.getDate()).padStart(2, '0')} ${String(date.getHours()).padStart(2, '0')}:${String(date.getMinutes()).padStart(2, '0')}`
    }
  }
}
</script>

<style scoped>
.page-shell {
  min-height: 100vh;
  padding: 2.5rem 3.5rem 3rem;
  background: transparent;
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 1.5rem;
  margin-bottom: 2rem;
}

.page-header-main {
  display: flex;
  flex-direction: column;
  gap: 0.35rem;
}

.page-title {
  margin: 0;
  font-size: 2.2rem;
  font-weight: 600;
  color: #0f172a;
  letter-spacing: -0.02em;
}

.page-subtitle {
  margin: 0;
  color: #64748b;
  font-size: 0.96rem;
}

.settings-layout {
  display: flex;
  flex-direction: column;
  gap: 1.5rem;
}

.content-card {
  border-radius: 20px;
  border: 1px solid rgba(148, 163, 184, 0.22);
  background: rgba(255, 255, 255, 0.88);
  box-shadow: 0 20px 40px rgba(15, 23, 42, 0.08);
  padding: 1.4rem 1.5rem 1.5rem;
  backdrop-filter: blur(14px);
}

.content-card::before {
  content: '';
  display: block;
  height: 3px;
  margin: -1.4rem -1.5rem 1.2rem;
  border-radius: 20px 20px 0 0;
  background: linear-gradient(90deg, rgba(34, 197, 94, 0.95), rgba(14, 165, 233, 0.92), rgba(56, 189, 248, 0.7));
}

.card-top {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  gap: 1rem;
  margin-bottom: 1.1rem;
}

.card-title {
  margin: 0;
  font-size: 1.1rem;
  font-weight: 600;
  color: #0f172a;
}

.card-desc {
  margin: 0.35rem 0 0;
  color: #64748b;
  line-height: 1.65;
  font-size: 0.93rem;
}

.status-pill {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  padding: 0.38rem 0.82rem;
  border-radius: 999px;
  background: rgba(14, 165, 233, 0.12);
  color: #0369a1;
  font-size: 0.8rem;
  font-weight: 600;
}

.meta-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 0.85rem;
}

.meta-item {
  padding: 0.95rem 1rem;
  border-radius: 18px;
  background: rgba(248, 250, 252, 0.9);
  border: 1px solid rgba(148, 163, 184, 0.18);
}

.meta-label {
  display: block;
  margin-bottom: 0.35rem;
  font-size: 0.78rem;
  color: #64748b;
}

.meta-value {
  color: #0f172a;
  font-weight: 600;
}

.field-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 1rem;
}

.field-block {
  display: flex;
  flex-direction: column;
  gap: 0.55rem;
}

.field-block-wide {
  grid-column: 1 / -1;
}

.field-label {
  font-size: 0.92rem;
  font-weight: 600;
  color: #334155;
}

.field-label em {
  font-style: normal;
  color: #dc2626;
}

.field-input {
  width: 100%;
  border-radius: 16px;
  border: 1px solid rgba(148, 163, 184, 0.26);
  background: rgba(255, 255, 255, 0.94);
  color: #0f172a;
  padding: 0.9rem 1rem;
  font-size: 0.95rem;
  transition: border-color 0.2s ease, box-shadow 0.2s ease;
}

.field-input:focus {
  outline: none;
  border-color: rgba(14, 165, 233, 0.55);
  box-shadow: 0 0 0 4px rgba(14, 165, 233, 0.12);
}

.field-hint {
  font-size: 0.82rem;
  color: #64748b;
}

.footer-card {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 1rem;
}

.footer-copy {
  max-width: 760px;
}

.form-actions {
  display: flex;
  justify-content: flex-end;
}

.primary-action {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 0.5rem;
  padding: 0.78rem 1.3rem;
  border-radius: 999px;
  border: 1px solid rgba(15, 23, 42, 0.12);
  background: #ffffff;
  color: #0f172a;
  font-size: 0.92rem;
  font-weight: 600;
  transition: all 0.2s ease;
  cursor: pointer;
}

.primary-action:hover {
  transform: translateY(-1px);
  border-color: rgba(20, 184, 166, 0.6);
  box-shadow: 0 12px 24px rgba(20, 184, 166, 0.18);
}

.primary-action:disabled {
  opacity: 0.65;
  cursor: not-allowed;
  transform: none;
  box-shadow: none;
}

.layout-shell.theme-dark .page-title,
.layout-shell.theme-dark .card-title,
.layout-shell.theme-dark .meta-value,
.layout-shell.theme-dark .field-label,
.layout-shell.theme-dark .primary-action {
  color: #e2e8f0;
}

.layout-shell.theme-dark .page-subtitle,
.layout-shell.theme-dark .card-desc,
.layout-shell.theme-dark .meta-label,
.layout-shell.theme-dark .field-hint {
  color: #94a3b8;
}

.layout-shell.theme-dark .content-card {
  background: rgba(15, 23, 42, 0.88);
  border-color: rgba(148, 163, 184, 0.2);
  box-shadow: 0 20px 40px rgba(2, 6, 23, 0.5);
}

.layout-shell.theme-dark .field-input,
.layout-shell.theme-dark .meta-item,
.layout-shell.theme-dark .primary-action {
  background: rgba(15, 23, 42, 0.92);
  border-color: rgba(148, 163, 184, 0.2);
  color: #e2e8f0;
}

.layout-shell.theme-dark .status-pill {
  background: rgba(94, 234, 212, 0.16);
  color: #99f6e4;
}

.layout-shell.theme-dark .primary-action:hover {
  border-color: rgba(94, 234, 212, 0.6);
  box-shadow: 0 12px 24px rgba(2, 6, 23, 0.55);
}

@media (max-width: 900px) {
  .page-shell {
    padding: 1.25rem;
  }

  .field-grid,
  .meta-grid {
    grid-template-columns: 1fr;
  }

  .footer-card {
    flex-direction: column;
    align-items: stretch;
  }

  .form-actions,
  .primary-action {
    width: 100%;
  }
}
</style>
