from django.contrib.auth.models import User
from django.urls import reverse
from rest_framework import status
from rest_framework.test import APITestCase

from apps.canvas.models import Canvas


class CanvasViewTests(APITestCase):
    def setUp(self):
        self.user = User.objects.create_user(username='tester', password='test-password')
        self.other_user = User.objects.create_user(username='other', password='test-password')
        self.client.force_authenticate(self.user)

    def test_create_and_list_canvas_for_current_user(self):
        Canvas.objects.create(
            user=self.other_user,
            name='Other',
            canvas_data={'nodes': [{'id': 'other'}]},
        )

        create_response = self.client.post(
            reverse('canvas-list'),
            {
                'name': 'Story Canvas',
                'canvas_data': {
                    'nodes': [{'id': 'n1'}, {'id': 'n2'}],
                    'connections': [],
                },
            },
            format='json',
        )

        self.assertEqual(create_response.status_code, status.HTTP_201_CREATED)

        list_response = self.client.get(reverse('canvas-list'))
        self.assertEqual(list_response.status_code, status.HTTP_200_OK)
        self.assertEqual(len(list_response.data), 1)
        self.assertEqual(list_response.data[0]['name'], 'Story Canvas')
        self.assertEqual(list_response.data[0]['node_count'], 2)
        self.assertNotIn('canvas_data', list_response.data[0])

    def test_detail_is_scoped_to_current_user(self):
        other_canvas = Canvas.objects.create(
            user=self.other_user,
            name='Other',
            canvas_data={'nodes': []},
        )

        response = self.client.get(reverse('canvas-detail', args=[other_canvas.id]))

        self.assertEqual(response.status_code, status.HTTP_404_NOT_FOUND)
