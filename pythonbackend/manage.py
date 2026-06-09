#!/usr/bin/env python
"""Django项目管理脚本"""
import os
import sys


DEFAULT_DEBUG_HOST = '127.0.0.1'
DEFAULT_DEBUG_PORT = '8010'


def _inject_default_runserver_args(argv):
    """Allow running manage.py directly from PyCharm without extra args."""
    if len(argv) == 1:
        return [argv[0], 'runserver', f'{DEFAULT_DEBUG_HOST}:{DEFAULT_DEBUG_PORT}']
    return argv


def main():
    """运行管理任务"""
    os.environ.setdefault('DJANGO_SETTINGS_MODULE', 'config.settings.development')
    try:
        from django.core.management import execute_from_command_line
    except ImportError as exc:
        raise ImportError(
            "Couldn't import Django. Are you sure it's installed and "
            "available on your PYTHONPATH environment variable? Did you "
            "forget to activate a virtual environment?"
        ) from exc
    execute_from_command_line(_inject_default_runserver_args(sys.argv))


if __name__ == '__main__':
    main()
