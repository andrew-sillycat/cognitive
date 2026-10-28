import os
from typing import Dict, Any, List
from services.file_service import FileService
from services.yaml_service import YamlService
from services.validation_service import ValidationService
from services.reference_service import ReferenceService

class WorkspaceService:
    def __init__(self):
        self.file_service = FileService()
        self.yaml_service = YamlService()
        self.validation_service = ValidationService()
        self.reference_service = ReferenceService()
        self.current_workspace = None
    
    def open_workspace(self, directory: str) -> Dict[str, Any]:
        """打开工作区目录"""
        files = {
            'm1': ['m1-object-model.yaml'],
            'm2': ['m2-behavior-model.yaml'],
            'm3': ['m3-rule-model.yaml'],
            'm4': ['m4-scenario-model.yaml'],
            'm5': ['m5-actor-model.yaml'],
            'event': ['me-event-model.yaml', 'event-model.yaml']
        }
        directory = self._resolve_directory(directory)
        
        workspace = {
            'workspaceMeta': {
                'directory': directory,
                'domain': None
            },
            'models': {
                'objectModel': None,
                'behaviorModel': None,
                'ruleModel': None,
                'eventModel': None,
                'scenarioModel': None,
                'actorModel': None
            },
            'validation': {'errors': [], 'warnings': []},
            'fileStats': {},
            'extensions': {
                'modelFiles': {}
            }
        }
        
        # 读取并解析文件
        for key, filenames in files.items():
            for filename in filenames:
                file_path = os.path.join(directory, filename)
                content = self.file_service.read_file(file_path)
                if content:
                    parsed = self.yaml_service.parse_yaml(content)
                    if parsed:
                        model_key = self._get_model_key(key)
                        workspace['models'][model_key] = parsed
                        workspace['extensions']['modelFiles'][model_key] = filename
                        if 'domain' in parsed and not workspace['workspaceMeta']['domain']:
                            workspace['workspaceMeta']['domain'] = parsed['domain']
                    break
        
        # 执行校验
        validation_result = self.validation_service.validate_workspace(workspace)
        workspace['validation'] = validation_result
        
        # 构建引用索引
        self.reference_service.build_index(workspace)
        
        self.current_workspace = workspace
        return workspace
    
    def save_workspace(self, workspace: Dict[str, Any], validate_before_save: bool = True) -> Dict[str, Any]:
        """保存工作区"""
        if validate_before_save:
            validation = self.validation_service.validate_workspace(workspace)
            if validation['errors']:
                return {
                    'success': False,
                    'error': {
                        'code': 'MODEL_VALIDATION_ERROR',
                        'message': '模型校验失败',
                        'details': validation
                    }
                }
        
        directory = workspace['workspaceMeta']['directory']
        model_files = workspace.get('extensions', {}).get('modelFiles', {})
        files = {
            'objectModel': model_files.get('objectModel', 'm1-object-model.yaml'),
            'behaviorModel': model_files.get('behaviorModel', 'm2-behavior-model.yaml'),
            'ruleModel': model_files.get('ruleModel', 'm3-rule-model.yaml'),
            'eventModel': model_files.get('eventModel', 'me-event-model.yaml'),
            'scenarioModel': model_files.get('scenarioModel', 'm4-scenario-model.yaml'),
            'actorModel': model_files.get('actorModel', 'm5-actor-model.yaml')
        }
        
        for model_key, filename in files.items():
            if workspace['models'].get(model_key):
                file_path = f"{directory}/{filename}"
                yaml_content = self.yaml_service.serialize_yaml(workspace['models'][model_key])
                if not yaml_content or not self.file_service.write_file(file_path, yaml_content):
                    raise OSError(f"模型文件保存失败: {filename}")
        
        self.current_workspace = workspace
        self.reference_service.build_index(workspace)
        return {'success': True, 'message': '保存成功'}

    def _resolve_directory(self, directory: str) -> str:
        """支持绝对路径、当前进程相对路径和项目根相对路径。"""
        if self.file_service.check_directory(directory):
            return directory

        project_root = os.path.abspath(os.path.join(os.path.dirname(__file__), '..', '..'))
        project_relative = os.path.join(project_root, directory)
        if self.file_service.check_directory(project_relative):
            return project_relative

        return directory
    
    def _get_model_key(self, file_key: str) -> str:
        mapping = {
            'm1': 'objectModel',
            'm2': 'behaviorModel',
            'm3': 'ruleModel',
            'm4': 'scenarioModel',
            'm5': 'actorModel',
            'event': 'eventModel'
        }
        return mapping.get(file_key, file_key)
