from pathlib import Path

import yaml

from src.core.ontology.schema import OntologyModel


class OntologyLoader:
    def __init__(self, base_dir: str = "model_packs"):
        self.base_dir = Path(base_dir)

    def load(self, domain: str) -> OntologyModel:
        ontology_path = self.base_dir / domain / "ontology.yaml"
        if not ontology_path.exists():
            raise FileNotFoundError(f"Ontology not found: {ontology_path}")

        with open(ontology_path) as f:
            raw = yaml.safe_load(f)

        return OntologyModel.model_validate(raw)

    def load_all(self) -> dict[str, OntologyModel]:
        result = {}
        for domain_dir in self.base_dir.iterdir():
            if domain_dir.is_dir() and (domain_dir / "ontology.yaml").exists():
                result[domain_dir.name] = self.load(domain_dir.name)
        return result
