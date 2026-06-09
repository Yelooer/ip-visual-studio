import uuid

from django.conf import settings
from django.db import models


class Canvas(models.Model):
    id = models.UUIDField(primary_key=True, default=uuid.uuid4, editable=False)
    user = models.ForeignKey(
        settings.AUTH_USER_MODEL,
        on_delete=models.CASCADE,
        related_name='canvases',
    )
    name = models.CharField('画布名称', max_length=255, default='未命名项目')
    canvas_data = models.JSONField('画布数据', default=dict, blank=True)
    thumbnail = models.TextField('缩略图', blank=True, default='')
    created_at = models.DateTimeField(auto_now_add=True)
    updated_at = models.DateTimeField(auto_now=True)

    class Meta:
        db_table = 'linknow_canvases'
        ordering = ['-updated_at']
        indexes = [
            models.Index(fields=['user', '-updated_at']),
        ]

    def __str__(self):
        return self.name
