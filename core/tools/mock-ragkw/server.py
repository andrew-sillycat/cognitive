#!/usr/bin/env python3
"""mock de-ragkw — 最小 RAGFlow 代理模拟，用于本地验证全流程。
启动: python3 tools/mock-ragkw/server.py
端口: 9380 (与 RAGFlow 默认端口一致)

支持接口:
  POST /v1/kb/create          — 创建知识库
  GET  /v1/kb/detail          — 知识库详情
  POST /v1/document/upload    — 上传文档
  POST /v1/document/run       — 触发解析(立即完成)
  GET  /v1/document/infos     — 文档状态
  POST /v1/de/retrieval_v2    — 语义检索(关键词匹配模拟)
  GET  /                      — 健康检查
"""
import json, uuid, time, re
from http.server import HTTPServer, BaseHTTPRequestHandler
from urllib.parse import urlparse, parse_qs

kbs = {}       # kb_id -> {name, description, created_at}
docs = {}      # doc_id -> {kb_id, name, content, chunks[], status}


def chunk_text(text, size=200):
    sentences = re.split(r'[。\n]', text)
    chunks, buf = [], ""
    for s in sentences:
        s = s.strip()
        if not s:
            continue
        if len(buf) + len(s) > size:
            if buf:
                chunks.append(buf)
            buf = s
        else:
            buf = buf + s if buf else s
    if buf:
        chunks.append(buf)
    return chunks


def search_chunks(question, kb_id, top_k=5, threshold=0.2):
    results = []
    # 按2字切分中文 + 保留完整词
    keywords = list(set(re.findall(r'[一-鿿]{2,}', question)))
    # 再加2-gram
    for kw in list(keywords):
        if len(kw) > 2:
            for i in range(len(kw) - 1):
                keywords.append(kw[i:i+2])
    keywords = list(set(keywords))
    if not keywords:
        keywords = [question]
    for doc_id, doc in docs.items():
        if kb_id and doc["kb_id"] != kb_id:
            continue
        if doc["status"] != "done":
            continue
        for i, chunk in enumerate(doc["chunks"]):
            hits = sum(1 for kw in keywords if kw in chunk)
            score = hits / max(len(keywords), 1)
            if score >= threshold:
                results.append({
                    "content_with_weight": chunk,
                    "content": chunk,
                    "docnm_kwd": doc["name"],
                    "doc_id": doc_id,
                    "chunk_id": f"{doc_id}_c{i}",
                    "similarity": round(min(score * 2, 1.0), 4),
                })
    results.sort(key=lambda x: x["similarity"], reverse=True)
    return results[:top_k]


class Handler(BaseHTTPRequestHandler):
    def _json(self, code, data, message="success"):
        body = json.dumps({"code": 0, "data": data, "message": message}, ensure_ascii=False).encode()
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.end_headers()
        self.wfile.write(body)

    def _error(self, code, msg):
        body = json.dumps({"code": code, "data": None, "message": msg}, ensure_ascii=False).encode()
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.end_headers()
        self.wfile.write(body)

    def _read_body(self):
        length = int(self.headers.get("Content-Length", 0))
        return self.rfile.read(length) if length else b""

    def do_GET(self):
        parsed = urlparse(self.path)
        if parsed.path == "/":
            self._json(0, {"status": "ok", "service": "mock-de-ragkw"})
        elif parsed.path == "/v1/kb/detail":
            params = parse_qs(parsed.query)
            kb_id = params.get("kb_id", [None])[0]
            if kb_id and kb_id in kbs:
                self._json(0, kbs[kb_id])
            else:
                self._error(101, "kb not found")
        elif parsed.path == "/v1/document/infos":
            params = parse_qs(parsed.query)
            doc_id = params.get("doc_id", [None])[0]
            if doc_id and doc_id in docs:
                d = docs[doc_id]
                self._json(0, {"doc_id": doc_id, "name": d["name"], "status": d["status"], "chunk_count": len(d["chunks"])})
            else:
                self._error(101, "doc not found")
        else:
            self._error(404, "not found")

    def do_POST(self):
        parsed = urlparse(self.path)
        body = self._read_body()

        if parsed.path == "/v1/kb/create":
            data = json.loads(body) if body else {}
            kb_id = str(uuid.uuid4()).replace("-", "")
            kbs[kb_id] = {"kb_id": kb_id, "name": data.get("name", ""), "description": data.get("description", ""), "doc_count": 0}
            self._json(0, {"kb_id": kb_id})

        elif parsed.path == "/v1/document/upload":
            content_type = self.headers.get("Content-Type", "")
            # 简单解析 multipart — 提取文本内容
            kb_id = ""
            filename = "unknown"
            text_content = ""
            if "multipart" in content_type:
                # 粗暴解析: 找 kb_id 和文件内容
                raw = body.decode("utf-8", errors="replace")
                for part in raw.split("------"):
                    if "name=\"kb_id\"" in part:
                        kb_id = part.split("\r\n\r\n")[-1].strip().strip("\r\n-")
                    if "filename=" in part:
                        fn_match = re.search(r'filename="([^"]+)"', part)
                        if fn_match:
                            filename = fn_match.group(1)
                        idx = part.find("\r\n\r\n")
                        if idx > 0:
                            text_content = part[idx+4:].strip().strip("\r\n-")
            else:
                data = json.loads(body) if body else {}
                kb_id = data.get("kb_id", "")
                text_content = data.get("content", "")
                filename = data.get("filename", "doc.txt")

            doc_id = str(uuid.uuid4()).replace("-", "")
            docs[doc_id] = {"kb_id": kb_id, "name": filename, "content": text_content, "chunks": [], "status": "pending"}
            if kb_id in kbs:
                kbs[kb_id]["doc_count"] += 1
            self._json(0, {"doc_id": doc_id})

        elif parsed.path == "/v1/document/run":
            data = json.loads(body) if body else {}
            doc_id = data.get("doc_id", "")
            if doc_id in docs:
                doc = docs[doc_id]
                doc["chunks"] = chunk_text(doc["content"])
                doc["status"] = "done"
                self._json(0, {"doc_id": doc_id, "chunk_count": len(doc["chunks"])})
            else:
                self._error(101, "doc not found")

        elif parsed.path == "/v1/de/retrieval_v2":
            data = json.loads(body) if body else {}
            question = data.get("question", "")
            kb_id = data.get("kb_id", "")
            top_k = data.get("top_k", 5)
            threshold = data.get("similarity_threshold", 0.2)
            chunks = search_chunks(question, kb_id, top_k, threshold)
            self._json(0, {"chunks": chunks, "total": len(chunks)})

        else:
            self._error(404, "not found")

    def log_message(self, format, *args):
        print(f"[mock-ragkw] {args[0]}")


if __name__ == "__main__":
    port = 9380
    server = HTTPServer(("0.0.0.0", port), Handler)
    print(f"mock de-ragkw 启动: http://localhost:{port}")
    print(f"  POST /v1/kb/create, /v1/document/upload, /v1/document/run, /v1/de/retrieval_v2")
    server.serve_forever()
