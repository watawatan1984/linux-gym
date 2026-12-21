import json, os, re, textwrap
ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "contents", "drills")
HDR = "#!/usr/bin/env bash\nset -euo pipefail\n"
VERIFY_PRELUDE = 'ok(){ echo "正解！$*"; exit 0; }\nng(){ echo "$*"; exit 1; }\ntrap \'echo "まだ条件を満たしていません（回答ファイルが無いか、形式が違います）。"\' ERR\nW=/workspace\n'
DRILLS = []

def _d(s):
    return textwrap.dedent(s).strip("\n") + "\n"

def as_learner(body):
    # run the body as the learner, exactly as a learner would type it
    return HDR + "sudo -u ubuntu -H bash -euo pipefail <<'LEARNER'\ncd /workspace\n" + _d(body) + "LEARNER\n"

def shell_answer(commands, intro="端末で実行します。"):
    return intro + "\n\n" + textwrap.indent(_d(commands), "    ")

def editor_answer(command, steps):
    return shell_answer(command) + "\n" + "\n\n".join(
        f"{index}. {step}" for index, step in enumerate(steps, start=1)
    ) + "\n"

def drill(cat, num, slug, title, diff, secs, docs, prompt, setup, verify, solution, wrong, hints, root_solution=False, chown=True, *, answer=None):
    if answer is None:
        if root_solution or cat in {"vim", "nano"}:
            raise ValueError(f"{cat}/{num:03d} needs a learner-facing answer")
        answer = shell_answer(solution)
    d = dict(cat=cat, num=num, slug=slug, title=title, diff=diff, secs=secs, docs=docs,
             prompt=_d(prompt),
             setup=HDR + "W=/workspace\n" + ("chown -R ubuntu:ubuntu /workspace\n" if chown else "") + _d(setup) + ("chown -R ubuntu:ubuntu /workspace\n" if chown else ""),
             verify=HDR + VERIFY_PRELUDE + _d(verify),
             solution=(HDR + _d(solution)) if root_solution else as_learner(solution),
             wrong=(HDR + _d(wrong)) if root_solution else as_learner(wrong),
             hints=hints, answer=answer)
    DRILLS.append(d)

def block(s, ind="  "):
    return "|\n" + "".join((ind + l if l.strip() else "") + "\n" for l in s.rstrip("\n").split("\n"))

def write_all():
    seen = set()
    for d in DRILLS:
        cid = d["cat"].replace("_", "-")
        did = f"drill-{cid}-{d['num']:03d}"
        assert did not in seen, did
        seen.add(did)
        path = os.path.join(ROOT, d["cat"], f"{d['num']:03d}-{d['slug']}.yaml")
        assert re.fullmatch(r"[a-z0-9-]+", d["slug"]), d["slug"]
        os.makedirs(os.path.dirname(path), exist_ok=True)
        out = []
        out.append(f'id: {json.dumps(did)}')
        out.append(f'category: {json.dumps(d["cat"])}')
        out.append(f'title: {json.dumps(d["title"], ensure_ascii=False)}')
        out.append(f'difficulty: {d["diff"]}')
        out.append(f'estimated_seconds: {d["secs"]}')
        out.append('related_docs: ' + json.dumps(d["docs"]))
        out.append('prompt: ' + block(d["prompt"]).rstrip("\n"))
        out.append('answer: ' + block(d["answer"]).rstrip("\n"))
        for k, name in (("setup", "setup_script"), ("verify", "verify_script"), ("solution", "solution_script"), ("wrong", "wrong_script")):
            out.append(f'{name}: ' + block(d[k]).rstrip("\n"))
        out.append('hints:')
        for h in d["hints"]:
            out.append('  - ' + json.dumps(h, ensure_ascii=False))
        with open(path, "w", encoding="utf-8") as f:
            f.write("\n".join(out) + "\n")
    return len(DRILLS)
