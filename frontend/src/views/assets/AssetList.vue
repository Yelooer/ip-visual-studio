<template>
  <div class="page-shell asset-list">
    <div class="page-header">
      <div class="page-header-main">
        <h1 class="page-title">资产管理</h1>
        <p class="page-subtitle">按资产文件夹分组查看全局变量与图片资产。</p>
      </div>
      <button class="primary-action" @click="handleCreate">
        <span>新建资产</span>
      </button>
    </div>

    <div class="filter-card">
      <div class="filter-copy">
        <span class="filter-label">Folder Layout</span>
        <p class="filter-text">一个大卡片代表一个文件夹，内部保留原有资产小卡片结构。</p>
      </div>
      <div class="select-group">
        <select v-model="filterType" class="select-input" @change="handleFilter">
          <option value="">全部类型</option>
          <option value="string">字符串</option>
          <option value="number">数字</option>
          <option value="boolean">布尔值</option>
          <option value="json">JSON</option>
          <option value="image">图片</option>
        </select>
      </div>
    </div>

    <div v-if="!loading && groupedAssets.length === 0" class="empty-state">
      <p class="empty-text">暂无资产</p>
      <p class="empty-hint">创建第一个资产，统一管理变量与图片资源。</p>
      <button class="secondary-action" @click="handleCreate">新建资产</button>
    </div>

    <div v-else class="folder-grid">
      <section
        v-for="group in groupedAssets"
        :key="group.name"
        class="folder-card"
      >
        <div class="folder-card-header">
          <div class="folder-title-block">
            <span class="folder-kicker">资产文件夹</span>
            <h2 class="folder-title">{{ group.name }}</h2>
          </div>
          <div class="folder-meta">
            <span class="pill">{{ group.assets.length }} 项</span>
            <span class="pill subtle">{{ group.imageCount }} 张图</span>
          </div>
        </div>

        <div class="card-grid">
          <article
            v-for="asset in group.assets"
            :key="asset.id"
            class="data-card"
            :class="{ 'image-card': asset.variable_type === 'image' }"
            role="button"
            tabindex="0"
            @click="handleEdit(asset)"
            @keydown.enter="handleEdit(asset)"
            @keydown.space.prevent="handleEdit(asset)"
          >
            <div class="card-actions">
              <button class="ghost-action" title="修改" @click.stop="handleEdit(asset)">修改</button>
              <button
                class="ghost-action danger"
                :disabled="asset.scope === 'system' && !isAdmin"
                title="删除"
                @click.stop="handleDelete(asset)"
              >
                删除
              </button>
            </div>

            <template v-if="asset.variable_type === 'image'">
              <div class="image-stage" @click.stop="asset.image_url && previewImage(asset.image_url)">
                <img
                  v-if="asset.image_url"
                  :src="asset.image_url"
                  :alt="asset.key"
                  class="card-image"
                >
                <div v-else class="image-placeholder">暂无图片</div>
                <div class="image-overlay">
                  <span class="image-label">Asset</span>
                  <span class="image-key">{{ asset.key }}</span>
                </div>
              </div>
            </template>

            <template v-else>
              <div class="card-header">
                <div class="asset-name-block">
                  <span class="asset-name-label">Asset Key</span>
                  <code class="asset-key">{{ asset.key }}</code>
                </div>
                <span
                  class="badge badge-sm"
                  :class="asset.is_active ? 'badge-success' : 'badge-secondary'"
                >
                  {{ asset.is_active ? 'Active' : 'Inactive' }}
                </span>
              </div>

              <div class="value-text" :title="String(asset.value || '')">
                {{ formatValue(asset) }}
              </div>
            </template>

            <div class="card-meta-row compact-tags">
              <span class="badge badge-sm" :class="getTypeBadgeClass(asset.variable_type)">
                {{ asset.variable_type_display || asset.variable_type }}
              </span>
              <span v-if="asset.group" class="pill">{{ asset.group }}</span>
            </div>

            <p v-if="asset.description" class="card-desc">
              {{ asset.description }}
            </p>
          </article>
        </div>
      </section>
    </div>

    <div v-if="previewImageUrl" class="modal modal-open" @click="previewImageUrl = null">
      <div class="modal-box max-w-4xl" @click.stop>
        <img :src="previewImageUrl" alt="预览" class="w-full">
        <div class="modal-action">
          <button class="btn" @click="previewImageUrl = null">关闭</button>
        </div>
      </div>
      <div class="modal-backdrop" @click="previewImageUrl = null" />
    </div>
  </div>
