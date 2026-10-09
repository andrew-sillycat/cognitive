from src.core.ontology.loader import OntologyLoader
from src.core.ontology.projector import OntologyProjector


def test_load_auto_retail():
    loader = OntologyLoader()
    ontology = loader.load("auto_retail")
    assert ontology.domain == "auto_retail"
    assert ontology.version == "1.0"
    assert "VehicleTrim" in ontology.entity_types


def test_vehicle_trim_properties():
    loader = OntologyLoader()
    ontology = loader.load("auto_retail")
    vt = ontology.entity_types["VehicleTrim"]
    assert vt.identity_fields == ["brand", "model_series", "year", "trim_name"]
    assert "guide_price" in vt.properties
    assert vt.properties["guide_price"].required is True
    assert vt.properties["guide_price"].validation.min == 1.0


def test_scheduler_view():
    loader = OntologyLoader()
    ontology = loader.load("auto_retail")
    projector = OntologyProjector(ontology)
    view = projector.scheduler_view("VehicleTrim")
    assert view.entity_type == "VehicleTrim"
    assert "guide_price" in view.freshness_rules
    assert view.freshness_rules["guide_price"]["interval"] == "7d"
    assert len(view.sources) == 2


def test_validator_view():
    loader = OntologyLoader()
    ontology = loader.load("auto_retail")
    projector = OntologyProjector(ontology)
    view = projector.validator_view("VehicleTrim")
    assert "brand" in view.required_fields
    assert "guide_price" in view.required_fields
    assert "year" in view.validation_rules
    assert view.validation_rules["year"]["min"] == 2000


def test_storage_router_view():
    loader = OntologyLoader()
    ontology = loader.load("auto_retail")
    projector = OntologyProjector(ontology)
    view = projector.storage_router_view("VehicleTrim")
    assert view.primary == "registry"
    assert view.attachments == "obs"
    assert view.conflict_strategy == "latest_wins"
