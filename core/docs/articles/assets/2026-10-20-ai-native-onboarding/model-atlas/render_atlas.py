from pathlib import Path
import json
BASE = Path('/Users/andredw/workspace/cognitive/document/80-articles')
stem = BASE / 'diagrams/2026-10-20-开户完整本体图谱'
data = json.loads(stem.with_suffix('.json').read_text())
template = Path(__file__).with_name('atlas-template.html').read_text()
stem.with_suffix('.html').write_text(template.replace('__ATLAS_JSON__', json.dumps(data, ensure_ascii=False).replace('</', '<\\/')))
print(stem.with_suffix('.html'))
