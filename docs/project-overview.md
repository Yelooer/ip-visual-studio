# 椤圭洰鎬昏

鏈€鍚庢洿鏂帮細2026-06-04 13:33:49 +08:00

## 1. 椤圭洰瀹氫綅

杩欐槸涓€涓互瑙嗛鐢熸垚宸ヤ綔娴佷负鏍稿績鐨勪笟鍔＄郴缁燂紝褰撳墠涓绘灦鏋勬槸锛?
- 鍓嶇锛歚Vue 2`
- 鍚庣锛歚Go + Gin + Gorm`
- 鏁版嵁搴擄細`MySQL`
- 缂撳瓨/闃熷垪鐩稿叧閰嶇疆锛歚Redis`
- 閮ㄧ讲锛歚Docker Compose`

宸茬煡鑳屾櫙锛?
- 鍘熷悗绔浘鏄?Python/Django銆?- 褰撳墠涓昏涓氬姟宸茬粡杩佺Щ鍒?Go銆?- 浠撳簱閲屼粛淇濈暀 `pythonbackend/`锛岀敤浜庡巻鍙插疄鐜板弬鑰冦€佸吋瀹规棫濯掍綋鐩綍浠ュ強閮ㄥ垎閬楃暀璧勬枡銆?- 鏍规嵁鐢ㄦ埛璇存槑锛孌ocker 宸茬粡鎵撻€氾紝娴嬭瘯鍙互鎵ц锛屽悗缁互灏忔敼鍔ㄥ拰鎸佺画缁存姢涓轰富銆?
## 2. 褰撳墠鏁翠綋鏋舵瀯

```text
Browser
  -> Nginx(frontend container, 41781:80)
  -> Vue2 SPA
  -> /api /media /storage 鍙嶅悜浠ｇ悊鍒?Gin

Gin API (:8010)
  -> MySQL
  -> Redis
  -> storage/
  -> pythonbackend/media/
  -> 澶栭儴 AI 鎻愪緵鍟嗘帴鍙?```

鍏抽敭閾捐矾锛?
- 鍓嶇瀹瑰櫒閫氳繃 Nginx 鎵樼 `dist/`锛屽苟灏?`/api`銆乣/media`銆乣/storage` 浠ｇ悊缁?Go 鍚庣銆?- Go 鍚庣瀵瑰鎻愪緵 REST API锛屽悓鏃剁洿鎺ユ寕杞介潤鎬佸獟浣撶洰褰曘€?- 瑙嗛鐢熸垚缁撴灉浼氳惤鍒?`storage/video/`锛屾棫濯掍綋璧勬簮浠嶄娇鐢?`pythonbackend/media/`銆?
## 3. 鍏抽敭鍏ュ彛

### 鍚庣鍏ュ彛

- `main.go`
  - `serve`锛氬惎鍔?Gin 鏈嶅姟
  - `migrate-schema`锛氭墽琛?Gorm 鑷姩寤鸿〃
  - `prune-schema-plan`锛氶瑙堝綋鍓?MySQL 涓摢浜涜〃浼氳涓氬姟鐧藉悕鍗曟竻鐞?  - `prune-schema`锛氬垹闄ゅ綋鍓?Go 涓氬姟涓嶅啀浣跨敤鐨勮〃
  - `migration-plan`锛氳緭鍑?SQLite -> MySQL 杩佺Щ璁″垝
  - `import-dump`锛氬鍏ヨ縼绉?dump
  - `verify-dump`锛氭牎楠岃縼绉?dump
  - `repair-video-urls`锛氫慨澶嶈棰戦樁娈垫暟鎹腑鐨勬湰鍦?URL

### 鍒濆鍖?
- `internal/bootstrap/bootstrap.go`
  - 鍔犺浇閰嶇疆
  - 鍒濆鍖栨棩蹇?  - 鍒濆鍖?MySQL
  - 纭繚杩愯鏈熷繀闇€琛ㄥ瓨鍦紝鐩墠浼氳ˉ寤?`video_provider_settings`

