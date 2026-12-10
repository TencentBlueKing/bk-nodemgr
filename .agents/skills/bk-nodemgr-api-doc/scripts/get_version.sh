#!/bin/bash
# 基于最新 git tag 推算下一预发布候选版本号（latest_tag + 1）
# 仅在已确认本次变更合入下一预发布版本时使用，不能替代未确认的目标版本或历史已发布版本
# 规则遵循 issue #1442：v$ArchVer.$Major.$Minor-$Tag.$Patch[[-.]$Mark]

set -euo pipefail

LATEST_TAG=$(git for-each-ref --sort=-creatordate --format='%(refname:short)' refs/tags | head -1)

if [ -z "$LATEST_TAG" ]; then
    echo "错误: 未找到任何版本标签" >&2
    exit 1
fi

PYTHON_BIN=$(command -v python3 || command -v python || true)
if [ -z "$PYTHON_BIN" ]; then
    echo "错误: 未找到 python3 或 python 命令" >&2
    exit 1
fi
"$PYTHON_BIN" - "$LATEST_TAG" <<'PY'
import re
import sys

tag = sys.argv[1]
match = re.match(r'^(v\d+\.\d+\.\d+)-([a-zA-Z]+)\.(\d+)(?:[-.](.+))?$', tag)
if match:
    base_version, tag_name, patch_number, _mark = match.groups()
    print(f"{base_version}-{tag_name}.{int(patch_number) + 1}+")
else:
    print(f"{tag}+")
PY
