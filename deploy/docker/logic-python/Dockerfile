# Build, inspect the resulting digest, then configure HARVEST_LOGIC_CODE_IMAGE.
ARG PYTHON_IMAGE=python:3.12-slim
FROM ${PYTHON_IMAGE}
COPY runner.py /runner.py
ENV PYTHONDONTWRITEBYTECODE=1
USER 65534:65534
ENTRYPOINT ["python3", "-I", "-S", "/runner.py"]
