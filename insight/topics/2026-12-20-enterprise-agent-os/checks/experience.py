"""Load the two standard-library-only Sico modules unchanged, without the service initializers."""
import sys
from pathlib import Path
from tempfile import TemporaryDirectory

assert __debug__, "Checks require Python assertions"
source = Path(sys.argv[1]).resolve() / 'core/app/experiences/playbook'
with TemporaryDirectory() as tmp:
    package = Path(tmp) / 'experience_study'
    package.mkdir()
    for name in ['delta.py', 'model.py']:
        (package / name).symlink_to(source / name)
    sys.path.insert(0, tmp)
    from experience_study.delta import DeltaBatch
    from experience_study.model import Playbook, RetentionPolicy

    notes = Playbook()
    batch = DeltaBatch.from_json({'reasoning': 'review of two sessions', 'operations': [
        {'type': 'ADD', 'section': 'scope', 'content': 'Explain the scope first', 'bullet_id': 'useful'},
        {'type': 'ADD', 'section': 'scope', 'content': 'Give a percentage alone', 'bullet_id': 'stale'},
        {'type': 'TAG', 'bullet_id': 'stale', 'metadata': {'harmful': 1, 'authority': 1}},
        {'type': 'TAG', 'bullet_id': 'useful', 'metadata': {'helpful': 1}},
    ]})
    assert batch.operations[2].metadata == {'harmful': 1}
    notes.apply_delta(batch)
    assert notes.prune(RetentionPolicy(max_bullets=2)) == 0
    assert notes.get_bullet('stale').harmful == 1
    assert notes.prune(RetentionPolicy(max_bullets=1)) == 1
    assert notes.get_bullet('stale') is None
    assert notes.get_bullet('useful').helpful == 1
    print("Sico: unrecognized TAG dropped, harmful retained at capacity, removed over capacity")
