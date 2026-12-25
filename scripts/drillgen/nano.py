from editors import E
from lib import drill, editor_answer
C = "nano"
SAVE = ["nano-save-exit"]; SR = ["nano-search-replace"]; CUT = ["nano-cut-copy-undo"]; OPT = ["nano-options"]

SAVE_EXIT = "`Ctrl+O`、`Enter`、`Ctrl+X` の順に押して保存し、終了します。"

def N(num, slug, title, diff, secs, docs, prompt, fname, init, exp, sol, wrong, okmsg, hints,
      *, steps, command=None, finish=SAVE_EXIT, **kw):
    # sol / wrong are shell commands run as the learner; the grader only looks at the saved file
    answer = editor_answer(command or f"nano {fname}", [*steps, finish])
    E(C, num, slug, title, diff, secs, docs, "**nano** で編集してください。\n" + prompt, fname, init, exp, None, None, okmsg, hints,
      sol_raw=sol, wrong_raw=wrong, answer=answer, **kw)

F = lambda n: f"/workspace/{n}"

N(6, "fix-typo-save", "タイプミスを直して上書き保存する", 1, 30, SAVE,
  "`/workspace/motd` の `Welcom to server` を `Welcome to server` に直して保存してください（`^O` → Enter → `^X`）。", "motd",
  ["Welcom to server", "Authorized users only"], ["Welcome to server", "Authorized users only"],
  f"sed -i 's/^Welcom /Welcome /' {F('motd')}", f"sed -i 's/^Welcom /Wellcome /' {F('motd')}",
  "^O で保存（Write Out）、^X で終了します。", ["`Ctrl+O` で保存、ファイル名を確認して Enter です。", "直したら `Ctrl+O` → `Enter` → `Ctrl+X`"],
  steps=["先頭行で `Ctrl+A`、`Ctrl+K` の順に押し、`Welcome to server` と入力して `Enter` を押します。"])

N(7, "append-line-end", "ファイル末尾に1行追加する", 1, 30, SAVE,
  "`/workspace/allowed_ips` の最後に `192.168.10.0/24` を追加して保存してください。", "allowed_ips",
  ["10.0.0.0/8", "172.16.0.0/12"], ["10.0.0.0/8", "172.16.0.0/12", "192.168.10.0/24"],
  f"echo 192.168.10.0/24 >> {F('allowed_ips')}", f"echo 192.168.1.0/24 >> {F('allowed_ips')}",
  "Alt+/ でファイル末尾に移動できます。", ["`Alt+/` で末尾へ移動して入力します。", "入力後 `Ctrl+O` → `Enter` → `Ctrl+X`"],
  steps=["`Alt+/` で末尾の空行へ移動し、`192.168.10.0/24` と入力します。"])

N(8, "save-as-new-name", "別名で保存する（^O でファイル名を変更）", 2, 60, SAVE,
  "`/workspace/nginx.conf` を開き、内容はそのままで **`/workspace/nginx.conf.bak`** という名前でも保存してください（元ファイルも残すこと）。", "nginx.conf.bak",
  ["worker_processes 2;"], ["worker_processes auto;", "events { worker_connections 1024; }"],
  f"cp {F('nginx.conf')} {F('nginx.conf.bak')}", f"cp {F('nginx.conf')} {F('nginx.conf.bak2')}",
  "^O でファイル名を書き換えると別名保存になります。", ["`Ctrl+O` のあと、表示されたファイル名を書き換えます。", "名前を `nginx.conf.bak` にして Enter"],
  pre_setup="printf '%s\\n' 'worker_processes auto;' 'events { worker_connections 1024; }' > /workspace/nginx.conf\n",
  post_setup="rm -f /workspace/nginx.conf.bak\n",
  check="[ -f /workspace/nginx.conf ] || ng \"元の nginx.conf が消えています。\"\n",
  steps=["`Ctrl+O` を押し、表示された保存先のファイル名を `nginx.conf.bak` に書き換えます。"],
  command="nano nginx.conf",
  finish="`Enter` を押して別名で保存し、別名保存の確認が出たら `Y` を押します。`Ctrl+X` で終了します。")

N(9, "delete-blank-lines", "空行をすべて削除する", 2, 60, CUT,
  "`/workspace/packages.txt` から **空行をすべて削除** して保存してください（`^K` で行ごと切り取れます）。", "packages.txt",
  ["nginx", "", "curl", "", "", "git"], ["nginx", "curl", "git"],
  f"sed -i '/^$/d' {F('packages.txt')}", f"sed -i '2d' {F('packages.txt')}",
  "^K は1行切り取り、連続で押すと複数行まとめて切り取ります。", ["空行で `Ctrl+K` を押すと行が消えます。", "3か所の空行それぞれで `Ctrl+K`"],
  steps=["空行の上で `Ctrl+K` を押して切り取ります。`nginx` の直後で1回、`curl` の直後で2回押します。"])

