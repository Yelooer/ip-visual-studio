"""
AI ?????
??????? LLM??????????????? ModelProvider ?????????
"""

import time
import uuid
import logging
import threading
from dataclasses import dataclass, field
from pathlib import Path
from typing import Any, Dict, List, Optional
from urllib.parse import urlparse

import requests
import yaml
from django.conf import settings
from django.core.exceptions import ValidationError
from django.core.cache import cache
from rest_framework import permissions, status
from rest_framework.response import Response
from rest_framework.views import APIView

from apps.models.models import ModelProvider
from apps.models.serializers import ModelProviderListSerializer
from core.ai_client.base import AIResponse
from core.ai_client.executors.openai_images_edit_executor import OpenAIImagesEditExecutor
from core.ai_client.factory import create_ai_client
from core.ai_client.image_service import ImageGenerationService
from core.ai_client.image2video_client import VideoGeneratorClient
from core.ai_client.schemas import ImageEditRequest, Text2ImageRequest
from core.ai_client.volcengine_image2video_client import VolcengineImage2VideoClient
from core.utils.file_storage import image_storage, video_storage

logger = logging.getLogger(__name__)

VIDEO_TASK_SUCCESS_STATUSES = frozenset({'success', 'succeeded', 'completed'})
VIDEO_TASK_FAILED_STATUSES = frozenset({'failed', 'error', 'cancelled', 'canceled'})
IMAGE_TASK_STATUS_QUEUED = 'queued'
IMAGE_TASK_STATUS_RUNNING = 'running'
IMAGE_TASK_STATUS_SUCCEEDED = 'succeeded'
IMAGE_TASK_STATUS_FAILED = 'failed'
IMAGE_TASK_TTL_SECONDS = 60 * 60 * 6


PROVIDER_TYPE_LABELS = {
    'llm': 'LLM',
    'text2image': 'Image',
    'image2video': 'Video',
    'image_edit': 'Image Edit',
}

MODEL_CATEGORY_DEFINITIONS = [
    {
        'key': 'chat',
        'title': 'Chat Models',
        'description': 'Text generation and dialogue models.',
        'icon_name': 'Bot',
        'provider_type': 'llm',
    },
    {
        'key': 'image',
        'title': 'Image Models',
        'description': 'Text-to-image generation models.',
        'icon_name': 'Image',
        'provider_type': 'text2image',
    },
    {
        'key': 'video',
        'title': 'Video Models',
        'description': 'Video generation from text or image prompts',
        'icon_name': 'Video',
        'provider_type': 'image2video',
    },
    {
        'key': 'image_edit',
        'title': 'Image Edit Models',
        'description': 'Image editing and image-to-image models.',
        'icon_name': 'Palette',
        'provider_type': 'image_edit',
    },
]


@dataclass
class StaticVideoProfileProvider:
    id: str
    name: str
    provider_type: str
    api_url: str
    api_key: str
    model_name: str
    executor_class: str
    timeout: int = 60
    is_active: bool = True
    priority: int = 0
    max_tokens: int = 0
    temperature: float = 0.7
    top_p: float = 1.0
    extra_config: Dict[str, Any] = field(default_factory=dict)

    def get_provider_type_display(self) -> str:
        return PROVIDER_TYPE_LABELS.get(self.provider_type, self.provider_type)

    def get_default_executor(self) -> str:
        return self.executor_class


def _ensure_list(value: Any) -> List[Any]:
    """Normalize input into list."""
    if value is None or value == '':
        return []
    if isinstance(value, list):
        return value
    return [value]


def _extract_request_values(request, key: str) -> List[Any]:
    """Read request values while preserving list order for JSON and multipart."""
    data = getattr(request, 'data', None)
    if data is None:
        return []

    getlist = getattr(data, 'getlist', None)
    if callable(getlist):
        values = getlist(key)
        if values:
            return [item for item in values if item not in (None, '')]

    if hasattr(data, 'get'):
        value = data.get(key)
    else:
        value = None
    return [item for item in _ensure_list(value) if item not in (None, '')]


def _extract_reference_images(request) -> List[Any]:
    """
    Resolve image inputs with explicit precedence:
    images/source_images list > image list > single image.
    """
    for key in ('images', 'source_images', 'image'):
        values = _extract_request_values(request, key)
        if values:
            return values

        bracket_values = _extract_request_values(request, f'{key}[]')
        if bracket_values:
            return bracket_values

    files = getattr(request, 'FILES', None)
    if files is None:
        return []

    getlist = getattr(files, 'getlist', None)
    if not callable(getlist):
        return []

    for key in ('images', 'source_images', 'image', 'images[]', 'source_images[]', 'image[]'):
        values = [item for item in getlist(key) if item not in (None, '')]
        if values:
            return values
    return []


