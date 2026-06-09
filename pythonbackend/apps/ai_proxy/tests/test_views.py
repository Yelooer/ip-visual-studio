from unittest.mock import Mock, patch

from django.contrib.auth.models import User
from django.core.files.uploadedfile import SimpleUploadedFile
from django.urls import reverse
from rest_framework import status
from rest_framework.test import APITestCase

from apps.models.models import ModelProvider


class AIProxyViewTests(APITestCase):
    def setUp(self):
        self.user = User.objects.create_user(username='tester', password='test-password')
        self.client.force_authenticate(self.user)

    def test_models_endpoint_groups_active_providers(self):
        ModelProvider.objects.create(
            name='Chat Provider',
            provider_type='llm',
            api_url='https://example.com/v1/chat/completions',
            api_key='key',
            model_name='gpt-test',
            executor_class='core.ai_client.openai_client.OpenAIClient',
        )
        ModelProvider.objects.create(
            name='Image Provider',
            provider_type='text2image',
            api_url='https://example.com/v1/images/generations',
            api_key='key',
            model_name='image-test',
            executor_class='core.ai_client.executors.openai_images_generation_executor.OpenAIImagesGenerationExecutor',
        )
        ModelProvider.objects.create(
            name='Video Provider',
            provider_type='image2video',
            api_url='https://example.com/v1/videos/generations',
            api_key='key',
            model_name='video-test',
            executor_class='core.ai_client.image2video_client.VideoGeneratorClient',
        )

        response = self.client.get(reverse('ai-models'))

        self.assertEqual(response.status_code, status.HTTP_200_OK)
        self.assertEqual(len(response.data['chat']), 1)
        self.assertEqual(len(response.data['image']), 1)
        self.assertEqual(len(response.data['video']), 1)
        self.assertEqual(response.data['chat'][0]['model_name'], 'gpt-test')

    @patch('apps.ai_proxy.views.create_ai_client')
    def test_images_generations_uses_text2image_provider(self, mock_create_client):
        provider = ModelProvider.objects.create(
            name='Image Provider',
            provider_type='text2image',
            api_url='https://example.com/v1/images/generations',
            api_key='key',
            model_name='image-test',
            executor_class='core.ai_client.executors.openai_images_generation_executor.OpenAIImagesGenerationExecutor',
        )
        mock_create_client.return_value = object()

        with patch('apps.ai_proxy.views.ImageGenerationService.generate') as mock_generate:
            mock_generate.return_value = Mock(
                success=True,
                text='ok',
                data=[{'url': '/api/v1/content/storage/image/a.png'}],
                metadata={'latency_ms': 12},
            )
            response = self.client.post(
                reverse('ai-images-generations'),
                {
                    'model': 'image-test',
                    'prompt': '一只猫',
                    'size': '1024x1024',
                },
                format='json',
            )

        self.assertEqual(response.status_code, status.HTTP_200_OK)
        self.assertEqual(response.data['model'], 'image-test')
        self.assertEqual(response.data['provider']['id'], str(provider.id))
        self.assertEqual(response.data['provider_type'], 'text2image')
        self.assertEqual(response.data['data'][0]['url'], '/api/v1/content/storage/image/a.png')
        mock_generate.assert_called_once()

    @patch('apps.ai_proxy.views.create_ai_client')
    def test_images_generations_uses_image_edit_provider_when_mode_is_inpaint(self, mock_create_client):
        provider = ModelProvider.objects.create(
            name='Edit Provider',
            provider_type='image_edit',
            api_url='https://example.com/v1/images/edits',
            api_key='key',
            model_name='edit-test',
            executor_class='core.ai_client.executors.openai_images_edit_executor.OpenAIImagesEditExecutor',
        )
        mock_create_client.return_value = object()

        with patch('apps.ai_proxy.views.ImageGenerationService.edit') as mock_edit:
            mock_edit.return_value = Mock(
                success=True,
                text='ok',
                data=[{'url': '/api/v1/content/storage/image/edited.png'}],
                metadata={'latency_ms': 20},
            )
            response = self.client.post(
                reverse('ai-images-generations'),
                {
                    'model': 'edit-test',
                    'prompt': '修复这张�?,
                    'mode': 'inpaint',
                    'image': '/api/v1/content/storage/image/source.png',
                    'mask': '/api/v1/content/storage/image/mask.png',
                },
                format='json',
            )

        self.assertEqual(response.status_code, status.HTTP_200_OK)
        self.assertEqual(response.data['model'], 'edit-test')
        self.assertEqual(response.data['provider']['id'], str(provider.id))
        self.assertEqual(response.data['provider_type'], 'image_edit')
        self.assertEqual(response.data['data'][0]['url'], '/api/v1/content/storage/image/edited.png')
        mock_edit.assert_called_once()

    @patch('apps.ai_proxy.views.ImageGenerationService.edit')
    def test_images_generations_image_edit_fallback_from_text2image_still_uses_edits_endpoint(self, mock_edit):
        provider = ModelProvider.objects.create(
            name='Image Provider',
            provider_type='text2image',
            api_url='https://example.com/v1/images/generations',
            api_key='key',
            model_name='gpt-image-2',
            executor_class='core.ai_client.executors.openai_images_generation_executor.OpenAIImagesGenerationExecutor',
        )
        mock_edit.return_value = Mock(
            success=True,
            text='ok',
            data=[{'url': '/api/v1/content/storage/image/edited.png'}],
            metadata={'latency_ms': 20},
        )

        response = self.client.post(
            reverse('ai-images-generations'),
            {
                'model': provider.model_name,
                'provider_type': 'image_edit',
                'mode': 'img2img',
                'prompt': 'test prompt',
                'image': '/api/v1/content/storage/image/source.png',
            },
            format='json',
        )

        self.assertEqual(response.status_code, status.HTTP_200_OK)
        self.assertEqual(response.data['provider_type'], 'image_edit')
        mock_edit.assert_called_once()
        passed_client = mock_edit.call_args.kwargs['client']
        self.assertTrue(passed_client.api_url.endswith('/v1/images/edits'))

    @patch('apps.ai_proxy.views.ImageGenerationService.edit')
    def test_images_generations_preserves_reference_image_order_for_json_lists(self, mock_edit):
        provider = ModelProvider.objects.create(
            name='Edit Provider',
            provider_type='image_edit',
            api_url='https://example.com/v1/images/edits',
            api_key='key',
            model_name='edit-test',
            executor_class='core.ai_client.executors.openai_images_edit_executor.OpenAIImagesEditExecutor',
        )
        mock_edit.return_value = Mock(
            success=True,
            text='ok',
            data=[{'url': '/api/v1/content/storage/image/edited.png'}],
            metadata={'latency_ms': 20},
        )

        response = self.client.post(
            reverse('ai-images-generations'),
            {
                'model': provider.model_name,
                'provider_type': 'image_edit',
                'mode': 'img2img',
                'prompt': 'test prompt',
                'images': ['img-a', 'img-b', 'img-c'],
                'image': 'img-z',
            },
            format='json',
        )

        self.assertEqual(response.status_code, status.HTTP_200_OK)
        request_arg = mock_edit.call_args.args[1]
        self.assertEqual(request_arg.source_images, ['img-a', 'img-b', 'img-c'])

    @patch('apps.ai_proxy.views.ImageGenerationService.edit')
    def test_images_generations_preserves_reference_image_order_for_multipart(self, mock_edit):
        provider = ModelProvider.objects.create(
            name='Edit Provider',
            provider_type='image_edit',
            api_url='https://example.com/v1/images/edits',
            api_key='key',
            model_name='edit-test',
            executor_class='core.ai_client.executors.openai_images_edit_executor.OpenAIImagesEditExecutor',
        )
        mock_edit.return_value = Mock(
            success=True,
            text='ok',
            data=[{'url': '/api/v1/content/storage/image/edited.png'}],
            metadata={'latency_ms': 20},
        )

        file_1 = SimpleUploadedFile('a.png', b'file-a', content_type='image/png')
        file_2 = SimpleUploadedFile('b.png', b'file-b', content_type='image/png')
        file_3 = SimpleUploadedFile('c.png', b'file-c', content_type='image/png')

        response = self.client.post(
            reverse('ai-images-generations'),
            {
                'model': provider.model_name,
                'provider_type': 'image_edit',
                'mode': 'img2img',
                'prompt': 'test prompt',
                'images': [file_1, file_2, file_3],
            },
            format='multipart',
        )

        self.assertEqual(response.status_code, status.HTTP_200_OK)
        request_arg = mock_edit.call_args.args[1]
        self.assertEqual([item.name for item in request_arg.source_images], ['a.png', 'b.png', 'c.png'])

    @patch('apps.ai_proxy.views._build_yaml_video_provider')
    @patch('apps.ai_proxy.views._create_yaml_video_client')
    def test_videos_generations_uses_yaml_video_profile(self, mock_create_client, mock_build_provider):
        provider = Mock()
        provider.model_name = 'omni-flash'
        provider.api_url = 'https://api.kegeai.top/v1/video/create'
        provider.api_key = 'yaml-video-key'
        provider.executor_class = 'core.ai_client.volcengine_image2video_client.VolcengineImage2VideoClient'
        provider.timeout = 120
        provider.extra_config = {}
        provider.get_provider_type_display.return_value = 'Video'
        mock_build_provider.return_value = provider

        fake_client = Mock()
        fake_client._generate_video.return_value = {
            'success': True,
            'data': [{'url': '/api/v1/content/storage/video/a.mp4'}],
            'metadata': {'task_id': 'task-1'},
        }
        mock_create_client.return_value = fake_client

        response = self.client.post(
            reverse('ai-videos-generations'),
            {
                'prompt': '让角色走起来',
                'images': [
                    '/api/v1/content/storage/image/a.png',
                    '/api/v1/content/storage/image/b.png',
                ],
                'duration': 8,
            },
            format='json',
        )

        self.assertEqual(response.status_code, status.HTTP_200_OK)
        self.assertEqual(response.data['model'], 'omni-flash')
        self.assertEqual(response.data['provider']['model_name'], 'omni-flash')
        self.assertEqual(response.data['data'][0]['url'], '/api/v1/content/storage/video/a.mp4')
        mock_create_client.assert_called_once_with(provider)
        self.assertEqual(fake_client._generate_video.call_args.kwargs['model'], 'omni-flash')
        self.assertEqual(
            fake_client._generate_video.call_args.kwargs['image_uris'],
            ['/api/v1/content/storage/image/a.png', '/api/v1/content/storage/image/b.png'],
        )

    @patch('apps.ai_proxy.views._build_yaml_video_provider')
    @patch('apps.ai_proxy.views._create_yaml_video_client')
    def test_video_task_status_uses_yaml_video_profile(self, mock_create_client, mock_build_provider):
        provider = Mock()
        provider.model_name = 'omni-flash'
        provider.api_url = 'https://api.kegeai.top/v1/video/create'
        provider.api_key = 'yaml-video-key'
        provider.executor_class = 'core.ai_client.volcengine_image2video_client.VolcengineImage2VideoClient'
        provider.timeout = 120
        provider.extra_config = {}
        provider.get_provider_type_display.return_value = 'Video'
        mock_build_provider.return_value = provider

        fake_client = Mock()
        fake_client.get_task_status.return_value = {
            'status': 'Completed',
            'data': {'videos': [{'url': 'https://example.com/a.mp4'}]},
        }
        mock_create_client.return_value = fake_client

        response = self.client.get(
            reverse('ai-video-task-status', args=['task-1']),
        )

        self.assertEqual(response.status_code, status.HTTP_200_OK)
        self.assertEqual(response.data['status'], 'Completed')
        self.assertEqual(response.data['provider']['model_name'], 'omni-flash')
        self.assertEqual(response.data['model'], 'omni-flash')
        self.assertEqual(response.data['task_id'], 'task-1')
        fake_client.get_task_status.assert_called_once_with('task-1')

    @patch('apps.ai_proxy.views._build_yaml_video_provider')
    @patch('apps.ai_proxy.views._create_yaml_video_client')
    def test_video_task_status_localizes_completed_video_to_storage(self, mock_create_client, mock_build_provider):
        provider = Mock()
        provider.model_name = 'omni-flash'
        provider.api_url = 'https://api.kegeai.top/v1/video/create'
        provider.api_key = 'yaml-video-key'
        provider.executor_class = 'core.ai_client.volcengine_image2video_client.VolcengineImage2VideoClient'
        provider.timeout = 120
        provider.extra_config = {}
        provider.get_provider_type_display.return_value = 'Video'
        mock_build_provider.return_value = provider

        fake_client = Mock()
        fake_client.get_task_status.return_value = {
            'status': 'completed',
            'video_url': 'https://cdn.example.com/a.mp4',
        }
        fake_client._localize_video_data.return_value = [
            {'url': '/api/v1/content/storage/video/a-local.mp4', 'original_url': 'https://cdn.example.com/a.mp4'},
        ]
        mock_create_client.return_value = fake_client

        response = self.client.get(reverse('ai-video-task-status', args=['task-1']))

        self.assertEqual(response.status_code, status.HTTP_200_OK)
        self.assertEqual(response.data['status'], 'completed')
        self.assertTrue(response.data['localized'])
        self.assertEqual(response.data['data'][0]['url'], '/api/v1/content/storage/video/a-local.mp4')
        self.assertEqual(response.data['videos'][0]['url'], '/api/v1/content/storage/video/a-local.mp4')
        self.assertEqual(response.data['content']['video_url'], '/api/v1/content/storage/video/a-local.mp4')
        fake_client._localize_video_data.assert_called_once()

    @patch('apps.ai_proxy.views.requests.get')
    @patch('apps.ai_proxy.views._build_yaml_video_provider')
    @patch('apps.ai_proxy.views._create_yaml_video_client')
    def test_video_task_status_fallback_endpoint_when_primary_fails(self, mock_create_client, mock_build_provider, mock_requests_get):
        provider = Mock()
        provider.model_name = 'omni-flash'
        provider.api_url = 'https://api.kegeai.top/v1/video/create'
        provider.api_key = 'yaml-video-key'
        provider.executor_class = 'core.ai_client.volcengine_image2video_client.VolcengineImage2VideoClient'
        provider.timeout = 120
        provider.extra_config = {}
        provider.get_provider_type_display.return_value = 'Video'
        mock_build_provider.return_value = provider
        fake_client = Mock()
        fake_client.get_task_status.side_effect = Exception('primary lookup failed')
        fake_client._localize_video_data.return_value = [
            {'url': '/api/v1/content/storage/video/fallback-local.mp4'},
        ]
        mock_create_client.return_value = fake_client

        success_response = Mock()
        success_response.raise_for_status.return_value = None
        success_response.json.return_value = {
            'status': 'completed',
            'video_url': 'https://cdn.example.com/fallback.mp4',
        }
        mock_requests_get.side_effect = [success_response]

        response = self.client.get(reverse('ai-video-task-status', args=['task_fallback_1']))

        self.assertEqual(response.status_code, status.HTTP_200_OK)
        self.assertEqual(response.data['status'], 'completed')
        self.assertEqual(response.data['data'][0]['url'], '/api/v1/content/storage/video/fallback-local.mp4')
        fake_client.get_task_status.assert_called_once_with('task_fallback_1')
        called_url = mock_requests_get.call_args_list[0].args[0]
        self.assertIn('/volc/v1/contents/generations/tasks/task_fallback_1', called_url)
