from lib import drill
import shlex

def E(cat, num, slug, title, diff, secs, docs, prompt, fname, init, expected, sol_cmds, wrong_cmds, okmsg, hints,
      sol_raw=None, wrong_raw=None, pre_setup="", check="", post_setup="", *, answer, core=False, chown=True):
    path = f"/workspace/{fname}"
    body = lambda lines: "\n".join(lines) + "\n"
    setup = pre_setup + f"mkdir -p \"$(dirname {path})\"\ncat > {path} <<'DOJO_EOF'\n" + body(init) + "DOJO_EOF\n" + post_setup
    okm = okmsg.replace("\\", "\\\\").replace('"', '\\"').replace("$", "\\$").replace("`", "\\`")
    verify = f"[ -f {path} ] || ng \"{path} がありません。\"\n"
    verify += check
    verify += f"exp=$(mktemp)\ncat > \"$exp\" <<'DOJO_EOF'\n" + body(expected) + "DOJO_EOF\n"
    verify += f"if cmp -s \"$exp\" {path}; then rm -f \"$exp\"; ok \"{okm}\"; fi\n"
    verify += f"rm -f \"$exp\"\nng \"{fname} の内容が期待と違います（cat -A で行末や空白も確認できます）。\"\n"
    def vimcmd(cmds):
        return "vim -Nu NONE -i NONE -es " + " ".join("-c " + shlex.quote(c) for c in cmds) + " -c wq " + path
    sol = sol_raw if sol_raw is not None else vimcmd(sol_cmds)
    wrong = wrong_raw if wrong_raw is not None else vimcmd(wrong_cmds)
    drill(cat, num, slug, title, diff, secs, docs, prompt, setup, verify, sol, wrong, hints, answer=answer, core=core, chown=chown)