def _parse_int(value: Any, default: Optional[int] = None) -> Optional[int]:
    """Safely parse integer."""
    if value in (None, ''):
        return default
    try:
        return int(value)
    except (TypeError, ValueError):
        return default


def _parse_float(value: Any, default: Optional[float] = None) -> Optional[float]:
    """Safely parse float."""
    if value in (None, ''):
        return default
    try:
        return float(value)
    except (TypeError, ValueError):
        return default


def _parse_size(value: Any) -> Dict[str, Optional[int]]:
    """Parse image size string like 1024x1024."""
    if not value or not isinstance(value, str) or 'x' not in value.lower():
        return {'width': None, 'height': None}

    width_str, height_str = value.lower().split('x', 1)
    return {
        'width': _parse_int(width_str),
        'height': _parse_int(height_str),
    }


def _coerce_images_edits_url(api_url: str) -> str:
    """Normalize any image endpoint/base URL to `/images/edits`."""
    normalized = (api_url or '').strip()
    if not normalized:
        return ''

    parsed = urlparse(normalized)
    path = (parsed.path or '').rstrip('/')
    generations_suffix = '/images/generations'
    edits_suffix = '/images/edits'

    if path.endswith(edits_suffix):
        target_path = path
    elif path.endswith(generations_suffix):
        target_path = f"{path[:-len(generations_suffix)]}{edits_suffix}"
    elif not path:
        target_path = '/v1/images/edits'
    elif path.endswith('/v1') or path.endswith('/openai') or path.endswith('/v1beta/openai'):
        target_path = f'{path}{edits_suffix}'
    else:
        target_path = f'{path}{edits_suffix}'

    return parsed._replace(path=target_path, params='', query='', fragment='').geturl()


def _build_provider_payload(provider: ModelProvider) -> Dict[str, Any]:
    """Build provider payload in API response."""
    return {
        'id': str(provider.id),
        'name': provider.name,
        'provider_type': provider.provider_type,
        'provider_type_display': provider.get_provider_type_display(),
        'model_name': provider.model_name,
    }


def _infer_video_executor_class(api_url: str) -> str:
    path = urlparse((api_url or '').strip()).path.rstrip('/').lower()
    if path.endswith('/contents/generations/tasks'):
        return 'core.ai_client.volcengine_image2video_client.VolcengineImage2VideoClient'
    return 'core.ai_client.image2video_client.VideoGeneratorClient'


def _load_ai_model_profiles() -> Dict[str, Any]:
    profile_path = Path(settings.BASE_DIR) / 'config' / 'ai_model_profiles.yaml'
    if not profile_path.exists():
        return {}

    try:
        with profile_path.open('r', encoding='utf-8') as handle:
            loaded = yaml.safe_load(handle) or {}
    except Exception as exc:
        logger.warning('Failed to load ai_model_profiles.yaml: %s', exc)
        return {}

    return loaded if isinstance(loaded, dict) else {}


def _build_yaml_video_provider() -> Optional[StaticVideoProfileProvider]:
    profiles = _load_ai_model_profiles()
    video_profile = profiles.get('video')
    if not isinstance(video_profile, dict):
        return None

    api_url = str(video_profile.get('api_url') or '').strip()
    api_key = str(video_profile.get('api_key') or '').strip()
    model_name = str(video_profile.get('model') or '').strip()
    if not api_url or not api_key or not model_name:
        return None

    executor_class = str(video_profile.get('executor_class') or '').strip() or _infer_video_executor_class(api_url)
    extra_config = {
        key: value
        for key, value in video_profile.items()
        if key not in {
            'api_url',
            'api_key',
            'model',
            'executor_class',
            'timeout',
            'max_tokens',
            'temperature',
            'top_p',
        }
    }

    return StaticVideoProfileProvider(
        id='yaml-video-profile',
        name=str(video_profile.get('name') or 'YAML Video Profile'),
        provider_type='image2video',
        api_url=api_url,
        api_key=api_key,
        model_name=model_name,
        executor_class=executor_class,
        timeout=_parse_int(video_profile.get('timeout'), 60) or 60,
        max_tokens=_parse_int(video_profile.get('max_tokens'), 0) or 0,
        temperature=_parse_float(video_profile.get('temperature'), 0.7) or 0.7,
        top_p=_parse_float(video_profile.get('top_p'), 1.0) or 1.0,
        extra_config=extra_config,
    )


def _create_yaml_video_client(provider: StaticVideoProfileProvider):
    executor_class = (provider.executor_class or '').strip()
    extra_kwargs = dict(provider.extra_config or {})
    extra_kwargs.setdefault('timeout', provider.timeout)

    if executor_class == 'core.ai_client.volcengine_image2video_client.VolcengineImage2VideoClient':
        return VolcengineImage2VideoClient(
            api_url=provider.api_url,
            api_token=provider.api_key,
            model=provider.model_name,
            **extra_kwargs,
        )

    return VideoGeneratorClient(
        api_url=provider.api_url,
        api_token=provider.api_key,
        model=provider.model_name,
        **extra_kwargs,
    )


