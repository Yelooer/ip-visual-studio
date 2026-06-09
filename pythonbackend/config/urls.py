"""
主URL配置
遵循REST API最佳实践
"""

from django.contrib import admin
from django.urls import path, include
from django.conf import settings
from django.conf.urls.static import static
from importlib.util import find_spec

urlpatterns = [
    path('admin/', admin.site.urls),
    path('api/v1/projects/', include('apps.projects.urls')),
    path('api/v1/prompts/', include('apps.prompts.urls')),
    path('api/v1/models/', include('apps.models.urls')),
    path('api/v1/content/', include('apps.content.urls')),
    path('api/v1/ai/', include('apps.ai_proxy.urls')),
    path('api/v1/canvas/', include('apps.canvas.urls')),
    path('api/v1/scripts/', include('apps.scripts.urls')),
    path('api/mock/', include('apps.mock_api.urls')),
]

if find_spec('apps.mcp') and find_spec('apps.mcp.urls'):
    urlpatterns.append(path('mcp/', include('apps.mcp.urls')))

if find_spec('apps.agent') and find_spec('apps.agent.urls'):
    urlpatterns.append(path('api/v1/agent/', include('apps.agent.urls')))

if find_spec('apps.workflows') and find_spec('apps.workflows.urls'):
    urlpatterns.append(path('api/v1/workflows/', include('apps.workflows.urls')))

# 开发环境下提供媒体文件和 storage 文件访问
if settings.DEBUG:
    urlpatterns += static(settings.MEDIA_URL, document_root=settings.MEDIA_ROOT)
    urlpatterns += static(settings.STORAGE_URL, document_root=settings.STORAGE_ROOT)
