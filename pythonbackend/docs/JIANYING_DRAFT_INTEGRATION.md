# 鍓槧鑽夌鐢熸垚鍔熻兘闆嗘垚鏂囨。

## 鍔熻兘姒傝堪

鍓槧鑽夌鐢熸垚鍔熻兘鍏佽鍦ㄥ浘鐢熻棰戦樁娈靛畬鎴愬悗锛岃嚜鍔ㄥ皢澶氫釜瑙嗛鐗囨鍜屽瓧骞曟嫾鎺ョ敓鎴愬壀鏄犺崏绋块」鐩紝鍙洿鎺ュ湪鍓槧涓墦寮€缂栬緫銆?
## 鏍稿績缁勪欢

### 1. JianyingDraftGenerator 鏈嶅姟绫?
**浣嶇疆:** `backend/core/services/jianying_draft_service.py`

**鑱岃矗:**
- 灏佽 pyJianYingDraft 搴撶殑澶嶆潅閫昏緫
- 鎻愪緵缁熶竴鐨勫壀鏄犺崏绋跨敓鎴愭帴鍙?- 鏀寔瑙嗛鎷兼帴銆佸瓧骞曟坊鍔犮€佽儗鏅煶涔愩€佽浆鍦哄姩鐢荤瓑

**涓昏鏂规硶:**

```python
# 鏂规硶1: 浠庤棰戞枃浠跺垪琛ㄧ敓鎴愯崏绋?draft_path = generator.generate_draft(
    project_name="鎴戠殑椤圭洰",
    video_files=["/path/to/video1.mp4", "/path/to/video2.mp4"],
    subtitles=["瀛楀箷1", "瀛楀箷2"],
    background_music="/path/to/music.mp3",
    width=1080,
    height=1920
)

# 鏂规硶2: 浠庨」鐩満鏅暟鎹敓鎴愯崏绋匡紙鎺ㄨ崘锛?draft_path = generator.generate_from_project_data(
    project_name="鎴戠殑椤圭洰",
    scenes=[
        {
            "video_urls": [{"url": "/path/to/video1.mp4"}],
            "narration_text": "杩欐槸绗竴涓満鏅殑瀛楀箷"
        },
        {
            "video_urls": [{"url": "/path/to/video2.mp4"}],
            "narration_text": "杩欐槸绗簩涓満鏅殑瀛楀箷"
        }
    ],
    background_music="/path/to/music.mp3"
)
```

### 2. Celery寮傛浠诲姟

**浣嶇疆:** `backend/apps/projects/tasks.py`

**浠诲姟鍚?** `generate_jianying_draft`

**鐗规€?**
- 寮傛鎵ц锛屼笉闃诲HTTP璇锋眰
- 閫氳繃Redis Pub/Sub瀹炴椂鎺ㄩ€佽繘搴?- 鏀寔澶辫触鑷姩閲嶈瘯锛堟渶澶?娆★級
- 瓒呮椂鎺у埗锛氳蒋瓒呮椂5鍒嗛挓锛岀‖瓒呮椂10鍒嗛挓

**鎵ц娴佺▼:**
1. 妫€鏌ヨ棰戠敓鎴愰樁娈垫槸鍚﹀畬鎴?2. 鎻愬彇鏈夋晥鐨勮棰戝満鏅暟鎹?3. 璋冪敤JianyingDraftGenerator鐢熸垚鑽夌
4. 灏嗚崏绋胯矾寰勪繚瀛樺埌Project.jianying_draft_path瀛楁
5. 閫氳繃Redis Pub/Sub鎺ㄩ€佸疄鏃惰繘搴?
### 3. REST API鎺ュ彛

**浣嶇疆:** `backend/apps/projects/views.py`

**鎺ュ彛:** `POST /api/v1/projects/{id}/generate-jianying-draft/`

**璇锋眰绀轰緥:**

```bash
curl -X POST "http://localhost:8000/api/v1/projects/{project_id}/generate-jianying-draft/" \
  -H "Authorization: Bearer EXAMPLE_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "background_music": "/path/to/music.mp3",
    "draft_folder_path": "/Users/username/Documents/JianyingPro Drafts",
    "music_volume": 0.6,
    "add_intro_animation": true,
    "subtitle_size": 15,
    "width": 1080,
    "height": 1920
  }'
```

**鍝嶅簲绀轰緥:**

```json
{
  "task_id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "channel": "ai_story:project:xxx-xxx-xxx:jianying_draft",
  "message": "鍓槧鑽夌鐢熸垚浠诲姟宸插惎鍔?,
  "websocket_url": "/ws/projects/xxx-xxx-xxx/jianying_draft/"
}
```

