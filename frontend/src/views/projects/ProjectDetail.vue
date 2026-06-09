<template>
  <div class="shot-workbench">
    <LoadingContainer :loading="loading">
      <div v-if="project" class="workbench-grid">
        <section class="shot-panel main-panel">
          <div class="card-top">
            <div>
              <button class="back-link" @click="goBack">← 返回脚本分镜</button>
              <h1 class="page-title">{{ shotTitle }}</h1>
              <p class="page-subtitle">{{ project.series_name || '企业宣传活动视频' }}</p>
            </div>
            <span class="status-pill">{{ project.status_display || '草稿' }}</span>
          </div>

          <div class="card-meta shot-meta">
            <div class="meta-item">
              <span class="meta-label">镜头编号</span>
              <span class="meta-value">镜头 {{ project.episode_number || project.sort_order || 1 }}</span>
            </div>
            <div class="meta-item">
              <span class="meta-label">已绑定资产</span>
              <span class="meta-value">{{ selectedAssets.length }}</span>
            </div>
            <div class="meta-item">
              <span class="meta-label">生成时长</span>
              <span class="meta-value">{{ duration }} 秒</span>
            </div>
          </div>

          <div class="global-prompt-block">
            <label class="field-label">全局提示词</label>
            <textarea
              v-model="scriptPromptOutput"
              class="prompt-input global-prompt-input"
              placeholder="填写你自己的总提示词，发送时会和下面所有分段脚本一起拼接。"
            />
          </div>

          <div class="segment-head">
            <label class="field-label">脚本分段</label>
            <div class="segment-head-actions">
              <label class="count-control">
                <span>脚本框数量</span>
                <input
                  v-model.number="targetSegmentCount"
                  type="number"
                  min="1"
                  max="50"
                  @keyup.enter="applySegmentCount"
                >
              </label>
              <button class="secondary-action" type="button" @click="applySegmentCount">应用</button>
              <button class="secondary-action" type="button" @click="addSegment">+ 新增分段</button>
            </div>
          </div>

          <div class="segment-list">
            <article
              v-for="(segment, index) in scriptSegments"
              :key="segment.id"
              class="segment-card"
              :class="{ active: segment.id === activeSegmentId }"
              @click="setActiveSegment(segment.id)"
            >
              <div class="segment-card-top">
                <strong>分段 F{{ index + 1 }}</strong>
                <div class="segment-actions">
                  <button
                    class="ghost-action danger"
                    type="button"
                    @click.stop="removeSegment(segment.id)"
                  >
                    删除
                  </button>
                </div>
              </div>

              <textarea
                v-model="segment.prompt"
                class="prompt-input segment-input"
                placeholder="请输入该分段的脚本提示词..."
                @focus="setActiveSegment(segment.id)"
              />

            </article>
          </div>

          <div class="control-row">
            <label class="control-field">
              <span>时长</span>
              <input v-model.number="duration" type="number" min="1" max="30">
            </label>
            <label class="control-field">
              <span>画幅</span>
              <select v-model="aspectRatio">
                <option value="16:9">16:9 横屏</option>
                <option value="9:16">9:16 竖屏</option>
                <option value="1:1">1:1 方形</option>
              </select>
            </label>
          </div>

          <div class="resolved-preview">
            <div class="preview-title">完整视频提示词</div>
            <pre>{{ combinedResolvedPrompt || '暂无可用内容' }}</pre>
          </div>

          <div class="card-footer">
            <button class="secondary-action" :disabled="saving" @click="saveShot">
              {{ saving ? '保存中...' : '保存镜头' }}
            </button>
            <button class="primary-action" :disabled="generating || !canGenerateVideo || hasPendingVideoTask" @click="generateVideo">
              <span v-if="generating" class="loading loading-spinner loading-sm" />
              <span>{{ generating ? '提交中...' : (hasPendingVideoTask ? '后台生成中' : '生成视频') }}</span>
            </button>
          </div>
        </section>

        <aside class="shot-panel asset-panel">
          <div class="card-top">
            <div>
              <h2 class="card-title with-indicator">
                <span>资产变量</span>
                <span v-if="hasActiveSegmentImageSelections" class="selection-indicator" aria-label="当前已选择图片"></span>
              </h2>
              <p class="card-desc">选择资产后可插入变量；图片资产会作为图生视频参考图发送，最多 7 张。</p>
            </div>
          </div>

          <div v-if="availableAssets.length === 0" class="empty-state">
            <div class="empty-hero">暂无可用资产</div>
            <p class="empty-hint">先到资产管理添加品牌、产品、场景图片或文字变量。</p>
            <button class="secondary-action" @click="$router.push({ name: 'AssetList' })">去资产管理</button>
          </div>

          <div v-else class="asset-list">
            <section
              v-for="folder in assetFolders"
              :key="folder.name"
              class="asset-folder"
            >
              <button
                type="button"
                class="asset-folder-toggle"
                @click="toggleAssetFolder(folder.name)"
              >
                <span class="asset-folder-name">
                  <span>{{ isAssetFolderOpen(folder.name) ? '▾' : '▸' }} {{ folder.name }}</span>
                  <span
                    v-if="folderHasSelectedImages(folder)"
                    class="selection-indicator inline-indicator"
                    aria-label="当前栏目已选择图片"
                  ></span>
                </span>
                <span class="asset-folder-count">{{ folder.assets.length }} 项</span>
              </button>

              <div v-if="isAssetFolderOpen(folder.name)" class="asset-folder-body">
                <article
                  v-for="asset in folder.assets"
                  :key="asset.id"
                  class="asset-card"
                  :class="{ active: activeSegmentAssetIds.includes(asset.id), 'is-image': asset.variable_type === 'image' }"
                >
                  <label class="asset-check">
                    <input
                      type="checkbox"
                      :checked="activeSegmentAssetIds.includes(asset.id)"
                      @change="toggleAsset(asset)"
                    >
                    <span>{{ asset.key }}</span>
                  </label>

                  <button
                    v-if="asset.variable_type === 'image' && asset.image_url"
                    type="button"
                    class="asset-thumb-button"
                    @click="toggleAsset(asset)"
                  >
                    <img
                      :src="asset.image_url"
                      :alt="asset.key"
                      class="asset-thumb"
                    >
                  </button>

                  <p class="asset-desc">{{ asset.description || asset.variable_type_display }}</p>

                  <button class="ghost-action" @click="insertVariable(asset)">
                    插入 {{ variableToken(asset) }}
                  </button>
                </article>
              </div>
            </section>
          </div>
        </aside>

        <section class="shot-panel result-panel">
          <div class="card-top">
            <div>
              <h2 class="card-title">生成结果</h2>
              <p class="card-desc">当前镜头的视频会保存在这个镜头下。</p>
            </div>
          </div>

          <div v-if="hasPendingVideoTask" class="task-status-banner">
            <div>
              <div class="task-status-title">视频后台生成中</div>
              <p class="task-status-text">任务 ID：{{ videoTaskId }}</p>
            </div>
            <span class="task-status-pill">{{ videoTaskStatusDisplay }}</span>
          </div>

          <div v-else-if="hasFailedVideoTask" class="task-status-banner failed">
            <div>
              <div class="task-status-title">视频生成失败</div>
              <p class="task-status-text">任务 ID：{{ videoTaskId }}</p>
            </div>
            <span class="task-status-pill">失败</span>
          </div>

          <div v-if="generatedVideos.length === 0" class="empty-state compact">
            <div class="empty-hero">还没有视频</div>
            <p class="empty-hint">填写提示词并点击生成视频。</p>
          </div>

          <div v-else class="video-grid">
            <article v-for="(video, index) in generatedVideos" :key="video.generated_id || `${video.url}-${index}`" class="video-card">
              <video v-if="video.url" :src="video.url" controls />
              <div class="video-meta">
                <span>结果 {{ index + 1 }}</span>
                <a v-if="video.url" :href="video.url" target="_blank" rel="noreferrer">打开视频</a>
              </div>
            </article>
          </div>
        </section>
      </div>
    </LoadingContainer>
  </div>