</template>

<script>
import { globalVariableAPI } from '@/api/prompts';

export default {
  name: 'AssetList',
  data() {
    return {
      loading: false,
      assets: [],
      filterType: '',
      previewImageUrl: null,
    };
  },
  computed: {
    isAdmin() {
      return this.$store.getters['auth/isAdmin'];
    },
    groupedAssets() {
      const groupMap = new Map();

      this.assets.forEach((asset) => {
        const groupName = (asset.group || '未分组').trim() || '未分组';
        if (!groupMap.has(groupName)) {
          groupMap.set(groupName, []);
        }
        groupMap.get(groupName).push(asset);
      });

      return Array.from(groupMap.entries())
        .map(([name, assets]) => {
          const sortedAssets = [...assets].sort((a, b) => {
            const aImageRank = a.variable_type === 'image' && a.image_url ? 1 : 0;
            const bImageRank = b.variable_type === 'image' && b.image_url ? 1 : 0;
            if (aImageRank !== bImageRank) {
              return bImageRank - aImageRank;
            }
            return String(a.key || '').localeCompare(String(b.key || ''), 'zh-Hans-CN');
          });

          return {
            name,
            assets: sortedAssets,
            imageCount: sortedAssets.filter((asset) => asset.variable_type === 'image' && asset.image_url).length,
          };
        })
        .sort((a, b) => a.name.localeCompare(b.name, 'zh-Hans-CN'));
    },
  },
  created() {
    this.loadAssets();
  },
  methods: {
    async loadAssets() {
      this.loading = true;
      try {
        const params = {
          variable_type: this.filterType || undefined,
        };
        const response = await globalVariableAPI.getList(params);
        this.assets = Array.isArray(response) ? response : (response.results || []);
      } catch (error) {
        console.error('加载资产失败:', error);
      } finally {
        this.loading = false;
      }
    },

    handleFilter() {
      this.loadAssets();
    },

    handleCreate() {
      this.$router.push({ name: 'AssetCreate' });
    },

    handleEdit(asset) {
      this.$router.push({ name: 'AssetDetail', params: { id: asset.id } });
    },

    async handleDelete(asset) {
      if (asset.scope === 'system' && !this.isAdmin) {
        return;
      }

      const confirmed = await this.$confirm(
        `确定要删除资产 "${asset.key}" 吗？`,
        '删除资产',
        { tone: 'danger', confirmText: '删除' }
      );
      if (!confirmed) {
        return;
      }

      try {
        await globalVariableAPI.delete(asset.id);
        await this.loadAssets();
      } catch (error) {
        console.error('删除资产失败:', error);
      }
    },

    previewImage(url) {
      this.previewImageUrl = url;
    },

    formatValue(asset) {
      const value = asset?.value;
      if (asset?.variable_type === 'json') {
        try {
          return JSON.stringify(JSON.parse(value), null, 2);
        } catch {
          return value || '-';
        }
      }
      if (typeof value === 'string' && value.length > 50) {
        return `${value.slice(0, 50)}...`;
      }
      return value || '-';
    },

    getTypeBadgeClass(type) {
      const classes = {
        string: 'badge-info',
        number: 'badge-success',
        boolean: 'badge-warning',
        json: 'badge-secondary',
        image: 'badge-accent',
      };
      return classes[type] || 'badge-ghost';
    },
  },
};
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
}

