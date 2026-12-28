"""对指定 AdminX 入口执行只读 HTTP 验收，不需要账号或额外依赖。"""
import argparse
import gzip
from html.parser import HTMLParser
import http.client
import json
from urllib.parse import urlsplit


class Scripts(HTMLParser):
    def __init__(self):
        super().__init__()
        self.assets = []

    def handle_starttag(self, tag, attrs):
        src = dict(attrs).get('src', '')
        if tag == 'script' and src.startswith('/adminx/assets/') and src.endswith('.js'):
            self.assets.append(src)


def verify(ok, explanation):
    if not ok:
        raise RuntimeError(explanation)


def check(origin):
    url = urlsplit(origin)
    verify(url.scheme in ('https', 'http') and url.hostname and not url.username and
           not url.password and url.path in ('', '/') and not url.query and not url.fragment,
           '请输入不含路径和凭据的访问源，如 http://localhost:8080')
    client = http.client.HTTPSConnection if url.scheme == 'https' else http.client.HTTPConnection

    def get(path, encoding='identity', expected=200):
        conn = client(url.hostname, url.port, timeout=10)
        try:
            conn.request('GET', path, headers={'Accept-Encoding': encoding})
            response = conn.getresponse()
            verify(response.status == expected, f'{path}: HTTP {response.status}，预期 {expected}')
            return response.headers, response.read()
        finally:
            conn.close()

    headers, html = get('/adminx/')
    verify('no-cache' in headers.get('Cache-Control', ''), 'HTML 未配置重新验证')
    verify(get('/adminx/system/roles')[1] == html, 'SPA 深链未返回入口页')
    get('/adminx/assets/check-missing-resource.js', expected=404)
    scripts = Scripts()
    scripts.feed(html.decode('utf-8'))
    verify(scripts.assets, '未找到生产构建的入口 JS')
    path = scripts.assets[0]
    raw_headers, raw = get(path)
    headers, encoded = get(path, 'gzip')
    verify(not raw_headers.get('Content-Encoding'), '不接受 gzip 时仍返回了压缩内容')
    verify(headers.get('Content-Encoding') == 'gzip', 'JS 未使用 gzip')
    verify('accept-encoding' in ','.join(headers.get_all('Vary', [])).lower(), '缺少 Vary: Accept-Encoding')
    verify(gzip.decompress(encoded) == raw and len(encoded) < len(raw), '压缩内容或体积不符合预期')
    verify('immutable' in headers.get('Cache-Control', ''), '指纹资源缺少长期缓存')
    print(f'PASS: HTML, SPA, 404, Vary, gzip, cache; {path}: {len(raw)} -> {len(encoded)} bytes')
    headers, body = get('/adminx/api/v1/common/health/', 'gzip')
    verify(not headers.get('Content-Encoding'), '动态接口被压缩，请检查外层代理')
    verify('no-store' in headers.get('Cache-Control', ''), '动态接口缺少 no-store')
    result = json.loads(body)
    verify(result.get('code') == 200 and (result.get('data') or {}).get('db') == 'up', '数据库未就绪')
    print('PASS: API, no-store, database readiness')


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('origin', nargs='?', default='http://localhost:8080')
    check(parser.parse_args().origin)