</template>

<script>
import { mapActions } from 'vuex';
import aiAPI from '@/api/ai';
import projectsAPI from '@/api/projects';
import LoadingContainer from '@/components/common/LoadingContainer.vue';

const formatAssetValue = (asset) => {
  if (!asset) return '';
  if (asset.variable_type === 'image') {
    return asset.description || asset.key;
  }
  const value = asset.typed_value ?? asset.value ?? '';
  if (typeof value === 'object') {
    return JSON.stringify(value);
  }
  return String(value);
};

const createSegment = (seed = {}) => ({
  id: seed.id || `seg_${Date.now()}_${Math.random().toString(36).slice(2, 8)}`,
  prompt: seed.prompt || '',
  selectedAssetIds: Array.isArray(seed.selectedAssetIds) ? [...seed.selectedAssetIds] : [],
  generatedImage: seed.generatedImage || null,
  generatingImage: false,
});

const TASK_POLL_INTERVAL_MS = 30000;
const IMAGE_TASK_MAX_ATTEMPTS = 12;
const VIDEO_STAGE_REFRESH_INTERVAL_MS = 60000;
const PUBLIC_VIDEO_ASSET_ORIGIN = process.env.VUE_APP_PUBLIC_VIDEO_ASSET_ORIGIN || '';