.page-subtitle {
  margin: 0;
  color: #64748b;
}

.filter-card {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
  flex-wrap: wrap;
  padding: 1rem 1.25rem;
  border-radius: 16px;
  background: rgba(255, 255, 255, 0.86);
  border: 1px solid rgba(148, 163, 184, 0.2);
  box-shadow: 0 16px 32px rgba(15, 23, 42, 0.08);
  margin-bottom: 2rem;
}

.filter-copy {
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
}

.filter-label {
  font-size: 0.72rem;
  font-weight: 700;
  letter-spacing: 0.08em;
  text-transform: uppercase;
  color: #0f766e;
}

.filter-text {
  margin: 0;
  color: #64748b;
}

.select-group {
  display: flex;
  gap: 0.75rem;
  flex-wrap: wrap;
}

.select-input {
  width: 100%;
  min-width: 180px;
  padding: 0.875rem 1rem;
  border-radius: 14px;
  border: 1px solid rgba(148, 163, 184, 0.35);
  background: rgba(255, 255, 255, 0.9);
  color: #0f172a;
  outline: none;
}

.folder-grid {
  display: flex;
  flex-direction: column;
  gap: 1.5rem;
}

.folder-card {
  border-radius: 22px;
  border: 1px solid rgba(148, 163, 184, 0.2);
  background: rgba(255, 255, 255, 0.88);
  box-shadow: 0 18px 36px rgba(15, 23, 42, 0.08);
  padding: 1.25rem;
}

.folder-card-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 1rem;
  margin-bottom: 1rem;
  padding-bottom: 1rem;
  border-bottom: 1px solid rgba(148, 163, 184, 0.16);
}

.folder-title-block {
  display: flex;
  flex-direction: column;
  gap: 0.3rem;
}

.folder-kicker {
  font-size: 0.72rem;
  font-weight: 700;
  letter-spacing: 0.08em;
  text-transform: uppercase;
  color: #0f766e;
}

.folder-title {
  margin: 0;
  font-size: 1.3rem;
  font-weight: 700;
  color: #0f172a;
}

.folder-meta {
  display: inline-flex;
  align-items: center;
  gap: 0.5rem;
  flex-wrap: wrap;
}

.card-grid {
  display: grid;
  gap: 1.5rem;
  grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
}

.data-card {
  position: relative;
  display: flex;
  flex-direction: column;
  gap: 0.9rem;
  padding: 1.2rem;
  border-radius: 16px;
  border: 1px solid rgba(148, 163, 184, 0.2);
  background: rgba(255, 255, 255, 0.92);
  cursor: pointer;
}

.image-card {
  padding: 0.85rem;
}

.card-actions {
  display: flex;
  justify-content: flex-end;
  gap: 0.5rem;
}

.card-header,
.card-meta-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  flex-wrap: wrap;
}

.asset-name-block {
  display: flex;
  flex-direction: column;
  gap: 0.35rem;
  min-width: 0;
}

.asset-name-label {
  font-size: 0.72rem;
  font-weight: 600;
  letter-spacing: 0.08em;
  text-transform: uppercase;
  color: #64748b;
}

.asset-key {
  font-family: "Courier New", monospace;
  background: rgba(148, 163, 184, 0.12);
  padding: 0.2rem 0.5rem;
  border-radius: 8px;
  font-size: 0.85rem;
  overflow-wrap: anywhere;
}

.value-text {
  color: #0f172a;
  line-height: 1.5;
  overflow-wrap: anywhere;
}

.card-desc {
  margin: 0;
  color: #64748b;
  font-size: 0.85rem;
}

.image-stage {
  position: relative;
  min-height: 260px;
  border-radius: 18px;
  overflow: hidden;
  background: linear-gradient(180deg, rgba(248, 250, 252, 0.98), rgba(226, 232, 240, 0.88));
}

.card-image {
  display: block;
  width: 100%;
  height: 260px;
  object-fit: cover;
}