### 璺敱鍏ュ彛

- `internal/http/router/router.go`
  - 鏄庣‘浜嗗綋鍓?Go 鍚庣瀹為檯鏆撮湶鐨勬帴鍙ｈ寖鍥?  - 鍚屾椂鎸傝浇 `/media` 涓?`/storage` 闈欐€佺洰褰?
### 鍓嶇鍏ュ彛

- `frontend/src/main.js`
- `frontend/src/router/index.js`
- `frontend/config/webpack.*.js`

## 4. 鐩綍缁撴瀯閫熻

### 椤跺眰鐩綍

- `frontend/`锛歏ue 2 鍓嶇婧愮爜
- `internal/`锛欸o 鏍稿績涓氬姟浠ｇ爜
- `config/`锛氬簲鐢ㄩ厤缃€丟orm 閰嶇疆銆丄I profile 閰嶇疆
- `docker/`锛歂ginx銆丮ySQL 鍒濆鍖栬剼鏈€佸悗绔?entrypoint
- `dist/`锛氬墠绔瀯寤轰骇鐗?- `storage/`锛氳繍琛屾湡鍥剧墖銆佽棰戙€佹棩蹇楃瓑鏁版嵁
- `pythonbackend/`锛氬巻鍙?Python 鍚庣涓庢棫濯掍綋鐩綍
- `tools/`锛氳緟鍔╄剼鏈紝鐩墠鏈?SQLite 瀵煎嚭鑴氭湰
- `docs/`锛氬綋鍓嶆帴鎵嬫枃妗?
### Go 浠ｇ爜缁撴瀯

- `internal/config/`锛氶厤缃姞杞戒笌鐜鍙橀噺瑕嗙洊
- `internal/database/`锛歁ySQL 鍒濆鍖栥€佽嚜鍔ㄨ縼绉汇€佹ā鍨嬫敞鍐?- `internal/domain/`锛氶鍩熸ā鍨?- `internal/http/handler/`锛欻TTP 澶勭悊鍣?- `internal/http/router/`锛欸in 璺敱娉ㄥ唽
- `internal/migration/`锛氳縼绉讳笌鏁版嵁淇宸ュ叿
- `internal/storage/`锛氭枃浠惰矾寰勩€乁RL 鍜屾湰鍦版枃浠跺鐞?- `internal/aiprofiles/`锛欰I profile 鏂囦欢瀹氫綅
- `internal/logger/`銆乣internal/response/`锛氭棩蹇椾笌缁熶竴鍝嶅簲灏佽

### 鍓嶇缁撴瀯

- `frontend/src/views/`锛氶〉闈㈢骇缁勪欢
- `frontend/src/components/`锛氶€氱敤缁勪欢銆侀」鐩伐浣滄祦缁勪欢銆佸姪鎵嬬粍浠?- `frontend/src/api/`锛欰PI 灏佽
- `frontend/src/services/`锛氳姹傚鎴风銆侀〉闈㈠姪鎵嬨€佸唴瀹规湇鍔＄瓑
- `frontend/src/store/`锛歏uex
- `frontend/src/router/`锛氬墠绔矾鐢?
## 5. 宸茬‘璁ょ殑鍚庣鑳藉姏

浠ヤ笅鍐呭鏄粠 `internal/http/router/router.go` 鐩存帴纭鐨勫綋鍓?Go 鍚庣鏆撮湶鑳藉姏銆?
### 绯荤粺

- `GET /api/v1/health`

### 妯″瀷绠＄悊

- `GET /api/v1/models/providers`
- `GET /api/v1/models/providers/:id`
- `POST /api/v1/models/providers`
- `PUT /api/v1/models/providers/:id`
- `DELETE /api/v1/models/providers/:id`
- `GET /api/v1/models/usage-logs`

### 椤圭洰涓庝綔鍝?
- `GET /api/v1/projects/series`
- `GET /api/v1/projects/series/:id`
- `GET /api/v1/projects/projects`
- `POST /api/v1/projects/projects`
- `GET /api/v1/projects/projects/:id`
- `GET /api/v1/projects/projects/:id/stages`
- `GET /api/v1/projects/projects/:id/available_assets`
- `PATCH /api/v1/projects/projects/:id/`
- `PATCH /api/v1/projects/projects/:id/update_stage_data/`

### 鎻愮ず璇嶄笌璧勪骇

- `GET /api/v1/prompts/variables`
- `GET /api/v1/prompts/variables/groups`
- `GET /api/v1/prompts/variables/for_template`
- `POST /api/v1/prompts/variables/validate_key`
- `POST /api/v1/prompts/variables`
- `GET /api/v1/prompts/variables/:id`
- `PUT /api/v1/prompts/variables/:id`
- `PATCH /api/v1/prompts/variables/:id`
- `DELETE /api/v1/prompts/variables/:id`

澶囨敞锛?
- 褰撳墠鈥滆祫浜х鐞嗏€濆疄璐ㄤ笂寤虹珛鍦?`GlobalVariable` 涓婏紝灏ゅ叾鏄浘鐗囧瀷鍙橀噺銆?- `compat.go` 鏄吋瀹瑰眰锛屾槑鏄炬壙鎷呬簡涓€閮ㄥ垎 Python 鏃朵唬鎺ュ彛褰㈡€佸吋瀹硅亴璐ｃ€?
### 椤甸潰鍔╂墜

- `GET /api/v1/agent/models`
- `POST /api/v1/agent/session/init`

### 璁剧疆

- `GET /api/v1/settings/video-provider`
- `PUT /api/v1/settings/video-provider`

鐢ㄩ€旓細

- 璇诲彇/淇濆瓨褰撳墠瑙嗛 API 鍙傛暟銆?- 棣栨娌℃湁鏁版嵁搴撹褰曟椂锛屼細鍒涘缓鐏北寮曟搸 Visual 榛樿鍥剧敓瑙嗛閰嶇疆銆?- 涔嬪悗瑙嗛鐢熸垚浠?MySQL 琛?`video_provider_settings` 涓哄噯锛岃缃〉鍙淮鎶ゆ帴鍙ｅ湴鍧€銆丄K/SK銆乣req_key`銆佺敾骞呫€佹椂闀裤€佽瑷€銆佹按鍗板拰璇锋眰瓒呮椂绛夌伀灞卞弬鏁般€?
### AI 瑙嗛浠ｇ悊