N(10, "uncomment-line", "コメントアウトを外す", 1, 40, SAVE,
  "`/workspace/sshd_config` の `#PasswordAuthentication no` の先頭の `#` を外して保存してください。", "sshd_config",
  ["Port 22", "#PasswordAuthentication no", "PermitRootLogin no"], ["Port 22", "PasswordAuthentication no", "PermitRootLogin no"],
  f"sed -i 's/^#PasswordAuthentication/PasswordAuthentication/' {F('sshd_config')}", f"sed -i 's/^#PasswordAuthentication no/PasswordAuthentication yes/' {F('sshd_config')}",
  "Alt+3 で選択範囲のコメント切り替えもできます。", ["行頭で `Delete` を押して # を消します。", "`Ctrl+_` で行番号指定して移動もできます"],
  steps=["`Alt+G`、`2`、`Enter` の順に押して2行目の先頭へ移動し、`Delete` で `#` を消します。"])

N(11, "goto-line-edit", "行番号へ移動して編集する（^_）", 1, 40, ["nano-search-replace"],
  "`/workspace/ports.list`（40行）の **33行目** `port33=closed` を `port33=open` に変えて保存してください。", "ports.list",
  [f"port{i}=closed" for i in range(1, 41)], [("port33=open" if i == 33 else f"port{i}=closed") for i in range(1, 41)],
  f"sed -i '33s/closed/open/' {F('ports.list')}", f"sed -i '32s/closed/open/' {F('ports.list')}",
  "^_（Ctrl+Shift+-）または Alt+G で行番号を指定して移動できます。", ["行番号ジャンプは `Ctrl+_` です。", "`Ctrl+_` → `33` → Enter"],
  steps=["`Alt+G`、`33`、`Enter` の順に押して33行目に移動します。",
    "`Ctrl+K` でその行を切り取り、`port33=open` と入力して `Enter` を押します。"])

N(12, "search-next-occurrence", "2番目に出てくる語だけを書き換える", 2, 60, SR,
  "`/workspace/upstream.conf` で **2番目の** `server 10.0.0.2;` の行だけを `server 10.0.0.20;` に変えて保存してください（`^W` で検索し、`Alt+W` で次を検索）。", "upstream.conf",
  ["upstream a {", "  server 10.0.0.2;", "}", "upstream b {", "  server 10.0.0.2;", "}"],
  ["upstream a {", "  server 10.0.0.2;", "}", "upstream b {", "  server 10.0.0.20;", "}"],
  f"sed -i '5s/10.0.0.2;/10.0.0.20;/' {F('upstream.conf')}", f"sed -i '2s/10.0.0.2;/10.0.0.20;/' {F('upstream.conf')}",
  "^W で検索、Alt+W で同じ語の次を検索します。", ["最初の一致は upstream a の中です。", "`Ctrl+W` → `10.0.0.2` → Enter → `Alt+W`"],
  steps=["`Ctrl+W`、`10.0.0.2`、`Enter` の順に入力し、`Alt+W` で2番目の一致へ移動します。",
    "カーソルが2番目のIPアドレスの先頭にある状態で `Ctrl+E`、`←` の順に押し、セミコロンの手前に `0` を入力します。"])

N(13, "replace-all-confirm", "全件置換する（^\\ と A）", 2, 60, SR,
  "`/workspace/app.env` の `localhost` を **すべて** `db.internal` に置き換えて保存してください。", "app.env",
  ["DB_HOST=localhost", "CACHE_HOST=localhost", "APP_URL=http://web"], ["DB_HOST=db.internal", "CACHE_HOST=db.internal", "APP_URL=http://web"],
  f"sed -i 's/localhost/db.internal/g' {F('app.env')}", f"sed -i '1s/localhost/db.internal/' {F('app.env')}",
  "置換の確認で A を押すと残りすべてを置き換えます。", ["置換は `Ctrl+\\` です。", "`Ctrl+\\` → `localhost` → `db.internal` → `A`"],
  steps=["`Ctrl+\\` を押し、`localhost` を入力して `Enter` を押します。",
    "`db.internal` と入力して `Enter` を押し、置換の確認で `A` を押します。"])

N(14, "replace-selective", "置換で一部だけ Yes にする", 3, 90, SR,
  "`/workspace/fstab` の `defaults` のうち **`/data` 行のものだけ** を `defaults,nofail` にして保存してください（置換確認で Y と N を使い分けます）。", "fstab",
  ["UUID=aaa / ext4 defaults 0 1", "UUID=bbb /data ext4 defaults 0 2", "UUID=ccc /boot ext4 defaults 0 2"],
  ["UUID=aaa / ext4 defaults 0 1", "UUID=bbb /data ext4 defaults,nofail 0 2", "UUID=ccc /boot ext4 defaults 0 2"],
  f"sed -i '/ \\/data /s/defaults/defaults,nofail/' {F('fstab')}", f"sed -i 's/defaults/defaults,nofail/' {F('fstab')}",
  "置換確認は Y（置換）・N（飛ばす）・A（全部）・^C（中止）です。", ["1件目は N、2件目は Y、3件目は N です。", "`Ctrl+\\` → `defaults` → `defaults,nofail` → N, Y, N"],
  steps=["`Ctrl+\\` を押し、`defaults` を入力して `Enter` を押します。",
    "`defaults,nofail` と入力して `Enter` を押します。置換の確認で、`/` の行は `N`、`/data` の行は `Y`、`/boot` の行は `N` を押します。"])