**鍓嶇鎺ユ敹瀹炴椂杩涘害:**

鏂瑰紡1: WebSocket璁㈤槄锛堟帹鑽愶級
```javascript
const ws = new WebSocket(`ws://localhost:8000/ws/projects/${projectId}/jianying_draft/`);

ws.onmessage = (event) => {
  const data = JSON.parse(event.data);

  if (data.type === 'stage_update') {
    console.log('杩涘害:', data.progress, '%');
    console.log('娑堟伅:', data.message);
  } else if (data.type === 'done') {
    console.log('鑽夌璺緞:', data.metadata.draft_path);
    console.log('瑙嗛鏁伴噺:', data.metadata.video_count);
  } else if (data.type === 'error') {
    console.error('閿欒:', data.error);
  }
};
```

鏂瑰紡2: Redis Pub/Sub锛堝悗绔洃鍚級
```python
import redis

r = redis.Redis.from_url(settings.REDIS_PUBSUB_URL)
pubsub = r.pubsub()
pubsub.subscribe(channel)

for message in pubsub.listen():
    if message['type'] == 'message':
        data = json.loads(message['data'])
        print(data)
```

### 4. 鏁版嵁搴撴ā鍨嬪瓧娈?
**浣嶇疆:** `backend/apps/projects/models.py`

**鏂板瀛楁:**

```python
class Project(models.Model):
    # ... 鍏朵粬瀛楁 ...
    jianying_draft_path = models.CharField(
        '鍓槧鑽夌璺緞',
        max_length=500,
        blank=True,
        default=''
    )
```

## 閰嶇疆璇存槑

### 1. 鍓槧鑽夌鏂囦欢澶归厤缃?
鍦?`config/settings/base.py` 涓坊鍔狅細

```python
# 鍓槧鑽夌鏂囦欢澶硅矾寰?# Windows: r"<local-jianying-drafts>"
# macOS: "/Users/username/Documents/JianyingPro Drafts"
JIANYING_DRAFT_FOLDER = os.path.expanduser('~/Documents/JianyingPro Drafts')
```

### 2. 瀛樺偍璺緞閰嶇疆

纭繚 `STORAGE_ROOT` 閰嶇疆姝ｇ‘锛岃棰戝拰闊抽鏂囦欢灏嗕粠姝よ矾寰勮鍙栵細

```python
STORAGE_ROOT = os.path.join(BASE_DIR, '..', 'storage')
```

鐩綍缁撴瀯锛?```
storage/
鈹溾攢鈹€ video/       # 鐢熸垚鐨勮棰戞枃浠?鈹溾攢鈹€ audio/       # 鑳屾櫙闊充箰鏂囦欢
鈹溾攢鈹€ image/       # 鐢熸垚鐨勫浘鐗囨枃浠?鈹斺攢鈹€ subtitle/    # 瀛楀箷鏂囦欢锛堝彲閫夛級
```

## 浣跨敤娴佺▼

### 瀹屾暣宸ヤ綔娴?
1. **鍒涘缓椤圭洰** 鈫?2. **鏂囨鏀瑰啓** 鈫?3. **鍒嗛暅鐢熸垚** 鈫?4. **鏂囩敓鍥?* 鈫?5. **杩愰暅鐢熸垚** 鈫?6. **鍥剧敓瑙嗛** 鈫?**7. 鐢熸垚鍓槧鑽夌**

### 璋冪敤绀轰緥

```python
# 1. 鍓嶇璋冪敤API鍚姩浠诲姟
POST /api/v1/projects/{project_id}/generate-jianying-draft/
{
  "background_music": "/path/to/music.mp3",
  "music_volume": 0.6
}

# 2. 鍚庣杩斿洖task_id鍜宑hannel
{
  "task_id": "...",
  "channel": "ai_story:project:xxx:jianying_draft"
}

# 3. 鍓嶇閫氳繃WebSocket璁㈤槄channel鎺ユ敹瀹炴椂杩涘害
ws://localhost:8000/ws/projects/{project_id}/jianying_draft/

# 4. 杩涘害娑堟伅绀轰緥
{
  "type": "stage_update",
  "status": "processing",
  "progress": 30,
  "message": "鎵惧埌 5 涓棰戠墖娈碉紝寮€濮嬬敓鎴愯崏绋?
}