.image-placeholder {
  display: flex;
  align-items: center;
  justify-content: center;
  height: 260px;
  color: #64748b;
}

.image-overlay {
  position: absolute;
  left: 0;
  right: 0;
  bottom: 0;
  padding: 1rem;
  background: linear-gradient(180deg, transparent, rgba(15, 23, 42, 0.78));
}

.image-label {
  display: block;
  margin-bottom: 0.35rem;
  font-size: 0.72rem;
  font-weight: 600;
  letter-spacing: 0.08em;
  text-transform: uppercase;
  color: rgba(226, 232, 240, 0.8);
}

.image-key {
  color: #f8fafc;
  font-weight: 600;
  overflow-wrap: anywhere;
}

.badge {
  background: rgba(148, 163, 184, 0.12);
  border-color: rgba(148, 163, 184, 0.24);
  color: #0f172a;
}

.pill {
  padding: 0.2rem 0.6rem;
  border-radius: 999px;
  font-size: 0.75rem;
  background: rgba(148, 163, 184, 0.16);
  color: #0f172a;
}

.pill.subtle {
  background: rgba(20, 184, 166, 0.12);
  color: #0f766e;
}

.ghost-action {
  padding: 0.35rem 0.75rem;
  border-radius: 999px;
  border: 1px solid transparent;
  background: rgba(15, 23, 42, 0.04);
  color: #0f172a;
  cursor: pointer;
}

.ghost-action.danger:hover {
  color: #dc2626;
}

.primary-action,
.secondary-action {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border-radius: 999px;
  padding: 0.75rem 1.25rem;
  border: 1px solid rgba(148, 163, 184, 0.25);
  background: #ffffff;
  color: #0f172a;
  cursor: pointer;
}

.empty-state {
  text-align: center;
  padding: 42px 16px;
  border-radius: 16px;
  border: 1px dashed rgba(148, 163, 184, 0.28);
}

.empty-text {
  margin: 0 0 0.5rem;
  font-size: 1.1rem;
  font-weight: 700;
}

.empty-hint {
  margin: 0 0 1rem;
  color: #64748b;
}

.layout-shell.theme-dark .page-title,
.layout-shell.theme-dark .folder-title,
.layout-shell.theme-dark .value-text,
.layout-shell.theme-dark .pill,
.layout-shell.theme-dark .badge,
.layout-shell.theme-dark .ghost-action,
.layout-shell.theme-dark .primary-action,
.layout-shell.theme-dark .secondary-action {
  color: #e2e8f0;
}

.layout-shell.theme-dark .filter-card,
.layout-shell.theme-dark .folder-card,
.layout-shell.theme-dark .data-card,
.layout-shell.theme-dark .select-input,
.layout-shell.theme-dark .primary-action,
.layout-shell.theme-dark .secondary-action {
  background: rgba(15, 23, 42, 0.9);
  border-color: rgba(148, 163, 184, 0.25);
}

.layout-shell.theme-dark .page-subtitle,
.layout-shell.theme-dark .filter-text,
.layout-shell.theme-dark .card-desc,
.layout-shell.theme-dark .empty-hint,
.layout-shell.theme-dark .asset-name-label,
.layout-shell.theme-dark .image-placeholder {
  color: #94a3b8;
}

.layout-shell.theme-dark .asset-key {
  background: rgba(148, 163, 184, 0.2);
  color: #e2e8f0;
}

.layout-shell.theme-dark .folder-card-header {
  border-bottom-color: rgba(148, 163, 184, 0.16);
}

.layout-shell.theme-dark .pill.subtle,
.layout-shell.theme-dark .folder-kicker,
.layout-shell.theme-dark .filter-label {
  color: #5eead4;
}

@media (max-width: 900px) {
  .page-shell {
    padding: 1.25rem;
  }

  .page-header,
  .filter-card,
  .folder-card-header {
    flex-direction: column;
    align-items: stretch;
  }
}
</style>