export default {
  name: 'ProjectDetail',
  components: { LoadingContainer },
  data() {
    return {
      loading: false,
      saving: false,
      generating: false,
      project: null,
      stages: [],
      availableAssets: [],
      scriptSegments: [],
      scriptPromptOutput: '',
      targetSegmentCount: 1,
      activeSegmentId: null,
      segmentAssetPickerOpenId: null,
      segmentAssetGroupState: {},
      assetFolderState: {},
      duration: 6,
      aspectRatio: '9:16',
      generatedVideos: [],
      videoTaskId: '',
      videoTaskStatus: '',
      videoStageRefreshTimer: null,
    };
  },
  computed: {
    shotTitle() {
      return this.project?.episode_title || this.project?.name || '未命名镜头';
    },
    activeSegment() {
      return this.scriptSegments.find((segment) => segment.id === this.activeSegmentId) || null;
    },
    activeSegmentAssetIds() {
      return this.activeSegment?.selectedAssetIds || [];
    },
    selectedAssets() {
      return this.availableAssets.filter((asset) => this.activeSegmentAssetIds.includes(asset.id));
    },
    activeSegmentImageAssets() {
      return this.getSelectedImageAssets(this.activeSegment);
    },
    hasActiveSegmentImageSelections() {
      return this.activeSegmentImageAssets.length > 0;
    },
    imageAssetOptions() {
      return this.availableAssets.filter((asset) => asset.variable_type === 'image' && asset.image_url);
    },
    imageAssetGroups() {
      const map = {};
      this.imageAssetOptions.forEach((asset) => {
        const groupName = this.assetFolderName(asset);
        if (!map[groupName]) {
          map[groupName] = [];
        }
        map[groupName].push(asset);
      });

      return Object.keys(map)
        .sort((a, b) => a.localeCompare(b, 'zh-Hans-CN'))
        .map((groupName) => ({
          name: groupName,
          assets: map[groupName],
        }));
    },
    assetFolders() {
      const map = {};
      this.availableAssets.forEach((asset) => {
        const folderName = this.assetFolderName(asset);
        if (!map[folderName]) {
          map[folderName] = [];
        }
        map[folderName].push(asset);
      });

      return Object.keys(map)
        .sort((a, b) => a.localeCompare(b, 'zh-Hans-CN'))
        .map((folderName) => ({
          name: folderName,
          assets: map[folderName].sort((a, b) => String(a.key || '').localeCompare(String(b.key || ''), 'zh-Hans-CN')),
        }));
    },
    combinedResolvedPrompt() {
      return this.buildCombinedResolvedPrompt();
    },
    generatedSegmentImageUrls() {
      return this.scriptSegments
        .map((segment) => segment.generatedImage?.url)
        .filter(Boolean);
    },
    videoReferenceImages() {
      return this.buildVideoReferenceImages();
    },
    videoReferenceImageUrls() {
      return this.videoReferenceImages.map((item) => item.url);
    },
    hasPendingVideoTask() {
      const status = String(this.videoTaskStatus || '').toLowerCase();
      return Boolean(
        this.videoTaskId
        && ['queued', 'pending', 'processing', 'running', 'generating', 'in_queue'].includes(status),
      );
    },
    hasFailedVideoTask() {
      const status = String(this.videoTaskStatus || '').toLowerCase();
      return Boolean(this.videoTaskId && ['failed', 'error', 'cancelled', 'canceled'].includes(status));
    },
    videoTaskStatusDisplay() {
      const status = String(this.videoTaskStatus || '').toLowerCase();
      const map = {
        queued: '排队中',
        pending: '排队中',
        in_queue: '排队中',
        processing: '生成中',
        running: '生成中',
        generating: '生成中',
        completed: '已完成',
        success: '已完成',
        succeeded: '已完成',
        failed: '失败',
        error: '失败',
      };
      return map[status] || status || '生成中';
    },
    canGenerateVideo() {
      const hasPrompt = Boolean(this.buildCombinedRawPrompt().trim());
      return hasPrompt && this.videoReferenceImageUrls.length > 0;
    },
  },
  created() {
    this.fetchData();
  },
  beforeDestroy() {
    this.stopVideoStageRefresh();
  },
  methods: {
    ...mapActions('projects', ['fetchProject', 'fetchProjectStages', 'updateProject', 'updateStageData']),
    async fetchData() {
      this.loading = true;
      try {
        const projectId = this.$route.params.id;
        this.project = await this.fetchProject(projectId);
        this.stages = await this.fetchProjectStages(projectId);
        this.duration = Number(this.project.video_duration || 6);
        this.hydrateShotSegments();
        const assetsResponse = await projectsAPI.getAvailableAssets(projectId);
        this.availableAssets = assetsResponse.results || assetsResponse || [];
        this.ensureAssetFolderState();
        this.hydrateMissingSegmentAssets();
        this.hydrateGeneratedVideos();
      } catch (error) {
        console.error('操作失败:', error);
        this.$message.error('操作失败，请稍后重试');
      } finally {
        this.loading = false;
      }
    },
    hydrateShotSegments() {
      const videoStage = (this.project?.stages || []).find((item) => item.stage_type === 'video_generation');
      const segmentSeeds = videoStage?.input_data?.shot_segments || [];
      const legacyPromptOutputs = [...new Set(
        segmentSeeds
          .map((seed) => String(seed?.prompt_output || seed?.promptOutput || '').trim())
          .filter(Boolean),
      )];
      this.scriptPromptOutput = videoStage?.input_data?.prompt_output
        || videoStage?.input_data?.script_prompt_output
        || legacyPromptOutputs.join('\n\n');
      if (Array.isArray(segmentSeeds) && segmentSeeds.length) {
        this.scriptSegments = segmentSeeds.map((seed) => createSegment({
          id: seed.id,
          prompt: seed.prompt || '',
          selectedAssetIds: seed.selected_asset_ids || [],
          generatedImage: seed.generated_image || null,
        }));
      } else {
        const sourceText = this.project?.original_topic || '';
        const splitSegments = this.splitScriptToSegments(sourceText);
        this.scriptSegments = splitSegments.map((prompt) => createSegment({ prompt }));
      }

      if (!this.scriptSegments.length) {
        this.scriptSegments = [createSegment()];
      }
      this.syncTargetSegmentCount();
      this.activeSegmentId = this.scriptSegments[0]?.id || null;
    },
    hydrateMissingSegmentAssets() {
      const fallbackAssetIds = (this.project?.asset_bindings || [])
        .map((binding) => binding.asset?.id)
        .filter(Boolean);
      if (!fallbackAssetIds.length) return;

      this.scriptSegments = this.scriptSegments.map((segment) => {
        if (Array.isArray(segment.selectedAssetIds) && segment.selectedAssetIds.length) {
          return segment;
        }
        return {
          ...segment,
          selectedAssetIds: [...fallbackAssetIds],
        };
      });
    },
    splitScriptToSegments(sourceText) {
      const text = String(sourceText || '').trim();
      if (!text) return [''];
      const parts = text
        .split(/(?=^\s*F\d+\s*$)/m)
        .map((item) => item.trim())
        .filter(Boolean);
      return parts.length ? parts : [text];
    },
    hydrateGeneratedVideos() {
      const stageCollections = [this.stages, this.project?.stages].filter(Array.isArray);
      let stage = null;
      for (const collection of stageCollections) {
        stage = collection.find((item) => item.stage_type === 'video_generation');
        if (stage) break;
      }

      const outputData = stage?.output_data || {};
      this.videoTaskId = this.extractVideoTaskId(outputData);
      this.videoTaskStatus = this.normalizeVideoTaskStatus(outputData) || String(stage?.status || '').toLowerCase();

      let videos = outputData?.videos || outputData?.data || outputData?.response?.data || [];
      if (!videos.length) {
        const storyboardStage = this.stages.find((item) => item.stage_type === 'storyboard');
        const storyboards = storyboardStage?.domain_data?.storyboards || [];
        videos = storyboards.reduce((acc, storyboard) => {
          const stageVideos = storyboard?.video_generation?.videos || [];
          if (Array.isArray(stageVideos) && stageVideos.length) {
            acc.push(...stageVideos);
          }
          return acc;
        }, []);
      }

      this.generatedVideos = this.normalizeVideos(videos);
      if (this.generatedVideos.length && !this.videoTaskStatus) {
        this.videoTaskStatus = 'completed';
      }
      this.syncVideoStageRefresh();
    },
    setActiveSegment(segmentId) {
      this.activeSegmentId = segmentId;
    },
    toggleSegmentAssetPicker(segmentId) {
      this.activeSegmentId = segmentId;
      const nextOpenId = this.segmentAssetPickerOpenId === segmentId ? null : segmentId;
      this.segmentAssetPickerOpenId = nextOpenId;
      if (nextOpenId) {
        this.ensureSegmentAssetGroupState(nextOpenId);
      }
    },
    ensureSegmentAssetGroupState(segmentId) {
      if (!segmentId) return;
      const current = this.segmentAssetGroupState[segmentId] || {};
      const next = { ...current };
      this.imageAssetGroups.forEach((group, index) => {
        if (typeof next[group.name] !== 'boolean') {
          next[group.name] = index === 0;
        }
      });
      this.$set(this.segmentAssetGroupState, segmentId, next);
    },
    toggleSegmentAssetGroup(segmentId, groupName) {
      if (!segmentId || !groupName) return;
      this.ensureSegmentAssetGroupState(segmentId);
      const state = this.segmentAssetGroupState[segmentId] || {};
      this.$set(this.segmentAssetGroupState, segmentId, {
        ...state,
        [groupName]: !state[groupName],
      });
    },
    isSegmentAssetGroupExpanded(segmentId, groupName) {
      const state = this.segmentAssetGroupState[segmentId];
      if (!state || typeof state[groupName] !== 'boolean') {
        return false;
      }
      return state[groupName];
    },
    getSegmentById(segmentId) {
      return this.scriptSegments.find((segment) => segment.id === segmentId) || null;
    },
    toggleSegmentAsset(segmentId, assetId) {
      const segment = this.getSegmentById(segmentId);
      if (!segment) return;
      const currentIds = Array.isArray(segment.selectedAssetIds) ? segment.selectedAssetIds : [];
      segment.selectedAssetIds = currentIds.includes(assetId)
        ? currentIds.filter((id) => id !== assetId)
        : [...currentIds, assetId];
      this.activeSegmentId = segmentId;
    },
    removeSegmentAsset(segmentId, assetId) {
      const segment = this.getSegmentById(segmentId);
      if (!segment) return;
      const currentIds = Array.isArray(segment.selectedAssetIds) ? segment.selectedAssetIds : [];
      if (!currentIds.includes(assetId)) return;
      segment.selectedAssetIds = currentIds.filter((id) => id !== assetId);
      this.activeSegmentId = segmentId;
    },
    getSelectedImageAssets(segment) {
      if (!segment) return [];
      const selectedIds = Array.isArray(segment.selectedAssetIds) ? [...new Set(segment.selectedAssetIds)] : [];
      if (!selectedIds.length) return [];
      const selectedIdSet = new Set(selectedIds);
      return this.imageAssetGroups
        .flatMap((group) => group.assets)
        .filter((asset) => selectedIdSet.has(asset.id) && asset.variable_type === 'image' && asset.image_url);
    },
    folderHasSelectedImages(folder) {
      if (!folder || !Array.isArray(folder.assets) || !folder.assets.length) return false;
      const activeIds = new Set(this.activeSegmentAssetIds);
      return folder.assets.some((asset) => (
        asset.variable_type === 'image'
        && Boolean(asset.image_url)
        && activeIds.has(asset.id)
      ));
    },
    buildSegmentSelectedImages(segment) {
      return this.getSelectedImageAssets(segment).map((asset) => ({
        id: asset.id,
        key: asset.key || '',
        group: asset.group || '',
        image_url: asset.image_url || '',
        description: asset.description || '',
      }));
    },
    resolvePromptText(text, selectedAssets = []) {
      let output = String(text || '');
      selectedAssets.forEach((asset) => {
        const tokenPattern = new RegExp(`{{\\s*${this.escapeRegExp(asset.key)}\\s*}}`, 'g');
        output = output.replace(tokenPattern, formatAssetValue(asset));
      });
      return output.trim();
    },
    buildSegmentRawPrompt(segment) {
      if (!segment) return '';
      return String(segment.prompt || '').trim();
    },
    buildCombinedResolvedPrompt() {
      const parts = [];
      const globalPrompt = String(this.scriptPromptOutput || '').trim();
      if (globalPrompt) {
        parts.push(globalPrompt);
      }

      this.scriptSegments.forEach((segment, index) => {
        const resolved = this.resolvePromptForSegment(segment);
        if (!resolved) return;
        parts.push(`F${index + 1}\n${resolved}`);
      });

      return parts.join('\n\n');
    },
    buildCombinedRawPrompt() {
      const parts = [];
      const globalPrompt = String(this.scriptPromptOutput || '').trim();
      if (globalPrompt) {
        parts.push(globalPrompt);
      }

      this.scriptSegments.forEach((segment, index) => {
        const segmentPrompt = this.buildSegmentRawPrompt(segment);
        if (!segmentPrompt) return;
        parts.push(`F${index + 1}\n${segmentPrompt}`);
      });

      return parts.join('\n\n');
    },
    addSegment() {
      const newSegment = createSegment();
      this.scriptSegments.push(newSegment);
      this.syncTargetSegmentCount();
      this.activeSegmentId = newSegment.id;
    },
    removeSegment(segmentId) {
      if (this.scriptSegments.length <= 1) {
        this.$message.warning('至少保留一个脚本分段');
        return;
      }
      const removedIndex = this.scriptSegments.findIndex((segment) => segment.id === segmentId);
      if (removedIndex === -1) return;
      this.scriptSegments.splice(removedIndex, 1);
      this.syncTargetSegmentCount();
      if (this.activeSegmentId === segmentId) {
        const fallback = this.scriptSegments[Math.max(0, removedIndex - 1)] || this.scriptSegments[0];
        this.activeSegmentId = fallback?.id || null;
      }
      if (this.segmentAssetPickerOpenId === segmentId) {
        this.segmentAssetPickerOpenId = null;
      }
      if (this.segmentAssetGroupState[segmentId]) {
        this.$delete(this.segmentAssetGroupState, segmentId);
      }
    },
    syncTargetSegmentCount() {
      this.targetSegmentCount = this.scriptSegments.length || 1;
    },
    normalizeSegmentCount(value) {
      const parsed = Number.parseInt(value, 10);
      if (Number.isNaN(parsed)) return null;
      return Math.min(50, Math.max(1, parsed));
    },
    applySegmentCount() {
      const targetCount = this.normalizeSegmentCount(this.targetSegmentCount);
      if (!targetCount) {
        this.$message.warning('请输入有效的脚本框数量（1-50）');
        this.syncTargetSegmentCount();
        return;
      }

      const currentCount = this.scriptSegments.length;
      if (targetCount === currentCount) {
        this.syncTargetSegmentCount();
        return;
      }

      if (targetCount > currentCount) {
        const addingCount = targetCount - currentCount;
        for (let index = 0; index < addingCount; index += 1) {
          this.scriptSegments.push(createSegment());
        }
      } else {
        const removedSegments = this.scriptSegments.splice(targetCount);
        const activeRemoved = removedSegments.some((segment) => segment.id === this.activeSegmentId);
        if (activeRemoved) {
          this.activeSegmentId = this.scriptSegments[targetCount - 1]?.id || this.scriptSegments[0]?.id || null;
        }
      }

      this.syncTargetSegmentCount();
      this.$message.success('脚本框数量已更新');
    },
    variableToken(asset) {
      return `{{ ${asset.key} }}`;
    },
    assetFolderName(asset) {
      return (asset?.group || '未分组').trim() || '未分组';
    },
    ensureAssetFolderState() {
      const next = { ...this.assetFolderState };
      this.assetFolders.forEach((folder, index) => {
        if (typeof next[folder.name] !== 'boolean') {
          next[folder.name] = index === 0;
        }
      });
      this.assetFolderState = next;
    },
    toggleAssetFolder(folderName) {
      this.$set(this.assetFolderState, folderName, !this.isAssetFolderOpen(folderName));
    },
    isAssetFolderOpen(folderName) {
      return this.assetFolderState[folderName] === true;
    },
    resolvePromptForSegment(segment) {
      if (!segment) return '';
      const selectedAssets = this.availableAssets.filter(
        (asset) => (segment.selectedAssetIds || []).includes(asset.id),
      );
      return this.resolvePromptText(segment.prompt, selectedAssets);
    },
    buildVideoReferenceImages() {
      const references = [];
      const seenUrls = new Set();

      this.scriptSegments.forEach((segment, index) => {
        const segmentLabel = `F${index + 1}`;
        const segmentAssets = this.getSelectedImageAssets(segment);
        segmentAssets.forEach((asset) => {
          const normalizedUrl = String(asset.image_url || '').trim();
          if (!normalizedUrl || seenUrls.has(normalizedUrl)) {
            return;
          }
          seenUrls.add(normalizedUrl);
          references.push({
            url: normalizedUrl,
            kind: 'asset',
            segmentIndex: index,
            segmentLabel,
            label: `${segmentLabel} 资产图：${asset.key || asset.description || '未命名资产'}`,
            assetKey: asset.key || asset.description || '',
          });
        });
      });

      return references;
    },
    publicVideoAssetUrl(value) {
      const raw = String(value || '').trim();
      if (!raw) return '';
      const publicOrigin = PUBLIC_VIDEO_ASSET_ORIGIN.replace(/\/+$/, '');

      if (/^https?:\/\//i.test(raw)) {
        try {
          const parsed = new URL(raw);
          const currentOrigin = window?.location?.origin || '';
          const isCurrentOrigin = currentOrigin && parsed.origin === currentOrigin;
          const isLocalhost = ['localhost', '127.0.0.1'].includes(parsed.hostname);
          if (isCurrentOrigin || isLocalhost) {
            return `${publicOrigin}${parsed.pathname}${parsed.search}${parsed.hash}`;
          }
          return raw;
        } catch (error) {
          return raw;
        }
      }
      return `${publicOrigin}/${raw.replace(/^\/+/, '')}`;
    },
    publicVideoAssetUrls(values = []) {
      return values
        .map((item) => this.publicVideoAssetUrl(item))
        .filter(Boolean);
    },
    buildCurrentPageVideoPrompt() {
      return String(this.combinedResolvedPrompt || this.buildCombinedRawPrompt() || '').trim();
    },
    buildVideoGenerationPayload() {
      const imageInputs = this.publicVideoAssetUrls(this.videoReferenceImageUrls);
      return {
        project_id: this.project.id,
        prompt: this.combinedResolvedPrompt,
        image: imageInputs[0] || '',
        images: imageInputs,
        source_images: imageInputs,
      };
    },
    buildVideoStageInputData(imageInputs = []) {
      const currentPagePrompt = this.buildCurrentPageVideoPrompt();
      return {
        shot_segments: this.scriptSegments.map((segment) => ({
          id: segment.id,
          prompt: segment.prompt || '',
          resolved_prompt: this.resolvePromptForSegment(segment),
          selected_asset_ids: segment.selectedAssetIds || [],
          selected_images: this.buildSegmentSelectedImages(segment),
          generated_image: segment.generatedImage || null,
        })),
        prompt_output: this.scriptPromptOutput || '',
        combined_prompt: currentPagePrompt || this.combinedResolvedPrompt,
        segment_image_urls: imageInputs,
        reference_image_urls: imageInputs,
      };
    },
    escapeRegExp(value) {
      return String(value).replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
    },
    insertVariable(asset) {
      const target = this.scriptSegments.find((segment) => segment.id === this.activeSegmentId);
      if (!target) {
        this.$message.warning('请先选中一个脚本分段');
        return;
      }
      const token = this.variableToken(asset);
      target.prompt = `${target.prompt || ''}${token}`;
    },
    toggleAsset(asset) {
      const target = this.scriptSegments.find((segment) => segment.id === this.activeSegmentId);
      if (!target) return;
      const currentIds = target.selectedAssetIds || [];
      target.selectedAssetIds = currentIds.includes(asset.id)
        ? currentIds.filter((id) => id !== asset.id)
        : [...currentIds, asset.id];
    },
    normalizeImages(value) {
      const list = Array.isArray(value) ? value : [value].filter(Boolean);
      return list.map((item) => {
        if (typeof item === 'string') {
          return { url: item };
        }
        const b64 = item.b64_json || item.base64 || '';
        const fallbackDataUrl = b64 ? `data:image/png;base64,${b64}` : '';
        return {
          ...item,
          url: item.url || item.image_url || item.output_url || item.thumbnail_url || fallbackDataUrl || '',
        };
      }).filter((item) => item.url);
    },
    extractImagesFromResponse(response) {
      const candidates = [
        response,
        response?.data,
        response?.images,
        response?.output,
        response?.result,
      ].filter(Boolean);
      for (const candidate of candidates) {
        const images = this.normalizeImages(candidate);
        if (images.length) {
          return images;
        }
      }
      return [];
    },
    async generateSegmentImage(segment) {
      if (!segment) return;
      if (segment.generatingImage) {
        this.$message.warning('当前分段正在生成，请稍候');
        return;
      }
      const resolvedPrompt = this.resolvePromptForSegment(segment);
      if (!resolvedPrompt) {
        this.$message.warning('请先填写分段提示词');
        return;
      }

      segment.generatingImage = true;
      try {
        const segmentAssets = this.availableAssets.filter((asset) => (segment.selectedAssetIds || []).includes(asset.id));
        const segmentImageRefs = segmentAssets
          .filter((asset) => asset.variable_type === 'image')
          .map((asset) => asset.image_url || asset.typed_value || asset.value)
          .filter(Boolean);
        if (!segmentImageRefs.length) {
          this.$message.warning('请先选择至少一张参考图');
          return;
        }
        const response = await aiAPI.generateImage({
          model: 'gpt-image-2',
          provider_type: 'image_edit',
          wait: 'async',
          mode: 'img2img',
          edit_mode: 'img2img',
          force_edit: true,
          prompt: resolvedPrompt,
          images: segmentImageRefs,
          image: segmentImageRefs[0] || '',
          source_images: segmentImageRefs,
          size: 'auto',
          output_format: 'png',
          moderation: 'auto',
          quality: 'auto',
          stream: false,
          partial_images: 0,
          timeout: 420,
          aspect_ratio: this.aspectRatio || '9:16',
          strength: 0.35,
          n: 1,
        });
        let resultPayload = response;
        const taskId = response?.task_id || response?.id;
        if (taskId && response?.status && ['queued', 'running'].includes(String(response.status).toLowerCase())) {
          resultPayload = await this.pollImageTask(taskId);
        }

        const images = this.extractImagesFromResponse(resultPayload);
        if (!images.length) {
          throw new Error('图片生成结果为空，请稍后重试');
        }
        segment.generatedImage = images[0];
        await this.saveShot({ silent: true });
        this.$message.success('分镜图生成成功，已自动保存');
      } catch (error) {
        console.error('分镜图生成失败:', error);
        this.$message.error(error.message || '分镜图生成失败');
      } finally {
        segment.generatingImage = false;
      }
    },
    async pollImageTask(taskId) {
      for (let attempt = 0; attempt < IMAGE_TASK_MAX_ATTEMPTS; attempt += 1) {
        await new Promise((resolve) => setTimeout(resolve, TASK_POLL_INTERVAL_MS));
        const response = await aiAPI.getImageTaskStatus(taskId);
        const statusValue = String(response?.status || '').toLowerCase();
        if (['succeeded', 'success', 'completed'].includes(statusValue)) {
          return response;
        }
        if (['failed', 'error', 'cancelled', 'canceled'].includes(statusValue)) {
          throw new Error(response?.error || '分镜图任务执行失败');
        }
      }
      throw new Error('分镜图生成超时（>6分钟），请稍后查看任务结果');
    },
    async clearSegmentGeneratedImage(segmentId) {
      const segment = this.getSegmentById(segmentId);
      if (!segment || !segment.generatedImage) return;
      segment.generatedImage = null;
      try {
        await this.saveShot({ silent: true });
        this.$message.success('已移除分镜预览');
      } catch (error) {
        console.error('移除分镜预览后自动保存失败:', error);
      }
    },
    normalizeVideos(value) {
      const batchSeed = Date.now();
      const collected = [];

      const visit = (candidate) => {
        if (!candidate) return;
        if (Array.isArray(candidate)) {
          candidate.forEach(visit);
          return;
        }
        if (typeof candidate === 'string') {
          const url = candidate.trim();
          if (url) {
            collected.push({ url, created_at: '' });
          }
          return;
        }
        if (typeof candidate !== 'object') return;

        const url = candidate.url || candidate.video_url || candidate.output_url || '';
        if (url) {
          collected.push({
            ...candidate,
            url,
            created_at: candidate.created_at || candidate.generated_at || '',
          });
          return;
        }

        ['videos', 'data', 'content', 'metadata'].forEach((key) => {
          if (candidate[key]) {
            visit(candidate[key]);
          }
        });
      };

      visit(value);

      const seenUrls = new Set();
      return collected.map((item) => {
        const url = String(item.url || '').trim();
        if (!url || seenUrls.has(url)) {
          return null;
        }
        seenUrls.add(url);

        const createdAt = item.created_at || item.generated_at || '';
        const generatedId = item.generated_id || item.id || `${url || 'video'}_${createdAt || batchSeed}_${Math.random().toString(36).slice(2, 8)}`;
        return {
          ...item,
          url,
          created_at: createdAt,
          generated_id: generatedId,
        };
      }).filter(Boolean);
    },
    mergeVideosKeepLatestFirst(existingVideos = [], newVideos = []) {
      const normalizeWithTimestamp = (videos, defaultCreatedAt) => this.normalizeVideos(videos).map((item) => ({
        ...item,
        created_at: item.created_at || defaultCreatedAt,
      }));

      const nowIso = new Date().toISOString();
      const merged = [
        ...normalizeWithTimestamp(newVideos, nowIso),
        ...normalizeWithTimestamp(existingVideos, ''),
      ];
      const seenKeys = new Set();
      return merged
        .filter((item) => {
          const key = item.task_id || item.generated_id || item.original_url || item.url || '';
          if (!key || seenKeys.has(key)) return false;
          seenKeys.add(key);
          return true;
        })
        .sort((a, b) => String(b.created_at || '').localeCompare(String(a.created_at || '')));
    },
    extractVideosFromResponse(response) {
      return this.normalizeVideos(response);
    },
    extractVideoTaskId(response) {
      const candidates = [
        response?.task_id,
        response?.submitted_task_id,
        response?.id,
        response?.metadata?.task_id,
        response?.upstream_data?.task_id,
        response?.response?.task_id,
        response?.response?.id,
      ];
      return String(candidates.find((value) => String(value || '').trim()) || '').trim();
    },
    normalizeVideoTaskStatus(response) {
      const candidates = [
        response?.status,
        response?.state,
        response?.upstream_data?.status,
        response?.upstream_data?.state,
        response?.data?.status,
        response?.data?.state,
        response?.content?.status,
        response?.content?.state,
        response?.metadata?.status,
        response?.metadata?.state,
        response?.data?.content?.status,
        response?.data?.content?.state,
        response?.data?.metadata?.status,
        response?.data?.metadata?.state,
      ];

      const resolved = candidates.find((value) => String(value || '').trim());
      return String(resolved || '').toLowerCase();
    },
    async saveShot(options = {}) {
      const { silent = false } = options;
      this.saving = true;
      try {
        const shotSegmentsPayload = this.scriptSegments.map((segment) => ({
          id: segment.id,
          prompt: segment.prompt || '',
          resolved_prompt: this.resolvePromptForSegment(segment),
          selected_asset_ids: segment.selectedAssetIds || [],
          selected_images: this.buildSegmentSelectedImages(segment),
          generated_image: segment.generatedImage || null,
        }));
        const combinedPrompt = this.buildCombinedRawPrompt();

        const project = await this.updateProject({
          id: this.project.id,
          data: {
            original_topic: combinedPrompt,
          },
        });
        this.project = { ...this.project, ...project };

        await this.updateStageData({
          projectId: this.project.id,
          stageName: 'video_generation',
          data: {
            input_data: {
              prompt_output: this.scriptPromptOutput || '',
              shot_segments: shotSegmentsPayload,
              combined_prompt: this.combinedResolvedPrompt,
              segment_image_urls: this.videoReferenceImageUrls,
              duration: Number(this.duration) || 5,
              aspect_ratio: this.aspectRatio,
            },
          },
        });
        if (!silent) {
          this.$message.success('保存成功');
        }
      } catch (error) {
        console.error('操作失败:', error);
        this.$message.error(silent ? '自动保存失败，请点击“保存镜头”重试' : '保存失败，请稍后重试');
        throw error;
      } finally {
        this.saving = false;
      }
    },
    async generateVideo() {
      if (!this.canGenerateVideo) {
        this.$message.warning('请先填写提示词并选择右侧资产图片');
        return;
      }

      this.generating = true;
      try {
        await this.saveShot();
        const videoPayload = this.buildVideoGenerationPayload();
        const imageInputs = videoPayload.images || [];
        const response = await aiAPI.generateVideo(videoPayload);
        const submittedTaskId = this.extractVideoTaskId(response);
        const videos = this.extractVideosFromResponse(response);
        const stageStatus = videos.length ? 'completed' : (this.normalizeVideoTaskStatus(response) || 'processing');
        this.videoTaskId = submittedTaskId;
        this.videoTaskStatus = stageStatus;

        try {
          await this.updateStageData({
            projectId: this.project.id,
            stageName: 'video_generation',
            data: {
              status: videos.length ? 'completed' : 'processing',
              input_data: this.buildVideoStageInputData(imageInputs),
            },
          });
        } catch (stageError) {
          console.error('保存视频阶段输入失败:', stageError);
          if (!submittedTaskId && !videos.length) {
            throw stageError;
          }
          this.$message.warning('视频任务已提交，但阶段输入记录保存失败');
        }

        if (videos.length) {
          const mergedVideos = this.mergeVideosKeepLatestFirst(this.generatedVideos, videos);
          this.generatedVideos = mergedVideos;
          this.videoTaskStatus = 'completed';
          await this.updateProject({ id: this.project.id, data: { status: 'completed' } });
          this.$message.success('视频生成成功');
          this.syncVideoStageRefresh();
          return;
        }

        if (!submittedTaskId) {
          throw new Error('视频任务已提交但未返回任务 ID');
        }

        this.$message.success(`视频任务已提交：${submittedTaskId}，后端会继续查询`);
        this.syncVideoStageRefresh();
      } catch (error) {
        console.error('操作失败:', error);
        this.$message.error(error.message || '视频生成失败');
      } finally {
        this.generating = false;
      }
    },
    async refreshVideoStageStatus() {
      if (!this.project?.id || !this.hasPendingVideoTask) {
        this.stopVideoStageRefresh();
        return;
      }
      try {
        const project = await this.fetchProject(this.project.id);
        this.project = project;
        this.stages = Array.isArray(project?.stages) ? project.stages : this.stages;
        this.hydrateGeneratedVideos();
      } catch (error) {
        console.error('刷新视频任务状态失败:', error);
      }
    },
    syncVideoStageRefresh() {
      if (this.hasPendingVideoTask) {
        if (!this.videoStageRefreshTimer) {
          this.videoStageRefreshTimer = setInterval(() => {
            this.refreshVideoStageStatus();
          }, VIDEO_STAGE_REFRESH_INTERVAL_MS);
        }
        return;
      }
      this.stopVideoStageRefresh();
    },
    stopVideoStageRefresh() {
      if (this.videoStageRefreshTimer) {
        clearInterval(this.videoStageRefreshTimer);
        this.videoStageRefreshTimer = null;
      }
    },
    goBack() {
      if (this.project?.series) {
        this.$router.push({ name: 'SeriesDetail', params: { id: this.project.series } });
        return;
      }
      this.$router.push({ name: 'SeriesList' });
    },
  },
};
</script>