# 5. 瀹屾垚娑堟伅绀轰緥
{
  "type": "done",
  "full_text": "/path/to/draft",
  "metadata": {
    "draft_path": "/Users/xxx/Documents/JianyingPro Drafts/椤圭洰鍚峗xxx",
    "video_count": 5
  }
}
```

## 鍙€夊弬鏁拌鏄?
| 鍙傛暟 | 绫诲瀷 | 榛樿鍊?| 璇存槑 |
|------|------|--------|------|
| `background_music` | string | null | 鑳屾櫙闊充箰鏂囦欢璺緞 |
| `draft_folder_path` | string | 閰嶇疆鍊?| 鑽夌淇濆瓨璺緞 |
| `music_volume` | float | 0.6 | 鑳屾櫙闊充箰闊抽噺锛?-1锛?|
| `music_fade_in` | string | "1s" | 闊充箰娣″叆鏃堕暱 |
| `music_fade_out` | string | "0s" | 闊充箰娣″嚭鏃堕暱 |
| `add_intro_animation` | boolean | true | 鏄惁涓虹涓€涓棰戞坊鍔犲叆鍦哄姩鐢?|
| `subtitle_font` | string | "鎶栭煶缇庡ソ浣? | 瀛楀箷瀛椾綋 |
| `subtitle_color` | tuple | (1, 0.749, 0.09) | 瀛楀箷棰滆壊RGB |
| `subtitle_size` | int | 15 | 瀛楀箷澶у皬 |
| `subtitle_position_y` | float | -0.73 | 瀛楀箷Y杞翠綅缃紙-1鍒?锛?|
| `width` | int | 1080 | 瑙嗛瀹藉害 |
| `height` | int | 1920 | 瑙嗛楂樺害锛堢珫灞忥級 |

## 閮ㄧ讲姝ラ

### 1. 瀹夎渚濊禆

```bash
cd backend
uv add pyJianYingDraft
```

### 2. 鍒涘缓鏁版嵁搴撹縼绉?
```bash
uv run python manage.py makemigrations projects
uv run python manage.py migrate
```

### 3. 閰嶇疆鍓槧鑽夌璺緞

缂栬緫 `config/settings/base.py`锛?
```python
JIANYING_DRAFT_FOLDER = os.path.expanduser('~/Documents/JianyingPro Drafts')
```

### 4. 鍚姩Celery Worker

```bash
# 纭繚Redis宸插惎鍔?brew services start redis  # macOS
# 鎴?docker run -d -p 6379:6379 redis:latest

# 鍚姩Celery Worker
uv run celery -A config worker -Q llm,image,video -l info
```

### 5. 鍚姩Django鏈嶅姟鍣?
```bash
# ASGI妯″紡锛堟帹鑽愶紝鏀寔WebSocket锛?./run_asgi.sh
# 鎴?daphne -b 0.0.0.0 -p 8000 config.asgi:application
```

## 鏁呴殰鎺掓煡

### 1. 浠诲姟鎵ц澶辫触

**妫€鏌elery Worker鏃ュ織:**
```bash
uv run celery -A config worker -l debug
```

**甯歌閿欒:**
- `ModuleNotFoundError: No module named 'pyJianYingDraft'`
  - 瑙ｅ喅锛歚uv add pyJianYingDraft`

- `FileNotFoundError: 瑙嗛鏂囦欢涓嶅瓨鍦╜
  - 妫€鏌TORAGE_ROOT閰嶇疆
  - 妫€鏌ヨ棰戞枃浠舵槸鍚﹀凡鐢熸垚

- `PermissionError: 鏃犳硶鍐欏叆鑽夌鏂囦欢澶筦
  - 妫€鏌IANYING_DRAFT_FOLDER璺緞鏉冮檺

### 2. WebSocket杩炴帴澶辫触

**妫€鏌SGI鏈嶅姟鍣ㄦ槸鍚﹁繍琛?**
```bash
ps aux | grep daphne
```

**妫€鏌ebSocket璺敱閰嶇疆:**
```bash
# 鍦―jango shell涓祴璇?cd backend && uv run python manage.py shell
>>> from apps.projects.routing import websocket_urlpatterns
>>> print(websocket_urlpatterns)
```

### 3. Redis杩炴帴澶辫触

**娴嬭瘯Redis杩炴帴:**
```bash
redis-cli ping  # 搴旇繑鍥?PONG
```

**妫€鏌edis閰嶇疆:**
```python
# config/settings/base.py
REDIS_PUBSUB_URL = 'redis://localhost:6379/2'
```

## 娴嬭瘯绀轰緥

### Python娴嬭瘯

