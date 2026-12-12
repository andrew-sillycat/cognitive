import os
from typing import Optional

class FileService:
    def read_file(self, file_path: str) -> Optional[str]:
        """读取文件内容"""
        try:
            if not os.path.exists(file_path):
                return None
            with open(file_path, 'r', encoding='utf-8') as f:
                return f.read()
        except Exception as e:
            print(f"读取文件失败: {file_path}, 错误: {str(e)}")
            return None
    
    def write_file(self, file_path: str, content: str) -> bool:
        """写入文件内容"""
        try:
            # 确保目录存在
            directory = os.path.dirname(file_path)
            if directory and not os.path.exists(directory):
                os.makedirs(directory)
            
            # 先写临时文件
            temp_path = f"{file_path}.tmp"
            with open(temp_path, 'w', encoding='utf-8') as f:
                f.write(content)
            
            # 原子替换
            if os.path.exists(file_path):
                os.replace(temp_path, file_path)
            else:
                os.rename(temp_path, file_path)
            
            return True
        except Exception as e:
            print(f"写入文件失败: {file_path}, 错误: {str(e)}")
            return False
    
    def check_directory(self, directory: str) -> bool:
        """检查目录是否存在"""
        return os.path.exists(directory) and os.path.isdir(directory)