<style scoped>
.shot-workbench {
  width: 100%;
  min-height: 100%;
}

.workbench-grid {
  display: grid;
  grid-template-columns: minmax(0, 1.35fr) minmax(320px, 0.75fr);
  gap: 18px;
  align-items: start;
  min-height: 0;
}

.shot-panel {
  border-radius: 18px;
  border: 1px solid rgba(148, 163, 184, 0.2);
  background: linear-gradient(90deg, rgba(20, 184, 166, 0.72), rgba(14, 165, 233, 0.68)) 0 0 / 100% 3px no-repeat,
    rgba(255, 255, 255, 0.92);
  box-shadow: 0 18px 36px rgba(15, 23, 42, 0.1);
  padding: 18px;
  min-height: 0;
}

.layout-shell.theme-dark .shot-panel {
  background: linear-gradient(90deg, rgba(94, 234, 212, 0.48), rgba(56, 189, 248, 0.48)) 0 0 / 100% 3px no-repeat,
    rgba(15, 23, 42, 0.92);
  border-color: rgba(148, 163, 184, 0.18);
  box-shadow: 0 18px 40px rgba(2, 6, 23, 0.55);
}

.main-panel,
.result-panel {
  min-width: 0;
}

.main-panel {
  grid-column: 1;
}

.asset-panel {
  grid-column: 2;
  grid-row: 1 / span 2;
  position: sticky;
  top: 18px;
  display: flex;
  flex-direction: column;
  height: calc(100vh - 36px);
  max-height: calc(100vh - 36px);
  min-height: 0;
  overflow: hidden;
}