N(15, "cut-multiple-lines", "連続した複数行を切り取って削除する", 2, 60, CUT,
  "`/workspace/crontab.txt` から `# --- old jobs ---` から始まる **4行（見出し＋3行）** を削除して保存してください。", "crontab.txt",
  ["0 2 * * * /usr/local/bin/backup", "# --- old jobs ---", "0 3 * * * /opt/old/a", "0 4 * * * /opt/old/b", "0 5 * * * /opt/old/c", "*/5 * * * * /usr/local/bin/health"],
  ["0 2 * * * /usr/local/bin/backup", "*/5 * * * * /usr/local/bin/health"],
  f"sed -i '2,5d' {F('crontab.txt')}", f"sed -i '2,4d' {F('crontab.txt')}",
  "^K を続けて押した行はまとめてカットバッファに入ります。", ["見出し行で `Ctrl+K` を4回押します。", "`Ctrl+_` で2行目へ → `Ctrl+K` ×4"],
  steps=["`Alt+G`、`2`、`Enter` の順に押して見出しの行へ移動します。",
    "`Ctrl+K` を続けて4回押し、見出しとその下の3行を切り取ります。"])

N(16, "copy-line-paste", "1行をコピーして貼り付ける（Alt+6）", 2, 60, CUT,
  "`/workspace/hosts.allow` の `sshd: 10.0.0.0/8` の行を **コピーして直後にもう1行** 貼り付け、2行目の方を `sshd: 192.168.0.0/16` に書き換えて保存してください。", "hosts.allow",
  ["sshd: 10.0.0.0/8", "ALL: LOCAL"], ["sshd: 10.0.0.0/8", "sshd: 192.168.0.0/16", "ALL: LOCAL"],
  f"sed -i '1a sshd: 192.168.0.0/16' {F('hosts.allow')}", f"sed -i '1s/.*/sshd: 192.168.0.0\\/16/' {F('hosts.allow')}",
  "Alt+6 で行をコピー、^U で貼り付けます。", ["コピーは `Alt+6`、貼り付けは `Ctrl+U` です。", "1行目で `Alt+6` → 2行目へ → `Ctrl+U` → 書き換え"],
  steps=["1行目で `Alt+6` を押して行をコピーします。",
    "`Alt+G`、`2`、`Enter` の順に押して2行目の先頭へ移動し、`Ctrl+U` で貼り付けます。",
    "再び `Alt+G`、`2`、`Enter` の順に押し、複製した行で `Ctrl+K` を押します。`sshd: 192.168.0.0/16` と入力して `Enter` を押します。"])

N(17, "move-block-to-end", "ブロックを末尾に移動する", 2, 90, CUT,
  "`/workspace/sudoers.d.txt` の **先頭2行**（`Defaults` で始まる行）を切り取り、ファイルの **末尾** に移動して保存してください。", "sudoers.d.txt",
  ["Defaults env_reset", "Defaults secure_path", "root ALL=(ALL) ALL", "%admin ALL=(ALL) ALL"],
  ["root ALL=(ALL) ALL", "%admin ALL=(ALL) ALL", "Defaults env_reset", "Defaults secure_path"],
  f"{{ sed -n '3,$p' {F('sudoers.d.txt')}; sed -n '1,2p' {F('sudoers.d.txt')}; }} > /tmp/s.$$ && cat /tmp/s.$$ > {F('sudoers.d.txt')} && rm -f /tmp/s.$$",
  f"sed -i '1,2d' {F('sudoers.d.txt')}",
  "^K で切り取ったものは ^U でどこにでも貼り付けられます。", ["先頭で `Ctrl+K` を2回押します。", "`Alt+/` で末尾へ移動して `Ctrl+U`"],
  steps=["先頭で `Ctrl+K` を続けて2回押し、2行を切り取ります。",
    "`Alt+/` で末尾の空行に移動し、`Ctrl+U` で2行を貼り付けます。"])

N(18, "undo-mistake", "間違えて消した行を元に戻す（Alt+U）", 2, 60, CUT,
  "`/workspace/firewall.rules` を開き、`-A INPUT -p tcp --dport 22 -j ACCEPT` の行だけを削除して保存してください。誤って他の行を消したら `Alt+U` で戻せます。", "firewall.rules",
  ["-A INPUT -i lo -j ACCEPT", "-A INPUT -p tcp --dport 22 -j ACCEPT", "-A INPUT -p tcp --dport 443 -j ACCEPT"],
  ["-A INPUT -i lo -j ACCEPT", "-A INPUT -p tcp --dport 443 -j ACCEPT"],
  f"sed -i '/--dport 22 /d' {F('firewall.rules')}", f"sed -i '/--dport 443 /d' {F('firewall.rules')}",
  "Alt+U で取り消し、Alt+E でやり直しです。", ["`Alt+U` は Undo です。", "22番の行で `Ctrl+K` → `Ctrl+O` → `Ctrl+X`"],
  steps=["`Alt+G`、`2`、`Enter` の順に押して22番ポートの行へ移動し、`Ctrl+K` でその行を切り取ります。誤って別の行を切り取った場合は、`Alt+U` で元に戻せます。"])