def _pick_provider(provider_type: str, model: str = '') -> Optional[ModelProvider]:
    """Pick active provider by model name or provider id."""
    queryset = ModelProvider.objects.filter(
        provider_type=provider_type,
        is_active=True,
    ).order_by('-priority', '-created_at')

    if model:
        provider = queryset.filter(model_name=model).first()
        if provider:
            return provider

        try:
            model_uuid = uuid.UUID(str(model).strip())
            provider = queryset.filter(id=model_uuid).first()
            if provider:
                return provider
        except (ValueError, TypeError, ValidationError, AttributeError):
            pass

    return queryset.first()


def _normalize_video_items(value: Any) -> List[Dict[str, Any]]:
    """Normalize mixed video response payloads into [{url: ...}] format."""
    if not value:
        return []

    if isinstance(value, list):
        normalized: List[Dict[str, Any]] = []
        for item in value:
            normalized.extend(_normalize_video_items(item))
        return normalized

    if isinstance(value, str):
        return [{'url': value}]

    if not isinstance(value, dict):
        return []

    direct_url = value.get('url') or value.get('video_url') or value.get('output_url')
    if isinstance(direct_url, str) and direct_url:
        item = dict(value)
        item['url'] = direct_url
        return [item]

    for nested_key in ('videos', 'data', 'content', 'metadata'):
        nested_value = value.get(nested_key)
        nested_items = _normalize_video_items(nested_value)
        if nested_items:
            return nested_items

    return []


def _dedupe_video_items(items: List[Dict[str, Any]]) -> List[Dict[str, Any]]:
    deduped: List[Dict[str, Any]] = []
    seen_urls = set()
    for item in items:
        if not isinstance(item, dict):
            continue
        url = str(item.get('url') or '').strip()
        if not url:
            continue
        if url in seen_urls:
            continue
        seen_urls.add(url)
        deduped.append(item)
    return deduped


def _image_task_cache_key(task_id: str) -> str:
    return f'ai:image_task:{task_id}'


class AIModelsView(APIView):
    """
    ??????
    GET /api/v1/ai/models
    """

    permission_classes = [permissions.IsAuthenticated]

    def get(self, request):
        provider_map = {}
        categories = []

        for category in MODEL_CATEGORY_DEFINITIONS:
            providers = ModelProvider.objects.filter(
                provider_type=category['provider_type'],
                is_active=True,
            ).order_by('-priority', '-created_at')
            serialized = ModelProviderListSerializer(providers, many=True).data
            provider_map[category['key']] = serialized
            categories.append({
                **category,
                'count': len(serialized),
                'items': serialized,
            })

        return Response({
            **provider_map,
            'categories': categories,
        })


class ChatCompletionsProxyView(APIView):
    """
    LLM ??????
    POST /api/v1/ai/chat/completions
    """

    permission_classes = [permissions.IsAuthenticated]

    def post(self, request):
        model = request.data.get('model', '')
        messages = request.data.get('messages', [])
        temperature = request.data.get('temperature', 0.7)
        max_tokens = request.data.get('max_tokens', 2000)

        if not messages:
            return Response(
                {'error': 'messages is required.'},
                status=status.HTTP_400_BAD_REQUEST,
            )

        provider = _pick_provider('llm', model)
        if not provider:
            return Response(
                {'error': 'No available LLM provider. Please configure ModelProvider.'},
                status=status.HTTP_503_SERVICE_UNAVAILABLE,
            )

        headers = {
            'Authorization': f'Bearer {provider.api_key}',
            'Content-Type': 'application/json',
        }
        payload = {
            'model': provider.model_name,
            'messages': messages,
            'temperature': temperature,
            'max_tokens': max_tokens,
            'stream': False,
        }

        try:
            start_time = time.time()
            upstream_response = requests.post(
                provider.api_url,
                headers=headers,
                json=payload,
                timeout=provider.timeout,
            )
            latency_ms = int((time.time() - start_time) * 1000)

            if upstream_response.status_code != 200:
                logger.error(
                    'LLM API request failed: status=%s provider=%s body=%s',
                    upstream_response.status_code,
                    provider.name,
                    upstream_response.text[:300],
                )
                return Response(
                    {'error': f'LLM API request failed: {upstream_response.status_code}'},
                    status=status.HTTP_502_BAD_GATEWAY,
                )

            result = upstream_response.json()
            if 'id' not in result:
                result['id'] = f'chatcmpl-{uuid.uuid4().hex[:8]}'
            result.setdefault('model', provider.model_name)
            result.setdefault('metadata', {})
            result['metadata'].update({
                'latency_ms': latency_ms,
                'provider': _build_provider_payload(provider),
            })
            return Response(result)

        except requests.Timeout:
            return Response(
                {'error': 'LLM API request timed out.'},
                status=status.HTTP_504_GATEWAY_TIMEOUT,
            )
        except Exception as exc:
            logger.error('LLM proxy error: %s', exc, exc_info=True)
            return Response(
                {'error': f'LLM proxy failed: {exc}'},
                status=status.HTTP_500_INTERNAL_SERVER_ERROR,
            )