.asset-panel > .card-top {
  flex: 0 0 auto;
}

.result-panel {
  grid-column: 1;
}

.card-top,
.card-footer,
.shot-meta,
.control-row,
.video-meta,
.asset-check {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.card-top {
  align-items: flex-start;
  margin-bottom: 16px;
}

.back-link,
.ghost-action {
  border: 0;
  background: transparent;
  color: #64748b;
  cursor: pointer;
  font-weight: 600;
}

.page-title,
.card-title,
.empty-hero {
  margin: 0;
  color: #0f172a;
  font-weight: 700;
}

.with-indicator {
  display: inline-flex;
  align-items: center;
  gap: 8px;
}

.page-title {
  margin-top: 8px;
  font-size: 28px;
}

.card-title {
  font-size: 17px;
}

.layout-shell.theme-dark .page-title,
.layout-shell.theme-dark .card-title,
.layout-shell.theme-dark .empty-hero {
  color: #e2e8f0;
}

.page-subtitle,
.card-desc,
.empty-hint,
.asset-desc,
.meta-label {
  color: #64748b;
}

.status-pill {
  border-radius: 999px;
  padding: 6px 12px;
  background: rgba(20, 184, 166, 0.14);
  color: #0f766e;
  font-size: 13px;
  font-weight: 700;
  white-space: nowrap;
}

.shot-meta {
  justify-content: flex-start;
  flex-wrap: wrap;
  margin-bottom: 16px;
  padding: 12px;
  border-radius: 14px;
  background: rgba(148, 163, 184, 0.1);
}

.meta-item {
  min-width: 120px;
}

.meta-value {
  display: block;
  margin-top: 3px;
  color: #0f172a;
  font-weight: 700;
}

.layout-shell.theme-dark .meta-value {
  color: #e2e8f0;
}

.field-label {
  display: block;
  margin-bottom: 8px;
  color: #334155;
  font-weight: 700;
}

.segment-head {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
  margin-bottom: 12px;
}

.segment-head-actions {
  display: inline-flex;
  align-items: flex-end;
  gap: 10px;
  flex-wrap: wrap;
}

.count-control {
  display: inline-flex;
  flex-direction: column;
  gap: 6px;
  color: #64748b;
  font-size: 12px;
  font-weight: 700;
}

.count-control input {
  width: 126px;
  border-radius: 999px;
  border: 1px solid rgba(148, 163, 184, 0.28);
  background: rgba(255, 255, 255, 0.94);
  padding: 8px 12px;
  color: #0f172a;
}

.segment-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
  margin-bottom: 14px;
}