N(19, "insert-file-contents", "別ファイルの内容を差し込む（^R）", 2, 90, SAVE,
  "`/workspace/main.conf` の末尾に、`/workspace/extra.conf` の内容を **そのまま差し込んで** 保存してください（`^R` でファイル読み込み）。", "main.conf",
  ["listen 80;", "server_name example.local;"], ["listen 80;", "server_name example.local;", "gzip on;", "gzip_types text/plain;"],
  f"cat {F('extra.conf')} >> {F('main.conf')}", f"head -n1 {F('extra.conf')} >> {F('main.conf')}",
  "^R（Read File）でカーソル位置に別ファイルを読み込めます。", ["末尾に移動して `Ctrl+R` です。", "`Alt+/` → `Ctrl+R` → `extra.conf` → Enter"],
  pre_setup="printf '%s\\n' 'gzip on;' 'gzip_types text/plain;' > /workspace/extra.conf\n",
  steps=["`Alt+/` で末尾の空行に移動します。",
    "`Ctrl+R` を押し、`extra.conf` と入力して `Enter` を押します。"])

N(20, "indent-block", "複数行をまとめてインデントする", 2, 90, CUT,
  "`/workspace/compose.yml` の `image:` と `ports:` の2行を、`web:` の下になるよう **先頭にスペース4つ** を付けて保存してください（範囲選択 `Alt+A` → `Tab` でインデントできます）。", "compose.yml",
  ["services:", "  web:", "image: nginx", "ports: [\"80:80\"]"], ["services:", "  web:", "    image: nginx", "    ports: [\"80:80\"]"],
  f"sed -i '3,4s/^/    /' {F('compose.yml')}", f"sed -i '3,4s/^/  /' {F('compose.yml')}",
  "Alt+A でマークし、Tab / Shift+Tab で選択範囲をインデントできます（tabsize とタブ設定に注意）。", ["スペース4つで揃えます。", "各行の先頭でスペースを4回入力しても OK"],
  steps=["`Alt+G`、`3`、`Enter` の順に押して `image:` の行頭に移動し、スペースを4つ入力します。",
    "`Alt+G`、`4`、`Enter` の順に押し、`Ctrl+A` で `ports:` の行頭に移動してスペースを4つ入力します。"])

N(21, "join-two-lines", "2行を1行につなげる", 2, 60, CUT,
  "`/workspace/cmdline.txt` の2行を **スペース1つ** でつないで1行にし、保存してください。", "cmdline.txt",
  ["console=tty1 root=/dev/sda1", "rootwait quiet"], ["console=tty1 root=/dev/sda1 rootwait quiet"],
  f"printf '%s\\n' 'console=tty1 root=/dev/sda1 rootwait quiet' > {F('cmdline.txt')}", f"printf '%s\\n' 'console=tty1 root=/dev/sda1rootwait quiet' > {F('cmdline.txt')}",
  "1行目の末尾で Delete を押すと次の行と結合されます（Alt+J は段落整形です）。", ["1行目の行末に移動します（`Ctrl+E`）。", "`Ctrl+E` → `Delete` → スペース入力"],
  steps=["1行目で `Ctrl+E` を押して行末に移動し、`Delete` で改行を消します。",
    "つないだ位置にスペースを1つ入力します。"])

N(22, "trailing-whitespace", "行末の空白を消す", 2, 60, SR,
  "`/workspace/Makefile.txt` の各行の **行末にある余計な空白** をすべて削除して保存してください（正規表現置換 `Alt+R` で `[ ]+$` を空文字に）。", "Makefile.txt",
  ["build:   ", "\tgo build ./...  ", "test:", "\tgo test ./... "], ["build:", "\tgo build ./...", "test:", "\tgo test ./..."],
  f"sed -i 's/[ ]*$//' {F('Makefile.txt')}", f"sed -i '1s/[ ]*$//' {F('Makefile.txt')}",
  "Alt+R で正規表現が使え、[ ]+$ で行末の空白にマッチします。", ["置換画面で `Alt+R` を押すと正規表現モードです。", "`Ctrl+\\` → `Alt+R` → `[ ]+$` → 空 → `A`"],
  steps=["`Ctrl+\\`、`Alt+R` の順に押して正規表現モードにし、`[ ]+$` と入力して `Enter` を押します。",
    "置換する文字は空欄のまま `Enter` を押し、確認で `A` を押します。"])

