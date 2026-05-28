from pydantic_settings import BaseSettings


class Settings(BaseSettings):
    model_config = {"env_prefix": "HARVEST_"}

    db_url: str = "mysql+aiomysql://harvest:harvest_pass@localhost:13306/dintal_harvest"
    db_sync_url: str = "mysql+pymysql://harvest:harvest_pass@localhost:13306/dintal_harvest"
    redis_url: str = "redis://localhost:16379/0"
    minio_endpoint: str = "localhost:19000"
    minio_access_key: str = "harvest_minio"
    minio_secret_key: str = "harvest_minio_pass"
    minio_bucket: str = "harvest-raw"
    model_packs_dir: str = "model_packs"


settings = Settings()