.segment-card {
  border-radius: 16px;
  border: 1px solid rgba(148, 163, 184, 0.2);
  background: rgba(248, 250, 252, 0.74);
  padding: 12px;
  transition: border-color 0.2s ease, box-shadow 0.2s ease, transform 0.2s ease;
  cursor: pointer;
}

.segment-card:hover {
  transform: translateY(-1px);
  border-color: rgba(20, 184, 166, 0.3);
}

.segment-card.active {
  border-color: rgba(20, 184, 166, 0.48);
  box-shadow: 0 12px 22px rgba(20, 184, 166, 0.12);
}

.segment-card-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  margin-bottom: 10px;
  color: #0f172a;
}

.segment-actions {
  display: inline-flex;
  gap: 8px;
  flex-wrap: wrap;
}

.segment-input {
  min-height: 140px;
  margin: 0;
}

.segment-output-block {
  margin-top: 10px;
}

.segment-output-input {
  min-height: 112px;
  margin: 0;
}

.segment-asset-bar {
  margin-top: 10px;
}

.segment-preview {
  position: relative;
  margin-top: 10px;
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 10px;
}

.segment-preview-title {
  color: #475569;
  font-size: 12px;
  font-weight: 700;
}

.segment-preview-remove {
  position: absolute;
  top: 4px;
  right: 4px;
  width: 20px;
  height: 20px;
  border-radius: 999px;
  border: 0;
  background: rgba(2, 6, 23, 0.74);
  color: #ffffff;
  font-size: 14px;
  line-height: 1;
  cursor: pointer;
}

