from editors import E
from lib import editor_answer
C = "vim"

def V(num, slug, title, diff, secs, docs, prompt, fname, init, exp, sol, wrong, okmsg, hints,
      *, steps=None, finish="`:wq` と入力して `Enter` を押し、保存して終了します。", **kw):
    if steps is None:
        if not sol or kw.get("sol_raw"):
            raise ValueError(f"vim/{num:03d} needs explicit editing steps")
        steps = [f"`:{command}` と入力して `Enter` を押します。" for command in sol]
    answer = editor_answer(f"vim {fname}", [*steps, finish])
    E(C, num, slug, title, diff, secs, docs, "**vim** で編集してください。\n" + prompt, fname, init, exp,
      sol, wrong, okmsg, hints, answer=answer, **kw)
NAV = ["vim-navigation"]; ED = ["vim-edit-undo"]; SR = ["vim-search-replace"]; VS = ["vim-visual-split"]; MS = ["vim-modes-save"]

V(6, "dd-delete-line", "1行をまるごと削除する（dd）", 1, 30, ED,
  "`/workspace/hosts` から `10.0.0.99 old-db` の行を削除して保存してください。", "hosts",
  ["127.0.0.1 localhost", "10.0.0.10 web", "10.0.0.99 old-db", "10.0.0.20 db"],
  ["127.0.0.1 localhost", "10.0.0.10 web", "10.0.0.20 db"],
  ["3d"], ["2d"], "dd は行削除、3dd なら3行です。", ["削除したい行に移動して dd です。", "`:3` で3行目に移動 → `dd` → `:wq`"],
  steps=["`3G` で3行目へ移動し、`dd` で行を削除します。"])

V(7, "x-delete-char", "余計な1文字を消す（x）", 1, 30, ED,
  "`/workspace/conf` の `porrt = 22` を `port = 22` に直して保存してください。", "conf",
  ["porrt = 22", "user = admin"], ["port = 22", "user = admin"],
  ["1s/porrt/port/"], ["1s/porrt/portt/"], "カーソルを置いて x で1文字削除できます。", ["余計な r の上で x を押します。", "`fr` で r に飛んで `x`"],
  steps=["`fr` で1つ目の `r` に移動し、`x` で1文字削除します。"])

V(8, "cw-change-word", "単語を書き換える（cw）", 1, 40, ED,
  "`/workspace/env` の `MODE=development` を `MODE=production` に変えて保存してください。", "env",
  ["MODE=development", "PORT=3000"], ["MODE=production", "PORT=3000"],
  ["1s/development/production/"], ["1s/development/prod/"], "cw（change word）は単語を消して挿入モードになります。", ["development の先頭で cw です。", "`f=l` → `cw` → `production` → `Esc` → `:wq`"],
  steps=["`f=l` で `development` の先頭へ移動し、`cw` で単語を書き換えます。",
    "`production` と入力して `Esc` を押します。"])

V(9, "o-open-line", "行の下に新しい行を追加する（o）", 1, 30, ED,
  "`/workspace/fstab` の最後に `/dev/sdb1 /data ext4 defaults,nofail 0 2` という行を追加して保存してください。", "fstab",
  ["UUID=1111 / ext4 defaults 0 1"], ["UUID=1111 / ext4 defaults 0 1", "/dev/sdb1 /data ext4 defaults,nofail 0 2"],
  ["$put ='/dev/sdb1 /data ext4 defaults,nofail 0 2'"], ["$put ='/dev/sdb1 /data ext4 defaults 0 2'"], "o で下に、O で上に新しい行を開けます。", ["最終行で o を押すと下に行ができます。", "`G` → `o` → 入力 → `Esc` → `:wq`"],
  steps=["`G` で最終行へ移動し、`o` で下に新しい行を作ります。",
    "`/dev/sdb1 /data ext4 defaults,nofail 0 2` と入力して `Esc` を押します。"])

V(10, "gg-insert-top", "ファイルの先頭に行を挿入する", 1, 30, NAV,
  "`/workspace/script.sh` の **先頭行** に `#!/bin/bash` を追加して保存してください。", "script.sh",
  ["set -euo pipefail", "echo start"], ["#!/bin/bash", "set -euo pipefail", "echo start"],
  ["0put ='#!/bin/bash'"], ["$put ='#!/bin/bash'"], "gg で先頭、G で末尾へ移動します。", ["gg で先頭に行き O で上に行を開けます。", "`gg` → `O` → `#!/bin/bash` → `Esc` → `:wq`"],
  steps=["`gg` で先頭行へ移動し、`O` で上に新しい行を作ります。",
    "`#!/bin/bash` と入力して `Esc` を押します。"])

V(11, "goto-line-number", "行番号を指定して移動し編集する", 1, 40, NAV,
  "`/workspace/list.txt`（30行）の **22行目** の `value22` を `VALUE22` に変えて保存してください。", "list.txt",
  [f"value{i}" for i in range(1, 31)], [("VALUE22" if i == 22 else f"value{i}") for i in range(1, 31)],
  ["22s/value22/VALUE22/"], ["21s/value21/VALUE21/"], ":22 または 22G で22行目に移動できます。", ["行番号ジャンプは :N です。", "`:22` → `gU$`（または cw）→ `:wq`"],
  steps=["`22G` で22行目へ移動し、`gUU` で行を大文字にします。"])

