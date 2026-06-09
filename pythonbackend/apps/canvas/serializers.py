from rest_framework import serializers

from .models import Canvas


class CanvasSerializer(serializers.ModelSerializer):
    class Meta:
        model = Canvas
        fields = [
            'id',
            'name',
            'canvas_data',
            'thumbnail',
            'created_at',
            'updated_at',
        ]
        read_only_fields = ['id', 'created_at', 'updated_at']


class CanvasListSerializer(serializers.ModelSerializer):
    node_count = serializers.SerializerMethodField()

    class Meta:
        model = Canvas
        fields = [
            'id',
            'name',
            'node_count',
            'thumbnail',
            'created_at',
            'updated_at',
        ]
        read_only_fields = fields

    def get_node_count(self, obj):
        canvas_data = obj.canvas_data if isinstance(obj.canvas_data, dict) else {}
        nodes = canvas_data.get('nodes', [])
        return len(nodes) if isinstance(nodes, list) else 0
