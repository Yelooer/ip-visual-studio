from django.urls import path

from .views import (
    AIModelsView,
    ChatCompletionsProxyView,
    FileUploadView,
    ImagesGenerationsProxyView,
    ImageTaskStatusProxyView,
    VideoTaskStatusProxyView,
    VideosGenerationsProxyView,
)

urlpatterns = [
    path('models', AIModelsView.as_view(), name='ai-models'),
    path('chat/completions', ChatCompletionsProxyView.as_view(), name='ai-chat-completions'),
    path('images/generations', ImagesGenerationsProxyView.as_view(), name='ai-images-generations'),
    path('images/tasks/<str:task_id>', ImageTaskStatusProxyView.as_view(), name='ai-image-task-status'),
    path('videos/generations', VideosGenerationsProxyView.as_view(), name='ai-videos-generations'),
    path('videos/tasks/<str:task_id>', VideoTaskStatusProxyView.as_view(), name='ai-video-task-status'),
    path('files/upload', FileUploadView.as_view(), name='ai-file-upload'),
]