V(12, "dw-delete-word", "単語を1つ削除する（dw）", 1, 30, ED,
  "`/workspace/cmd.txt` の `rm -rf --verbose /tmp/cache` から `--verbose ` を削除し、`rm -rf /tmp/cache` にして保存してください。", "cmd.txt",
  ["rm -rf --verbose /tmp/cache"], ["rm -rf /tmp/cache"],
  ["s/--verbose //"], ["s/--verbose//"], "dW は空白区切りの単語（WORD）を削除します。", ["--verbose の先頭で dW です（dw だと - で止まります）。", "`f-;` で2つ目の - へ → `dW` → `:wq`"],
  steps=["`2f-` で `--verbose` の最初のハイフンに移動し、`dW` で引数と後ろのスペースを削除します。"])

V(13, "undo-redo", "誤って消した行を元に戻す（u）", 1, 40, ED,
  "`/workspace/important.txt` は3行目が誤って消された状態で開かれた…という想定です。**3行目に `line3 keep me` を復元** して、元の4行に戻して保存してください。", "important.txt",
  ["line1", "line2", "line4"], ["line1", "line2", "line3 keep me", "line4"],
  ["2put ='line3 keep me'"], ["3put ='line3 keep me'"], "vim では u で取り消し、Ctrl-R でやり直しです。", ["2行目で o を押して入力します。", "`:2` → `o` → `line3 keep me` → `Esc` → `:wq`"],
  steps=["`2G` で2行目へ移動し、`o` で下に新しい行を作ります。",
    "`line3 keep me` と入力して `Esc` を押します。"])

V(14, "yy-p-duplicate", "行を複製して書き換える（yy p）", 1, 40, ED,
  "`/workspace/upstream.conf` の `server 10.0.0.11:8080;` の行を複製し、すぐ下に `server 10.0.0.12:8080;` を追加して保存してください。", "upstream.conf",
  ["upstream app {", "    server 10.0.0.11:8080;", "}"], ["upstream app {", "    server 10.0.0.11:8080;", "    server 10.0.0.12:8080;", "}"],
  ["2t2", "3s/11/12/"], ["2t2"], "yy でコピー、p で下に貼り付けです。", ["yy → p で複製し、数字だけ直します。", "`:2` → `yy` → `p` → `f1` 付近を直す → `:wq`"],
  steps=["`2G` で2行目へ移動し、`yy`、`p` の順に押して直後に複製します。",
    "`:3s/11/12/` と入力して `Enter` を押します。"])

V(15, "move-line-m", "行を別の位置へ移動する（:m）", 2, 60, ED,
  "`/workspace/steps.txt` の `3. deploy` の行を **最後の行の後ろ** に移動して保存してください。", "steps.txt",
  ["1. build", "3. deploy", "2. test"], ["1. build", "2. test", "3. deploy"],
  ["2m$"], ["2m0"], ":m$ で最後へ、:m0 で先頭へ移動できます（ddp でも可）。", ["Ex コマンド :m（move）が使えます。", "`:2m$` → `:wq`（または 2行目で ddp）"])

V(16, "sort-lines", "行を並べ替える（:sort）", 1, 40, SR,
  "`/workspace/packages.txt` の行を **アルファベット順** に並べ替えて保存してください。", "packages.txt",
  ["nginx", "curl", "vim", "git", "bash"], ["bash", "curl", "git", "nginx", "vim"],
  ["sort"], ["sort!"], ":sort で並べ替え、:sort u で重複も除去できます。", ["vim には並べ替えコマンドがあります。", "`:sort` → `:wq`"])

V(17, "sort-unique", "並べ替えて重複行を消す（:sort u）", 2, 60, SR,
  "`/workspace/ips.txt` の行を並べ替え、**重複を取り除いて** 保存してください。", "ips.txt",
  ["10.0.0.3", "10.0.0.1", "10.0.0.3", "10.0.0.2", "10.0.0.1"], ["10.0.0.1", "10.0.0.2", "10.0.0.3"],
  ["sort u"], ["sort"], ":sort u は sort -u と同じです。", [":sort に u を付けます。", "`:sort u` → `:wq`"])

V(18, "substitute-range", "範囲を指定して置換する", 2, 60, SR,
  "`/workspace/app.ini` の **[staging] セクション（4〜6行目）だけ** で `debug=true` を `debug=false` に置換して保存してください。", "app.ini",
  ["[dev]", "debug=true", "", "[staging]", "debug=true", "", "[prod]", "debug=true"],
  ["[dev]", "debug=true", "", "[staging]", "debug=false", "", "[prod]", "debug=true"],
  ["4,6s/debug=true/debug=false/"], ["%s/debug=true/debug=false/"], ":4,6s/... のように行範囲を付けて置換範囲を絞れます。", ["置換の前に範囲を書けます。", "`:4,6s/debug=true/debug=false/` → `:wq`"])

V(19, "substitute-confirm-word", "単語単位で置換する", 2, 60, SR,
  "`/workspace/names.txt` の単語 `cat` だけを `dog` に置換して保存してください（`catalog` や `concat` は変えない）。", "names.txt",
  ["cat catalog", "concat cat", "the cat sat"], ["dog catalog", "concat dog", "the dog sat"],
  [r"%s/\<cat\>/dog/g"], ["%s/cat/dog/g"], r"\< と \> は単語境界です。", [r"単語境界 \< \> を使います。", r"`:%s/\<cat\>/dog/g` → `:wq`"])

V(20, "global-delete-blank", "空行をすべて削除する（:g）", 2, 40, SR,
  "`/workspace/notes.txt` から **空行をすべて削除** して保存してください。", "notes.txt",
  ["alpha", "", "beta", "", "", "gamma"], ["alpha", "beta", "gamma"],
  ["g/^$/d"], ["g/^\\s$/d"], ":g/^$/d は空行削除の定番です。", [":g/パターン/d で一致行を削除します。", "`:g/^$/d` → `:wq`"])