N(23, "regex-replace-ip", "正規表現でIPの末尾を一括変更する", 3, 90, SR,
  "`/workspace/inventory.ini` の `192.168.1.数字` を **すべて `10.10.1.同じ数字`** に変えて保存してください（正規表現置換を使います）。", "inventory.ini",
  ["[web]", "192.168.1.11", "192.168.1.12", "[db]", "192.168.1.21"], ["[web]", "10.10.1.11", "10.10.1.12", "[db]", "10.10.1.21"],
  f"sed -i 's/^192\\.168\\.1\\./10.10.1./' {F('inventory.ini')}", f"sed -i 's/^192\\.168\\.1\\.\\(.*\\)/10.10.1.1/' {F('inventory.ini')}",
  "置換語では \\1 で後方参照が使えます（例: 192\\.168\\.1\\.([0-9]+) → 10.10.1.\\1）。", ["192.168.1. の部分だけ置き換えれば数字は残ります。", "`Ctrl+\\` → `192.168.1.` → `10.10.1.` → `A`"],
  steps=["`Ctrl+\\`、`Alt+R` の順に押し、`^192\\.168\\.1\\.` と入力して `Enter` を押します。",
    "`10.10.1.` と入力して `Enter` を押し、確認で `A` を押します。"])

N(24, "case-sensitive-search", "大文字小文字を区別して置換する（Alt+C）", 3, 90, SR,
  "`/workspace/notes.md` の **大文字の `TODO` だけ** を `DONE` に置き換えて保存してください（小文字の `todo` は残します）。", "notes.md",
  ["TODO: backup", "todo list review", "TODO: rotate logs"], ["DONE: backup", "todo list review", "DONE: rotate logs"],
  f"sed -i 's/TODO/DONE/g' {F('notes.md')}", f"sed -i 's/[Tt][Oo][Dd][Oo]/DONE/g' {F('notes.md')}",
  "検索・置換画面で Alt+C を押すと大文字小文字を区別します。", ["既定では大文字小文字を区別しません。", "`Ctrl+\\` → `Alt+C` → `TODO` → `DONE` → `A`"],
  steps=["`Ctrl+\\`、`Alt+C` の順に押し、大文字と小文字を区別するようにします。",
    "`TODO`、`Enter`、`DONE`、`Enter` の順に入力し、確認で `A` を押します。"])

N(25, "new-script-file", "新しいスクリプトを作る", 1, 60, SAVE,
  "nano で `/workspace/hello.sh` を新規作成し、次の2行だけを書いて保存してください。\n```\n#!/bin/bash\necho hello\n```", "hello.sh",
  ["placeholder"], ["#!/bin/bash", "echo hello"],
  f"printf '%s\\n' '#!/bin/bash' 'echo hello' > {F('hello.sh')}", f"printf '%s\\n' '#!/bin/sh' 'echo hello' > {F('hello.sh')}",
  "nano ファイル名 で新規作成でき、^O で初めて保存されます。", ["`nano /workspace/hello.sh` で開きます。", "2行入力 → `Ctrl+O` → `Enter` → `Ctrl+X`"],
  post_setup="rm -f /workspace/hello.sh\n",
  steps=["`#!/bin/bash` と入力し、`Enter` を押して次の行に `echo hello` と入力します。"])

N(26, "discard-changes", "保存せずに終了する（^X → N）", 2, 60, SAVE,
  "`/workspace/prod.conf` は **変更してはいけません**。`/workspace/prod.conf` の `debug=false` を手で変えたあと、保存せずに終了する練習をし、最後に `/workspace/checked` という空ファイルを作ってください（`touch`）。", "prod.conf",
  ["debug=false", "workers=8"], ["debug=false", "workers=8"],
  f"touch /workspace/checked", f"sed -i 's/debug=false/debug=true/' {F('prod.conf')}; touch /workspace/checked",
  "^X で終了するとき「保存しますか？」に N と答えると変更は捨てられます。", ["終了時の確認で `N` を押します。", "`Ctrl+X` → `N`"],
  post_setup="rm -f /workspace/checked\n",
  check="[ -f /workspace/checked ] || ng \"/workspace/checked がまだありません。\"\n",
  steps=["先頭行で `Ctrl+E` を押し、末尾に文字を1つ入力します。",
    "`Ctrl+X` を押し、変更を保存するか聞かれたら `N` を押します。"],
  finish="端末に戻ったら `touch /workspace/checked` を実行します。")

N(27, "backup-on-save", "保存時にバックアップを作る（-B）", 2, 60, OPT,
  "`nano -B /workspace/resolv.conf` で開き、`nameserver 8.8.8.8` を `nameserver 1.1.1.1` に変えて保存してください。`-B` により元の内容が `/workspace/resolv.conf~` に残ります。", "resolv.conf~",
  ["placeholder"], ["nameserver 8.8.8.8"],
  f"cp {F('resolv.conf')} {F('resolv.conf~')} && sed -i 's/8.8.8.8/1.1.1.1/' {F('resolv.conf')}", f"sed -i 's/8.8.8.8/1.1.1.1/' {F('resolv.conf')}; cp {F('resolv.conf')} {F('resolv.conf~')}",
  "-B（--backup）で保存前の内容が ファイル名~ に残ります。", ["`nano -B` で開いてから保存します。", "置換後 `Ctrl+O` → Enter"],
  pre_setup="printf '%s\\n' 'nameserver 8.8.8.8' > /workspace/resolv.conf\n",
  post_setup="rm -f '/workspace/resolv.conf~'\n",
  check="grep -qx 'nameserver 1.1.1.1' /workspace/resolv.conf || ng \"resolv.conf がまだ 1.1.1.1 になっていません。\"\n",
  steps=["`Ctrl+\\`、`8.8.8.8`、`Enter`、`1.1.1.1`、`Enter` の順に入力し、確認で `Y` を押します。"],
  command="nano -B resolv.conf")

