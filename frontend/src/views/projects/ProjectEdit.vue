<template>
  <div class="page-shell project-edit-page">
    <div class="page-header">
      <div class="page-header-main">
        <button
          class="back-link"
          @click="goBack"
        >
          ← 返回
        </button>
        <h1 class="page-title">
          编辑镜头
        </h1>
        <p class="page-subtitle">
          调整镜头标题、顺序和你自己的视频提示词。
        </p>
      </div>
    </div>

    <LoadingContainer :loading="loading">
      <div class="form-panel">
        <form
          class="form-body"
          @submit.prevent="handleSubmit"
        >
          <div class="form-grid two-columns">
            <div class="form-control">
              <label class="field-label">所属作品 <span class="required-mark">*</span></label>
              <select
                v-model="form.series"
                class="field-input"
                :disabled="loadingSeries"
              >
                <option
                  :value="null"
                  disabled
                >
                  {{ loadingSeries ? '加载中...' : '请选择作品' }}
                </option>
                <option
                  v-for="item in seriesList"
                  :key="item.id"
                  :value="item.id"
                >
                  {{ item.name }}
                </option>
              </select>
            </div>
            <div class="form-control">
              <label class="field-label">镜头序号 <span class="required-mark">*</span></label>
              <input
                v-model.number="form.episode_number"
                type="number"
                min="1"
                class="field-input"
                placeholder="1"
              >
            </div>
          </div>

          <div class="form-grid two-columns">
            <div class="form-control">
              <label class="field-label">镜头标题 <span class="required-mark">*</span></label>
              <input
                v-model="form.episode_title"
                type="text"
                class="field-input"
                placeholder="例如：开场品牌主视觉"
              >
            </div>
            <div class="form-control">
              <label class="field-label">镜头名称</label>
              <input
                v-model="form.name"
                type="text"
                class="field-input"
                placeholder="例如：镜头 1"
              >
            </div>
          </div>

          <div class="form-control">
            <label class="field-label">镜头描述</label>
            <input
              v-model="form.description"
              type="text"
              class="field-input"
              placeholder="可选，描述这个镜头在活动视频里的用途"
            >
          </div>

          <div class="form-control">
            <label class="field-label">视频提示词 <span class="required-mark">*</span></label>
            <textarea
              v-model="form.original_topic"
              class="field-input field-textarea"
              :class="{ 'field-error': errors.original_topic }"
              placeholder="把这一镜头的视频生成提示词放在这里。"
            />
            <p
              v-if="errors.original_topic"
              class="error-text"
            >
              {{ errors.original_topic }}
            </p>
          </div>

          <div class="submit-bar">
            <button
              type="button"
              class="ghost-link"
              :disabled="submitting"
              @click="goBack"
            >
              取消
            </button>
            <button
              type="submit"
              class="primary-action"
              :disabled="submitting"
            >
              <span
                v-if="submitting"
                class="loading loading-spinner loading-sm"
              />
              <span>{{ submitting ? '保存中...' : '保存镜头' }}</span>
            </button>
          </div>
        </form>
      </div>
    </LoadingContainer>
  </div>
</template>

<script>
import { mapActions, mapState } from 'vuex';
import LoadingContainer from '@/components/common/LoadingContainer.vue';

export default {
  name: 'ProjectEdit',
  components: {
    LoadingContainer,
  },
  data() {
    return {
      loading: false,
      loadingSeries: false,
      submitting: false,
      form: {
        series: null,
        episode_number: 1,
        episode_title: '',
        name: '',
        description: '',
        original_topic: '',
      },
      errors: {
        original_topic: '',
      },
    };
  },
  computed: {
    ...mapState('projects', ['seriesList']),
  },
  async created() {
    await Promise.all([this.fetchProjectData(), this.fetchSeriesOptions()]);
  },
  methods: {
    ...mapActions('projects', ['fetchProject', 'updateProject', 'fetchSeries']),
    async fetchProjectData() {
      this.loading = true;
      try {
        const project = await this.fetchProject(this.$route.params.id);
        this.form = {
          series: project.series || null,
          episode_number: project.episode_number || 1,
          episode_title: project.episode_title || '',
          name: project.name || '',
          description: project.description || '',
          original_topic: project.original_topic || '',
        };
      } catch (error) {
        console.error('Failed to fetch shot:', error);
        this.$message.error('加载镜头失败');
      } finally {
        this.loading = false;
      }
    },
    async fetchSeriesOptions() {
      this.loadingSeries = true;
      try {
        await this.fetchSeries();
      } finally {
        this.loadingSeries = false;
      }
    },
    validateForm() {
      this.errors = { original_topic: '' };

      if (!this.form.series) {
        this.$message.error('请选择所属作品');
        return false;
      }
      if (!this.form.episode_number || this.form.episode_number < 1) {
        this.$message.error('请输入有效的镜头序号');
        return false;
      }
      if (!this.form.episode_title.trim()) {
        this.$message.error('请输入镜头标题');
        return false;
      }
      if (!this.form.original_topic.trim()) {
        this.errors.original_topic = '请输入视频提示词';
        return false;
      }
      return true;
    },
    async handleSubmit() {
      if (!this.validateForm()) {
        return;
      }

      this.submitting = true;
      try {
        const project = await this.updateProject({
          id: this.$route.params.id,
          data: {
            series: this.form.series,
            episode_number: this.form.episode_number,
            episode_title: this.form.episode_title.trim(),
            name: this.form.name.trim() || `镜头 ${this.form.episode_number}`,
            description: this.form.description.trim(),
            original_topic: this.form.original_topic.trim(),
            sort_order: this.form.episode_number,
          },
        });
        this.$message.success('镜头已保存');
        this.$router.push({ name: 'ProjectDetail', params: { id: project.id } });
      } catch (error) {
        console.error('Failed to update shot:', error);
        this.$message.error('保存镜头失败');
      } finally {
        this.submitting = false;
      }
    },
    goBack() {
      this.$router.back();
    },
  },
};
</script>

