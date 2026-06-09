"""Authentication helpers for internal deployments."""

from django.contrib.auth.models import User
from rest_framework import authentication


class InternalAdminAuthentication(authentication.BaseAuthentication):
    """Authenticate every request as a local admin user."""

    username = "internal-admin"

    def authenticate(self, request):
        user, _ = User.objects.get_or_create(
            username=self.username,
            defaults={
                "email": "internal-admin@local",
                "is_staff": True,
                "is_superuser": True,
                "is_active": True,
            },
        )

        updated_fields = []
        if not user.is_staff:
            user.is_staff = True
            updated_fields.append("is_staff")
        if not user.is_superuser:
            user.is_superuser = True
            updated_fields.append("is_superuser")
        if not user.is_active:
            user.is_active = True
            updated_fields.append("is_active")
        if updated_fields:
            user.save(update_fields=updated_fields)

        return (user, None)
