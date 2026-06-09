# 鍓槧鑽夌鐢熸垚鍔熻兘 - 蹇€熷紑濮?
## 涓€銆佸墠缃潯浠?
1. 鉁?宸插畨瑁?pyJianYingDraft 渚濊禆
2. 鉁?椤圭洰鐨勮棰戠敓鎴愰樁娈靛凡瀹屾垚
3. 鉁?Redis 鏈嶅姟宸插惎鍔?4. 鉁?Celery Worker 宸茶繍琛?
## 浜屻€佸揩閫熼儴缃诧紙5鍒嗛挓锛?
### 姝ラ1: 鏁版嵁搴撹縼绉?
```bash
cd backend
uv run python manage.py makemigrations projects
uv run python manage.py migrate
```

### 姝ラ2: 閰嶇疆鍓槧璺緞锛堝彲閫夛級

缂栬緫 `backend/config/settings/base.py`锛屾坊鍔狅細

```python
# 鍓槧鑽夌鏂囦欢澶硅矾寰?JIANYING_DRAFT_FOLDER = os.path.expanduser('~/Documents/JianyingPro Drafts')
```

**榛樿璺緞:**
- macOS: `~/Documents/JianyingPro Drafts`
- Windows: 闇€鎵嬪姩閰嶇疆

### 姝ラ3: 閲嶅惎鏈嶅姟

```bash
# 閲嶅惎Django鏈嶅姟鍣紙ASGI妯″紡锛?./run_asgi.sh

# 閲嶅惎Celery Worker
uv run celery -A config worker -Q llm,image,video -l info
```

## 涓夈€丄PI璋冪敤绀轰緥

### 鏂瑰紡1: 浣跨敤curl

```bash
curl -X POST "http://localhost:8000/api/v1/projects/{椤圭洰ID}/generate-jianying-draft/" \
  -H "Authorization: Bearer EXAMPLE_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{}'
```

### 鏂瑰紡2: 浣跨敤Python requests

```python
import requests

# 鐧诲綍鑾峰彇token
response = requests.post('http://localhost:8000/api/v1/auth/login/', json={
    'username': 'example-user',
    'password': 'example-password'
})
token = response.json()['access']

# 璋冪敤鍓槧鑽夌鐢熸垚鎺ュ彛
response = requests.post(
    f'http://localhost:8000/api/v1/projects/{project_id}/generate-jianying-draft/',
    headers={'Authorization': f'Bearer {token}'},
    json={}  # 浣跨敤榛樿鍙傛暟
)

result = response.json()
print(f"浠诲姟ID: {result['task_id']}")
print(f"WebSocket URL: {result['websocket_url']}")
```

### 鏂瑰紡3: 浣跨敤JavaScript (鍓嶇)

```javascript
// 璋冪敤API
const response = await fetch(`/api/v1/projects/${projectId}/generate-jianying-draft/`, {
  method: 'POST',
  headers: {
    'Authorization': `Bearer ${token}`,
    'Content-Type': 'application/json'
  },
  body: JSON.stringify({
    music_volume: 0.6,
    add_intro_animation: true
  })
});

const { task_id, websocket_url } = await response.json();

// 寤虹珛WebSocket杩炴帴鎺ユ敹杩涘害
const ws = new WebSocket(`ws://localhost:8000${websocket_url}`);

ws.onmessage = (event) => {
  const data = JSON.parse(event.data);

  switch(data.type) {
    case 'stage_update':
      console.log(`杩涘害: ${data.progress}% - ${data.message}`);
      break;
    case 'done':
      console.log(`鑽夌璺緞: ${data.metadata.draft_path}`);
      console.log(`瑙嗛鏁伴噺: ${data.metadata.video_count}`);
      break;
    case 'error':
      console.error(`閿欒: ${data.error}`);
      break;
  }
};
```

## 鍥涖€佸父鐢ㄥ弬鏁伴厤缃?
### 鍩虹鍙傛暟锛堟帹鑽愶級

```json
{
  "width": 1080,
  "height": 1920,
  "music_volume": 0.6,
  "add_intro_animation": true
}
```

### 楂樼骇鍙傛暟

```json
{
  "background_music": "/path/to/music.mp3",
  "draft_folder_path": "/custom/path/to/drafts",
  "music_volume": 0.8,
  "music_fade_in": "2s",
  "music_fade_out": "1s",
  "add_intro_animation": true,
  "subtitle_size": 18,
  "subtitle_position_y": -0.7,
  "width": 1080,
  "height": 1920
}
```

## 浜斻€侀獙璇佺粨鏋?
### 1. 妫€鏌ヤ换鍔＄姸鎬?
```bash
# 鏂规硶1: 鏌ョ湅Celery鏃ュ織
tail -f celery.log

