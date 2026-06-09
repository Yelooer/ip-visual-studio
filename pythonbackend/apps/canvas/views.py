from rest_framework import generics, permissions

from .models import Canvas
from .serializers import CanvasListSerializer, CanvasSerializer


class CanvasListCreateView(generics.ListCreateAPIView):
    permission_classes = [permissions.IsAuthenticated]

    def get_queryset(self):
        return Canvas.objects.filter(user=self.request.user)

    def get_serializer_class(self):
        if self.request.method == 'GET':
            return CanvasListSerializer
        return CanvasSerializer

    def perform_create(self, serializer):
        serializer.save(user=self.request.user)


class CanvasDetailView(generics.RetrieveUpdateDestroyAPIView):
    permission_classes = [permissions.IsAuthenticated]
    serializer_class = CanvasSerializer

    def get_queryset(self):
        return Canvas.objects.filter(user=self.request.user)
