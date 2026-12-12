import shutil
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch
from app import app
from routes.workspace_routes import workspace_service


class IntegrationTest(unittest.TestCase):
    def test_workspace_roundtrip_references_and_write_failure(self):
        with tempfile.TemporaryDirectory() as directory:
            shutil.copytree(Path(__file__).resolve().parents[1] / 'sample', directory, dirs_exist_ok=True)
            client = app.test_client()
            response = client.post('/api/workspace/open', json={'directory': directory})
            self.assertEqual(response.status_code, 200)
            workspace = response.json['data']
            references = client.post('/api/references/find', json={'nodeType': 'rule', 'nodeId': 'RULE-TAX-CALC'})
            self.assertTrue(references.json['data'])
            workspace['models']['ruleModel']['rules'][0]['description'] = 'Round-trip check'
            saved = client.post('/api/workspace/save', json={'workspace': workspace})
            self.assertTrue(saved.json['success'], saved.json)
            reopened = client.post('/api/workspace/open', json={'directory': directory}).json['data']
            self.assertEqual(reopened['models']['ruleModel']['rules'][0]['description'], 'Round-trip check')
            with patch.object(workspace_service.file_service, 'write_file', return_value=False):
                failed = client.post('/api/workspace/save', json={'workspace': workspace})
                self.assertEqual(failed.status_code, 500)
                self.assertFalse(failed.json['success'])


if __name__ == '__main__':
    unittest.main()