class ImagesGenerationsProxyView(APIView):
    """
    ????????
    POST /api/v1/ai/images/generations
    """

    permission_classes = [permissions.IsAuthenticated]

    def _cache_image_task(self, task_id: str, payload: Dict[str, Any]) -> None:
        cache.set(_image_task_cache_key(task_id), payload, timeout=IMAGE_TASK_TTL_SECONDS)

    def _get_cached_image_task(self, task_id: str) -> Optional[Dict[str, Any]]:
        cached = cache.get(_image_task_cache_key(task_id))
        if isinstance(cached, dict):
            return cached
        return None

    def _build_error_status_code(self, error_text: str) -> int:
        lowered = str(error_text or '').lower()
        if 'timed out' in lowered or 'timeout' in lowered:
            return status.HTTP_504_GATEWAY_TIMEOUT
        if 'proxy' in lowered or 'connection refused' in lowered:
            return status.HTTP_503_SERVICE_UNAVAILABLE
        return status.HTTP_502_BAD_GATEWAY

    def _create_image_client(self, provider: ModelProvider, provider_type: str):
        if provider_type == 'image_edit':
            edit_api_url = _coerce_images_edits_url(provider.api_url)
            return OpenAIImagesEditExecutor(
                api_url=edit_api_url,
                api_key=provider.api_key,
                model_name=provider.model_name,
                timeout=provider.timeout,
                max_tokens=provider.max_tokens,
                temperature=provider.temperature,
                top_p=provider.top_p,
                **(provider.extra_config or {}),
            )
        return create_ai_client(provider)

    def _execute_image_generation(
        self,
        provider: ModelProvider,
        provider_type: str,
        context: Dict[str, Any],
    ) -> AIResponse:
        client = self._create_image_client(provider, provider_type)
        if provider_type == 'image_edit':
            return ImageGenerationService.edit(
                provider,
                ImageEditRequest(
                    source_images=context['reference_images'],
                    prompt=context['prompt'],
                    mask_image=context['mask'],
                    negative_prompt=context['negative_prompt'],
                    strength=context['strength'],
                    width=context['width'],
                    height=context['height'],
                    edit_mode=context['mode'] or 'img2img',
                    extra=context['extra'],
                ),
                client=client,
            )
        return ImageGenerationService.generate(
            provider,
            Text2ImageRequest(
                prompt=context['prompt'],
                negative_prompt=context['negative_prompt'],
                reference_images=context['reference_images'],
                width=context['width'],
                height=context['height'],
                aspect_ratio=context['aspect_ratio'],
                sample_count=context['sample_count'],
                seed=context['seed'],
                extra=context['extra'],
            ),
            client=client,
        )

    def _run_image_task(
        self,
        task_id: str,
        provider: ModelProvider,
        provider_type: str,
        context: Dict[str, Any],
    ) -> None:
        running_at = int(time.time())
        self._cache_image_task(task_id, {
            'status': IMAGE_TASK_STATUS_RUNNING,
            'created': running_at,
            'updated': running_at,
            'provider': _build_provider_payload(provider),
            'provider_type': provider_type,
            'model': provider.model_name,
        })
        try:
            result = self._execute_image_generation(provider, provider_type, context)
            if result.success:
                finished_at = int(time.time())
                self._cache_image_task(task_id, {
                    'status': IMAGE_TASK_STATUS_SUCCEEDED,
                    'created': running_at,
                    'updated': finished_at,
                    'provider': _build_provider_payload(provider),
                    'provider_type': provider_type,
                    'model': provider.model_name,
                    'result': {
                        'data': result.data if isinstance(result.data, list) else _ensure_list(result.data),
                        'text': result.text,
                        'metadata': result.metadata or {},
                    },
                })
                return
            finished_at = int(time.time())
            self._cache_image_task(task_id, {
                'status': IMAGE_TASK_STATUS_FAILED,
                'created': running_at,
                'updated': finished_at,
                'provider': _build_provider_payload(provider),
                'provider_type': provider_type,
                'model': provider.model_name,
                'error': result.error or 'Image generation failed.',
                'metadata': result.metadata or {},
            })
        except Exception as exc:
            finished_at = int(time.time())
            self._cache_image_task(task_id, {
                'status': IMAGE_TASK_STATUS_FAILED,
                'created': running_at,
                'updated': finished_at,
                'provider': _build_provider_payload(provider),
                'provider_type': provider_type,
                'model': provider.model_name,
                'error': str(exc),
                'metadata': {},
            })

    def _resolve_provider_type(self, request) -> str:
        mode = str(request.data.get('mode', '') or request.data.get('edit_mode', '')).lower()
        source_images = _extract_reference_images(request)
        mask = request.data.get('mask') or request.data.get('mask_image')

        if mode in {'inpaint', 'img2img', 'image_edit', 'edit'}:
            return 'image_edit'
        if mask:
            return 'image_edit'
        if request.data.get('provider_type') == 'image_edit':
            return 'image_edit'
        if source_images and request.data.get('force_edit') is True:
            return 'image_edit'
        return 'text2image'

    def _build_request_context(self, request) -> Dict[str, Any]:
        size = _parse_size(request.data.get('size'))
        width = _parse_int(request.data.get('width'), size['width'])
        height = _parse_int(request.data.get('height'), size['height'])
        reference_images = _extract_reference_images(request)
        payload_model = request.data.get('model', '')

        return {
            'model': payload_model,
            'prompt': request.data.get('prompt', ''),
            'negative_prompt': request.data.get('negative_prompt', ''),
            'mask': request.data.get('mask') or request.data.get('mask_image') or '',
            'width': width,
            'height': height,
            'reference_images': reference_images,
            'aspect_ratio': request.data.get('aspect_ratio') or request.data.get('ratio') or '',
            'sample_count': _parse_int(request.data.get('n'), _parse_int(request.data.get('sample_count'), 1)) or 1,
            'seed': _parse_int(request.data.get('seed')),
            'strength': _parse_float(request.data.get('strength'), 0.35) or 0.35,
            'mode': request.data.get('mode') or request.data.get('edit_mode') or '',
            'extra': {
                key: value for key, value in request.data.items()
                if key not in {
                    'model', 'prompt', 'negative_prompt', 'mask', 'mask_image', 'width', 'height',
                    'image', 'images', 'source_images', 'aspect_ratio', 'ratio', 'n', 'sample_count',
                    'seed', 'strength', 'mode', 'edit_mode', 'size', 'provider_type', 'force_edit',
                }
            },
        }

    def _normalize_image_result(
        self,
        result: AIResponse,
        provider: ModelProvider,
        provider_type: str,
    ) -> Response:
        if not result.success:
            status_code = self._build_error_status_code(result.error or '')
            return Response({
                'error': result.error or 'Image generation failed.',
                'metadata': result.metadata or {},
            }, status=status_code)
        return Response({
            'id': f'imggen-{uuid.uuid4().hex[:8]}',
            'object': 'list',
            'created': int(time.time()),
            'model': provider.model_name,
            'provider': _build_provider_payload(provider),
            'provider_type': provider_type,
            'data': result.data if isinstance(result.data, list) else _ensure_list(result.data),
            'text': result.text,
            'metadata': result.metadata,
        })

    def post(self, request):
        provider_type = self._resolve_provider_type(request)
        context = self._build_request_context(request)
        wait_mode = str(request.data.get('wait', 'sync')).lower()
        async_requested = wait_mode in {'0', 'false', 'no', 'off', 'async'}

        if not context['prompt']:
            return Response(
                {'error': 'prompt is required.'},
                status=status.HTTP_400_BAD_REQUEST,
            )

        provider = _pick_provider(provider_type, context['model'])
        if not provider and provider_type == 'image_edit':
            # Keep image-edit flow, but allow reusing a provider configured under text2image.
            provider = _pick_provider('text2image', context['model'])
        if not provider:
            return Response(
                {'error': f'No available {PROVIDER_TYPE_LABELS.get(provider_type, provider_type)} provider.'},
                status=status.HTTP_503_SERVICE_UNAVAILABLE,
            )

        if async_requested:
            task_id = f'imgtask-{uuid.uuid4().hex}'
            now_ts = int(time.time())
            self._cache_image_task(task_id, {
                'status': IMAGE_TASK_STATUS_QUEUED,
                'created': now_ts,
                'updated': now_ts,
                'provider': _build_provider_payload(provider),
                'provider_type': provider_type,
                'model': provider.model_name,
            })
            thread = threading.Thread(
                target=self._run_image_task,
                args=(task_id, provider, provider_type, context),
                daemon=True,
            )
            thread.start()
            return Response({
                'id': task_id,
                'object': 'image.task',
                'created': now_ts,
                'task_id': task_id,
                'status': IMAGE_TASK_STATUS_QUEUED,
                'provider': _build_provider_payload(provider),
                'provider_type': provider_type,
                'model': provider.model_name,
                'poll_url': f'/api/v1/ai/images/tasks/{task_id}',
            }, status=status.HTTP_202_ACCEPTED)

        try:
            ai_response = self._execute_image_generation(provider, provider_type, context)
            return self._normalize_image_result(ai_response, provider, provider_type)
        except Exception as exc:
            logger.error('Image generation proxy error: %s', exc, exc_info=True)
            return Response(
                {'error': f'Image generation proxy failed: {exc}'},
                status=status.HTTP_500_INTERNAL_SERVER_ERROR,
            )