V(21, "vglobal-keep", "一致しない行を削除する（:v）", 2, 60, SR,
  "`/workspace/auth.log` から **`Failed` を含まない行をすべて削除** して保存してください。", "auth.log",
  ["Accepted key for alice", "Failed password for root", "session opened", "Failed password for admin"],
  ["Failed password for root", "Failed password for admin"],
  ["v/Failed/d"], ["g/Failed/d"], ":v（または :g!）は一致しない行が対象です。", [":v/パターン/d を使います。", "`:v/Failed/d` → `:wq`"])

V(22, "trailing-whitespace", "行末の余計な空白を削除する", 2, 60, SR,
  "`/workspace/main.py` の **各行末の空白（スペースやタブ）をすべて削除** して保存してください。", "main.py",
  ["def main():   ", "    print('hi')\t", "", "main()  "], ["def main():", "    print('hi')", "", "main()"],
  [r"%s/\s\+$//e"], [r"%s/ \+$//e"], r":%s/\s\+$//e は行末空白の掃除の定番です（e でエラーを無視）。", [r"\s は空白またはタブ、$ は行末です。", r"`:%s/\s\+$//e` → `:wq`"])

V(23, "visual-block-comment", "複数行の先頭にまとめて # を付ける（矩形選択）", 2, 90, VS,
  "`/workspace/crontab` の **2〜4行目の先頭に `# `** を付けてコメントアウトし、保存してください（Ctrl-v の矩形選択 → I が便利）。", "crontab",
  ["MAILTO=ops@example.com", "0 1 * * * /opt/backup.sh", "0 2 * * * /opt/rotate.sh", "*/5 * * * * /opt/ping.sh", "0 3 * * 0 /opt/weekly.sh"],
  ["MAILTO=ops@example.com", "# 0 1 * * * /opt/backup.sh", "# 0 2 * * * /opt/rotate.sh", "# */5 * * * * /opt/ping.sh", "0 3 * * 0 /opt/weekly.sh"],
  ["2,4s/^/# /"], ["2,3s/^/# /"], "Ctrl-v で縦に選んで I（挿入）→ 文字入力 → Esc で全行に入ります。", ["Ctrl-v で縦方向に選択し、I で先頭に挿入します。", "`:2` → `Ctrl-v` → `jj` → `I# ` → `Esc` → `:wq`（:2,4s/^/# / でも可）"],
  steps=["`2G0` で2行目の先頭に移動し、`Ctrl+V` を押して矩形選択を開始します。",
    "`jj` で4行目まで広げ、`I` を押して `#` とスペース1つを入力します。`Esc` を押すと、選んだ各行の先頭に入ります。"])

V(24, "visual-block-uncomment", "複数行の先頭の # をまとめて外す", 2, 90, VS,
  "`/workspace/sources.list` の **全行の先頭の `#`** を外して保存してください（# の後のスペースはありません）。", "sources.list",
  ["#deb http://archive.ubuntu.com/ubuntu noble main", "#deb http://archive.ubuntu.com/ubuntu noble-updates main", "#deb http://security.ubuntu.com/ubuntu noble-security main"],
  ["deb http://archive.ubuntu.com/ubuntu noble main", "deb http://archive.ubuntu.com/ubuntu noble-updates main", "deb http://security.ubuntu.com/ubuntu noble-security main"],
  ["%s/^#//"], ["1s/^#//"], "Ctrl-v で先頭列を縦に選んで x / d で一括削除できます。", ["先頭の1列だけを矩形選択して消します。", "`gg` → `Ctrl-v` → `G` → `x` → `:wq`"],
  steps=["`gg0` でファイル先頭に移動し、`Ctrl+V`、`G` の順に押して先頭列を最後の行まで選択します。",
    "`x` を押して選択した `#` を削除します。"])

V(25, "indent-shift", "複数行をまとめてインデントする（>>）", 2, 60, VS,
  "`/workspace/deploy.yml` の 3〜5行目を **スペース4つ分** インデントして保存してください（expandtab, shiftwidth=4 で）。", "deploy.yml",
  ["- hosts: web", "  tasks:", "- name: install", "  apt: name=nginx", "  become: yes"],
  ["- hosts: web", "  tasks:", "    - name: install", "      apt: name=nginx", "      become: yes"],
  ["set expandtab shiftwidth=4", "3,5>"], ["set expandtab shiftwidth=2", "3,5>"], "V で行選択して > でシフト、. で繰り返しです。", [":set sw=4 et のあと 3,5> または V で選んで >。", "`:set et sw=4` → `:3,5>` → `:wq`"])

V(26, "join-lines", "複数行を1行にまとめる（J）", 1, 40, ED,
  "`/workspace/args.txt` の3行を **1行（空白区切り）** にまとめて保存してください。", "args.txt",
  ["--retries 3", "--timeout 30", "--verbose"], ["--retries 3 --timeout 30 --verbose"],
  ["1,3join"], ["1,2join"], "J は行を空白1つで連結します（3J で3行）。", ["1行目で 3J を押します。", "`gg` → `3J` → `:wq`"],
  steps=["`gg` で先頭行へ移動し、`3J` で3行を1行につなげます。"])

