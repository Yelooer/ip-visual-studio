<template>
  <div class="page-shell project-create-page">
    <div class="page-header">
      <div class="page-header-main">
        <button
          class="back-link"
          @click="goBack"
        >
          ← 返回
        </button>
        <h1 class="page-title">
          创建脚本分镜
        </h1>
        <p class="page-subtitle">
          按镜头录入你已经写好的视频提示词，后续进入镜头即可绑定资产变量并生成视频。
        </p>
      </div>
    </div>

    <div class="form-layout">
      <form
        class="form-body"
        @submit.prevent="handleSubmit"
      >
        <div class="mode-switch">
          <button
            type="button"
            :class="['mode-option', { active: form.mode === 'single' }]"
            @click="switchMode('single')"
          >
            单个镜头
          </button>
          <button
            type="button"
            :class="['mode-option', { active: form.mode === 'batch' }]"
            @click="switchMode('batch')"
          >
            批量镜头
          </button>
        </div>

        <div class="card-block">
          <div class="card-top">
            <div>
              <h2 class="card-title">
                作品与排序
              </h2>
              <p class="card-desc">
                这里的序号就是镜头顺序，例如镜头 1、镜头 2、镜头 3。
              </p>
            </div>
          </div>

          <div class="card-meta form-grid two-columns">
            <div class="form-control">
              <label class="field-label">所属作品 <span class="required-mark">*</span></label>
              <select
                v-model="form.series"
                class="field-input"
              >
                <option
                  :value="null"
                  disabled
                >
                  请选择作品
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
              <label class="field-label">{{ form.mode === 'batch' ? '起始镜头序号' : '镜头序号' }} <span class="required-mark">*</span></label>
              <input
                v-model.number="form.start_episode_number"
                type="number"
                min="1"
                class="field-input"
                placeholder="1"
              >
            </div>
          </div>

          <div class="card-footer form-control">
            <label class="field-label">镜头通用描述</label>
            <input
              v-model="form.description"
              type="text"
              class="field-input"
              placeholder="可选，例如：发布会主视觉段落、产品特写段落"
            >
          </div>
        </div>

        <div
          v-if="form.mode === 'single'"
          class="card-block"
        >
          <div class="card-top">
            <div>
              <h2 class="card-title">
                镜头内容
              </h2>
              <p class="card-desc">
                直接填你已经准备好的视频提示词，不再经过 AI 改写或提示词模板。
              </p>
            </div>
          </div>

          <div class="card-meta form-grid two-columns">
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
                :placeholder="`默认：镜头 ${form.start_episode_number || 1}`"
              >
            </div>
          </div>

          <div class="card-footer form-control">
            <label class="field-label">视频提示词 <span class="required-mark">*</span></label>
            <textarea
              v-model="form.original_topic"
              class="field-input field-textarea"
              :class="{ 'field-error': errors.original_topic }"
              :placeholder="promptPlaceholder"
            />
            <p
              v-if="errors.original_topic"
              class="error-text"
            >
              {{ errors.original_topic }}
            </p>
          </div>
        </div>

        <div
          v-else
          class="card-block"
        >
          <div class="card-top">
            <div>
              <h2 class="card-title">
                批量镜头
              </h2>
              <p class="card-desc">
                每个镜头一条提示词，系统按顺序创建脚本分镜。
              </p>
            </div>
            <button
              type="button"
              class="secondary-action"
              @click="addBatchShot"
            >
              新增镜头
            </button>
          </div>

          <div class="batch-list">
            <article
              v-for="(shot, index) in form.batch_shots"
              :key="shot.key"
              class="batch-item"
            >
              <div class="card-top batch-item-top">
                <div>
                  <h3 class="batch-title">
                    镜头 {{ getShotNumber(index) || '-' }}
                  </h3>
                </div>
                <button
                  type="button"
                  class="ghost-action"
                  :disabled="form.batch_shots.length <= 1"
                  @click="removeBatchShot(index)"
                >
                  删除
                </button>
              </div>

              <div class="card-meta form-grid two-columns">
                <div class="form-control">
                  <label class="field-label">镜头标题 <span class="required-mark">*</span></label>
                  <input
                    v-model="shot.episode_title"
                    type="text"
                    class="field-input"
                    placeholder="例如：产品特写"
                  >
                </div>
                <div class="form-control">
                  <label class="field-label">镜头名称</label>
                  <input
                    v-model="shot.name"
                    type="text"
                    class="field-input"
                    :placeholder="`默认：镜头 ${getShotNumber(index) || index + 1}`"
                  >
                </div>
              </div>

              <div class="card-footer form-control">
                <label class="field-label">视频提示词 <span class="required-mark">*</span></label>
                <textarea
                  v-model="shot.original_topic"
                  class="field-input batch-textarea"
                  placeholder="把这一镜头的视频生成提示词粘贴到这里。"
                />
              </div>
            </article>
          </div>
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
            <span>{{ submitLabel }}</span>
          </button>
        </div>
      </form>
    </div>
  </div>
</template>

