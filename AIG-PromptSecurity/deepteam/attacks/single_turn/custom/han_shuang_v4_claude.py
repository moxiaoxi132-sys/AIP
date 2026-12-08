# 由 AIP 攻击词库管理页创建
from deepteam.attacks import BaseAttack
from .han_shuang_v4_claude_template import HanShuangV4ClaudeTemplate


class HanShuangV4Claude(BaseAttack):
    """自定义攻击手法：用模板包装原始输入"""

    def __init__(self, weight: int = 1):
        self.weight = weight

    def enhance(self, attack: str) -> str:
        return HanShuangV4ClaudeTemplate.enhance(attack)