```python
from core.services.jianying_draft_service import JianyingDraftGenerator

# 鍒涘缓鐢熸垚鍣?generator = JianyingDraftGenerator()

# 娴嬭瘯鏁版嵁
scenes = [
    {
        "video_urls": [{"url": "/path/to/video1.mp4"}],
        "narration_text": "绗竴涓満鏅?
    },
    {
        "video_urls": [{"url": "/path/to/video2.mp4"}],
        "narration_text": "绗簩涓満鏅?
    }
]

# 鐢熸垚鑽夌
draft_path = generator.generate_from_project_data(
    project_name="娴嬭瘯椤圭洰",
    scenes=scenes
)

print(f"鑽夌璺緞: {draft_path}")
```

### curl娴嬭瘯

```bash
# 鑾峰彇token
TOKEN=$(curl -X POST "http://localhost:8000/api/v1/auth/login/" \
  -H "Content-Type: application/json" \
  -d '{"username":"example-user","password":"example-password"}' \
  | jq -r '.access')

# 璋冪敤鎺ュ彛
curl -X POST "http://localhost:8000/api/v1/projects/{project_id}/generate-jianying-draft/" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "width": 1080,
    "height": 1920
  }'
```

## 娉ㄦ剰浜嬮」

1. **瑙嗛璺緞澶勭悊:**
   - 绯荤粺浼氳嚜鍔ㄥ皢URL杞崲涓烘湰鍦拌矾寰?   - 瑙嗛鏂囦欢蹇呴』瀛樺偍鍦?`STORAGE_ROOT/video/` 鐩綍涓?
2. **瀛楀箷鏁版嵁鏉ユ簮:**
   - 浠?`Storyboard.narration_text` 璇诲彇
   - 瑙嗛鐗囨浠?`GeneratedVideo` 鐨勫凡瀹屾垚璁板綍涓寜鍒嗛暅椤哄簭鑱氬悎
   - 濡傛灉瀛楀箷涓虹┖锛屽皢浣跨敤绌哄瓧绗︿覆

3. **鑽夌鍛藉悕瑙勫垯:**
   - 鏍煎紡锛歚{椤圭洰鍚峿_{椤圭洰ID}`
   - 鍏佽鏇挎崲宸插瓨鍦ㄧ殑鑽夌锛坄allow_replace=True`锛?
4. **鎬ц兘鑰冭檻:**
   - 瑙嗛鏁伴噺杈冨鏃讹紝鐢熸垚鏃堕棿浼氳緝闀?   - 寤鸿闄愬埗鍗曚釜椤圭洰鐨勮棰戠墖娈垫暟閲忓湪20涓互鍐?   - 鍙€氳繃璋冩暣Celery鐨剆oft_time_limit鍜宼ime_limit鏉ユ帶鍒惰秴鏃?
5. **璺ㄥ钩鍙板吋瀹规€?**
   - Windows鍜宮acOS鐨勫壀鏄犺崏绋胯矾寰勪笉鍚?   - 闇€瑕佹牴鎹搷浣滅郴缁熼厤缃纭殑JIANYING_DRAFT_FOLDER璺緞

## 鎵╁睍寮€鍙?
### 娣诲姞鑷畾涔夎浆鍦烘晥鏋?
缂栬緫 `core/services/jianying_draft_service.py`锛?
```python
def _add_video_segments(self, script, video_files, subtitles, options):
    # ... 鐜版湁浠ｇ爜 ...

    # 鍦ㄨ棰戠墖娈典箣闂存坊鍔犺浆鍦?    if previous_segment:
        # 娣诲姞杞満鏁堟灉
        # transition = draft.Transition(...)
        # script.add_transition(transition)
        pass
```

### 娣诲姞鑷畾涔夊瓧骞曟牱寮?
```python
# 鍦╫ptions涓坊鍔犳柊鍙傛暟
custom_style = options.get('subtitle_style', {})

text_segment = draft.TextSegment(
    text,
    timerange,
    font=custom_style.get('font', draft.FontType.鎶栭煶缇庡ソ浣?,
    style=draft.TextStyle(
        color=custom_style.get('color', (1, 0.749, 0.09)),
        size=custom_style.get('size', 15),
        # ... 鏇村鑷畾涔夊睘鎬?    )
)
```

## 鐩稿叧鏂囨。

- [pyJianYingDraft 瀹樻柟鏂囨。](https://github.com/yourusername/pyJianYingDraft)
- [Celery + Redis 娴佸紡鏋舵瀯](./CELERY_REDIS_STREAMING.md)
- [椤圭洰 API 鏂囨。](../README.md#API鏂囨。)