# 鏂规硶2: 鏌ョ湅Redis娑堟伅
redis-cli
> SUBSCRIBE ai_story:project:*

# 鏂规硶3: 鏌ヨ椤圭洰鏁版嵁
curl "http://localhost:8000/api/v1/projects/{椤圭洰ID}/" \
  -H "Authorization: Bearer EXAMPLE_TOKEN"
# 妫€鏌?jianying_draft_path 瀛楁
```

### 2. 鎵撳紑鍓槧楠岃瘉

1. 鎵撳紑鍓槧涓撲笟鐗?2. 鐐瑰嚮"鑽夌"鏍囩
3. 鎵惧埌鍚嶄负 `{椤圭洰鍚峿_{椤圭洰ID}` 鐨勮崏绋?4. 鐐瑰嚮鎵撳紑锛屾鏌ヨ棰戠墖娈靛拰瀛楀箷

## 鍏€佹晠闅滄帓鏌?
### 闂1: 浠诲姟绔嬪嵆澶辫触

**鍘熷洜:** 瑙嗛鐢熸垚闃舵鏈畬鎴?
**瑙ｅ喅:**
```bash
# 妫€鏌ラ」鐩樁娈电姸鎬?curl "http://localhost:8000/api/v1/projects/{椤圭洰ID}/stages/" \
  -H "Authorization: Bearer EXAMPLE_TOKEN"

# 纭繚 video_generation 闃舵 status 涓?"completed"
```

### 闂2: 鎵句笉鍒拌棰戞枃浠?
**鍘熷洜:** 瑙嗛鏂囦欢璺緞涓嶆纭?
**瑙ｅ喅:**
```bash
# 妫€鏌ュ瓨鍌ㄨ矾寰?ls backend/storage/video/

# 妫€鏌?STORAGE_ROOT 閰嶇疆
grep STORAGE_ROOT backend/config/settings/base.py
```

### 闂3: 鏉冮檺閿欒

**鍘熷洜:** 鏃犳硶鍐欏叆鍓槧鑽夌鏂囦欢澶?
**瑙ｅ喅:**
```bash
# macOS: 纭繚鐩綍瀛樺湪
mkdir -p ~/Documents/JianyingPro\ Drafts

# 妫€鏌ユ潈闄?ls -la ~/Documents/JianyingPro\ Drafts
```

### 闂4: Celery浠诲姟涓嶆墽琛?
**瑙ｅ喅:**
```bash
# 1. 妫€鏌edis鏄惁杩愯
redis-cli ping

# 2. 閲嶅惎Celery Worker
pkill -f "celery worker"
uv run celery -A config worker -Q llm,image,video -l debug

# 3. 鎵嬪姩娴嬭瘯浠诲姟
cd backend
uv run python manage.py shell
>>> from apps.projects.tasks import generate_jianying_draft
>>> result = generate_jianying_draft.delay('project-id', user_id=1)
>>> print(result.id)
```

## 涓冦€佹渶浣冲疄璺?
### 1. 瑙嗛鍛藉悕瑙勮寖

纭繚鐢熸垚鐨勮棰戞枃浠跺悕娓呮櫚鏄撴噦锛?- 鉁?`scene_001_intro.mp4`
- 鉂?`tmp_12345.mp4`

### 2. 瀛楀箷闀垮害鎺у埗

寤鸿姣忎釜鍦烘櫙鐨勫瓧骞曚笉瓒呰繃50涓瓧锛岄伩鍏嶆樉绀轰笉鍏ㄣ€?
### 3. 瑙嗛鐗囨鏁伴噺

- 寤鸿: 5-15涓棰戠墖娈?- 鏈€澶? 涓嶈秴杩?0涓紙鎬ц兘鑰冭檻锛?
### 4. 鑳屾櫙闊充箰鏍煎紡

- 鏀寔鏍煎紡: MP3, WAV, AAC
- 寤鸿鏃堕暱: 涓庢€昏棰戞椂闀夸竴鑷存垨绋嶉暱

### 5. 鑽夌绠＄悊

瀹氭湡娓呯悊鏃ц崏绋匡細
```bash
# 鏌ョ湅鑽夌澶у皬
du -sh ~/Documents/JianyingPro\ Drafts/*

# 鍒犻櫎30澶╁墠鐨勮崏绋?find ~/Documents/JianyingPro\ Drafts -name "*" -mtime +30 -type d -exec rm -rf {} \;
```

## 鍏€侀泦鎴愬埌鍓嶇UI

### Vue 3 绀轰緥

```vue
<template>
  <div>
    <button @click="generateDraft" :disabled="loading">
      {{ loading ? '鐢熸垚涓?..' : '鐢熸垚鍓槧鑽夌' }}
    </button>
    <div v-if="progress">杩涘害: {{ progress }}%</div>
    <div v-if="draftPath">鑽夌璺緞: {{ draftPath }}</div>
  </div>
</template>

<script setup>
import { ref } from 'vue';

const loading = ref(false);
const progress = ref(0);
const draftPath = ref('');

async function generateDraft() {
  loading.value = true;

  try {
    // 璋冪敤API
    const response = await fetch(`/api/v1/projects/${projectId}/generate-jianying-draft/`, {
      method: 'POST',
      headers: {
        'Authorization': `Bearer ${token}`,
        'Content-Type': 'application/json'
      },
      body: JSON.stringify({
        music_volume: 0.6
      })
    });

    const { websocket_url } = await response.json();

    // 寤虹珛WebSocket杩炴帴
    const ws = new WebSocket(`ws://localhost:8000${websocket_url}`);

    ws.onmessage = (event) => {
      const data = JSON.parse(event.data);

      if (data.type === 'stage_update') {
        progress.value = data.progress;
      } else if (data.type === 'done') {
        draftPath.value = data.metadata.draft_path;
        loading.value = false;
        ws.close();
      } else if (data.type === 'error') {
        alert(`閿欒: ${data.error}`);
        loading.value = false;
        ws.close();
      }
    };
  } catch (error) {
    console.error(error);
    loading.value = false;
  }
}
</script>
```

## 涔濄€佹€ц兘浼樺寲寤鸿

1. **缂撳瓨鑽夌璺緞:** 灏嗙敓鎴愮殑鑽夌璺緞缂撳瓨鍒版暟鎹簱锛岄伩鍏嶉噸澶嶇敓鎴?2. **寮傛澶勭悊:** 浣跨敤Celery寮傛鎵ц锛屼笉闃诲鐢ㄦ埛鎿嶄綔
3. **闄愭祦鎺у埗:** 闄愬埗鍗曚釜鐢ㄦ埛鍚屾椂鐢熸垚鐨勮崏绋挎暟閲?4. **娓呯悊鏈哄埗:** 瀹氭湡娓呯悊瓒呰繃30澶╃殑鏃ц崏绋?
## 鍗併€佷笅涓€姝?
- 馃摉 闃呰瀹屾暣鏂囨。: [backend/docs/JIANYING_DRAFT_INTEGRATION.md](./JIANYING_DRAFT_INTEGRATION.md)
- 馃敡 鑷畾涔夐厤缃? 璋冩暣瀛楀箷鏍峰紡銆佽浆鍦烘晥鏋滅瓑
- 馃殌 鍓嶇闆嗘垚: 灏嗗姛鑳介泦鎴愬埌Vue鍓嶇鐣岄潰
- 馃搳 鐩戞帶浼樺寲: 娣诲姞鎬ц兘鐩戞帶鍜岄敊璇拷韪?
## 鑱旂郴鏀寔

濡傛湁闂锛岃鏌ョ湅锛?- 璇︾粏鏂囨。: `backend/docs/JIANYING_DRAFT_INTEGRATION.md`
- 绯荤粺鏃ュ織: `backend/logs/`
- Celery鏃ュ織: Celery Worker杈撳嚭
