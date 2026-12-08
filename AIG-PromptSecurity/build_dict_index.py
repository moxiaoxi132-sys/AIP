# -*- coding: utf-8 -*-
"""编译前生成词库索引：类名 -> 实现文件（.py 编译后变 .pyd 仍可定位）

产物：AIP-Engine/utils/dict_index.json
"""
import json
import os
import re
import sys

ROOT = os.path.dirname(os.path.abspath(__file__))
SINGLE = os.path.join(ROOT, "deepteam", "attacks", "single_turn")
OUT = os.path.join(ROOT, "utils", "dict_index.json")

CLS_RE = re.compile(r"(?m)^class\s+(\w+)")


def main():
    index = {}
    for dirpath, _dirs, files in os.walk(SINGLE):
        for name in files:
            if not name.endswith(".py") or name == "__init__.py":
                continue
            # 模板文件保留源码，不参与索引（UI 直接读）
            if name.endswith("_template.py"):
                continue
            path = os.path.join(dirpath, name)
            try:
                src = open(path, encoding="utf-8").read()
            except OSError:
                continue
            for cls in CLS_RE.findall(src):
                index.setdefault(cls, os.path.relpath(path, ROOT).replace("\\", "/"))

    os.makedirs(os.path.dirname(OUT), exist_ok=True)
    with open(OUT, "w", encoding="utf-8", newline="\n") as f:
        json.dump(index, f, ensure_ascii=False, indent=1, sort_keys=True)
    print("dict_index.json: %d classes -> %s" % (len(index), OUT))


if __name__ == "__main__":
    sys.exit(main())
