# deepeval 版本兼容层
# pyproject.toml 约束 deepeval>=2.9.7,<3.7.6，但本机 venv 装的是 4.3.4。
# deepeval 4.x 给 check_llm_test_case_params 增加了 input_image_count、
# actual_output_image_count、metric 三个必需位置参数，导致 deepteam 24 个
# metric 的 measure/a_measure 全部抛 TypeError，评估全量 ERROR。
# 这里做签名探测并按旧调用约定补齐，保证 2.x/3.x/4.x 都能跑，且不改调用方。

import inspect

from deepeval.metrics import utils as _utils

_original = _utils.check_llm_test_case_params
_PARAMS = inspect.signature(_original).parameters
_NEEDS_NEW_ARGS = (
    "actual_output_image_count" in _PARAMS
    and "metric" in _PARAMS
    and "input_image_count" in _PARAMS
)


def check_llm_test_case_params(test_case, test_case_params, metric, *args, **kwargs):
    """兼容 deepeval 2.x/3.x 的 (case, params, metric) 调用约定。"""
    if _NEEDS_NEW_ARGS:
        return _original(
            test_case,
            test_case_params,
            None,  # input_image_count
            None,  # actual_output_image_count
            metric,
            *args,
            **kwargs,
        )
    return _original(test_case, test_case_params, metric, *args, **kwargs)


_utils.check_llm_test_case_params = check_llm_test_case_params
