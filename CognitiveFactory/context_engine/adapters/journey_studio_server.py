"""Serve Journey Studio and its local Context Engine API on one origin."""
from __future__ import annotations

import argparse
from functools import partial
from http.server import HTTPServer, SimpleHTTPRequestHandler
import json
import traceback
from pathlib import Path
from urllib.parse import urlparse, parse_qs

from .journey_studio import StudioStore


class Handler(SimpleHTTPRequestHandler):
    def __init__(self, *args, store, **kwargs):
        self.store = store
        super().__init__(*args, **kwargs)

    def end_headers(self):
        self.send_header('Cache-Control', 'no-store')
        super().end_headers()

    def respond(self, data, status=200):
        payload = json.dumps(data, ensure_ascii=False, allow_nan=False).encode()
        self.send_response(status)
        self.send_header('Content-Type', 'application/json; charset=utf-8')
        self.send_header('Content-Length', str(len(payload)))
        self.end_headers()
        self.wfile.write(payload)

    def local_request(self):
        port = self.server.server_port
        hosts = {'127.0.0.1:' + str(port), 'localhost:' + str(port)}
        if self.headers.get('Host') not in hosts:
            raise ValueError('仅允许本机 Host')
        origin = self.headers.get('Origin')
        if origin and origin not in {'http://' + h for h in hosts}:
            raise ValueError('不接受跨站请求')
        if self.headers.get('Sec-Fetch-Site') == 'cross-site':
            raise ValueError('不接受跨站请求')

    def do_GET(self):
        parsed = urlparse(self.path)
        if not parsed.path.startswith('/api/journey-engine/'):
            # Engine fixtures may contain business facts; do not expose the state DB as a static download.
            resolved = Path(self.translate_path(self.path)).resolve()
            if resolved == Path(self.store.path).resolve() or str(resolved).startswith(str(Path(self.store.path).resolve()) + '-'):
                return self.respond({'error': '运行状态不可作为静态文件下载'}, 403)
            return super().do_GET()
        try:
            self.local_request()
            key = parse_qs(parsed.query).get('id', [''])[0]
            if parsed.path.endswith('/health'):
                result = {'status': 'ready', 'scope': 'local_fixture', 'harness_connected': False}
            elif parsed.path.endswith('/engine'):
                result = self.store.engine(key)
            elif parsed.path.endswith('/instance'):
                result = self.store.instance(key)
            else:
                return self.respond({'error': '接口不存在'}, 404)
            self.respond(result)
        except (ValueError, TypeError, KeyError) as exc:
            self.respond({'error': str(exc)}, 400)

    def do_POST(self):
        try:
            self.local_request()
            if self.headers.get('Content-Type', '').split(';')[0] != 'application/json':
                raise ValueError('需要 application/json')
            size = int(self.headers.get('Content-Length', '0'))
            if not 0 < size <= 2_000_000:
                raise ValueError('请求必须在 2 MB 内')
            def invalid_number(value):
                raise ValueError('JSON 不允许非有限数字')
            body = json.loads(self.rfile.read(size), parse_constant=invalid_number)
            if not isinstance(body, dict):
                raise ValueError('请求必须为 JSON 对象')
            route = urlparse(self.path).path
            if route == '/api/journey-engine/build':
                result = self.store.build(body['workspace'], body['journey_id'])
            elif route == '/api/journey-engine/start':
                result = self.store.start(body['engine_id'], body['subject_id'], body['run_key'])
            elif route == '/api/journey-engine/event':
                result = self.store.apply(body['instance_id'], body['event'])
            else:
                return self.respond({'error': '接口不存在'}, 404)
            self.respond(result)
        except (ValueError, TypeError, KeyError) as exc:
            self.respond({'error': str(exc)}, 400)
        except Exception:
            traceback.print_exc()
            self.respond({'error': '引擎处理失败；未报告运行成功，请检查本地服务日志'}, 500)


def main():
    root = Path(__file__).resolve().parents[2]
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--port', type=int, default=8789)
    parser.add_argument('--db', type=Path, default=root / 'runtime' / 'state' / 'journey-studio.sqlite')
    args = parser.parse_args()
    args.db.parent.mkdir(parents=True, exist_ok=True)
    handler = partial(Handler, directory=str(root), store=StudioStore(args.db))
    with HTTPServer(('127.0.0.1', args.port), handler) as server:
        print('Journey Studio: http://127.0.0.1:%d/docs/product-design/journey-workbench/people/' % args.port, flush=True)
        server.serve_forever()


if __name__ == '__main__':
    main()