- `POST /api/v1/ai/videos/generations`
- `GET /api/v1/ai/videos/tasks/:task_id`

璇ユā鍧楅櫎浜嗚浆鍙戝锛岃繕浼氾細

- 姣忔璇锋眰瀹炴椂璇诲彇 MySQL 涓殑 `video_provider_settings` 榛樿閰嶇疆锛屼笉鍋氬父椹诲唴瀛樼紦瀛?- 杞澶栭儴浠诲姟鐘舵€?- 灏嗚繙绔棰戜笅杞藉埌鏈湴 `storage/video/`
- 鍦ㄩ樁娈佃緭鍑轰腑鍐欏叆鏈湴鍙闂?URL
- 鍚屼竴椤圭洰鍙疮璁″鏉″巻鍙茶棰戯紝浣嗘彁浜ゆ柊浠诲姟鍜屾煡璇㈠崟涓换鍔℃椂鎸夊綋鍓?`task_id` 鐙珛杩斿洖锛屼笉鎶婃棫瀹屾垚瑙嗛褰撴垚鏈浠诲姟缁撴灉
- 鍓嶇鎻愪氦瑙嗛鐢熸垚璇锋眰鍓嶄細鎶婂悓婧愩€乴ocalhost 鎴栫浉瀵瑰浘鐗囧湴鍧€鏄犲皠鍒?`VUE_APP_PUBLIC_VIDEO_ASSET_ORIGIN` 閰嶇疆鐨勫叕缃戝湴鍧€锛屼繚鐣欏師璺緞锛岀‘淇濊棰戞湇鍔¤兘璁块棶鍙傝€冨浘