def RC(num, slug, title, diff, secs, prompt, line, wrong_line, okmsg, hints):
    drill(C, num, slug, title, diff, secs, OPT, "**nano** の設定ファイルを編集してください。\n" + prompt,
          "rm -f /home/ubuntu/.nanorc\n",
          f"[ -f /home/ubuntu/.nanorc ] || ng \"/home/ubuntu/.nanorc がありません。\"\n"
          f"if grep -Eq '^[[:space:]]*{line}[[:space:]]*$' /home/ubuntu/.nanorc; then ok \"{okmsg}\"; fi\n"
          f"ng \"~/.nanorc に 「{line}」 の行が見つかりません。\"\n",
          f"sudo -u ubuntu -H bash -c 'echo \"{line}\" >> ~/.nanorc'",
          f"sudo -u ubuntu -H bash -c 'echo \"{wrong_line}\" >> ~/.nanorc'",
          hints, root_solution=True,
          answer=editor_answer("nano ~/.nanorc", [f"`{line}` と入力します。", SAVE_EXIT]))

RC(28, "nanorc-linenumbers", "行番号を常に表示する設定", 2, 45,
   "`~/.nanorc` に **行番号を常に表示する** 設定（`set linenumbers`）を追加してください。", "set linenumbers", "set linenumber",
   "~/.nanorc の set linenumbers で起動時から行番号が出ます（一時的には Alt+N）。", ["設定ファイルは `~/.nanorc` です。", "`nano ~/.nanorc` → `set linenumbers`"])
RC(29, "nanorc-tabsize", "タブ幅を4にする設定", 2, 45,
   "`~/.nanorc` に **タブ幅を4** にする設定（`set tabsize 4`）を追加してください。", "set tabsize 4", "set tabsize 8",
   "set tabsize 4 でタブの表示幅が4になります。", ["オプション名は tabsize です。", "`set tabsize 4`"])
RC(30, "nanorc-tabstospaces", "タブをスペースに変換する設定", 2, 45,
   "YAML を書くために、`~/.nanorc` に **Tab キーでスペースを入れる** 設定（`set tabstospaces`）を追加してください。", "set tabstospaces", "unset tabstospaces",
   "set tabstospaces で Tab がスペースになります（YAML ではタブ禁止）。", ["YAML はタブ文字を使えません。", "`set tabstospaces`"])
RC(31, "nanorc-autoindent", "自動インデントを有効にする", 2, 45,
   "`~/.nanorc` に **改行時に前の行のインデントを引き継ぐ** 設定（`set autoindent`）を追加してください。", "set autoindent", "set smarthome",
   "set autoindent で改行時にインデントが引き継がれます。", ["オプション名は autoindent です。", "`set autoindent`"])
RC(32, "nanorc-backup", "常にバックアップを作る設定", 2, 45,
   "`~/.nanorc` に **保存時に毎回バックアップを作る** 設定（`set backup`）を追加してください。", "set backup", "set backupdir",
   "set backup は -B と同じく ファイル名~ を残します。", ["-B オプションと同じ動きです。", "`set backup`"])
RC(33, "nanorc-mouse", "マウス操作を有効にする", 2, 45,
   "`~/.nanorc` に **マウスでカーソル移動できる** 設定（`set mouse`）を追加してください。", "set mouse", "set nomouse",
   "set mouse でクリックによるカーソル移動や範囲選択ができます。", ["オプション名は mouse です。", "`set mouse`"])
RC(34, "nanorc-softwrap", "長い行を折り返して表示する", 2, 45,
   "ログを読みやすくするため、`~/.nanorc` に **長い行を画面内で折り返して表示する** 設定（`set softwrap`）を追加してください。", "set softwrap", "set nowrap",
   "set softwrap は表示だけ折り返し、ファイルの中身は変えません。", ["一時的には Alt+S で切り替えられます。", "`set softwrap`"])