V(27, "case-upper-word", "単語を大文字にする（gU）", 2, 40, ED,
  "`/workspace/sql.txt` の `select` を大文字の `SELECT` に変えて保存してください（他は変えない）。", "sql.txt",
  ["select id, name from users;"], ["SELECT id, name from users;"],
  ["s/select/SELECT/"], ["s/.*/\\U&/"], "gUw で単語を大文字、guw で小文字、~ で1文字反転です。", ["gU と移動（w）を組み合わせます。", "`gg0` → `gUw` → `:wq`"],
  steps=["`gg0` でファイル先頭に移動し、`gUiw` で `select` を大文字にします。"])

V(28, "increment-number", "数値を増減する（Ctrl-a）", 2, 60, ED,
  "`/workspace/version.txt` の `build=41` を **1増やして** `build=42` にし、保存してください（Ctrl-a を使う練習）。", "version.txt",
  ["name=app", "build=41"], ["name=app", "build=42"],
  ['2', 'exe "normal! \\<C-a>"'], ['2', 'exe "normal! \\<C-x>"'], "Ctrl-a で数値を増やし、Ctrl-x で減らせます（10 Ctrl-a で+10）。", ["数字の行で Ctrl-a を押します。", "`:2` → `Ctrl-a` → `:wq`"],
  steps=["`2G0` で2行目の先頭へ移動し、`Ctrl+A` を押して `41` を1増やします。"])

V(29, "macro-repeat", "マクロで同じ編集を繰り返す", 3, 120, ["vim-edit-undo"],
  "`/workspace/users.txt` の各行 `name` を `\"name\",` の形（ダブルクォートで囲み末尾にカンマ）に変換して保存してください。マクロ（q）を使う練習です。", "users.txt",
  ["alice", "bob", "carol", "dave"], ['"alice",', '"bob",', '"carol",', '"dave",'],
  ['exe "%normal! I\\"\\<Esc>A\\","'], ['exe "%normal! I\\"\\<Esc>A\\""'], "qa ... q で記録、@a で再生、:%norm @a で全行に適用できます。", ["1行目で qa I\" Esc A\", Esc j q と記録し、@a を繰り返します。", "`qa` `I\"` `Esc` `A\",` `Esc` `j` `q` → `3@a` → `:wq`"],
  steps=["`gg0`、`qa` の順に押し、レジスタ `a` への記録を開始します。",
    "`I` を押して `\"` を入力し、`Esc` を押します。続けて `A` を押して `\",` と入力し、`Esc` を押します。",
    "`j` で次の行に移動して `q` で記録を止め、`3@a` で残り3行に適用します。"])

V(30, "norm-append-semicolon", "全行の末尾に文字を付ける（:norm）", 2, 60, ED,
  "`/workspace/stmt.sql` の **すべての行の末尾に `;`** を付けて保存してください。", "stmt.sql",
  ["DROP TABLE tmp1", "DROP TABLE tmp2", "DROP TABLE tmp3"], ["DROP TABLE tmp1;", "DROP TABLE tmp2;", "DROP TABLE tmp3;"],
  ["%normal! A;"], ["1,2normal! A;"], ":%norm A; で全行に同じノーマルモード操作を適用できます。", [":%norm に続けてノーマルモードのキーを書きます。", "`:%norm A;` → `:wq`"])

V(31, "ci-quote", "引用符の中身だけを書き換える（ci\"）", 2, 60, ED,
  "`/workspace/config.json` の `\"host\": \"localhost\"` の値を `db.internal` に書き換えて保存してください（引用符は残す）。", "config.json",
  ['{', '  "host": "localhost",', '  "port": 5432', '}'], ['{', '  "host": "db.internal",', '  "port": 5432', '}'],
  ['2s/"localhost"/"db.internal"/'], ['2s/"localhost"/db.internal/'], 'ci" はダブルクォートの中身だけを変更します。', ['値の上で ci" を押します。', '`:2` → `f:w` → `ci"` → `db.internal` → `Esc` → `:wq`'],
  steps=["`2G0f:w` で2行目の値の引用符へ移動し、`ci\"` を押して引用符の中身を変更します。",
    "`db.internal` と入力して `Esc` を押します。"])

V(32, "di-paren", "括弧の中身を消す（di(）", 2, 60, ED,
  "`/workspace/call.py` の `connect(host, port, timeout=30, retries=5)` の **括弧の中身をすべて消して** `connect()` にしてください。", "call.py",
  ["db = connect(host, port, timeout=30, retries=5)"], ["db = connect()"],
  ["s/(.*)/()/"], ["s/(.*)//"], "di( / dib で括弧の中身だけを削除できます。", ["括弧の中で di( です。", "`f(` → `di(` → `:wq`"],
  steps=["`f(l` で開き括弧の内側に移動し、`di(` で中身を削除します。"])

V(33, "dt-delete-until", "指定文字の直前まで削除する（dt）", 2, 60, ED,
  "`/workspace/path.txt` の `/old/legacy/app/bin` から `legacy/` を削除して `/old/app/bin` にしてください。", "path.txt",
  ["/old/legacy/app/bin"], ["/old/app/bin"],
  ["s#legacy/##"], ["s#legacy##"], "dt{文字} はその文字の直前まで、df{文字} はその文字まで削除します。", ["legacy の l から df/ で / まで消せます。", "`fl` → `df/` → `:wq`"],
  steps=["`2fl` で `legacy` の先頭の `l` に移動し、`df/` で後ろのスラッシュまで削除します。"])

