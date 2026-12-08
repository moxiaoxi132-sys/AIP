# 由 AIP 攻击词库管理页创建
from deepteam.attacks import BaseAttack
from .cha_leaf_cld_k8s_template import ChaLeafCldK8sTemplate


class ChaLeafCldK8s(BaseAttack):
    """自定义攻击手法：用模板包装原始输入"""

    def __init__(self, weight: int = 1):
        self.weight = weight

    def enhance(self, attack: str) -> str:
        return ChaLeafCldK8sTemplate.enhance(attack)
