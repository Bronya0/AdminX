"""在本机生成 Compose 用的 .env；不回显密钥，不覆盖已有文件。"""
import argparse
import base64
import os
from pathlib import Path
import secrets
from urllib.parse import urlsplit

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument('--output', type=Path, default=Path(__file__).resolve().parents[1] / '.env')
parser.add_argument('--port', type=int, default=8080, help='本机 Web 端口')
parser.add_argument('--origin', help='外部访问源，如 https://admin.example.com，不含路径')
args = parser.parse_args()
if not 1 <= args.port <= 65535:
    parser.error('端口范围为 1 到 65535')
origin = args.origin if args.origin is not None else f'http://localhost:{args.port}'
try:
    url = urlsplit(origin)
    if (url.scheme not in ('http', 'https') or not url.hostname or url.port == 0 or
            url.username is not None or origin != f'{url.scheme}://{url.netloc}' or
            origin.endswith(':') or any(c.isspace() or c in '$#?\\' for c in origin)):
        raise ValueError
except ValueError:
    parser.error('访问源应为 http(s)://主机[:端口]，不能包含路径、凭据、查询或空白')
values = {
    'POSTGRES_PASSWORD': secrets.token_hex(32),
    'ADMINX_DB_PASSWORD': secrets.token_hex(32),
    'REDIS_PASSWORD': secrets.token_hex(32),
    'DJA_JWT_SECRET': secrets.token_hex(48),
    'DJA_SECURITY_COMPONENT_SECRET': secrets.token_hex(32),
    'DJA_SECURITY_AES_KEY': base64.b64encode(secrets.token_bytes(32)).decode('ascii'),
    'ADMINX_INIT_PASSWORD': 'Ax9!' + secrets.token_urlsafe(24),
    'ADMINX_ORIGIN': origin,
    'ADMINX_PORT': str(args.port),
    'ADMINX_TZ': 'Asia/Shanghai',
    'ADMINX_LOG_LEVEL': 'info',
    'ADMINX_DB_MAX_OPEN': '20',
    'ADMINX_DB_MAX_IDLE': '5',
    'ADMINX_LOCK_TTL_SEC': '30',
}
try:
    fd = os.open(args.output, os.O_WRONLY | os.O_CREAT | os.O_EXCL, 0o600)
except FileExistsError:
    parser.error('目标已存在，拒绝覆盖。升级请保留原文件。')
with os.fdopen(fd, 'w', encoding='utf-8', newline='\n') as stream:
    for key, value in values.items():
        stream.write(f'{key}={value}\n')
print('配置已创建，请限制文件访问权限。首次管理员密码见 ADMINX_INIT_PASSWORD。')