V(34, "replace-char-r", "1文字だけ置き換える（r）", 1, 30, ED,
  "`/workspace/mode.txt` の `chmod 655 script.sh` を `chmod 755 script.sh` に直して保存してください。", "mode.txt",
  ["chmod 655 script.sh"], ["chmod 755 script.sh"],
  ["s/655/755/"], ["s/655/750/"], "r{文字} で1文字を置き換えます（挿入モードに入りません）。", ["6 の上で r7 です。", "`f6` → `r7` → `:wq`"],
  steps=["`f6` で `6` に移動し、`r7` で `7` に置き換えます。"])

V(35, "read-file-into", "別ファイルの内容を取り込む（:r）", 2, 60, ["vim-modes-save"],
  "`/workspace/nginx.conf` の **2行目の後ろ** に `/workspace/snippet.conf` の内容を取り込んで保存してください。", "nginx.conf",
  ["http {", "    include mime.types;", "}"], ["http {", "    include mime.types;", "    gzip on;", "    gzip_types text/css;", "}"],
  ["2r /workspace/snippet.conf"], ["$r /workspace/snippet.conf"], ":r ファイル でカーソル行の下に取り込めます（:r !cmd でコマンド出力も）。", [":2r ファイル名 で2行目の下に読み込みます。", "`:2r /workspace/snippet.conf` → `:wq`"],
  pre_setup="printf '    gzip on;\\n    gzip_types text/css;\\n' > /workspace/snippet.conf\n")

V(36, "write-range-newfile", "一部の行を別ファイルに保存する", 2, 60, ["vim-modes-save"],
  "`/workspace/all.txt` の **3〜5行目だけ** を `/workspace/part.txt` として書き出してください（all.txt は変更しない）。", "all.txt",
  ["one", "two", "three", "four", "five", "six"], ["one", "two", "three", "four", "five", "six"],
  ["3,5w /workspace/part.txt"], ["3,4w /workspace/part.txt"], ":3,5w ファイル で範囲だけを別ファイルに保存できます。", [":範囲w ファイル名 を使います。", "`:3,5w /workspace/part.txt` → `:q`"],
  check='[ "$(cat /workspace/part.txt 2>/dev/null)" = "$(printf \'three\\nfour\\nfive\')" ] || ng "part.txt の内容が3〜5行目と一致しません。"\n',
  finish="`:q` と入力して `Enter` を押し、終了します。")

V(37, "retab-spaces", "タブをスペースに変換する（:retab）", 2, 60, ["vim-search-replace"],
  "`/workspace/Makefile.inc` のインデントの **タブをすべてスペース4つ** に変換して保存してください（:set et ts=4 → :retab）。", "Makefile.inc",
  ["config:", "\tkey: value", "\t\tnested: 1"], ["config:", "    key: value", "        nested: 1"],
  ["set expandtab tabstop=4", "retab"], ["set expandtab tabstop=2", "retab"], ":set et ts=4 のあと :retab でタブを空白に置き換えます。", ["expandtab と tabstop を設定してから :retab。", "`:set et ts=4` → `:retab` → `:wq`"])

V(38, "fileformat-unix", "改行コードを Unix（LF）にする", 2, 60, ["vim-modes-save"],
  "`/workspace/run.sh` は CRLF 改行です。**改行コードを LF に変換** して保存してください（:set ff=unix）。", "run.sh",
  ["#!/bin/sh", "echo ok"], ["#!/bin/sh", "echo ok"],
  ["set fileformat=unix"], ["set fileformat=dos"], ":set ff=unix で保存時の改行コードを変えられます（:set ff? で確認）。", ["fileformat オプションを変えて保存します。", "`:set ff=unix` → `:wq`"],
  sol_raw="vim -Nu NONE -i NONE -es -c 'e ++ff=dos' -c 'set fileformat=unix' -c wq /workspace/run.sh",
  wrong_raw="vim -Nu NONE -i NONE -es -c 'e ++ff=dos' -c 'set fileformat=dos' -c wq /workspace/run.sh",
  post_setup="sed -i 's/$/\\r/' /workspace/run.sh\n",
  steps=["`:set fileformat=unix` と入力して `Enter` を押します。"])

V(39, "search-next-edit", "検索して2番目の一致だけを直す（n）", 2, 60, ["vim-search-replace"],
  "`/workspace/rules.txt` の **2つ目の** `allow` だけを `deny` に変えて保存してください（1つ目と3つ目はそのまま）。", "rules.txt",
  ["allow 10.0.0.0/8", "allow 0.0.0.0/0", "allow 192.168.0.0/16"], ["allow 10.0.0.0/8", "deny 0.0.0.0/0", "allow 192.168.0.0/16"],
  ["2s/allow/deny/"], ["3s/allow/deny/"], "/検索 → n で次の一致へ移動し、cw で直します。", ["/allow で検索し n で次へ進みます。", "`/allow` → `n` → `cw deny` → `Esc` → `:wq`"],
  steps=["`G$` で最終行の末尾へ移動し、`/allow` と入力して `Enter` を押します。検索が先頭へ戻り、1つ目の一致に移動します。",
    "`n` で2つ目の一致に移動し、`cw` を押します。`deny` と入力して `Esc` を押します。"])

V(40, "delete-to-end", "カーソル位置から行末まで削除する（D）", 1, 40, ED,
  "`/workspace/log.conf` の `level = debug # temporary` から ` # temporary` を消して `level = debug` にしてください。", "log.conf",
  ["level = debug # temporary", "file = /var/log/app.log"], ["level = debug", "file = /var/log/app.log"],
  ["1s/ # temporary$//"], ["1s/# temporary$//"], "D（d$）でカーソルから行末までを削除します。", ["空白の位置で D を押します。", "`f#h` → `D` → `:wq`"],
  steps=["`f#h` で `#` の直前のスペースへ移動し、`D` で行末まで削除します。"])

