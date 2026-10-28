from pathlib import Path
from flask import Flask, send_from_directory
from routes.workspace_routes import workspace_bp
from routes.validation_routes import validation_bp
from routes.reference_routes import reference_bp

DIST = Path(__file__).resolve().parents[1] / 'frontend' / 'dist'
app = Flask(__name__, static_folder=str(DIST / 'assets'), static_url_path='/assets')
app.register_blueprint(workspace_bp, url_prefix='/api/workspace')
app.register_blueprint(validation_bp, url_prefix='/api/validation')
app.register_blueprint(reference_bp, url_prefix='/api/references')

@app.get('/')
def index():
    return send_from_directory(DIST, 'index.html')

if __name__ == '__main__':
    app.run(host='127.0.0.1', port=9903, debug=False)
