package sqlite2mysql

type TablePlan struct {
	Name        string
	PrimaryKey  string
	DependsOn   []string
	JSONColumns []string
	TimeColumns []string
}

func plan(name, primaryKey string, dependsOn, jsonColumns, timeColumns []string) TablePlan {
	return TablePlan{
		Name:        name,
		PrimaryKey:  primaryKey,
		DependsOn:   dependsOn,
		JSONColumns: jsonColumns,
		TimeColumns: timeColumns,
	}
}

func DefaultPlans() []TablePlan {
	return []TablePlan{
		plan("django_content_type", "id", nil, nil, nil),
		plan("auth_permission", "id", []string{"django_content_type"}, nil, nil),
		plan("auth_group", "id", nil, nil, nil),
		plan("auth_user", "id", nil, nil, []string{"last_login", "date_joined"}),
		plan("auth_group_permissions", "id", []string{"auth_group", "auth_permission"}, nil, nil),
		plan("auth_user_groups", "id", []string{"auth_user", "auth_group"}, nil, nil),
		plan("auth_user_user_permissions", "id", []string{"auth_user", "auth_permission"}, nil, nil),
		plan("django_migrations", "id", nil, nil, []string{"applied"}),
		plan("django_admin_log", "id", []string{"django_content_type", "auth_user"}, nil, []string{"action_time"}),
		plan("django_session", "session_key", nil, nil, []string{"expire_date"}),
		plan("django_celery_beat_clockedschedule", "id", nil, nil, []string{"clocked_time"}),
		plan("django_celery_beat_crontabschedule", "id", nil, nil, nil),
		plan("django_celery_beat_intervalschedule", "id", nil, nil, nil),
		plan("django_celery_beat_solarschedule", "id", nil, nil, nil),
		plan("django_celery_beat_periodictask", "id", []string{
			"django_celery_beat_crontabschedule",
			"django_celery_beat_intervalschedule",
			"django_celery_beat_solarschedule",
			"django_celery_beat_clockedschedule",
		}, nil, []string{"expires", "last_run_at", "date_changed", "start_time"}),
		plan("django_celery_beat_periodictasks", "ident", nil, nil, []string{"last_update"}),
		plan("model_providers", "id", nil, []string{"extra_config"}, []string{"created_at", "updated_at"}),
		plan("vendor_connection_configs", "id", []string{"auth_user"}, nil, []string{"created_at", "updated_at"}),
		plan("prompt_template_sets", "id", []string{"auth_user"}, nil, []string{"created_at", "updated_at"}),
		plan("global_variables", "id", []string{"auth_user"}, nil, []string{"created_at", "updated_at"}),
		plan("prompt_templates", "id", []string{"prompt_template_sets", "model_providers"}, []string{"variables", "client_params"}, []string{"created_at", "updated_at"}),
		plan("prompt_debug_sessions", "id", []string{"auth_user", "prompt_templates", "prompt_template_sets", "model_providers"}, []string{
			"draft_variables",
			"draft_client_params",
			"latest_variable_values",
			"latest_input_payload",
		}, []string{"last_run_at", "created_at", "updated_at"}),
		plan("prompt_debug_runs", "id", []string{"prompt_debug_sessions", "model_providers"}, []string{
			"variable_values",
			"input_payload",
			"resolved_variables",
			"raw_response",
			"parsed_output",
		}, []string{"created_at", "updated_at"}),
		plan("prompt_debug_artifacts", "id", []string{"prompt_debug_runs", "auth_user"}, []string{"content"}, []string{"created_at", "updated_at"}),
		plan("screenplays", "id", []string{"auth_user"}, nil, []string{"created_at", "updated_at"}),
		plan("screenplay_episodes", "id", []string{"screenplays"}, nil, []string{"created_at", "updated_at"}),
		plan("series", "id", []string{"auth_user"}, nil, []string{"created_at", "updated_at"}),
		plan("projects", "id", []string{"auth_user", "series", "prompt_template_sets", "screenplays"}, nil, []string{"created_at", "updated_at", "completed_at"}),
		plan("project_model_configs", "id", []string{"projects"}, nil, []string{"created_at", "updated_at"}),
		plan("project_model_configs_rewrite_providers", "id", []string{"project_model_configs", "model_providers"}, nil, nil),
		plan("project_model_configs_storyboard_providers", "id", []string{"project_model_configs", "model_providers"}, nil, nil),
		plan("project_model_configs_image_providers", "id", []string{"project_model_configs", "model_providers"}, nil, nil),
		plan("project_model_configs_camera_providers", "id", []string{"project_model_configs", "model_providers"}, nil, nil),
		plan("project_model_configs_video_providers", "id", []string{"project_model_configs", "model_providers"}, nil, nil),
		plan("project_stages", "id", []string{"projects"}, []string{"input_data", "output_data"}, []string{"started_at", "completed_at", "created_at"}),
		plan("project_asset_bindings", "id", []string{"projects", "global_variables"}, nil, []string{"created_at", "updated_at"}),
		plan("content_rewrites", "id", []string{"projects", "model_providers"}, []string{"generation_metadata"}, []string{"created_at", "updated_at"}),
		plan("storyboards", "id", []string{"projects", "model_providers"}, []string{"generation_metadata"}, []string{"created_at", "updated_at"}),
		plan("generated_images", "id", []string{"storyboards", "model_providers"}, []string{"generation_params"}, []string{"created_at", "updated_at"}),
		plan("camera_movements", "id", []string{"storyboards", "model_providers"}, []string{"movement_params", "generation_metadata"}, []string{"created_at", "updated_at"}),
		plan("generated_videos", "id", []string{"storyboards", "generated_images", "camera_movements", "model_providers"}, []string{"generation_params"}, []string{"created_at", "updated_at"}),
		plan("multi_grid_image_tasks", "id", []string{"storyboards", "model_providers"}, []string{"split_config", "generation_params", "generation_metadata"}, []string{"created_at", "updated_at"}),
		plan("multi_grid_tiles", "id", []string{"multi_grid_image_tasks"}, []string{"crop_box"}, []string{"created_at", "updated_at"}),
		plan("edited_images", "id", []string{"storyboards", "multi_grid_image_tasks", "multi_grid_tiles", "model_providers"}, []string{"generation_params", "generation_metadata"}, []string{"created_at", "updated_at"}),
		plan("episode_task_queue", "id", []string{"series", "projects", "auth_user"}, []string{"payload"}, []string{"started_at", "completed_at", "created_at", "updated_at"}),
		plan("model_usage_logs", "id", []string{"model_providers", "projects"}, []string{"request_data", "response_data"}, []string{"created_at"}),
		plan("user_preferences", "id", []string{"auth_user"}, nil, []string{"created_at", "updated_at"}),
		plan("token_blacklist_outstandingtoken", "id", []string{"auth_user"}, nil, []string{"created_at", "expires_at"}),
		plan("token_blacklist_blacklistedtoken", "id", []string{"token_blacklist_outstandingtoken"}, nil, []string{"blacklisted_at"}),
		plan("linknow_canvases", "id", []string{"auth_user"}, []string{"canvas_data"}, []string{"created_at", "updated_at"}),
	}
}