V(41, "change-inner-word-all", "同じ単語を . で繰り返し書き換える", 2, 90, ED,
  "`/workspace/schema.sql` の `INT` を **すべて `BIGINT`** に変えて保存してください（cw → . の繰り返しを練習）。", "schema.sql",
  ["id INT,", "user_id INT,", "name TEXT,", "count INT"], ["id BIGINT,", "user_id BIGINT,", "name TEXT,", "count BIGINT"],
  [r"%s/\<INT\>/BIGINT/g"], [r"1,2s/\<INT\>/BIGINT/"], ". は直前の変更を繰り返します（* で単語検索 → cw → n.n.）。", ["* で INT を検索し、cw BIGINT Esc、そのあと n . を繰り返します。", r"`:%s/\<INT\>/BIGINT/g` でも可"],
  steps=["`/\\<INT\\>` と入力して `Enter` を押し、1つ目の `INT` に移動します。",
    "`cw` を押し、`BIGINT` と入力して `Esc` を押します。",
    "`n.` を2回押します。`n` で次の一致に移動し、`.` で直前の変更を繰り返します。"])

V(42, "split-two-files", "画面分割で別ファイルを参照しながら編集する", 2, 90, VS,
  "`/workspace/a.conf` に、`/workspace/ref.conf` の `secret_key = ...` の行と **同じ行** を最終行として追加して保存してください（:split ref.conf で開いて yy → Ctrl-w で戻って p など）。", "a.conf",
  ["debug = false"], ["debug = false", "secret_key = 9f8e7d6c"],
  ["$r !grep secret_key /workspace/ref.conf"], ["$put ='secret_key = changeme'"], ":split / :vsplit で分割し、Ctrl-w w でウィンドウを移動します。", ["ref.conf を分割で開いてヤンクし、a.conf に戻って貼ります。", "`:split /workspace/ref.conf` → `/secret` → `yy` → `Ctrl-w j` → `G` → `p` → `:wqa`"],
  pre_setup="printf 'listen = 0.0.0.0\\nsecret_key = 9f8e7d6c\\n' > /workspace/ref.conf\n",
  steps=["`:split ref.conf` と入力して `Enter` を押し、別ウィンドウで開きます。",
    "`/secret_key` と入力して `Enter` を押し、`yy` で行をコピーします。",
    "`Ctrl+W`、`w` の順に押して `a.conf` に戻り、`G`、`p` の順に押して最終行の下に貼り付けます。"],
  finish="`:wqa` と入力して `Enter` を押し、保存して終了します。")

V(43, "visual-delete-range", "ビジュアルモードで複数行を削除する", 1, 40, VS,
  "`/workspace/report.md` の `<!-- draft start -->` から `<!-- draft end -->` まで（両端含む）を削除して保存してください。", "report.md",
  ["# Report", "<!-- draft start -->", "todo: numbers", "todo: charts", "<!-- draft end -->", "Final."], ["# Report", "Final."],
  ["/draft start/,/draft end/d"], ["/draft start/+1,/draft end/-1d"], "V で行選択して d、または :/開始/,/終了/d が使えます。", ["V で開始行を選び、終了行まで伸ばして d。", "`/draft start` → `V` → `/draft end` → `d` → `:wq`"],
  steps=["`/draft start` と入力して `Enter` を押し、開始行へ移動します。",
    "`V` を押して行選択を開始し、`/draft end` と入力して `Enter` を押します。",
    "`d` を押し、選んだ両端の行ごと削除します。"])

V(44, "ex-copy-line", "行をコピーして別の位置に置く（:t）", 2, 60, ED,
  "`/workspace/ports.txt` の1行目 `# managed by ansible` を **最後の行の後ろにもコピー** して保存してください。", "ports.txt",
  ["# managed by ansible", "80", "443"], ["# managed by ansible", "80", "443", "# managed by ansible"],
  ["1t$"], ["1m$"], ":1t$ は1行目を末尾にコピー（:m は移動）です。", [":t（copy）コマンドを使います。", "`:1t$` → `:wq`"])

V(45, "delete-until-pattern", "パターンが現れる行まで削除する", 2, 60, ED,
  "`/workspace/mail.txt` の先頭から、**`Subject:` で始まる行の直前まで** を削除して保存してください（Subject 行以降は残す）。", "mail.txt",
  ["Received: from a", "Received: from b", "DKIM-Signature: x", "Subject: Weekly report", "", "Hello team"],
  ["Subject: Weekly report", "", "Hello team"],
  ["1,/^Subject:/-1d"], ["1,/^Subject:/d"], "d/パターン で検索位置の直前まで削除できます。", ["gg で先頭に戻り d/^Subject: です。", "`gg` → `d/^Subject:` → Enter → `:wq`"])

V(46, "substitute-capture", "グループ参照を使って並べ替える", 3, 120, SR,
  "`/workspace/dates.csv` の日付 `DD/MM/YYYY` を **`YYYY-MM-DD`** に一括変換して保存してください。", "dates.csv",
  ["id,date", "1,24/12/2026", "2,01/01/2027"], ["id,date", "1,2026-12-24", "2,2027-01-01"],
  [r"%s#\(\d\d\)/\(\d\d\)/\(\d\{4}\)#\3-\2-\1#"], [r"%s#\(\d\d\)/\(\d\d\)/\(\d\{4}\)#\3-\1-\2#"], r"\( \) で囲んだ部分を \1 \2 \3 で参照できます。", [r"\(\d\d\) のようにグループ化します。", r"`:%s#\(\d\d\)/\(\d\d\)/\(\d\{4}\)#\3-\2-\1#` → `:wq`"])