class ImageTaskStatusProxyView(APIView):
    """Poll asynchronous image generation task status."""

    permission_classes = [permissions.IsAuthenticated]

    def get(self, request, task_id):
        task = cache.get(_image_task_cache_key(task_id))
        if not isinstance(task, dict):
            return Response({
                'error': 'Image task not found or expired.',
                'task_id': task_id,
            }, status=status.HTTP_404_NOT_FOUND)

        status_value = task.get('status')
        if status_value in {IMAGE_TASK_STATUS_QUEUED, IMAGE_TASK_STATUS_RUNNING}:
            return Response({
                'id': task_id,
                'object': 'image.task',
                'task_id': task_id,
                'status': status_value,
                'created': task.get('created'),
                'updated': task.get('updated'),
                'provider': task.get('provider'),
                'provider_type': task.get('provider_type'),
                'model': task.get('model'),
            }, status=status.HTTP_200_OK)

        if status_value == IMAGE_TASK_STATUS_FAILED:
            error_text = str(task.get('error') or 'Image generation failed.')
            lowered = error_text.lower()
            if 'timed out' in lowered or 'timeout' in lowered:
                status_code = status.HTTP_504_GATEWAY_TIMEOUT
            elif 'proxy' in lowered or 'connection refused' in lowered:
                status_code = status.HTTP_503_SERVICE_UNAVAILABLE
            else:
                status_code = status.HTTP_502_BAD_GATEWAY
            return Response({
                'id': task_id,
                'object': 'image.task',
                'task_id': task_id,
                'status': status_value,
                'error': error_text,
                'metadata': task.get('metadata') or {},
                'provider': task.get('provider'),
                'provider_type': task.get('provider_type'),
                'model': task.get('model'),
            }, status=status_code)

        result_payload = task.get('result') if isinstance(task.get('result'), dict) else {}
        return Response({
            'id': f'imggen-{uuid.uuid4().hex[:8]}',
            'object': 'list',
            'created': int(time.time()),
            'task_id': task_id,
            'status': status_value,
            'model': task.get('model'),
            'provider': task.get('provider'),
            'provider_type': task.get('provider_type'),
            'data': result_payload.get('data') or [],
            'text': result_payload.get('text') or '',
            'metadata': result_payload.get('metadata') or {},
        }, status=status.HTTP_200_OK)