N(35, "convert-tabs-yaml", "YAML のタブをスペースに直す", 3, 90, SR,
  "`/workspace/config.yml` は行頭に **タブ文字** が入っていて YAML として読めません。行頭のタブ1つを **スペース2つ** に置き換えて保存してください。", "config.yml",
  ["server:", "\tport: 8080", "\thost: 0.0.0.0"], ["server:", "  port: 8080", "  host: 0.0.0.0"],
  f"sed -i 's/^\\t/  /' {F('config.yml')}", f"sed -i 's/^\\t/    /' {F('config.yml')}",
  "Alt+R の正規表現置換で ^\\t（行頭のタブ）を検索できます。", ["タブは画面ではスペースに見えるので注意します。", "`Ctrl+\\` → `Alt+R` → `^\\t` → スペース2つ → `A`"],
  steps=["`Alt+G`、`2`、`Enter` の順に押して2行目の先頭へ移動します。`Delete` を1回押してタブを消し、スペースを2つ入力します。",
    "`Alt+G`、`3`、`Enter`、`Ctrl+A` の順に押し、3行目の先頭でもタブをスペース2つに置き換えます。"])

N(36, "dos-to-unix-save", "改行コードを Unix 形式で保存する（Alt+D）", 3, 90, OPT,
  "`/workspace/deploy.sh` は Windows の改行（CRLF）です。nano の保存画面で **DOS 形式をオフ**（`Alt+D`）にして、LF 改行で保存し直してください。", "deploy.sh",
  ["#!/bin/sh", "echo deploy"], ["#!/bin/sh", "echo deploy"],
  f"sed -i 's/\\r$//' {F('deploy.sh')}", f"sed -i '1s/\\r$//' {F('deploy.sh')}",
  "保存画面（^O）で Alt+D を押すと DOS / Unix 形式を切り替えられます。", ["`cat -A` で行末に `^M` があれば CRLF です。", "`Ctrl+O` → `Alt+D` → Enter"],
  post_setup="sed -i 's/$/\\r/' /workspace/deploy.sh\n",
  steps=["`Ctrl+O` を押し、保存画面で `Alt+D` を押して DOS 形式の表示を消します。"],
  finish="`Enter` を押して LF 改行で保存し、`Ctrl+X` で終了します。")

N(37, "spell-error-port", "エラーメッセージの行番号から直す", 2, 60, ["nano-search-replace"],
  "設定チェックで `line 17: unknown directive \"listn\"` と言われました。`/workspace/site.conf` の **17行目** を `listen 8080;` に直して保存してください。", "site.conf",
  [("listn 8080;" if i == 17 else f"# line {i}") for i in range(1, 26)], [("listen 8080;" if i == 17 else f"# line {i}") for i in range(1, 26)],
  f"sed -i '17s/listn/listen/' {F('site.conf')}", f"sed -i '17s/listn/listen /' {F('site.conf')}",
  "nano +17 ファイル名 で17行目から開けます。", ["`nano +17 /workspace/site.conf` で行を指定して開けます。", "開いたら listn を listen に直して保存"],
  steps=["17行目で `Ctrl+A`、`Ctrl+K` の順に押し、`listen 8080;` と入力して `Enter` を押します。"],
  command="nano +17 site.conf")

N(38, "delete-to-end", "カーソル位置から末尾までを削除する", 3, 90, CUT,
  "`/workspace/report.log` の `--- debug dump ---` の行 **以降をすべて** 削除して保存してください（`Alt+A` でマーク → `Alt+/` → `^K`）。", "report.log",
  ["summary: ok", "errors: 0", "--- debug dump ---", "x=1", "y=2", "z=3"], ["summary: ok", "errors: 0"],
  f"sed -i '/^--- debug dump ---$/,$d' {F('report.log')}", f"sed -i '/^--- debug dump ---$/d' {F('report.log')}",
  "Alt+A で開始位置をマークし、移動してから ^K で範囲を切り取れます。", ["見出し行の先頭で `Alt+A` を押します。", "`Alt+A` → `Alt+/` → `Ctrl+K`"],
  steps=["`Alt+G`、`3`、`Enter` の順に押して見出しの行頭へ移動します。",
    "`Alt+A` で選択を開始し、`Alt+/` で末尾まで範囲を広げ、`Ctrl+K` で切り取ります。"])

N(39, "sort-by-moving", "行を並べ替える（切り取りと貼り付け）", 2, 90, CUT,
  "`/workspace/priority.txt` の行を `P1` → `P2` → `P3` の順になるよう、行を切り取り・貼り付けで並べ替えて保存してください。", "priority.txt",
  ["P3 cleanup", "P1 outage", "P2 upgrade"], ["P1 outage", "P2 upgrade", "P3 cleanup"],
  f"printf '%s\\n' 'P1 outage' 'P2 upgrade' 'P3 cleanup' > {F('priority.txt')}", f"printf '%s\\n' 'P1 outage' 'P3 cleanup' 'P2 upgrade' > {F('priority.txt')}",
  "^K と ^U の組み合わせで行を自由に移動できます。", ["先頭の P3 の行を切り取って末尾に貼ります。", "1行目で `Ctrl+K` → `Alt+/` → `Ctrl+U`"],
  steps=["1行目の `P3 cleanup` を `Ctrl+K` で切り取ります。",
    "`Alt+/` で末尾の空行に移動し、`Ctrl+U` で貼り付けます。"])

