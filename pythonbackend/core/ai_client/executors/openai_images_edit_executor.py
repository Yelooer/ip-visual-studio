"""Executor for OpenAI-compatible /images/edits endpoints."""

from __future__ import annotations

import json
import os
import time
import uuid
from typing import Any, Dict, List, Optional
from urllib.parse import urlparse

import requests

from core.ai_client.base import AIResponse, ImageEditClient as BaseImageEditClient
from core.ai_client.image_result_utils import (
    extract_image_urls_from_content,
    localize_image_item,
    normalize_result_data,
)
from core.ai_client.schemas import ImageEditRequest
from core.utils.file_storage import image_storage


class OpenAIImagesEditExecutor(BaseImageEditClient):
    """Compatible with providers that require multipart images/edits payloads."""

    def generate_from_image_edit_request(self, request: ImageEditRequest) -> AIResponse:
        return self._run_request(request=request)

    def _edit_image(
        self,
        image_url: str,
        prompt: str = "",
        mask_url: str = "",
        strength: float = 0.35,
        width: int = 1024,
        height: int = 1024,
        **kwargs,
    ) -> AIResponse:
        source_images = kwargs.get('source_images') or [image_url]
        request = ImageEditRequest(
            source_images=source_images,
            prompt=prompt,
            mask_image=mask_url,
            negative_prompt=kwargs.get('negative_prompt', ''),
            strength=strength,
            width=width,
            height=height,
            edit_mode=kwargs.get('edit_mode', 'img2img'),
            extra={
                'size': kwargs.get('size'),
                'output_format': kwargs.get('output_format'),
                'moderation': kwargs.get('moderation'),
                'quality': kwargs.get('quality'),
                'stream': kwargs.get('stream'),
                'partial_images': kwargs.get('partial_images'),
                'steps': kwargs.get('steps'),
            },
        )
        return self._run_request(request=request)

    def _run_request(
        self,
        request: ImageEditRequest,
        api_url: Optional[str] = None,
        api_key: Optional[str] = None,
        model_name: Optional[str] = None,
    ) -> AIResponse:
        start_time = time.time()
        request_url = api_url or self.api_url
        request_key = api_key or self.api_key
        request_model = model_name or self.model_name
        requested_timeout = request.extra.get('timeout')
        base_timeout = requested_timeout if requested_timeout not in (None, '') else self.config.get('timeout', 300)
        try:
            timeout = int(float(base_timeout))
        except (TypeError, ValueError):
            timeout = 300
        # Keep image-edit requests alive long enough for slower upstream generation.
        timeout = max(timeout, 210)

        resolved_size = request.extra.get('size') or request.size
        if not resolved_size:
            resolved_size = self._resolve_default_size_for_endpoint(request_url) or 'auto'

        form_data: Dict[str, Any] = {
            'model': request_model,
            'prompt': request.prompt,
            'size': resolved_size,
            'output_format': request.extra.get('output_format') or 'png',
            'moderation': request.extra.get('moderation') or 'auto',
            'quality': request.extra.get('quality') or 'auto',
            'stream': request.extra.get('stream', False),
            'partial_images': request.extra.get('partial_images', 1),
            'edit_mode': request.edit_mode or 'img2img',
            'strength': request.strength,
        }
        if request.mask_image:
            form_data['mask'] = request.mask_image
        if request.negative_prompt:
            form_data['negative_prompt'] = request.negative_prompt
        if request.extra.get('steps'):
            form_data['steps'] = request.extra['steps']

        headers = {
            'Authorization': f'Bearer {request_key}',
        }

        files = self._build_multipart_images(request.source_images, timeout)
        if not files:
            return AIResponse(success=False, error='未提供可用参考图，无法调用 images/edits。')

        session = requests.Session()
        session.trust_env = False
        try:
            response = session.post(
                request_url,
                headers=headers,
                data=form_data,
                files=files,
                timeout=(15, timeout),
            )
            if response.status_code != 200:
                return AIResponse(
                    success=False,
                    error=f'API请求失败: {response.status_code} - {response.text}',
                )

            result = self._parse_response_payload(response)
            latency_ms = int((time.time() - start_time) * 1000)
            result_data = normalize_result_data(result.get('data'))
            if not result_data:
                fallback_urls = self._extract_urls_from_payload(result)
                if fallback_urls:
                    result_data = [{'url': item} for item in fallback_urls]
            if not result_data:
                return AIResponse(
                    success=False,
                    error='响应格式错误: 未从返回结果中解析到图片数据',
                    metadata={
                        'latency_ms': latency_ms,
                        'model': request_model,
                        'request_url': request_url,
                    },
                )

            localized_data = []
            for item in result_data:
                if not item.get('url') and not item.get('b64_json'):
                    continue
                localized_item = localize_image_item(
                    item=item,
                    width=request.width or 1024,
                    height=request.height or 1024,
                    timeout=timeout,
                )
                localized_item['source_image_url'] = request.primary_source_image
                localized_data.append(localized_item)

            if not localized_data:
                return AIResponse(
                    success=False,
                    error='响应格式错误: 未从 data 中解析到有效图片结果',
                )

            return AIResponse(
                success=True,
                text='\n'.join(item.get('url', '') for item in localized_data if item.get('url')),
                data=localized_data,
                metadata={
                    'latency_ms': latency_ms,
                    'model': request_model,
                    'request_url': request_url,
                    'source_image_url': request.primary_source_image,
                    'strength': request.strength,
                    'usage': result.get('usage', {}),
                },
            )
        except requests.exceptions.RequestException as exc:
            return AIResponse(success=False, error=f'网络请求错误: {str(exc)}')
        except ValueError as exc:
            return AIResponse(success=False, error=f'响应解析错误: {str(exc)}')
        except Exception as exc:
            return AIResponse(success=False, error=f'未知错误: {str(exc)}')
        finally:
            session.close()
            for _, file_tuple in files:
                file_obj = file_tuple[1]
                try:
                    path = file_obj.name
                    file_obj.close()
                    if path and os.path.exists(path) and os.path.basename(path).startswith('.tmp_'):
                        os.remove(path)
                except Exception:
                    pass

    def _build_multipart_images(self, source_images: List[Any], timeout: int):
        files = []
        for image_ref in source_images or []:
            loaded = self._load_image_file(image_ref, timeout)
            if not loaded:
                continue
            filename, content_type, file_obj = loaded
            files.append(('image[]', (filename, file_obj, content_type)))
        return files

    def _load_image_file(self, image_ref: Any, timeout: int):
        if not image_ref:
            return None
        image_url = str(image_ref)

        if image_url.startswith('/api/v1/content/storage/image/'):
            relative_path = image_url.split('/api/v1/content/storage/image/', 1)[1]
            full_path = image_storage.base_dir / relative_path
            if not full_path.exists():
                return None
            file_obj = open(full_path, 'rb')
            return full_path.name, self._guess_content_type(full_path.name), file_obj

        if image_url.startswith('http://') or image_url.startswith('https://'):
            session = requests.Session()
            session.trust_env = False
            try:
                response = session.get(image_url, timeout=(15, timeout))
                response.raise_for_status()
                suffix = os.path.basename(urlparse(image_url).path) or f'image_{uuid.uuid4().hex}.png'
                temp_path = image_storage.base_dir / f'.tmp_{uuid.uuid4().hex}_{suffix}'
                temp_path.parent.mkdir(parents=True, exist_ok=True)
                temp_path.write_bytes(response.content)
                file_obj = open(temp_path, 'rb')
                content_type = response.headers.get('Content-Type') or self._guess_content_type(suffix)
                return suffix, content_type, file_obj
            finally:
                session.close()

        return None

    def _guess_content_type(self, filename: str) -> str:
        lower = str(filename).lower()
        if lower.endswith('.jpg') or lower.endswith('.jpeg'):
            return 'image/jpeg'
        if lower.endswith('.webp'):
            return 'image/webp'
        if lower.endswith('.gif'):
            return 'image/gif'
        return 'image/png'

    def _resolve_default_size_for_endpoint(self, request_url: str) -> str:
        parsed = urlparse(request_url or '')
        hostname = (parsed.hostname or '').lower()
        path = (parsed.path or '').rstrip('/')
        if hostname == '88996api.cloud' and path.endswith('/images/edits'):
            return '944x1664'
        return ''

    def _parse_response_payload(self, response: requests.Response) -> Dict[str, Any]:
        content_type = (response.headers.get('Content-Type') or '').lower()
        body = response.text or ''

        if 'application/json' in content_type:
            return response.json()
        if 'text/event-stream' in content_type or body.lstrip().startswith('data:'):
            return self._parse_stream_payload(body)
        return {'raw_text': body}

    def _parse_stream_payload(self, stream_text: str) -> Dict[str, Any]:
        data_items = []
        metadata: Dict[str, Any] = {}
        for line in stream_text.splitlines():
            line = line.strip()
            if not line.startswith('data:'):
                continue
            payload = line[5:].strip()
            if not payload or payload == '[DONE]':
                continue
            try:
                chunk = json.loads(payload)
            except ValueError:
                continue
            if not isinstance(chunk, dict):
                continue
            metadata.update({k: v for k, v in chunk.items() if k not in {'data'}})
            if any(key in chunk for key in ('url', 'image_url', 'output_url', 'b64_json')):
                data_items.append(chunk)
            chunk_data = chunk.get('data')
            if isinstance(chunk_data, list):
                data_items.extend(item for item in chunk_data if isinstance(item, dict))
            elif isinstance(chunk_data, dict):
                data_items.append(chunk_data)
        return {'data': data_items, 'metadata': metadata}

    def _extract_urls_from_payload(self, payload: Any) -> List[str]:
        queue = [payload]
        seen_ids = set()
        urls: List[str] = []

        while queue:
            node = queue.pop(0)
            node_id = id(node)
            if node_id in seen_ids:
                continue
            seen_ids.add(node_id)

            if isinstance(node, dict):
                for key, value in node.items():
                    if key in {'url', 'image_url', 'output_url'} and isinstance(value, str):
                        if value.startswith(('http://', 'https://', '/')):
                            urls.append(value)
                    if isinstance(value, (dict, list, str)):
                        queue.append(value)
                continue

            if isinstance(node, list):
                queue.extend(node)
                continue

            if isinstance(node, str):
                urls.extend(extract_image_urls_from_content(node))

        deduped = []
        seen = set()
        for url in urls:
            if url in seen:
                continue
            seen.add(url)
            deduped.append(url)
        return deduped

    def validate_config(self) -> bool:
        return bool(self.api_url and self.api_key and self.model_name)