class VideosGenerationsProxyView(APIView):
    """
    ????????
    POST /api/v1/ai/videos/generations
    """

    permission_classes = [permissions.IsAuthenticated]

    def _build_generation_kwargs(self, request, provider: ModelProvider, image_inputs: List[Any], image_base64: Any, image_base64s: List[Any]) -> Dict[str, Any]:
        return {
            'model': provider.model_name,
            'image_uri': image_inputs[0] if image_inputs else '',
            'image_uris': image_inputs,
            'image_base64': image_base64,
            'image_base64s': image_base64s,
            'image_mime_type': request.data.get('image_mime_type', 'image/jpeg'),
            'duration_seconds': _parse_int(request.data.get('duration_seconds'), _parse_int(request.data.get('duration'), 5)) or 5,
            'sample_count': _parse_int(request.data.get('sample_count'), _parse_int(request.data.get('n'), 1)) or 1,
            'aspect_ratio': request.data.get('aspect_ratio') or request.data.get('ratio') or '16:9',
            'resolution': request.data.get('resolution'),
            'seed': _parse_int(request.data.get('seed')),
            'negative_prompt': request.data.get('negative_prompt'),
            'generate_audio': request.data.get('generate_audio', True),
            'camera_movement_description': (
                request.data.get('camera_movement_description')
                or request.data.get('cameraMovementDescription')
                or ''
            ),
        }

    def _normalize_task_id(self, task_result: Any) -> str:
        if isinstance(task_result, dict):
            data = task_result.get('data')
            if isinstance(data, dict):
                return str(data.get('task_id') or data.get('id') or '')
            return str(task_result.get('task_id') or task_result.get('id') or '')
        return str(task_result or '')

    def _normalize_video_result(self, result: Any) -> Dict[str, Any]:
        if isinstance(result, AIResponse):
            return {
                'success': result.success,
                'data': result.data if isinstance(result.data, list) else _ensure_list(result.data),
                'metadata': result.metadata,
                'error': result.error,
            }

        if isinstance(result, dict):
            normalized_data = result.get('data', [])
            if not isinstance(normalized_data, list):
                normalized_data = _ensure_list(normalized_data)
            return {
                'success': result.get('success', True),
                'data': normalized_data,
                'metadata': result.get('metadata', {}),
                'error': result.get('error'),
            }

        return {
            'success': False,
            'data': [],
            'metadata': {},
            'error': 'Unrecognized video response format.',
        }

    def post(self, request):
        prompt = request.data.get('prompt', '')
        provider = _build_yaml_video_provider()
        image_inputs = _ensure_list(request.data.get('images') or request.data.get('source_images'))
        image_input = request.data.get('image_url') or request.data.get('image')
        if image_input and image_input not in image_inputs:
            image_inputs.insert(0, image_input)
        image_base64 = request.data.get('image_base64')
        image_base64s = _ensure_list(request.data.get('image_base64s'))

        if not prompt:
            return Response(
                {'error': 'prompt is required.'},
                status=status.HTTP_400_BAD_REQUEST,
            )

        if not provider:
            return Response(
                {'error': 'No available video profile in ai_model_profiles.yaml.'},
                status=status.HTTP_503_SERVICE_UNAVAILABLE,
            )

        try:
            client = _create_yaml_video_client(provider)
            generation_kwargs = self._build_generation_kwargs(
                request,
                provider,
                image_inputs,
                image_base64,
                image_base64s,
            )

            if hasattr(client, 'create_video_task') and request.data.get('wait') is not True:
                task_result = client.create_video_task(prompt=prompt, **generation_kwargs)
                print(f'[VideosGenerationsProxyView] async create_video_task res: {task_result}')
                if isinstance(task_result, list):
                    raw_result = {
                        'success': True,
                        'data': task_result,
                        'metadata': {'mode': 'direct', 'provider': _build_provider_payload(provider)},
                    }
                else:
                    task_id = self._normalize_task_id(task_result)
                    if not task_id:
                        return Response(
                            {'error': 'Video task creation failed: missing task_id', 'raw_result': task_result},
                            status=status.HTTP_502_BAD_GATEWAY,
                        )
                    return Response(
                        {
                            'id': f'vidtask-{uuid.uuid4().hex[:8]}',
                            'object': 'video.task',
                            'created': int(time.time()),
                            'model': provider.model_name,
                            'provider': _build_provider_payload(provider),
                            'task_id': task_id,
                            'status': 'queued',
                            'metadata': {
                                'mode': 'async',
                                'request_url': getattr(client, '_build_create_video_url', lambda: provider.api_url)(),
                            },
                        },
                        status=status.HTTP_202_ACCEPTED,
                    )
            else:
                raw_result = client._generate_video(prompt=prompt, **generation_kwargs)
                print(f'[VideosGenerationsProxyView] sync generate_video res: {raw_result}')

            result = self._normalize_video_result(raw_result)
            if not result['success']:
                return Response(
                    {'error': result['error'] or 'Video generation failed.'},
                    status=status.HTTP_502_BAD_GATEWAY,
                )

            return Response({
                'id': f'vidgen-{uuid.uuid4().hex[:8]}',
                'object': 'list',
                'created': int(time.time()),
                'model': provider.model_name,
                'provider': _build_provider_payload(provider),
                'data': result['data'],
                'metadata': result['metadata'],
            })
        except Exception as exc:
            logger.error('Video generation proxy error: %s', exc, exc_info=True)
            return Response(
                {'error': f'Video generation proxy failed: {exc}'},
                status=status.HTTP_500_INTERNAL_SERVER_ERROR,
            )