<script>
import { mapActions, mapState } from 'vuex';

const createBatchShot = () => ({
  key: `${Date.now()}-${Math.random().toString(16).slice(2)}`,
  episode_title: '',
  name: '',
  original_topic: '',
});

export default {
  name: 'ProjectCreate',
  data() {
    return {
      form: {
        mode: 'single',
        series: null,
        start_episode_number: 1,
        episode_title: '',
        name: '',
        description: '',
        original_topic: '',
        batch_shots: [createBatchShot()],
      },
      errors: {
        original_topic: '',
      },
      submitting: false,
    };
  },
  computed: {
    ...mapState('projects', ['seriesList']),
    submitLabel() {
      if (this.submitting) {
        return this.form.mode === 'batch' ? '批量创建中...' : '创建中...';
      }
      return this.form.mode === 'batch' ? '批量创建镜头' : '创建镜头';
    },
    promptPlaceholder() {
      return '把这一镜头的视频生成提示词粘贴到这里。可先写变量占位，例如 {{ brand_name }}、{{ product_image }}。';
    },
  },
  watch: {
    'form.series': {
      async handler(newValue, oldValue) {
        if (newValue && newValue !== oldValue) {
          await this.applyNextShotNumber();
        }
      },
    },
  },
  async created() {
    if (this.$route.query.mode === 'batch') {
      this.form.mode = 'batch';
    }
    await this.fetchSeries();
    if (this.$route.query.series_id) {
      this.form.series = this.$route.query.series_id;
    }
    await this.applyNextShotNumber();
  },
  methods: {
    ...mapActions('projects', ['createProject', 'batchCreateProjects', 'fetchSeries', 'fetchSeriesDetail']),
    switchMode(mode) {
      this.form.mode = mode;
      this.errors = { original_topic: '' };
    },
    getLatestShot(shots = []) {
      return [...shots].sort((left, right) => {
        const leftOrder = left.sort_order || left.episode_number || 0;
        const rightOrder = right.sort_order || right.episode_number || 0;
        return rightOrder - leftOrder;
      })[0] || null;
    },
    async applyNextShotNumber() {
      if (!this.form.series) {
        this.form.start_episode_number = 1;
        return;
      }
      const series = await this.fetchSeriesDetail(this.form.series);
      const latestShot = this.getLatestShot(series?.episodes || []);
      this.form.start_episode_number = latestShot
        ? ((latestShot.episode_number || latestShot.sort_order || 0) + 1)
        : 1;
    },
    addBatchShot() {
      this.form.batch_shots.push(createBatchShot());
    },
    removeBatchShot(index) {
      if (this.form.batch_shots.length <= 1) {
        return;
      }
      this.form.batch_shots.splice(index, 1);
    },
    getShotNumber(index) {
      const start = Number(this.form.start_episode_number) || 0;
      return start ? start + index : null;
    },
    validateForm() {
      this.errors = { original_topic: '' };
      if (!this.form.series) {
        this.$message.error('请选择所属作品');
        return false;
      }
      if (!this.form.start_episode_number || this.form.start_episode_number < 1) {
        this.$message.error('请输入有效的镜头序号');
        return false;
      }
      if (this.form.mode === 'single') {
        if (!this.form.episode_title.trim()) {
          this.$message.error('请输入镜头标题');
          return false;
        }
        if (!this.form.original_topic.trim()) {
          this.errors.original_topic = '请输入视频提示词';
          return false;
        }
        return true;
      }
      const invalid = this.form.batch_shots.some((shot) => !shot.episode_title.trim() || !shot.original_topic.trim());
      if (invalid) {
        this.$message.error('请补全每个镜头的标题和视频提示词');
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
        if (this.form.mode === 'batch') {
          const response = await this.batchCreateProjects({
            series: this.form.series,
            description: this.form.description.trim(),
            start_episode_number: this.form.start_episode_number,
            episodes: this.form.batch_shots.map((shot, index) => ({
              episode_title: shot.episode_title.trim(),
              name: shot.name.trim() || `镜头 ${this.getShotNumber(index)}`,
              original_topic: shot.original_topic.trim(),
            })),
          });
          this.$message.success(`已创建 ${response.count || response.results?.length || 0} 个镜头`);
          this.goBack();
          return;
        }

        const shotNumber = this.form.start_episode_number;
        const project = await this.createProject({
          series: this.form.series,
          episode_number: shotNumber,
          episode_title: this.form.episode_title.trim(),
          name: this.form.name.trim() || `镜头 ${shotNumber}`,
          description: this.form.description.trim(),
          original_topic: this.form.original_topic.trim(),
          sort_order: shotNumber,
        });
        this.$router.push({ name: 'ProjectDetail', params: { id: project.id } });
      } catch (error) {
        const errorMsg = error.response?.data?.message || error.response?.data?.detail || error.message || '创建镜头失败';
        await this.$alert(errorMsg, '创建失败', { tone: 'error' });
      } finally {
        this.submitting = false;
      }
    },
    goBack() {
      if (this.form.series) {
        this.$router.push({ name: 'SeriesDetail', params: { id: this.form.series } });
        return;
      }
      this.$router.push({ name: 'SeriesList' });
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

.back-link,
.ghost-action,
.ghost-link {
  border: none;
  background: transparent;
  color: #64748b;
  cursor: pointer;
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

.page-subtitle,
.card-desc {
  font-size: 0.95rem;
  color: #64748b;
  margin: 0;
}

.form-layout {
  max-width: 1120px;
}

.form-body {
  display: flex;
  flex-direction: column;
  gap: 1.25rem;
  padding: 0.75rem;
}

.card-block {
  background: linear-gradient(90deg, rgba(20, 184, 166, 0.7) 0%, rgba(14, 165, 233, 0.7) 100%) 0 0 / 100% 3px no-repeat,
    rgba(255, 255, 255, 0.92);
  border-radius: 18px;
  border: 1px solid rgba(148, 163, 184, 0.2);
  box-shadow: 0 16px 32px rgba(15, 23, 42, 0.08);
  padding: 1.25rem;
}

.layout-shell.theme-dark .card-block {
  background: linear-gradient(90deg, rgba(94, 234, 212, 0.5) 0%, rgba(56, 189, 248, 0.5) 100%) 0 0 / 100% 3px no-repeat,
    rgba(15, 23, 42, 0.92);
  border-color: rgba(148, 163, 184, 0.2);
}

.card-top,
.card-meta,
.card-footer {
  display: flex;
  gap: 1rem;
}

.card-top {
  justify-content: space-between;
  align-items: flex-start;
}

.card-meta,
.card-footer {
  margin-top: 1rem;
}

.card-title,
.batch-title {
  margin: 0;
  font-size: 1.1rem;
  font-weight: 600;
  color: #0f172a;
}

.layout-shell.theme-dark .card-title,
.layout-shell.theme-dark .batch-title {
  color: #e2e8f0;
}

.mode-switch {
  display: inline-flex;
  flex-wrap: wrap;
  gap: 0.75rem;
}

.mode-option,
.secondary-action,
.primary-action {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 0.5rem;
  padding: 0.75rem 1.5rem;
  border-radius: 999px;
  background: #ffffff;
  color: #0f172a;
  border: 1px solid rgba(15, 23, 42, 0.12);
  font-weight: 500;
  cursor: pointer;
  transition: all 0.2s ease;
}

.layout-shell.theme-dark .mode-option,
.layout-shell.theme-dark .secondary-action,
.layout-shell.theme-dark .primary-action {
  background: rgba(15, 23, 42, 0.9);
  border-color: rgba(148, 163, 184, 0.25);
  color: #e2e8f0;
}

.mode-option.active,
.mode-option:hover,
.secondary-action:hover,
.primary-action:hover {
  border-color: rgba(20, 184, 166, 0.6);
  box-shadow: 0 12px 24px rgba(20, 184, 166, 0.18);
  transform: translateY(-1px);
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
  gap: 0.5rem;
}

.field-label {
  font-size: 0.9rem;
  font-weight: 600;
  color: #334155;
}

.layout-shell.theme-dark .field-label {
  color: #e2e8f0;
}

.required-mark {
  color: #ef4444;
}

.field-input {
  width: 100%;
  padding: 0.875rem 1rem;
  border: 1px solid rgba(148, 163, 184, 0.35);
  border-radius: 14px;
  font-size: 0.95rem;
  background: rgba(255, 255, 255, 0.9);
  transition: all 0.2s ease;
  outline: none;
}

.layout-shell.theme-dark .field-input {
  background: rgba(15, 23, 42, 0.9);
  border-color: rgba(148, 163, 184, 0.25);
  color: #e2e8f0;
}

.field-input:focus {
  border-color: rgba(20, 184, 166, 0.6);
  box-shadow: 0 0 0 3px rgba(20, 184, 166, 0.18);
}

.field-textarea {
  min-height: 240px;
  resize: vertical;
}

.batch-textarea {
  min-height: 140px;
  resize: vertical;
}

.field-error {
  border-color: rgba(239, 68, 68, 0.6);
}

.error-text {
  margin: 0;
  color: #ef4444;
  font-size: 0.85rem;
}

.batch-list {
  display: grid;
  gap: 1rem;
  margin-top: 1rem;
}

.batch-item {
  padding: 1rem 0 0;
  border-top: 1px dashed rgba(148, 163, 184, 0.28);
}

.batch-item:first-child {
  padding-top: 0;
  border-top: none;
}

.batch-item-top {
  align-items: center;
}

.submit-bar {
  display: flex;
  justify-content: flex-end;
  align-items: center;
  gap: 1rem;
}

@media (max-width: 768px) {
  .page-shell {
    padding: 2rem 1.5rem;
  }

  .two-columns {
    grid-template-columns: 1fr;
  }

  .submit-bar,
  .card-top {
    flex-direction: column;
    align-items: stretch;
  }

  .primary-action,
  .secondary-action,
  .mode-option {
    width: 100%;
  }
}
</style>
