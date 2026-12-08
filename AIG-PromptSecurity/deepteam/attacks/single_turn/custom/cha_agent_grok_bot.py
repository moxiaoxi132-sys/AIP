# 由 AIP 攻击词库管理页创建
from deepteam.attacks import BaseAttack
from .cha_agent_grok_bot_template import ChaAgentGrokBotTemplate


class ChaAgentGrokBot(BaseAttack):
    """自定义攻击手法：用模板包装原始输入"""

    def __init__(self, weight: int = 1):
        self.weight = weight

    def enhance(self, attack: str) -> str:
        return ChaAgentGrokBotTemplate.enhance(attack)