class VideoTaskStatusProxyView(APIView):
    """
    ??????????
    GET /api/v1/ai/videos/tasks/<task_id>
    """

    permission_classes = [permissions.IsAuthenticated]

    def _build_task_status_fallback_urls(self, provider: ModelProvider, task_id: str) -> List[str]:
        """Build fallback task-status endpoints for providers that return `task_*` ids."""
        parsed = urlparse(provider.api_url)
        base_origin = f'{parsed.scheme}://{parsed.netloc}'.rstrip('/')
        return [
            f'{base_origin}/volc/v1/contents/generations/tasks/{task_id}',
            f'{base_origin}/v1/video/tasks/{task_id}',
            f'{base_origin}/v1/video/create/{task_id}',
        ]

    def _fetch_task_status_with_fallback(
        self,
        client: Any,
        provider: ModelProvider,
        task_id: str,
    ) -> Dict[str, Any]:
        """Query status with client endpoint first; then try known fallback endpoints."""
        try:
            result = client.get_task_status(task_id)
            if isinstance(result, dict):
                return result
            return {'data': result}
        except Exception as primary_exc:
            logger.warning(
                'Primary video task status lookup failed: task_id=%s error=%s',
                task_id,
                primary_exc,
            )

        headers = {
            'Authorization': f'Bearer {provider.api_key}',
            'Content-Type': 'application/json',
        }
        last_error: Optional[Exception] = None

        for fallback_url in self._build_task_status_fallback_urls(provider, task_id):
            try:
                response = requests.get(fallback_url, headers=headers, timeout=provider.timeout)
                response.raise_for_status()
                payload = response.json()
                if isinstance(payload, dict):
                    return payload
                return {'data': payload}
            except Exception as fallback_exc:
                last_error = fallback_exc
                logger.warning(
                    'Fallback video task status lookup failed: task_id=%s url=%s error=%s',
                    task_id,
                    fallback_url,
                    fallback_exc,
                )

        if last_error:
            raise last_error
        raise RuntimeError('No available status endpoint for video task')

    def _localize_completed_task_result(
        self,
        client: Any,
        provider: ModelProvider,
        task_result: Dict[str, Any],
    ) -> Dict[str, Any]:
        """Download remote video to local storage before returning completed task result."""
        status_value = str(task_result.get('status') or '').lower()
        if status_value not in VIDEO_TASK_SUCCESS_STATUSES:
            return task_result

        raw_video_items = _normalize_video_items(task_result)
        raw_video_items = _dedupe_video_items(raw_video_items)
        if not raw_video_items:
            return task_result

        timeout = int(getattr(provider, 'timeout', 60) or 60)
        if hasattr(client, '_localize_video_data'):
            localized_items = client._localize_video_data(raw_video_items, timeout)
        else:
            localized_items = raw_video_items

        normalized_local_items = _dedupe_video_items(_normalize_video_items(localized_items))
        if not normalized_local_items:
            return task_result

        localized_result = dict(task_result)
        localized_result['data'] = normalized_local_items
        localized_result['videos'] = normalized_local_items
        localized_result['localized'] = True

        first_url = normalized_local_items[0].get('url')
        if first_url:
            content = localized_result.get('content')
            if isinstance(content, dict):
                content_copy = dict(content)
                content_copy['video_url'] = first_url
                localized_result['content'] = content_copy
            else:
                localized_result['content'] = {'video_url': first_url}

            metadata = localized_result.get('metadata')
            if isinstance(metadata, dict):
                metadata_copy = dict(metadata)
                metadata_copy['url'] = first_url
                localized_result['metadata'] = metadata_copy

        return localized_result

    def get(self, request, task_id):
        provider = _build_yaml_video_provider()
        if not provider:
            return Response(
                {'error': 'No available video profile in ai_model_profiles.yaml.'},
                status=status.HTTP_503_SERVICE_UNAVAILABLE,
            )

        try:
            client = _create_yaml_video_client(provider)
            if not hasattr(client, 'get_task_status'):
                return Response(
                    {'error': 'Current video model does not support task status query.'},
                    status=status.HTTP_400_BAD_REQUEST,
                )

            task_result = self._fetch_task_status_with_fallback(client, provider, task_id)
            if not isinstance(task_result, dict):
                task_result = {'data': task_result}

            task_result = self._localize_completed_task_result(client, provider, task_result)
            task_result.setdefault('provider', _build_provider_payload(provider))
            task_result.setdefault('model', provider.model_name)
            task_result.setdefault('task_id', task_id)
            return Response(task_result)
        except Exception as exc:
            logger.error('Video task status proxy error: %s', exc, exc_info=True)
            return Response(
                {'error': f'Video task status query failed: {exc}'},
                status=status.HTTP_500_INTERNAL_SERVER_ERROR,
            )
