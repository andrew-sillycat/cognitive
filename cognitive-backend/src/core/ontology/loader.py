from pathlib import Path

import yaml

from src.core.ontology.schema import ConnectorProfileDef, ConnectorProfilesModel, OntologyModel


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

    def load_connector_profiles(self, domain: str) -> list[ConnectorProfileDef]:
        connectors_dir = self.base_dir / domain / "connectors"
        if not connectors_dir.exists():
            return []

        profiles: list[ConnectorProfileDef] = []
        for yaml_file in sorted(connectors_dir.glob("*.yaml")):
            with open(yaml_file) as f:
                raw = yaml.safe_load(f)
            model = ConnectorProfilesModel.model_validate(raw)
            profiles.extend(model.connector_profiles)
        return profiles

    def load_all(self) -> dict[str, OntologyModel]:
        result = {}
        for domain_dir in self.base_dir.iterdir():
            if domain_dir.is_dir() and (domain_dir / "ontology.yaml").exists():
                result[domain_dir.name] = self.load(domain_dir.name)
        return result