N(40, "comment-block-alt3", "複数行をまとめてコメントアウトする（Alt+3）", 3, 90, CUT,
  "`/workspace/smb.conf` の `[old_share]` セクション（3行）を **行頭に `#` を付けて** コメントアウトし保存してください（`Alt+A` で範囲選択 → `Alt+3`）。", "smb.conf",
  ["[global]", "   workgroup = WORKGROUP", "[old_share]", "   path = /srv/old", "   read only = yes", "[public]", "   path = /srv/public"],
  ["[global]", "   workgroup = WORKGROUP", "#[old_share]", "#   path = /srv/old", "#   read only = yes", "[public]", "   path = /srv/public"],
  f"sed -i '3,5s/^/#/' {F('smb.conf')}", f"sed -i '3s/^/#/' {F('smb.conf')}",
  "Alt+3 は選択範囲（または現在行）のコメントを切り替えます。", ["`[old_share]` の行で `Alt+A` を押してから2行下まで選びます。", "範囲選択して `Alt+3`"],
  steps=["`Alt+G`、`3`、`Enter` の順に押して `[old_share]` の先頭へ移動し、`Alt+A` で選択を開始します。",
    "`↓` を2回押して5行目まで選び、`Ctrl+E` で5行目の末尾まで広げて `Alt+3` を押します。",
    "`Alt+A` で選択を解除します。"],
  command="nano -Y sh smb.conf")

# ---- 毎日使う操作（2026-12-25 追加） ----
N(41, "env-value", ".env の値を書き換える", 1, 40, SAVE,
  "`/workspace/.env` の `APP_DEBUG=true` を `APP_DEBUG=false` に変えて保存してください。", ".env",
  ["APP_ENV=production", "APP_DEBUG=true", "APP_PORT=3000"], ["APP_ENV=production", "APP_DEBUG=false", "APP_PORT=3000"],
  f"sed -i 's/^APP_DEBUG=true/APP_DEBUG=false/' {F('.env')}", f"sed -i 's/^APP_DEBUG=true/APP_DEBUG=fals/' {F('.env')}",
  "本番で debug を残さないのは基本です。", ["矢印キーで移動し、そのまま打ち直せます。", "直したら `Ctrl+O` → `Enter` → `Ctrl+X`"],
  steps=["`↓` で2行目へ移動し、`End` で行末へ移ります。", "`Backspace` で `true` を消し、`false` と入力します。"], core=True)
N(42, "search-jump", "文字を検索して移動する（^W）", 1, 45, SR,
  "`/workspace/my.cnf` は長いファイルです。`^W` で `max_connections` を探し、値を `151` から `300` に変えて保存してください。", "my.cnf",
  [f"opt_{i}={i}" for i in range(1, 50)] + ["max_connections=151"] + [f"opt_{i}={i}" for i in range(50, 90)],
  [f"opt_{i}={i}" for i in range(1, 50)] + ["max_connections=300"] + [f"opt_{i}={i}" for i in range(50, 90)],
  f"sed -i 's/^max_connections=.*/max_connections=300/' {F('my.cnf')}", f"sed -i 's/^max_connections=.*/max_connections=30/' {F('my.cnf')}",
  "Alt+W で次の一致に移れます。", ["`Ctrl+W` の後に探す文字を入れて Enter です。", "`Ctrl+W` → `max_conn` → `Enter`"],
  steps=["`Ctrl+W` を押し、`max_connections` と入力して `Enter` を押します。", "`End` で行末へ移り、`Backspace` で `151` を消して `300` と入力します。"], core=True)
N(43, "delete-line", "1行をまるごと消す（^K）", 1, 30, CUT,
  "`/workspace/crontab.txt` の `* * * * * /tmp/test.sh` の行を消して保存してください。", "crontab.txt",
  ["0 3 * * * /opt/backup.sh", "* * * * * /tmp/test.sh", "0 5 * * 1 /opt/report.sh"], ["0 3 * * * /opt/backup.sh", "0 5 * * 1 /opt/report.sh"],
  f"sed -i '2d' {F('crontab.txt')}", f"sed -i '3d' {F('crontab.txt')}",
  "^K で切り取った行は、^U で貼り付けられます。", ["消したい行で `Ctrl+K` です。", "`↓` → `Ctrl+K` → 保存"],
  steps=["`↓` で2行目へ移動し、`Ctrl+K` を押します。"], core=True)
N(44, "sudo-nano", "root のファイルを編集する", 1, 40, SAVE,
  "`/workspace/etc/hostname` は root だけが書けます。中身を `web01` に変えて保存してください（所有者は root のまま）。", "etc/hostname",
  ["localhost"], ["web01"], "echo web01 | sudo tee etc/hostname > /dev/null", "echo web1 | sudo tee etc/hostname > /dev/null",
  "保存できないときは、閉じてから sudo を付けて開き直します。", ["開くときに sudo を付けます。", "`sudo nano /workspace/etc/hostname`"],
  check='[ "$(stat -c %U /workspace/etc/hostname)" = root ] || ng "所有者が root ではなくなっています。"\n', chown=False,
  steps=["`Ctrl+K` で行を消し、`web01` と入力します。"], command="sudo nano etc/hostname", core=True)