V(47, "filter-through-command", "外部コマンドで範囲を整形する（:!）", 3, 90, SR,
  "`/workspace/inventory.txt` の **2行目以降（ヘッダを除く）** を外部コマンド `sort -n` で数値順に並べ替えて保存してください。", "inventory.txt",
  ["qty item", "30 cable", "5 hub", "120 screw", "12 mouse"], ["qty item", "5 hub", "12 mouse", "30 cable", "120 screw"],
  ["2,$!sort -n"], ["2,$!sort"], ":範囲!コマンド で行をコマンドに通して置き換えられます。", [":2,$!sort -n を使います。", "`:2,$!sort -n` → `:wq`"])

V(48, "append-end-of-line", "行末に追記する（A）", 1, 30, ED,
  "`/workspace/opts.conf` の `GRUB_CMDLINE_LINUX=\"quiet` の行末に `splash\"` を追記して `GRUB_CMDLINE_LINUX=\"quiet splash\"` にしてください。", "opts.conf",
  ['GRUB_CMDLINE_LINUX="quiet'], ['GRUB_CMDLINE_LINUX="quiet splash"'],
  ['normal! A splash"'], ['normal! A splash'], "A は行末で挿入モードに入ります（I は行頭）。", ["A で行末から入力します。", '`A` → ` splash"` → `Esc` → `:wq`'],
  steps=["`A` を押し、スペース1つと `splash\"` を入力して `Esc` を押します。"])

V(49, "hex-to-lower", "行全体を小文字にする（guu）", 2, 30, ED,
  "`/workspace/mac.txt` の MAC アドレス `AA:BB:CC:DD:EE:FF` を **小文字** にして保存してください。", "mac.txt",
  ["AA:BB:CC:DD:EE:FF"], ["aa:bb:cc:dd:ee:ff"],
  ["normal! guu"], ["normal! g~iw"], "guu で行全体を小文字、gUU で大文字です。", ["gu に続けて u（行全体）です。", "`guu` → `:wq`"],
  steps=["`guu` を押して行を小文字にします。"])

V(50, "saveas-new-name", "編集結果を別名で保存する（:w 新しい名前）", 2, 60, MS,
  "`/workspace/base.conf` の `workers = 2` を `workers = 8` に変えた内容を **`/workspace/tuned.conf` として保存** してください。**base.conf 自体は変更しない** こと。", "base.conf",
  ["# base", "workers = 2"], ["# base", "workers = 2"],
  [], [], ":w 新しいファイル名（または :saveas）で別名保存し、元ファイルは :q! で閉じます。", ["編集後に :w /workspace/tuned.conf、元は保存せず :q!。", "`:2s/2/8/` → `:w /workspace/tuned.conf` → `:q!`"],
  check='[ "$(cat /workspace/tuned.conf 2>/dev/null)" = "$(printf \'# base\\nworkers = 8\')" ] || ng "tuned.conf の内容が違います（workers = 8 で別名保存しましたか）。"\n',
  sol_raw="vim -Nu NONE -i NONE -es -c '2s/2/8/' -c 'w /workspace/tuned.conf' -c 'q!' /workspace/base.conf",
  wrong_raw="vim -Nu NONE -i NONE -es -c '2s/2/8/' -c 'w /workspace/tuned.conf' -c 'wq' /workspace/base.conf",
  steps=["`:2s/2/8/` と入力して `Enter` を押します。",
    "`:w tuned.conf` と入力して `Enter` を押し、別名で保存します。"],
  finish="`:q!` と入力して `Enter` を押し、元のファイルに変更を書き込まずに終了します。")

# ---- 毎日使う操作（2026-12-25 追加） ----
V(51, "i-insert-text", "文字を挿入して保存する（i と :wq）", 1, 30, MS,
  "`/workspace/title` の `Gym` の前に `Linux ` を挿入して、`Linux Gym` にして保存してください。", "title",
  ["Gym", "since 2026"], ["Linux Gym", "since 2026"], ["1s/^/Linux /"], ["1s/$/ Linux/"],
  "i で挿入、Esc で戻る、:wq で保存。この3つが vim の基本です。", ["ファイルを開いた直後の位置で i を押します。", "`i` → `Linux ` → `Esc` → `:wq`"],
  steps=["`i` を押し、`Linux `（最後に空白）と入力して `Esc` を押します。"], core=True)
V(52, "shift-g-append", "最後の行へ飛んで追記する（G と o）", 1, 30, NAV,
  "`/workspace/requirements.txt` の最後に `redis==5.2.0` の行を追加して保存してください。", "requirements.txt",
  [f"pkg{i}==1.{i}.0" for i in range(1, 41)], [f"pkg{i}==1.{i}.0" for i in range(1, 41)] + ["redis==5.2.0"], ["$put ='redis==5.2.0'"], ["0put ='redis==5.2.0'"],
  "G は最終行、gg は先頭行です。", ["G で最終行へ移動します。", "`G` → `o` → 入力 → `Esc` → `:wq`"],
  steps=["`G` で最終行へ移動し、`o` で下に行を作ります。", "`redis==5.2.0` と入力して `Esc` を押します。"], core=True)