### 闈欐€佸唴瀹?
- `GET /api/v1/content/storage/image`
- `GET /api/v1/content/storage/image/*filepath`
- `GET /api/v1/content/storage/video/*filepath`
- Gin 鍚屾椂鐩存帴鎸傝浇 `/media/*` 涓?`/storage/*`

## 6. 涓昏棰嗗煙妯″瀷

### 鏍稿績涓氬姟涓荤嚎

- `Series`锛氫綔鍝?绯诲垪
- `Project`锛氬叿浣撻」鐩垨鍒嗛暅浠诲姟
- `ProjectStage`锛氶」鐩樁娈电姸鎬?
褰撳墠闃舵鍚嶄粠鍓嶇鍜屾暟鎹粨鏋勫彲浠ョ‘璁よ嚦灏戝寘鎷細

- `rewrite`
- `asset_extraction`
- `storyboard`
- `image_generation`
- `multi_grid_image`
- `camera_movement`
- `video_generation`
- `image_edit`

### 妯″瀷閰嶇疆

- `ProjectModelConfig`
- `ProjectModelConfigRewriteProvider`
- `ProjectModelConfigStoryboardProvider`
- `ProjectModelConfigImageProvider`
- `ProjectModelConfigCameraProvider`
- `ProjectModelConfigVideoProvider`

鐢ㄩ€旀槸鎶婇」鐩笉鍚岄樁娈电粦瀹氬埌涓嶅悓鐨勬ā鍨嬫彁渚涘晢銆?
### 鎻愮ず璇嶄笌璧勪骇

- `PromptTemplateSet`
- `PromptTemplate`
- `GlobalVariable`

### 鍐呭浜х墿

- `ContentRewrite`
- `Storyboard`
- `GeneratedImage`
- `CameraMovement`
- `GeneratedVideo`
- `MultiGridImageTask`
- `MultiGridTile`
- `EditedImage`

### 妯″瀷鎻愪緵鍟?
- `ModelProvider`
- `ModelUsageLog`

### 璁剧疆

- `VideoProviderSetting`锛氳〃鍚?`video_provider_settings`锛屼繚瀛樺綋鍓嶈棰?API 鍦板潃銆丄K/SK銆乣req_key`銆佺敾骞呫€佽緭鍑烘椂闀裤€佽瑷€銆佹按鍗般€佽姹傝秴鏃讹紝浠ュ強鍚庣鍐呴儴鍥哄畾浣跨敤鐨勭伀灞辩鍚嶅弬鏁?
### 鍏朵粬

- 褰撳墠 Go 璺敱浠嶄娇鐢?`auth_user` 浣滀负鐢ㄦ埛琛紝鍥犳淇濈暀璇ヨ〃銆?- `Canvas`銆乣Screenplay`銆乣ScreenplayEpisode`銆乣PromptDebug*`銆乣VendorConnectionConfig` 浠ュ強涓€鎵?`legacy.*` Django/Celery/token 琛ㄥ凡涓嶅啀娉ㄥ唽鍒板綋鍓嶈嚜鍔ㄨ縼绉绘竻鍗曘€?
### 褰撳墠淇濈暀鐨勪笟鍔¤〃

褰撳墠 MySQL `videos` 搴撴竻鐞嗗悗鍙繚鐣?26 寮犺〃锛?
- `auth_user`
- `model_providers`
- `model_usage_logs`
- `prompt_template_sets`
- `prompt_templates`
- `global_variables`
- `series`
- `projects`
- `project_stages`
- `project_model_configs`
- `project_model_configs_rewrite_providers`
- `project_model_configs_storyboard_providers`
- `project_model_configs_image_providers`
- `project_model_configs_camera_providers`
- `project_model_configs_video_providers`
- `episode_task_queue`
- `project_asset_bindings`
- `content_rewrites`
- `storyboards`
- `generated_images`
- `camera_movements`
- `generated_videos`
- `multi_grid_image_tasks`
- `multi_grid_tiles`
- `edited_images`
- `video_provider_settings`

宸插垹闄ょ殑鏃ц〃绫诲埆鍖呮嫭锛欴jango auth 鏉冮檺/缁勫叧绯汇€丏jango migration/session/admin銆丆elery beat銆乼oken blacklist銆乣user_preferences`銆乣prompt_debug_*`銆乣screenplays`銆乣screenplay_episodes`銆乣linknow_canvases`銆乣vendor_connection_configs`銆?
## 7. 杩愯涓庨儴缃叉柟寮?
### Docker Compose

`docker-compose.yml` 褰撳墠缂栨帓 4 涓湇鍔★細

- `mysql`
- `redis`
- `backend`
- `frontend`

榛樿澶栭儴璁块棶锛?
- 鍓嶇锛歚http://127.0.0.1:41781`
- 鍚庣锛氬鍣ㄥ唴 `:8010`锛岀敱鍓嶇 Nginx 浠ｇ悊

