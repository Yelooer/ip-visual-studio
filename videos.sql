/*
 Schema-only MySQL initialization dump

 Source Server         : sanitized
 Source Server Type    : MySQL
 Source Server Version : 80045 (8.0.45)
 Source Host           : example.local:3306
 Source Schema         : videos

 Target Server Type    : MySQL
 Target Server Version : 80045 (8.0.45)
 File Encoding         : 65001

 Date: sanitized
*/

SET NAMES utf8mb4;
SET FOREIGN_KEY_CHECKS = 0;

-- ----------------------------
-- Table structure for auth_user
-- ----------------------------
DROP TABLE IF EXISTS `auth_user`;
CREATE TABLE `auth_user`  (
  `id` bigint UNSIGNED NOT NULL AUTO_INCREMENT,
  `password` varchar(128) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `last_login` datetime(3) NULL DEFAULT NULL,
  `is_superuser` tinyint(1) NOT NULL,
  `username` varchar(150) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `last_name` varchar(150) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `email` varchar(254) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `is_staff` tinyint(1) NOT NULL,
  `is_active` tinyint(1) NOT NULL,
  `date_joined` datetime(3) NULL DEFAULT NULL,
  `first_name` varchar(150) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `idx_auth_user_username`(`username` ASC) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 3 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '鐢ㄦ埛琛? ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Records of auth_user
-- ----------------------------

-- ----------------------------
-- Table structure for camera_movements
-- ----------------------------
DROP TABLE IF EXISTS `camera_movements`;
CREATE TABLE `camera_movements`  (
  `id` char(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `created_at` datetime(3) NULL DEFAULT NULL,
  `updated_at` datetime(3) NULL DEFAULT NULL,
  `storyboard_id` char(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `movement_type` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `movement_params` json NULL,
  `model_provider_id` char(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL,
  `prompt_used` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `generation_metadata` json NULL,
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `idx_camera_movements_storyboard_id`(`storyboard_id` ASC) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '杩愰暅琛? ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Records of camera_movements
-- ----------------------------

-- ----------------------------
-- Table structure for content_rewrites
-- ----------------------------
DROP TABLE IF EXISTS `content_rewrites`;
CREATE TABLE `content_rewrites`  (
  `id` char(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `created_at` datetime(3) NULL DEFAULT NULL,
  `updated_at` datetime(3) NULL DEFAULT NULL,
  `project_id` char(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `original_text` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `rewritten_text` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `model_provider_id` char(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL,
  `prompt_used` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `generation_metadata` json NULL,
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `idx_content_rewrites_project_id`(`project_id` ASC) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '鏂囨鏀瑰啓缁撴灉琛? ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Records of content_rewrites
-- ----------------------------

-- ----------------------------
-- Table structure for edited_images
-- ----------------------------
DROP TABLE IF EXISTS `edited_images`;
CREATE TABLE `edited_images`  (
  `id` char(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `created_at` datetime(3) NULL DEFAULT NULL,
  `updated_at` datetime(3) NULL DEFAULT NULL,
  `storyboard_id` char(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `multi_grid_task_id` char(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL,
  `multi_grid_tile_id` char(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL,
  `source_stage_type` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'multi_grid_image',
  `source_image_url` varchar(1024) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `edited_image_url` varchar(1024) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `prompt_used` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `generation_params` json NULL,
  `generation_metadata` json NULL,
  `model_provider_id` char(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL,
  `status` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'completed',
  `retry_count` bigint NOT NULL DEFAULT 0,
  `width` bigint NOT NULL DEFAULT 0,
  `height` bigint NOT NULL DEFAULT 0,
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `idx_edited_images_storyboard_status`(`storyboard_id` ASC, `status` ASC) USING BTREE,
  INDEX `idx_edited_images_multi_grid_tile_id`(`multi_grid_tile_id` ASC) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '鍥剧墖缂栬緫缁撴灉琛? ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Records of edited_images
-- ----------------------------

-- ----------------------------
-- Table structure for episode_task_queue
-- ----------------------------
DROP TABLE IF EXISTS `episode_task_queue`;
CREATE TABLE `episode_task_queue`  (
  `id` char(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `created_at` datetime(3) NULL DEFAULT NULL,
  `updated_at` datetime(3) NULL DEFAULT NULL,
  `task_type` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `stage_name` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `status` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `payload` json NULL,
  `celery_task_id` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `started_at` datetime(3) NULL DEFAULT NULL,
  `completed_at` datetime(3) NULL DEFAULT NULL,
  `created_by_id` bigint UNSIGNED NOT NULL,
  `project_id` char(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `series_id` char(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `idx_episode_task_series_status_created`(`series_id` ASC, `status` ASC) USING BTREE,
  INDEX `idx_episode_task_project_status_created`(`project_id` ASC, `status` ASC) USING BTREE,
  INDEX `idx_episode_task_celery_task_id`(`celery_task_id` ASC) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '鍒嗛泦浠诲姟闃熷垪琛? ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Records of episode_task_queue
-- ----------------------------

-- ----------------------------
-- Table structure for generated_images
-- ----------------------------
DROP TABLE IF EXISTS `generated_images`;
CREATE TABLE `generated_images`  (
  `id` char(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `created_at` datetime(3) NULL DEFAULT NULL,
  `updated_at` datetime(3) NULL DEFAULT NULL,
  `storyboard_id` char(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `image_url` varchar(1024) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `thumbnail_url` varchar(1024) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `generation_params` json NULL,
  `model_provider_id` char(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL,
  `status` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'pending',
  `retry_count` bigint NOT NULL DEFAULT 0,
  `file_size` bigint NOT NULL DEFAULT 0,
  `width` bigint NOT NULL DEFAULT 0,
  `height` bigint NOT NULL DEFAULT 0,
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `idx_generated_images_storyboard_status`(`storyboard_id` ASC, `status` ASC) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '鐢熸垚鍥剧墖琛? ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Records of generated_images
-- ----------------------------

-- ----------------------------
-- Table structure for generated_videos
-- ----------------------------
DROP TABLE IF EXISTS `generated_videos`;
CREATE TABLE `generated_videos`  (
  `id` char(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `created_at` datetime(3) NULL DEFAULT NULL,
  `updated_at` datetime(3) NULL DEFAULT NULL,
  `storyboard_id` char(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `image_id` char(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `camera_movement_id` char(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `video_url` varchar(1024) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `thumbnail_url` varchar(1024) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `duration` double NOT NULL DEFAULT 0,
  `width` bigint NOT NULL DEFAULT 0,
  `height` bigint NOT NULL DEFAULT 0,
  `fps` bigint NOT NULL DEFAULT 24,
  `file_size` bigint NOT NULL DEFAULT 0,
  `model_provider_id` char(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL,
  `generation_params` json NULL,
  `status` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'pending',
  `retry_count` bigint NOT NULL DEFAULT 0,
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `idx_generated_videos_storyboard_status`(`storyboard_id` ASC, `status` ASC) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '鐢熸垚瑙嗛琛? ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Records of generated_videos
-- ----------------------------

-- ----------------------------
-- Table structure for global_variables
-- ----------------------------
DROP TABLE IF EXISTS `global_variables`;
CREATE TABLE `global_variables`  (
  `id` char(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `created_at` datetime(3) NULL DEFAULT NULL,
  `updated_at` datetime(3) NULL DEFAULT NULL,
  `key` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `value` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `image_file` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL,
  `variable_type` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'string',
  `scope` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'user',
  `group` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '',
  `description` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `is_active` tinyint(1) NOT NULL DEFAULT 1,
  `created_by_id` bigint UNSIGNED NOT NULL,
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `uniq_global_variable_key_owner_scope`(`key` ASC, `created_by_id` ASC, `scope` ASC) USING BTREE,
  INDEX `idx_global_variables_key`(`key` ASC) USING BTREE,
  INDEX `idx_global_variables_scope_active`(`scope` ASC, `is_active` ASC) USING BTREE,
  INDEX `idx_global_variables_group_active`(`group` ASC, `is_active` ASC) USING BTREE,
  INDEX `idx_global_variables_created_by_active`(`created_by_id` ASC, `is_active` ASC) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '鍏ㄥ眬鍙橀噺琛? ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Records of global_variables
-- ----------------------------

-- ----------------------------
-- Table structure for model_providers
-- ----------------------------
DROP TABLE IF EXISTS `model_providers`;
CREATE TABLE `model_providers`  (
  `id` char(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `created_at` datetime(3) NULL DEFAULT NULL,
  `updated_at` datetime(3) NULL DEFAULT NULL,
  `name` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `provider_type` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `executor_class` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `api_url` varchar(200) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `api_key` varchar(512) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `model_name` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `max_tokens` bigint NOT NULL DEFAULT 2000,
  `temperature` double NOT NULL DEFAULT 0.7,
  `top_p` double NOT NULL DEFAULT 1,
  `timeout` bigint NOT NULL DEFAULT 60,
  `is_active` tinyint(1) NOT NULL DEFAULT 1,
  `priority` bigint NOT NULL DEFAULT 0,
  `rate_limit_rpm` bigint NOT NULL DEFAULT 60,
  `rate_limit_rpd` bigint NOT NULL DEFAULT 1000,
  `extra_config` json NULL,
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `idx_model_providers_type_active_priority`(`provider_type` ASC, `is_active` ASC, `priority` DESC) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '妯″瀷鎻愪緵鏂归厤缃〃' ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Records of model_providers
-- ----------------------------

-- ----------------------------
-- Table structure for model_usage_logs
-- ----------------------------
DROP TABLE IF EXISTS `model_usage_logs`;
CREATE TABLE `model_usage_logs`  (
  `id` char(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `created_at` datetime(3) NULL DEFAULT NULL,
  `model_provider_id` char(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `request_data` json NULL,
  `response_data` json NULL,
  `tokens_used` bigint NOT NULL DEFAULT 0,
  `latency_ms` bigint NOT NULL DEFAULT 0,
  `status` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'success',
  `error_message` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `project_id` char(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL,
  `stage_type` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `idx_model_usage_provider_created`(`model_provider_id` ASC) USING BTREE,
  INDEX `idx_model_usage_project_stage`(`project_id` ASC, `stage_type` ASC) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '妯″瀷璋冪敤鏃ュ織琛? ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Records of model_usage_logs
-- ----------------------------

-- ----------------------------
-- Table structure for multi_grid_image_tasks
-- ----------------------------
DROP TABLE IF EXISTS `multi_grid_image_tasks`;
CREATE TABLE `multi_grid_image_tasks`  (
  `id` char(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `created_at` datetime(3) NULL DEFAULT NULL,
  `updated_at` datetime(3) NULL DEFAULT NULL,
  `storyboard_id` char(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `source_image_url` varchar(1024) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `grid_rows` bigint NOT NULL DEFAULT 2,
  `grid_cols` bigint NOT NULL DEFAULT 2,
  `tile_gap` bigint NOT NULL DEFAULT 0,
  `outer_padding` bigint NOT NULL DEFAULT 0,
  `split_config` json NULL,
  `generation_params` json NULL,
  `model_provider_id` char(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL,
  `status` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'pending',
  `prompt_used` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `generation_metadata` json NULL,
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `idx_multi_grid_tasks_storyboard_status`(`storyboard_id` ASC, `status` ASC) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '澶氬鏍煎浘鐗囦换鍔¤〃' ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Records of multi_grid_image_tasks
-- ----------------------------

-- ----------------------------
-- Table structure for multi_grid_tiles
-- ----------------------------
DROP TABLE IF EXISTS `multi_grid_tiles`;
CREATE TABLE `multi_grid_tiles`  (
  `id` char(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `created_at` datetime(3) NULL DEFAULT NULL,
  `updated_at` datetime(3) NULL DEFAULT NULL,
  `task_id` char(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `tile_index` bigint NOT NULL,
  `row_index` bigint NOT NULL,
  `col_index` bigint NOT NULL,
  `crop_box` json NULL,
  `tile_image_url` varchar(1024) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `status` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'completed',
  `width` bigint NOT NULL DEFAULT 0,
  `height` bigint NOT NULL DEFAULT 0,
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `uniq_multi_grid_tile`(`task_id` ASC, `tile_index` ASC) USING BTREE,
  INDEX `idx_multi_grid_tiles_task_index`(`task_id` ASC, `tile_index` ASC) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '澶氬鏍煎垏鐗囪〃' ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Records of multi_grid_tiles
-- ----------------------------

-- ----------------------------
-- Table structure for project_asset_bindings
-- ----------------------------
DROP TABLE IF EXISTS `project_asset_bindings`;
CREATE TABLE `project_asset_bindings`  (
  `id` char(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `created_at` datetime(3) NULL DEFAULT NULL,
  `updated_at` datetime(3) NULL DEFAULT NULL,
  `project_id` char(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `asset_id` char(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `uniq_project_asset`(`project_id` ASC, `asset_id` ASC) USING BTREE,
  INDEX `idx_project_asset_project_created`(`project_id` ASC) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '椤圭洰璧勪骇缁戝畾琛? ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Records of project_asset_bindings
-- ----------------------------

-- ----------------------------
-- Table structure for project_model_configs
-- ----------------------------
DROP TABLE IF EXISTS `project_model_configs`;
CREATE TABLE `project_model_configs`  (
  `id` char(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `created_at` datetime(3) NULL DEFAULT NULL,
  `updated_at` datetime(3) NULL DEFAULT NULL,
  `project_id` char(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `load_balance_strategy` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'weighted',
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `idx_project_model_configs_project_id`(`project_id` ASC) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '椤圭洰妯″瀷閰嶇疆琛? ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Records of project_model_configs
-- ----------------------------

-- ----------------------------
-- Table structure for project_model_configs_camera_providers
-- ----------------------------
DROP TABLE IF EXISTS `project_model_configs_camera_providers`;
CREATE TABLE `project_model_configs_camera_providers`  (
  `id` bigint UNSIGNED NOT NULL AUTO_INCREMENT,
  `projectmodelconfig_id` char(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `modelprovider_id` char(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `uniq_project_camera_provider`(`projectmodelconfig_id` ASC, `modelprovider_id` ASC) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '椤圭洰杩愰暅妯″瀷鍏宠仈琛? ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Records of project_model_configs_camera_providers
-- ----------------------------

-- ----------------------------
-- Table structure for project_model_configs_image_providers
-- ----------------------------
DROP TABLE IF EXISTS `project_model_configs_image_providers`;
CREATE TABLE `project_model_configs_image_providers`  (
  `id` bigint UNSIGNED NOT NULL AUTO_INCREMENT,
  `projectmodelconfig_id` char(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `modelprovider_id` char(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `uniq_project_image_provider`(`projectmodelconfig_id` ASC, `modelprovider_id` ASC) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '椤圭洰鏂囩敓鍥炬ā鍨嬪叧鑱旇〃' ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Records of project_model_configs_image_providers
-- ----------------------------

-- ----------------------------
-- Table structure for project_model_configs_rewrite_providers
-- ----------------------------
DROP TABLE IF EXISTS `project_model_configs_rewrite_providers`;
CREATE TABLE `project_model_configs_rewrite_providers`  (
  `id` bigint UNSIGNED NOT NULL AUTO_INCREMENT,
  `projectmodelconfig_id` char(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `modelprovider_id` char(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `uniq_project_rewrite_provider`(`projectmodelconfig_id` ASC, `modelprovider_id` ASC) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '椤圭洰鏀瑰啓妯″瀷鍏宠仈琛? ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Records of project_model_configs_rewrite_providers
-- ----------------------------

-- ----------------------------
-- Table structure for project_model_configs_storyboard_providers
-- ----------------------------
DROP TABLE IF EXISTS `project_model_configs_storyboard_providers`;
CREATE TABLE `project_model_configs_storyboard_providers`  (
  `id` bigint UNSIGNED NOT NULL AUTO_INCREMENT,
  `projectmodelconfig_id` char(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `modelprovider_id` char(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `uniq_project_storyboard_provider`(`projectmodelconfig_id` ASC, `modelprovider_id` ASC) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '椤圭洰鍒嗛暅妯″瀷鍏宠仈琛? ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Records of project_model_configs_storyboard_providers
-- ----------------------------

-- ----------------------------
-- Table structure for project_model_configs_video_providers
-- ----------------------------
DROP TABLE IF EXISTS `project_model_configs_video_providers`;
CREATE TABLE `project_model_configs_video_providers`  (
  `id` bigint UNSIGNED NOT NULL AUTO_INCREMENT,
  `projectmodelconfig_id` char(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `modelprovider_id` char(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `uniq_project_video_provider`(`projectmodelconfig_id` ASC, `modelprovider_id` ASC) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '椤圭洰瑙嗛妯″瀷鍏宠仈琛? ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Records of project_model_configs_video_providers
-- ----------------------------

-- ----------------------------
-- Table structure for project_stages
-- ----------------------------
DROP TABLE IF EXISTS `project_stages`;
CREATE TABLE `project_stages`  (
  `id` char(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `project_id` char(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `stage_type` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `status` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'pending',
  `input_data` json NULL,
  `output_data` json NULL,
  `retry_count` bigint NOT NULL DEFAULT 0,
  `max_retries` bigint NOT NULL DEFAULT 3,
  `error_message` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `started_at` datetime(3) NULL DEFAULT NULL,
  `completed_at` datetime(3) NULL DEFAULT NULL,
  `created_at` datetime(3) NULL DEFAULT NULL,
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `uniq_project_stage`(`project_id` ASC, `stage_type` ASC) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '椤圭洰闃舵琛? ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Records of project_stages
-- ----------------------------

-- ----------------------------
-- Table structure for projects
-- ----------------------------
DROP TABLE IF EXISTS `projects`;
CREATE TABLE `projects`  (
  `id` char(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `created_at` datetime(3) NULL DEFAULT NULL,
  `updated_at` datetime(3) NULL DEFAULT NULL,
  `name` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `description` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `episode_number` bigint NULL DEFAULT NULL,
  `episode_title` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `sort_order` bigint NOT NULL DEFAULT 0,
  `original_topic` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `status` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `jianying_draft_path` varchar(500) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `completed_at` datetime(3) NULL DEFAULT NULL,
  `prompt_template_set_id` char(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL,
  `series_id` char(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL,
  `user_id` bigint UNSIGNED NOT NULL,
  `screenplay_id` char(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL,
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `uniq_series_episode_number`(`series_id` ASC, `episode_number` ASC) USING BTREE,
  INDEX `idx_projects_series_sort`(`series_id` ASC, `sort_order` ASC) USING BTREE,
  INDEX `idx_projects_user_status_created`(`user_id` ASC, `status` ASC) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '椤圭洰琛? ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Records of projects
-- ----------------------------

-- ----------------------------
-- Table structure for prompt_template_sets
-- ----------------------------
DROP TABLE IF EXISTS `prompt_template_sets`;
CREATE TABLE `prompt_template_sets`  (
  `id` char(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `created_at` datetime(3) NULL DEFAULT NULL,
  `updated_at` datetime(3) NULL DEFAULT NULL,
  `name` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `description` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `is_active` tinyint(1) NOT NULL DEFAULT 1,
  `is_default` tinyint(1) NOT NULL DEFAULT 0,
  `created_by_id` bigint UNSIGNED NOT NULL,
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `idx_prompt_template_sets_active_default`(`is_active` ASC, `is_default` ASC) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '鎻愮ず璇嶆ā鏉块泦琛? ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Records of prompt_template_sets
-- ----------------------------

-- ----------------------------
-- Table structure for prompt_templates
-- ----------------------------
DROP TABLE IF EXISTS `prompt_templates`;
CREATE TABLE `prompt_templates`  (
  `id` char(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `created_at` datetime(3) NULL DEFAULT NULL,
  `updated_at` datetime(3) NULL DEFAULT NULL,
  `template_set_id` char(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `stage_type` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `template_content` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `variables` json NULL,
  `version` bigint NOT NULL DEFAULT 1,
  `is_active` tinyint(1) NOT NULL DEFAULT 1,
  `model_provider_id` char(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL,
  `client_params` json NULL,
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `uniq_active_template_per_stage`(`template_set_id` ASC, `stage_type` ASC, `is_active` ASC) USING BTREE,
  INDEX `idx_prompt_templates_set_stage_active`(`template_set_id` ASC, `stage_type` ASC, `is_active` ASC) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '鎻愮ず璇嶆ā鏉胯〃' ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Records of prompt_templates
-- ----------------------------

-- ----------------------------
-- Table structure for series
-- ----------------------------
DROP TABLE IF EXISTS `series`;
CREATE TABLE `series`  (
  `id` char(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `created_at` datetime(3) NULL DEFAULT NULL,
  `updated_at` datetime(3) NULL DEFAULT NULL,
  `name` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `description` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `user_id` bigint UNSIGNED NOT NULL,
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `idx_series_user_created`(`user_id` ASC) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '浣滃搧绯诲垪琛? ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Records of series
-- ----------------------------

-- ----------------------------
-- Table structure for storyboards
-- ----------------------------
DROP TABLE IF EXISTS `storyboards`;
CREATE TABLE `storyboards`  (
  `id` char(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `created_at` datetime(3) NULL DEFAULT NULL,
  `updated_at` datetime(3) NULL DEFAULT NULL,
  `project_id` char(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `sequence_number` bigint NOT NULL,
  `scene_description` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `narration_text` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `image_prompt` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `duration_seconds` double NOT NULL DEFAULT 3,
  `prompt_used` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `generation_metadata` json NULL,
  `model_provider_id` char(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL,
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `uniq_project_sequence_storyboard`(`project_id` ASC, `sequence_number` ASC) USING BTREE,
  INDEX `idx_storyboards_project_sequence`(`sequence_number` ASC, `project_id` ASC) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '鍒嗛暅琛? ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Records of storyboards
-- ----------------------------

-- ----------------------------
-- Table structure for video_provider_settings
-- ----------------------------
DROP TABLE IF EXISTS `video_provider_settings`;
CREATE TABLE `video_provider_settings`  (
  `id` bigint UNSIGNED NOT NULL AUTO_INCREMENT,
  `config_key` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `api_url` varchar(500) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `api_key` varchar(512) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `model_name` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `duration_seconds` bigint NOT NULL DEFAULT 5,
  `request_timeout_seconds` bigint NOT NULL DEFAULT 60,
  `task_status_url` varchar(1000) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `created_at` datetime(3) NULL DEFAULT NULL,
  `updated_at` datetime(3) NULL DEFAULT NULL,
  `provider_type` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'generic',
  `access_key` varchar(512) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '',
  `secret_key` varchar(512) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '',
  `public_base_url` varchar(500) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '',
  `region` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'cn-north-1',
  `service` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'cv',
  `request_key` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '',
  `api_version` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '2022-08-31',
  `submit_action` varchar(128) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'CVSync2AsyncSubmitTask',
  `query_action` varchar(128) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'CVSync2AsyncGetResult',
  `ratio` varchar(16) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '9:16',
  `duration_mode` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '锝?5s',
  `language` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'Chinese',
  `enable_watermark` tinyint(1) NOT NULL DEFAULT 0,
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `idx_video_provider_settings_config_key`(`config_key` ASC) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 3 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '瑙嗛浠ｇ悊閰嶇疆琛? ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of video_provider_settings
-- ----------------------------

SET FOREIGN_KEY_CHECKS = 1;