<style scoped>
.page-shell {
  min-height: 100%;
  padding: 2.5rem 3.5rem 3rem;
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

.back-link {
  border: none;
  background: transparent;
  padding: 0;
  color: #64748b;
  cursor: pointer;
  text-align: left;
}

.page-title {
  font-size: 2.2rem;
  font-weight: 600;
  color: #0f172a;
  margin: 0;
}

.layout-shell.theme-dark .page-title {
  color: #e2e8f0;
}

.page-subtitle {
  font-size: 0.95rem;
  color: #64748b;
  margin: 0;
}

.form-panel {
  background: linear-gradient(90deg, rgba(20, 184, 166, 0.7) 0%, rgba(14, 165, 233, 0.7) 100%) 0 0 / 100% 3px no-repeat,
    rgba(255, 255, 255, 0.92);
  border-radius: 22px;
  border: 1px solid rgba(148, 163, 184, 0.2);
  box-shadow: 0 16px 32px rgba(15, 23, 42, 0.08);
}

.layout-shell.theme-dark .form-panel {
  background: linear-gradient(90deg, rgba(94, 234, 212, 0.5) 0%, rgba(56, 189, 248, 0.5) 100%) 0 0 / 100% 3px no-repeat,
    rgba(15, 23, 42, 0.92);
  border-color: rgba(148, 163, 184, 0.2);
}

.form-body {
  display: flex;
  flex-direction: column;
  gap: 1.25rem;
  padding: 1.75rem;
}

.form-grid {
  display: grid;
  gap: 1rem;
}

.two-columns {
  grid-template-columns: repeat(2, minmax(0, 1fr));
}

.form-control {
  display: flex;
  flex-direction: column;
  gap: 0.55rem;
}

.field-label {
  font-size: 0.92rem;
  font-weight: 600;
  color: #0f172a;
}

.layout-shell.theme-dark .field-label {
  color: #e2e8f0;
}

.required-mark {
  color: #ef4444;
}

.field-input {
  width: 100%;
  border-radius: 14px;
  border: 1px solid rgba(148, 163, 184, 0.28);
  background: rgba(255, 255, 255, 0.92);
  padding: 0.85rem 1rem;
  color: #0f172a;
  transition: all 0.2s ease;
}

.layout-shell.theme-dark .field-input {
  background: rgba(15, 23, 42, 0.88);
  color: #e2e8f0;
  border-color: rgba(148, 163, 184, 0.2);
}

.field-input:focus {
  outline: none;
  border-color: rgba(20, 184, 166, 0.55);
  box-shadow: 0 0 0 4px rgba(45, 212, 191, 0.14);
}

.field-textarea {
  min-height: 260px;
  resize: vertical;
}

.field-error {
  border-color: rgba(239, 68, 68, 0.58);
}

.error-text {
  margin: 0;
  font-size: 0.85rem;
  color: #dc2626;
}

.submit-bar {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 0.85rem;
  padding-top: 0.5rem;
}

.ghost-link,
.primary-action {
  border-radius: 999px;
  padding: 0.78rem 1.5rem;
  cursor: pointer;
  transition: all 0.2s ease;
}

.ghost-link {
  background: transparent;
  border: 1px solid rgba(148, 163, 184, 0.24);
  color: #475569;
}

.primary-action {
  display: inline-flex;
  align-items: center;
  gap: 0.5rem;
  background: #ffffff;
  color: #0f172a;
  border: 1px solid rgba(15, 23, 42, 0.12);
}

.layout-shell.theme-dark .ghost-link {
  color: #cbd5e1;
  border-color: rgba(148, 163, 184, 0.2);
}

.layout-shell.theme-dark .primary-action {
  background: rgba(15, 23, 42, 0.9);
  color: #e2e8f0;
  border-color: rgba(148, 163, 184, 0.24);
}

.primary-action:hover,
.ghost-link:hover {
  transform: translateY(-1px);
}

.primary-action:hover {
  border-color: rgba(20, 184, 166, 0.55);
  box-shadow: 0 12px 24px rgba(20, 184, 166, 0.18);
}

@media (max-width: 960px) {
  .page-shell {
    padding: 1.5rem;
  }

  .two-columns {
    grid-template-columns: 1fr;
  }

  .submit-bar {
    justify-content: stretch;
    flex-direction: column-reverse;
  }

  .ghost-link,
  .primary-action {
    width: 100%;
    justify-content: center;
  }
}
</style>