class FileUploadView(APIView):
    """
    ??????
    POST /api/v1/ai/files/upload
    """

    permission_classes = [permissions.IsAuthenticated]

    def post(self, request):
        file = request.FILES.get('file')
        if not file:
            return Response(
                {'error': 'Please upload file in `file` field.'},
                status=status.HTTP_400_BAD_REQUEST,
            )

        content_type = file.content_type or ''
        filename = file.name

        try:
            file_content = file.read()

            if content_type.startswith('image/'):
                _, relative_path = image_storage.save_file(filename, file_content)
                url_path = f'storage/image/{relative_path}'
            else:
                _, relative_path = video_storage.save_file(filename, file_content)
                url_path = f'storage/video/{relative_path}'

            scheme = request.scheme
            host = request.get_host()
            file_url = f'{scheme}://{host}/{url_path}'

            return Response({
                'id': f'file-{uuid.uuid4().hex[:8]}',
                'filename': filename,
                'url': file_url,
                'size': len(file_content),
                'created_at': time.strftime('%Y-%m-%dT%H:%M:%SZ', time.gmtime()),
            }, status=status.HTTP_201_CREATED)

        except Exception as exc:
            logger.error('File upload error: %s', exc, exc_info=True)
            return Response(
                {'error': f'File upload failed: {exc}'},
                status=status.HTTP_500_INTERNAL_SERVER_ERROR,
            )
