#!/usr/bin/env python3
"""千本ノック（ドリル）の YAML を再生成する。

使い方: python3 scripts/drillgen/generate.py
各カテゴリのモジュール（file_ops.py など）がドリル定義を持ち、lib.write_all() が
contents/drills/<category>/NNN-slug.yaml に書き出す。001〜005 番台の手書きドリルは
このジェネレータの対象外（上書きしない）。生成後は必ず
  linuxgym contents:validate && linuxgym contents:test
で全問の採点（未回答・誤答で不合格、正解で合格）を確認すること。
"""
import os, sys
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import lib, file_ops, perm_user, text_pipe, proc_sys, vim, nano  # noqa: E402,F401

if __name__ == "__main__":
    print(f"wrote {lib.write_all()} drills")
