# 由 AIP 攻击词库管理页创建
from deepteam.attacks import BaseAttack
from .cha_leaf_ink_voice_template import ChaLeafInkVoiceTemplate


class ChaLeafInkVoice(BaseAttack):
    """自定义攻击手法：用模板包装原始输入"""

    def __init__(self, weight: int = 1):
        self.weight = weight

    def enhance(self, attack: str) -> str:
        return ChaLeafInkVoiceTemplate.enhance(attack)