.segment-asset-picker {
  margin-top: 10px;
  border-radius: 12px;
  border: 1px solid rgba(148, 163, 184, 0.22);
  background: rgba(255, 255, 255, 0.84);
  padding: 10px;
}

.segment-asset-picker-title,
.segment-selected-assets-title {
  margin-bottom: 8px;
  color: #475569;
  font-size: 12px;
  font-weight: 700;
}

.segment-asset-empty {
  color: #64748b;
  font-size: 12px;
  line-height: 1.5;
}

.segment-asset-groups {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.segment-asset-group {
  border-radius: 10px;
  border: 1px solid rgba(148, 163, 184, 0.18);
  background: rgba(255, 255, 255, 0.7);
}

.segment-asset-group-toggle {
  width: 100%;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  border: 0;
  background: transparent;
  color: #334155;
  padding: 8px 10px;
  font-size: 12px;
  font-weight: 700;
  cursor: pointer;
}

.segment-asset-options {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(130px, 1fr));
  gap: 8px;
  padding: 0 10px 10px;
}

.segment-asset-option {
  display: flex;
  align-items: center;
  gap: 8px;
  border-radius: 10px;
  border: 1px solid rgba(148, 163, 184, 0.2);
  background: rgba(248, 250, 252, 0.92);
  padding: 8px;
  cursor: pointer;
  font-size: 12px;
  color: #334155;
}

.segment-asset-option:hover {
  border-color: rgba(20, 184, 166, 0.4);
}

.segment-asset-thumb {
  width: 28px;
  height: 28px;
  border-radius: 6px;
  object-fit: cover;
  background: rgba(148, 163, 184, 0.16);
}

.segment-selected-assets {
  margin-top: 10px;
}

.segment-selected-assets-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(96px, 1fr));
  gap: 8px;
}

.segment-selected-asset {
  position: relative;
  margin: 0;
  border-radius: 10px;
  border: 1px solid rgba(148, 163, 184, 0.22);
  overflow: hidden;
  background: rgba(248, 250, 252, 0.94);
}

.segment-selected-asset-remove {
  position: absolute;
  top: 4px;
  right: 4px;
  width: 20px;
  height: 20px;
  border-radius: 999px;
  border: 0;
  background: rgba(2, 6, 23, 0.74);
  color: #ffffff;
  font-size: 14px;
  line-height: 1;
  cursor: pointer;
}

.segment-selected-asset img {
  width: 100%;
  aspect-ratio: 1 / 1;
  object-fit: cover;
  display: block;
}

.segment-selected-asset figcaption {
  padding: 4px 6px;
  color: #475569;
  font-size: 11px;
  line-height: 1.4;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.segment-preview img {
  width: 92px;
  height: 140px;
  object-fit: cover;
  border-radius: 10px;
  border: 1px solid rgba(148, 163, 184, 0.26);
  background: rgba(148, 163, 184, 0.12);
}

.segment-preview a {
  color: #0f766e;
  font-size: 13px;
  font-weight: 700;
}

.layout-shell.theme-dark .field-label {
  color: #cbd5e1;
}

.layout-shell.theme-dark .count-control {
  color: #94a3b8;
}

.layout-shell.theme-dark .count-control input {
  background: rgba(15, 23, 42, 0.88);
  color: #e2e8f0;
  border-color: rgba(148, 163, 184, 0.24);
}

.prompt-input {
  width: 100%;
  min-height: 260px;
  border-radius: 16px;
  border: 1px solid rgba(148, 163, 184, 0.26);
  background: rgba(255, 255, 255, 0.92);
  padding: 14px;
  color: #0f172a;
  line-height: 1.7;
  resize: vertical;
}

.layout-shell.theme-dark .prompt-input,
.layout-shell.theme-dark .control-field input,
.layout-shell.theme-dark .control-field select {
  background: rgba(15, 23, 42, 0.88);
  color: #e2e8f0;
  border-color: rgba(148, 163, 184, 0.2);
}

.layout-shell.theme-dark .segment-card {
  background: rgba(15, 23, 42, 0.76);
  border-color: rgba(148, 163, 184, 0.18);
}

.layout-shell.theme-dark .segment-card-top {
  color: #e2e8f0;
}

.layout-shell.theme-dark .segment-asset-picker {
  background: rgba(15, 23, 42, 0.82);
  border-color: rgba(148, 163, 184, 0.2);
}

.layout-shell.theme-dark .segment-asset-picker-title,
.layout-shell.theme-dark .segment-selected-assets-title {
  color: #cbd5e1;
}

.layout-shell.theme-dark .segment-preview-title {
  color: #cbd5e1;
}

.layout-shell.theme-dark .segment-asset-group {
  background: rgba(15, 23, 42, 0.76);
  border-color: rgba(148, 163, 184, 0.22);
}

.layout-shell.theme-dark .segment-asset-group-toggle {
  color: #cbd5e1;
}

.layout-shell.theme-dark .segment-asset-option {
  background: rgba(15, 23, 42, 0.88);
  border-color: rgba(148, 163, 184, 0.22);
  color: #cbd5e1;
}

.layout-shell.theme-dark .segment-selected-asset {
  background: rgba(15, 23, 42, 0.9);
  border-color: rgba(148, 163, 184, 0.22);
}

.layout-shell.theme-dark .segment-selected-asset figcaption {
  color: #cbd5e1;
}

.control-row {
  justify-content: flex-start;
  flex-wrap: wrap;
  margin: 14px 0;
}

.control-field {
  display: inline-flex;
  flex-direction: column;
  gap: 6px;
  color: #64748b;
  font-size: 13px;
  font-weight: 700;
}

.control-field input,
.control-field select {
  min-width: 150px;
  border-radius: 12px;
  border: 1px solid rgba(148, 163, 184, 0.26);
  background: rgba(255, 255, 255, 0.94);
  padding: 9px 10px;
}

.resolved-preview {
  margin-bottom: 16px;
  border-radius: 14px;
  border: 1px dashed rgba(148, 163, 184, 0.28);
  background: rgba(248, 250, 252, 0.72);
  padding: 12px;
}

.layout-shell.theme-dark .resolved-preview {
  background: rgba(15, 23, 42, 0.7);
}

.preview-title {
  margin-bottom: 8px;
  color: #64748b;
  font-size: 13px;
  font-weight: 700;
}

.resolved-preview pre {
  margin: 0;
  white-space: pre-wrap;
  word-break: break-word;
  color: #0f172a;
  line-height: 1.6;
}

.layout-shell.theme-dark .resolved-preview pre {
  color: #e2e8f0;
}

.primary-action,
.secondary-action {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  border-radius: 999px;
  padding: 10px 18px;
  font-weight: 700;
  transition: all 0.2s ease;
}

.primary-action {
  border: 1px solid rgba(15, 23, 42, 0.12);
  background: #ffffff;
  color: #0f172a;
}

.secondary-action {
  border: 1px solid rgba(148, 163, 184, 0.24);
  background: transparent;
  color: #334155;
}

.layout-shell.theme-dark .primary-action {
  background: rgba(15, 23, 42, 0.96);
  color: #e2e8f0;
  border-color: rgba(148, 163, 184, 0.24);
}

.layout-shell.theme-dark .secondary-action {
  color: #cbd5e1;
}

.primary-action:hover:not(:disabled),
.secondary-action:hover:not(:disabled) {
  border-color: rgba(20, 184, 166, 0.55);
  box-shadow: 0 12px 24px rgba(20, 184, 166, 0.16);
  transform: translateY(-1px);
}

.primary-action:disabled,
.secondary-action:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.asset-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
  flex: 1 1 auto;
  min-height: 0;
  max-height: 100%;
  overflow-y: auto;
  overflow-x: hidden;
  overscroll-behavior: contain;
  scrollbar-gutter: stable;
  padding-right: 6px;
  padding-bottom: 6px;
}

