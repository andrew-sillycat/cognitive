"""One JSON request per disposable container; isolation is provided by Docker."""
import ast
import contextlib
import io
import json
import sys


class Discard(io.TextIOBase):
    def write(self, value):
        return len(value)


def handle(request):
    source = request["source"]
    entry = request["entry"]
    if not isinstance(source, str) or len(source.encode()) > 32000:
        raise ValueError("invalid source")
    if not isinstance(entry, str) or not entry.isidentifier():
        raise ValueError("invalid entry")
    tree = ast.parse(source, filename="logic.py", mode="exec")
    # Validation parses and compiles without executing module code.
    entries = [node for node in tree.body if isinstance(node, ast.FunctionDef) and node.name == entry]
    if len(entries) != 1:
        raise ValueError("exactly one entry function is required")
    function = entries[0]
    if function.decorator_list or function.args.defaults or function.args.kw_defaults:
        raise ValueError("entry decorators and default arguments are not supported")
    if len(function.args.args) != 1 or function.args.posonlyargs or function.args.kwonlyargs or function.args.vararg or function.args.kwarg:
        raise ValueError("entry must accept one inputs object")
    compiled = compile(tree, "logic.py", "exec")
    if request["mode"] == "validate":
        return None
    if request["mode"] != "run":
        raise ValueError("invalid operation")
    namespace = {"__name__": "logic"}
    # Console output is discarded so it cannot corrupt the JSON protocol.
    with contextlib.redirect_stdout(Discard()), contextlib.redirect_stderr(Discard()):
        exec(compiled, namespace)
        return namespace[entry](request.get("inputs", {}))


def main():
    try:
        raw = sys.stdin.buffer.read((2 << 20) + 1)
        if len(raw) > 2 << 20:
            raise ValueError("request too large")
        result = {"output": handle(json.loads(raw))}
        encoded = json.dumps(result, ensure_ascii=False, allow_nan=False)
        if len(encoded.encode()) > 1 << 20:
            raise ValueError("output too large")
    except BaseException as error:
        encoded = json.dumps({"output": None, "error": f"{type(error).__name__}: {str(error)[:2000]}"})
    sys.stdout.write(encoded)


if __name__ == "__main__":
    main()
