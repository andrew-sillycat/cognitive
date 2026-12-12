import yaml
from typing import Dict, Any, Optional

class YamlService:
    def parse_yaml(self, content: str) -> Optional[Dict[str, Any]]:
        """解析YAML内容"""
        try:
            return yaml.safe_load(content)
        except yaml.YAMLError as e:
            print(f"YAML解析失败: {str(e)}")
            return None
    
    def serialize_yaml(self, data: Dict[str, Any]) -> str:
        """序列化为YAML"""
        try:
            return yaml.dump(data, allow_unicode=True, sort_keys=False, default_flow_style=False)
        except Exception as e:
            print(f"YAML序列化失败: {str(e)}")
            return ""