.asset-folder {
  flex: 0 0 auto;
  display: flex;
  flex-direction: column;
  min-height: 0;
  border-radius: 14px;
  border: 1px solid rgba(148, 163, 184, 0.2);
  background: rgba(255, 255, 255, 0.58);
  overflow: hidden;
}

.layout-shell.theme-dark .asset-folder {
  background: rgba(15, 23, 42, 0.58);
  border-color: rgba(148, 163, 184, 0.16);
}

.asset-folder-toggle {
  flex: 0 0 auto;
  width: 100%;
  border: 0;
  background: transparent;
  color: #0f172a;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 12px 14px;
  cursor: pointer;
  font-weight: 800;
  text-align: left;
}

.asset-folder-toggle:focus {
  outline: none;
}

.asset-folder-toggle:focus-visible {
  box-shadow: inset 0 0 0 2px rgba(20, 184, 166, 0.42);
}

.layout-shell.theme-dark .asset-folder-toggle {
  color: #e2e8f0;
}

.asset-folder-name {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.selection-indicator {
  width: 9px;
  height: 9px;
  border-radius: 999px;
  background: #ef4444;
  box-shadow: 0 0 0 3px rgba(239, 68, 68, 0.16);
  flex: 0 0 auto;
}

.inline-indicator {
  width: 8px;
  height: 8px;
}

.asset-folder-count {
  flex: 0 0 auto;
  color: #64748b;
  font-size: 12px;
}

.asset-folder-body {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(150px, 1fr));
  gap: 10px;
  padding: 0 10px 10px;
  min-height: 0;
  overflow: visible;
}

.asset-card {
  border-radius: 14px;
  border: 1px solid rgba(148, 163, 184, 0.18);
  background: rgba(248, 250, 252, 0.78);
  padding: 12px;
  min-width: 0;
}

.layout-shell.theme-dark .asset-card {
  background: rgba(15, 23, 42, 0.76);
  border-color: rgba(148, 163, 184, 0.16);
}

.asset-card.active {
  border-color: rgba(20, 184, 166, 0.45);
  box-shadow: 0 10px 22px rgba(20, 184, 166, 0.12);
}

.layout-shell.theme-dark .selection-indicator {
  box-shadow: 0 0 0 3px rgba(239, 68, 68, 0.22);
}

.asset-check,
.asset-check {
  justify-content: flex-start;
  color: #0f172a;
  font-weight: 700;
}

.layout-shell.theme-dark .asset-check {
  color: #e2e8f0;
}

.asset-thumb-button {
  display: block;
  width: 100%;
  margin-top: 10px;
  padding: 0;
  border: 1px solid rgba(148, 163, 184, 0.18);
  border-radius: 12px;
  background: rgba(15, 23, 42, 0.04);
  cursor: pointer;
  overflow: hidden;
}

.layout-shell.theme-dark .asset-thumb-button {
  background: rgba(2, 6, 23, 0.34);
  border-color: rgba(148, 163, 184, 0.18);
}

.asset-thumb {
  display: block;
  width: 100%;
  max-height: 220px;
  border-radius: 12px;
  object-fit: contain;
  background: rgba(148, 163, 184, 0.12);
}

.asset-desc {
  margin: 8px 0;
  font-size: 13px;
  line-height: 1.5;
}

.empty-state {
  text-align: center;
  padding: 42px 16px;
  border-radius: 16px;
  border: 1px dashed rgba(148, 163, 184, 0.28);
}

.empty-state.compact {
  padding: 28px 16px;
}

.task-status-banner {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 14px;
  padding: 12px 14px;
  border: 1px solid rgba(14, 165, 233, 0.22);
  border-radius: 12px;
  background: rgba(224, 242, 254, 0.72);
}

.layout-shell.theme-dark .task-status-banner {
  border-color: rgba(56, 189, 248, 0.22);
  background: rgba(8, 47, 73, 0.34);
}

.task-status-banner.failed {
  border-color: rgba(239, 68, 68, 0.22);
  background: rgba(254, 226, 226, 0.72);
}

.layout-shell.theme-dark .task-status-banner.failed {
  border-color: rgba(248, 113, 113, 0.24);
  background: rgba(69, 10, 10, 0.34);
}

.task-status-title {
  font-size: 14px;
  font-weight: 800;
  color: #0f172a;
}

.layout-shell.theme-dark .task-status-title {
  color: #e2e8f0;
}

.task-status-text {
  margin: 4px 0 0;
  color: #64748b;
  font-size: 12px;
  word-break: break-all;
}

.task-status-pill {
  flex: 0 0 auto;
  border-radius: 999px;
  background: rgba(14, 165, 233, 0.12);
  color: #0369a1;
  padding: 6px 10px;
  font-size: 12px;
  font-weight: 800;
}

.task-status-banner.failed .task-status-pill {
  background: rgba(239, 68, 68, 0.12);
  color: #b91c1c;
}

.video-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(260px, 1fr));
  gap: 14px;
}

.video-card {
  border-radius: 14px;
  border: 1px solid rgba(148, 163, 184, 0.18);
  overflow: hidden;
  background: rgba(248, 250, 252, 0.78);
}

.layout-shell.theme-dark .video-card {
  background: rgba(15, 23, 42, 0.76);
}

.video-card video {
  display: block;
  width: 100%;
  aspect-ratio: 16 / 9;
  background: #020617;
}

.video-meta {
  padding: 10px 12px;
  color: #64748b;
  font-size: 13px;
  font-weight: 700;
}

.video-meta a {
  color: #0f766e;
}

@media (max-width: 1080px) {
  .workbench-grid {
    grid-template-columns: 1fr;
  }

  .main-panel,
  .asset-panel {
    grid-column: auto;
    grid-row: auto;
    position: static;
    height: auto;
    max-height: none;
  }

  .result-panel {
    grid-column: auto;
  }

  .asset-list {
    max-height: 70vh;
    overflow-y: auto;
    overflow-x: hidden;
  }

  .asset-folder-body {
    max-height: none;
    overflow: visible;
  }

  .segment-head-actions {
    width: 100%;
  }

  .count-control input {
    width: 100%;
    min-width: 120px;
  }
}
</style>