### Backend 瀹瑰櫒鍚姩閫昏緫

`docker/backend/entrypoint.sh` 浼氾細

1. 绛夊緟 MySQL 鍙繛鎺?2. 榛樿鎵ц `videoBackend migrate-schema`
3. 鍚姩 `videoBackend serve`

鏈湴鐩存帴杩愯 `serve` 鏃讹紝`bootstrap.New` 涔熶細纭繚 `video_provider_settings` 瀛樺湪锛涘鏋滆繍琛屼腑鐨勬棫杩涚▼鏈縼绉诲鑷磋缃〉淇濆瓨鎶?MySQL 1146 缂鸿〃锛宍video_provider_settings` handler 浼氬崟琛ㄨ縼绉诲悗閲嶈瘯涓€娆°€?
### Frontend 寮€鍙戞ā寮?
`frontend/config/webpack.dev.js`锛?
- 鏈湴寮€鍙戠鍙ｏ細`3000`
- `/api`銆乣/media` 浠ｇ悊鍒?`http://127.0.0.1:8010`

### Frontend 鐢熶骇鏋勫缓

- 鏋勫缓鍛戒护锛歚npm run build`
- 杈撳嚭鐩綍锛氶」鐩牴鐩綍 `dist/`

## 8. 閰嶇疆涓庢晱鎰熶俊鎭?
### 鏍稿績閰嶇疆鏂囦欢

- `config/config.yml`锛氬簲鐢ㄣ€佺鍙ｃ€佹棩蹇椼€佸瓨鍌ㄣ€丷edis銆丄gent銆丄IProfiles
- `config/gorm_v2.yml`锛歁ySQL 杩炴帴鍙傛暟
- `config/ai_model_profiles.yaml`锛氬閮?AI 鎺ュ彛閰嶇疆

瑙嗛 API 閰嶇疆杩佺Щ鍚庯紝姝ｅ父杩愯鏃朵互 MySQL 鐨?`video_provider_settings` 涓哄噯銆傚綋鍓嶉粯璁ょ瀛愪负鐏北寮曟搸 Visual 鍥剧敓瑙嗛閰嶇疆锛沗config/ai_model_profiles.yaml` 鐨?`video` 鑺傜偣浠呬繚鐣欎负鍘嗗彶鍏煎鍙傝€冦€?
### 鐜鍙橀噺瑕嗙洊鍓嶇紑

Go 鍚庣鏀寔 `VIDEO_BACKEND_*` 褰㈠紡瑕嗙洊閰嶇疆锛屼緥濡傦細

- `VIDEO_BACKEND_SERVER_PORT`
- `VIDEO_BACKEND_MYSQL_HOST`
- `VIDEO_BACKEND_MYSQL_PASSWORD`
- `VIDEO_BACKEND_STORAGE_ROOT`
- `VIDEO_BACKEND_AI_PROFILES_FILE`

### 閲嶈鎻愰啋

