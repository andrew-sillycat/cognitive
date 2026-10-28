FROM python:3.12-slim@sha256:dd29372629eeba2dd003fd9e9d35a5b8236c44727875a0364254b5127af88e65
ENV PYTHONDONTWRITEBYTECODE=1 PYTHONUNBUFFERED=1 PCA_STATE_DIR=/var/lib/pca
# The preserved .16 model client resolves a historical four-parent path.
# This fixed installation path supports it without modifying the domain SHA.
WORKDIR /opt/cognitive/runtime
COPY requirements.txt /tmp/pca-requirements.txt
RUN pip install --no-cache-dir -r /tmp/pca-requirements.txt \
    && useradd --uid 10001 --create-home pca \
    && mkdir -p /var/lib/pca && chown pca:pca /var/lib/pca
COPY . /opt/cognitive/runtime
USER pca
RUN python -I -B /opt/cognitive/runtime/bootstrap.py --check
VOLUME ["/var/lib/pca"]
ENTRYPOINT ["python", "-I", "-B", "/opt/cognitive/runtime/bootstrap.py"]