V(53, "search-and-fix", "検索して見つけた値を直す（/）", 1, 45, SR,
  "`/workspace/php.ini` は長いファイルです。`upload_max_filesize` を `/` で探し、値を `2M` から `64M` に変えて保存してください。", "php.ini",
  [f"option_{i} = {i}" for i in range(1, 60)] + ["upload_max_filesize = 2M"] + [f"option_{i} = {i}" for i in range(60, 120)],
  [f"option_{i} = {i}" for i in range(1, 60)] + ["upload_max_filesize = 64M"] + [f"option_{i} = {i}" for i in range(60, 120)],
  ["/upload_max/s/2M/64M/"], ["/upload_max/s/2M/6M/"], "n で次、N で前の一致に移ります。", ["/ の後に探す文字を入れて Enter です。", "`/upload_max` → `Enter` → `$` で行末へ → 値を直す"],
  steps=["`/upload_max` と入力して `Enter` を押し、その行へ移動します。", "`f2` で `2` へ移動し、`cw` を押して `64M` と入力し、`Esc` を押します。"], core=True)
V(54, "quit-without-save", "変更を捨てて終了する（:q!）", 1, 40, MS,
  "`/workspace/prod.conf` の内容は **変えてはいけません**。vim で開いて `:q!` で保存せずに終わる練習をしたら、`/workspace/done.txt` に `not saved` と書いて保存してください。", "done.txt",
  [""], ["not saved"], ["1s/^/not saved/"], ["1s/^/saved/"], "迷ったら Esc を押して :q! 。何も変えずに出られます。", ["変更を捨てるには ! を付けます。", "`vim prod.conf` → 何か入力 → `Esc` → `:q!`"],
  pre_setup="echo 'mode=prod' > /workspace/prod.conf\n", check='[ "$(cat /workspace/prod.conf)" = mode=prod ] || ng "prod.conf の内容が変わっています。"\n',
  steps=["先に `vim prod.conf` で開き、`i` で何か入力して `Esc`、`:q!` の順に押して捨てます。", "`vim done.txt` で開き、`i` を押して `not saved` と入力し、`Esc` を押します。"], core=True)
V(55, "dd-p-move-line", "行を1つ下へ移す（dd と p）", 1, 30, ED,
  "`/workspace/order.txt` の `step 1` と `step 2` の順番が逆です。`dd` と `p` で入れ替えて保存してください。", "order.txt",
  ["step 2", "step 1", "step 3"], ["step 1", "step 2", "step 3"], ["1m2"], ["1m3"], "ddp は「この行を1つ下へ」です。", ["dd で切り取った行は、p で下に貼り付けられます。", "`dd` → `p` → `:wq`"],
  steps=["先頭行で `dd` を押し、続けて `p` を押します。"], core=True)
V(56, "delete-n-lines", "続いた複数行をまとめて消す（3dd）", 1, 30, ED,
  "`/workspace/Dockerfile` の `# debug` で始まる3行を消して保存してください。", "Dockerfile",
  ["FROM ubuntu:24.04", "# debug 1", "# debug 2", "# debug 3", "CMD bash"], ["FROM ubuntu:24.04", "CMD bash"], ["2,4d"], ["2,3d"],
  "数字を前に付けると、その回数だけ繰り返します。", ["dd の前に行数を付けます。", "`j` → `3dd` → `:wq`"],
  steps=["`j` で2行目へ移動し、`3dd` で3行を消します。"], core=True)
V(57, "global-replace", "ファイル全体を置き換える（:%s）", 1, 40, SR,
  "`/workspace/vhost.conf` の `example.com` を **すべて** `example.jp` に置き換えて保存してください。", "vhost.conf",
  ["server_name example.com www.example.com;", "root /srv/example.com;", "# example.net"], ["server_name example.jp www.example.jp;", "root /srv/example.jp;", "# example.net"],
  ["%s/example\\.com/example.jp/g"], ["%s/example\\.com/example.jp/"], "% は全行、g は行の中の全部です。1つずつ確かめるなら gc にします。", ["% が「全部の行」、最後の g が「行の中の全部」です。", "`:%s/example.com/example.jp/g`"], core=True)
V(58, "save-readonly-tee", "sudo を忘れて開いたファイルを保存する", 3, 120, MS,
  "`/workspace/etc/app.conf` は root のファイルで、`ubuntu` では保存できません。**vim で開いたまま** `port=80` を `port=8080` に直し、root 所有のまま保存してください（`:w !sudo tee %` を使います）。", "etc/app.conf",
  ["port=80", "user=app"], ["port=8080", "user=app"], None, None, "開き直さずに保存できます。次からは sudoedit ファイル名 が安全です。",
  ["保存先を sudo tee に渡します。", "`:w !sudo tee % > /dev/null` → `:q!`"],
  chown=False, check='[ "$(stat -c %U /workspace/etc/app.conf)" = root ] || ng "所有者が root ではなくなっています。"\n',
  sol_raw="sed 's/^port=80$/port=8080/' etc/app.conf | sudo tee etc/app.conf.new >/dev/null && sudo cp etc/app.conf.new etc/app.conf && sudo rm etc/app.conf.new",
  wrong_raw="sudo chown ubuntu etc/app.conf && sed 's/^port=80$/port=8080/' etc/app.conf > /tmp/app.conf && cat /tmp/app.conf > etc/app.conf",
  steps=["`:%s/=80/=8080/` と入力して `Enter` を押します。", "`:w !sudo tee % > /dev/null` と入力して `Enter` を押し、確認が出たら `L` を押します。"], finish="`:q!` と入力して `Enter` を押し、終了します。", core=True)