- `config/ai_model_profiles.yaml` 褰撳墠鍖呭惈鐪熷疄 API Key锛屽悗缁鏋滆澶栧彂浠撳簱銆佹埅鍥炬垨鍚屾鍒板叾浠栫幆澧冿紝蹇呴』鍏堣劚鏁忋€?- `config/gorm_v2.yml` 閲屼篃瀛樺湪鏁版嵁搴撳彛浠わ紝澶勭悊鏂瑰紡鍚屼笂銆?
## 9. 褰撳墠浠撳簱鐘舵€佷笌娉ㄦ剰浜嬮」

### 宸茬‘璁ょ幇璞?
- 褰撳墠鐩綍娌℃湁 `.git/`锛屼笉鏄竴涓彲鐩存帴浣跨敤 `git status` 鐨勬爣鍑嗗伐浣滄爲銆?- 浠撳簱鍐呭寘鍚ぇ閲忚繍琛屼骇鐗╁拰鍘嗗彶娈嬬暀锛屼緥濡傦細
  - `dist/`
  - `frontend/node_modules/`
  - `storage/`
  - `handler.test`
  - `example-prompt-file.txt`
  - 鑻ュ共 `*.go.<闅忔満鍚庣紑>` 澶囦唤鏂囦欢

### 寮€鍙戞椂鐨勬敞鎰忕偣

- `pythonbackend/` 涓嶅啀鏄富鍚庣鍏ュ彛锛屼絾 `Storage.MediaRoot` 浠嶉粯璁ゆ寚鍚?`pythonbackend/media`锛屼笉鑳介殢鎰忓垹闄ゃ€?- 鍓嶇浠ｇ爜閲屼繚鐣欎簡澶ч噺姣斿綋鍓?Go 璺敱鏇村畬鏁寸殑鏃?API 灏佽涓庨〉闈㈡ā鍧椼€?- 鍥犳锛屾敼鍓嶇鍓嶄竴瀹氳鍏堟牳瀵?`internal/http/router/router.go`锛屼笉瑕佸亣璁惧墠绔凡鏈夎皟鐢ㄥ氨浠ｈ〃 Go 鍚庣宸茬粡瀹炵幇銆?- 鈥滆祫浜х鐞嗏€濋〉闈㈢洰鍓嶅熀浜?`prompts/variables` 杩欏鎺ュ彛锛屼笉鏄崟鐙殑璧勪骇琛ㄦ帴鍙ｃ€?- 涓嶈鎶?`internal/domain/legacy` 閲岀殑妯″瀷閲嶆柊鍔犲叆 `RegisteredModels()`锛屽惁鍒欐墽琛?`migrate-schema` 浼氭妸宸叉竻鐞嗙殑鏃ц〃閲嶆柊寤哄洖 MySQL銆?- 濡傞渶鍐嶆鏍稿鏁版嵁搴撴竻鐞嗙姸鎬侊紝鍏堣窇 `go run . prune-schema-plan`锛涘彧鏈夌‘璁ゅ垹闄ゆ竻鍗曞悎鐞嗗悗鍐嶈窇 `go run . prune-schema`銆?
## 10. 蹇€熸帴鎵嬪缓璁?
濡傛灉鍚庣画浠诲姟涓柇锛屽缓璁寜杩欎釜椤哄簭鎭㈠涓婁笅鏂囷細

1. 鍏堢湅 `docs/task-tracker.md`
2. 鍐嶇湅鏈枃浠?3. 鍐嶇湅 `main.go`
4. 鍐嶇湅 `internal/http/router/router.go`
5. 杩涘叆鏈浠诲姟鐩稿叧椤甸潰鎴?handler

甯哥敤鍒ゆ柇鍘熷垯锛?
- 鏀规帴鍙ｏ細浼樺厛鐪?`router.go` + 瀵瑰簲 `handler`
- 鏀规暟鎹細浼樺厛鐪?`internal/domain/*` + `internal/database/models.go`
- 鏀归儴缃诧細浼樺厛鐪?`Dockerfile` + `docker-compose.yml`
- 鏀瑰墠绔〉闈細浼樺厛鐪?`frontend/src/router/index.js` + 瀵瑰簲 `views/`
