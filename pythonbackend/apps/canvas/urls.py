from django.urls import path

from .views import CanvasDetailView, CanvasListCreateView

urlpatterns = [
    path('', CanvasListCreateView.as_view(), name='canvas-list'),
    path('<uuid:pk>/', CanvasDetailView.as_view(), name='canvas-detail'),
]
