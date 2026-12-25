from lib import drill, shell_answer
C = "perm_user"
def P(num, slug, title, diff, secs, docs, prompt, setup, verify, sol, wrong, hints, **kw):
    drill(C, num, slug, title, diff, secs, docs, prompt, setup, verify, sol, wrong, hints, **kw)
MODE = 'mode(){ stat -c %a "$1"; }\n'

P(6, "chmod-numeric-755", "スクリプトに実行権限を付ける（数値指定）", 1, 30, ["linux-chmod"],
  "`/workspace/deploy.sh` を **所有者は読み書き実行、グループとその他は読み実行のみ**（755）にしてください。",
  "printf '#!/bin/sh\\necho deploy\\n' > $W/deploy.sh; chmod 600 $W/deploy.sh",
  MODE + '[ "$(mode $W/deploy.sh)" = 755 ] && ok "rwx=7, r-x=5 で 755 です。"\nng "権限が $(mode $W/deploy.sh) です。"',
  "chmod 755 deploy.sh", "chmod 744 deploy.sh",
  ["r=4, w=2, x=1 を足して各桁を作ります。", "`chmod 755 /workspace/deploy.sh`"])

P(7, "chmod-symbolic-gw", "記号指定でグループに書き込み権限を足す", 1, 30, ["linux-chmod"],
  "`/workspace/shared.txt`（現在 644）に、**他の権限は変えずに** グループの書き込み権限だけを追加してください。",
  "echo s > $W/shared.txt; chmod 644 $W/shared.txt",
  MODE + '[ "$(mode $W/shared.txt)" = 664 ] && ok "chmod g+w で差分だけ変更できます。"\nng "権限が $(mode $W/shared.txt) です（664 になるはず）。"',
  "chmod g+w shared.txt", "chmod 666 shared.txt",
  ["記号指定は u/g/o と +/- を組み合わせます。", "`chmod g+w /workspace/shared.txt`"])

P(8, "chmod-remove-other", "その他ユーザーの権限をすべて外す", 1, 30, ["linux-chmod"],
  "`/workspace/payroll.csv`（現在 666）から **その他（other）の権限だけ** をすべて外してください。所有者とグループの権限は変えないこと。",
  "echo pay > $W/payroll.csv; chmod 666 $W/payroll.csv",
  MODE + '[ "$(mode $W/payroll.csv)" = 660 ] && ok "chmod o= や o-rwx で other を空にできます。"\nng "権限が $(mode $W/payroll.csv) です。"',
  "chmod o= payroll.csv", "chmod 600 payroll.csv",
  ["o= と書くと other を空にできます。", "`chmod o-rwx /workspace/payroll.csv`"])

P(9, "chmod-recursive-x-dirs", "ディレクトリにだけ実行ビットを付ける（X）", 3, 90, ["linux-chmod"],
  "`/workspace/pub` 配下のディレクトリが開けません（実行ビットなし）。**大文字 X を使って**、ディレクトリにだけ other の rx を付け、ファイルには other の r だけを付けてください（ファイルに x を付けない）。最終的にディレクトリは 755、ファイルは 644。",
  "mkdir -p $W/pub/a/b; echo x > $W/pub/a/f1; echo y > $W/pub/a/b/f2; chmod 750 $W/pub $W/pub/a $W/pub/a/b; chmod 640 $W/pub/a/f1 $W/pub/a/b/f2",
  'for d in pub pub/a pub/a/b; do [ "$(stat -c %a $W/$d)" = 755 ] || ng "$d が 755 ではありません。"; done\nfor f in pub/a/f1 pub/a/b/f2; do [ "$(stat -c %a $W/$f)" = 644 ] || ng "$f が 644 ではありません（x が付いていませんか）。"; done\nok "X は「ディレクトリ、または既に誰かに x があるファイル」にだけ実行権を付けます。"',
  "chmod -R o+rX pub", "chmod -R o+rx pub",
  ["小文字 x はファイルにも付きます。大文字 X はディレクトリ向けです。", "`chmod -R o+rX /workspace/pub`"])

P(10, "chown-user-only", "所有者だけを変える", 1, 40, ["linux-chown"],
  "`/workspace/report.txt` の **所有者を `www-data`** に変更してください（グループは ubuntu のまま）。sudo が使えます。",
  "echo r > $W/report.txt",
  '[ "$(stat -c %U:%G $W/report.txt)" = www-data:ubuntu ] && ok "chown ユーザー ファイル で所有者だけ変わります。"\nng "所有者:グループ が $(stat -c %U:%G $W/report.txt) です。"',
  "sudo chown www-data report.txt", "sudo chown www-data:www-data report.txt",
  ["chown にユーザー名だけを渡すとグループは変わりません。", "`sudo chown www-data /workspace/report.txt`"])

P(11, "chgrp-group-only", "グループだけを変える", 1, 40, ["linux-chown"],
  "`/workspace/logs` ディレクトリとその中身すべての **グループを `adm`** に変更してください（所有者は変えない）。",
  "mkdir -p $W/logs/old; echo a > $W/logs/a.log; echo b > $W/logs/old/b.log",
  'for p in logs logs/a.log logs/old logs/old/b.log; do [ "$(stat -c %U:%G $W/$p)" = ubuntu:adm ] || ng "$p が $(stat -c %U:%G $W/$p) です。"; done\nok "chgrp -R（または chown -R :adm）で再帰的にグループを変えられます。"',
  "sudo chgrp -R adm logs", "sudo chgrp adm logs",
  ["中身も含めるには再帰オプションが必要です。", "`sudo chgrp -R adm /workspace/logs`"])

P(12, "chown-reference", "別ファイルと同じ所有者・グループにそろえる", 2, 60, ["linux-chown"],
  "`/workspace/new.conf` の所有者とグループを、`/workspace/ref.conf` と **同じ** にしてください。",
  "echo r > $W/ref.conf; echo n > $W/new.conf; chown ubuntu:ubuntu $W/new.conf; chown www-data:adm $W/ref.conf",
  '[ "$(stat -c %U:%G $W/new.conf)" = "$(stat -c %U:%G $W/ref.conf)" ] && ok "chown --reference=参照ファイル で同じ所有者にそろえられます。"\nng "new.conf が $(stat -c %U:%G $W/new.conf)、ref.conf は $(stat -c %U:%G $W/ref.conf) です。"',
  "sudo chown --reference=ref.conf new.conf", "sudo chown root:root new.conf",
  ["chown には他のファイルを手本にするオプションがあります。", "`sudo chown --reference=/workspace/ref.conf /workspace/new.conf`"],
  chown=False)

P(13, "sticky-bit-shared", "共有ディレクトリにスティッキービットを付ける", 2, 60, ["linux-chmod"],
  "`/workspace/drop` は全員が書き込める共有ディレクトリ（777）です。**他人のファイルを削除できない** ようにスティッキービットを付けてください（結果 1777）。",
  "mkdir -p $W/drop; chmod 777 $W/drop",
  '[ "$(stat -c %a $W/drop)" = 1777 ] && ok "/tmp と同じ 1777 です。ls -ld では末尾が t になります。"\nng "権限が $(stat -c %a $W/drop) です。"',
  "chmod +t drop", "chmod 775 drop",
  ["スティッキービットは記号では t です。", "`chmod +t /workspace/drop`（または chmod 1777）"])

P(14, "setgid-dir", "ディレクトリに setgid を付けてグループを継承させる", 3, 90, ["linux-chmod", "linux-chown"],
  "`/workspace/team` ディレクトリのグループを `staff` にし、**中に作ったファイルが自動的に staff グループになる** よう setgid ビットを付けてください（ディレクトリの権限は 2775）。",
  "mkdir -p $W/team; chmod 775 $W/team",
  'd=$W/team; [ "$(stat -c %G $d)" = staff ] || ng "team のグループが staff ではありません。"\n[ "$(stat -c %a $d)" = 2775 ] || ng "権限が $(stat -c %a $d) です（2775 にする）。"\nsudo -u ubuntu touch $d/.probe; g=$(stat -c %G $d/.probe); rm -f $d/.probe; [ "$g" = staff ] || ng "新しいファイルが staff になりません。"\nok "setgid ディレクトリはチーム共有フォルダの定番設定です。"',
  "sudo chgrp staff team && sudo chmod 2775 team", "sudo chgrp staff team && chmod 775 team",
  ["ディレクトリの setgid は g+s です。", "`sudo chgrp staff /workspace/team && sudo chmod 2775 /workspace/team`"])

P(15, "find-setuid", "setuid ビットが付いたファイルを探す", 3, 60, ["linux-find", "linux-chmod"],
  "`/workspace/bin` 配下から **setuid ビットが付いたファイル** を探し、名前だけを1行ずつ `/workspace/answer.txt` に書いてください（順不同）。",
  "mkdir -p $W/bin/sub; for f in a b c sub/d; do echo x > $W/bin/$f; done; chown -R ubuntu:ubuntu $W; chmod 755 $W/bin/*/ $W/bin/a $W/bin/b $W/bin/c $W/bin/sub/d; chmod 4755 $W/bin/b $W/bin/sub/d; chmod 2755 $W/bin/c",
  'got=$(xargs -n1 basename < $W/answer.txt | sort | tr "\\n" " "); [ "$got" = "b d " ] && ok "find -perm -4000 で setuid ファイルを監査できます（2000 は setgid）。"\nng "一覧が違います: $got"',
  "find bin -type f -perm -4000 -printf '%f\\n' > answer.txt", "find bin -type f -perm /6000 -printf '%f\\n' > answer.txt",
  ["setuid は 4000 のビットです。-perm -4000 で「少なくともそのビットを持つ」を表します。", "`find /workspace/bin -type f -perm -4000`"],
  chown=False)

P(16, "umask-077", "umask で自分だけが読めるファイルを作る", 2, 60, ["linux-chmod"],
  "**umask を 077 にしたシェルで** `/workspace/private/key.txt` を作成してください（chmod は使わない）。結果の権限は 600 になります。",
  "mkdir -p $W/private",
  '[ "$(stat -c %a $W/private/key.txt 2>/dev/null)" = 600 ] && ok "umask 077 なら新規ファイルは 600、ディレクトリは 700 になります。"\nng "権限が 600 ではありません。"',
  "umask 077 && echo secret > private/key.txt", "echo secret > private/key.txt",
  ["umask は「外す」ビットを指定します。", "`(umask 077; echo secret > /workspace/private/key.txt)`"])

P(17, "umask-value-answer", "umask から新規ディレクトリの権限を計算する", 3, 60, ["linux-chmod"],
  "umask が `0026` のとき、`mkdir` で新しく作られる **ディレクトリの権限**（3桁の数字）を `/workspace/answer.txt` に書いてください。",
  "true",
  '[ "$(tr -d " \\n" < $W/answer.txt)" = 751 ] && ok "ディレクトリは 777 から umask を引いて 751 です（ファイルは 666 → 640）。"\nng "答えが違います。"',
  "umask 0026 && mkdir probe && stat -c %a probe > answer.txt && rmdir probe", "echo 640 > answer.txt",
  ["ディレクトリの基準は 777、ファイルは 666 です。", "実際に `umask 0026; mkdir x; stat -c %a x` で確かめられます。"])

P(18, "acl-grant-user", "ACL で特定ユーザーに読み取りを許可する", 3, 90, ["linux-chmod"],
  "`/workspace/audit.log`（640, ubuntu:ubuntu）を、**グループを変えずに** ユーザー `www-data` だけが読めるようにしてください（ACL を使う）。",
  "echo audit > $W/audit.log; chmod 640 $W/audit.log",
  'acl=$(getfacl -cp $W/audit.log 2>/dev/null); echo "$acl" | grep -q "^user:www-data:r--" || ng "www-data への ACL がありません。"\n[ "$(stat -c %G $W/audit.log)" = ubuntu ] || ng "グループは変えないでください。"\nsudo -u www-data cat $W/audit.log >/dev/null 2>&1 || ng "www-data が読めません（mask を確認）。"\nok "setfacl -m u:www-data:r で個別に権限を足せます（getfacl で確認）。"',
  "setfacl -m u:www-data:r audit.log", "chmod 644 audit.log",
  ["ACL はユーザー単位で権限を追加できます。", "`setfacl -m u:www-data:r /workspace/audit.log`"])

P(19, "acl-remove", "付けすぎた ACL を外す", 2, 60, ["linux-chmod"],
  "`/workspace/notes.txt` には不要な ACL（`nobody` に rw）が付いています。**ACL をすべて削除** して通常の権限だけにしてください。",
  "echo n > $W/notes.txt; chmod 640 $W/notes.txt; setfacl -m u:nobody:rw $W/notes.txt",
  '[ -z "$(getfacl -cp --skip-base $W/notes.txt 2>/dev/null)" ] && ok "setfacl -b で拡張 ACL をすべて削除できます（ls -l の + が消えます）。"\nng "まだ ACL が残っています: $(getfacl -cp $W/notes.txt | tr "\\n" " ")"',
  "setfacl -b notes.txt", "chmod 600 notes.txt",
  ["ls -l の権限の末尾に + があれば ACL 付きです。", "`setfacl -b /workspace/notes.txt`"])

P(20, "acl-default-dir", "ディレクトリに既定 ACL を設定する", 3, 120, ["linux-chmod"],
  "`/workspace/inbox` 内に **今後作られるファイル** にも、ユーザー `www-data` の読み取り権限が自動で付くように **既定（default）ACL** を設定してください。",
  "mkdir -p $W/inbox",
  'getfacl -cp $W/inbox 2>/dev/null | grep -q "^default:user:www-data:r" || ng "inbox に www-data の既定 ACL がありません。"\nsudo -u ubuntu touch $W/inbox/.probe; a=$(getfacl -cp $W/inbox/.probe | grep "^user:www-data"); rm -f $W/inbox/.probe; [ -n "$a" ] || ng "新しいファイルに ACL が継承されません。"\nok "setfacl -d -m で既定 ACL を付けると、新規ファイルに自動で継承されます。"',
  "setfacl -d -m u:www-data:rX inbox", "setfacl -m u:www-data:rX inbox",
  ["既定 ACL を付けるには -d を使います。", "`setfacl -d -m u:www-data:rX /workspace/inbox`"])

P(21, "id-groups-answer", "自分が所属するグループを調べる", 1, 30, ["linux-chown"],
  "ユーザー `ubuntu` が所属している **すべてのグループ名** をスペース区切り1行で `/workspace/answer.txt` に書いてください（順序は問いません）。",
  "true",
  'exp=$(id -nG ubuntu | tr " " "\\n" | sort | tr "\\n" " "); got=$(tr " " "\\n" < $W/answer.txt | sed "/^$/d" | sort | tr "\\n" " "); [ "$got" = "$exp" ] && ok "id -nG で所属グループを一覧できます。"\nng "グループ一覧が違います。"',
  "id -nG ubuntu > answer.txt", "id -gn ubuntu > answer.txt",
  ["id にはグループ名を出すオプションがあります。", "`id -nG ubuntu > /workspace/answer.txt`"])

P(22, "uid-of-user", "ユーザーの UID を調べる", 1, 30, ["linux-chown"],
  "ユーザー `www-data` の **UID（数字）** を `/workspace/answer.txt` に書いてください。",
  "true",
  '[ "$(tr -d " \\n" < $W/answer.txt)" = "$(id -u www-data)" ] && ok "id -u ユーザー で UID、/etc/passwd の3列目でも確認できます。"\nng "UID が違います。"',
  "id -u www-data > answer.txt", "id -g ubuntu > answer.txt",
  ["id には UID だけを出すオプションがあります。", "`id -u www-data > /workspace/answer.txt`"])

P(23, "passwd-shell-list", "/etc/passwd から特定シェルのユーザーを抜き出す", 2, 60, ["linux-awk-sed"],
  "`/etc/passwd` から、ログインシェルが **`/bin/bash`** のユーザー名だけを1行ずつ `/workspace/answer.txt` に書いてください（順不同）。",
  "true",
  'exp=$(awk -F: "\\$7==\\"/bin/bash\\"{print \\$1}" /etc/passwd | sort | tr "\\n" " "); got=$(sort $W/answer.txt | tr "\\n" " "); [ -n "$exp" ] && [ "$got" = "$exp" ] && ok "awk -F: で /etc/passwd の列（7列目がシェル）を扱えます。"\nng "一覧が違います: $got"',
  "awk -F: '$7==\"/bin/bash\"{print $1}' /etc/passwd > answer.txt", "grep bash /etc/passwd > answer.txt",
  ["/etc/passwd は : 区切りで7列目がシェルです。", "`awk -F: '$7==\"/bin/bash\"{print $1}' /etc/passwd`"])

P(24, "group-members", "グループのメンバーを調べる", 2, 40, ["linux-chown"],
  "グループ `sudo` に **所属しているユーザー名** を `/workspace/answer.txt` に1行ずつ書いてください（追加グループとして所属している人）。",
  "true",
  'exp=$(getent group sudo | cut -d: -f4 | tr "," "\\n" | sed "/^$/d" | sort | tr "\\n" " "); got=$(sort $W/answer.txt | sed "/^$/d" | tr "\\n" " "); [ "$got" = "$exp" ] && ok "getent group グループ名 の4列目がメンバーです。"\nng "一覧が違います: ${got:-なし}（期待: $exp）"',
  "getent group sudo | cut -d: -f4 | tr ',' '\\n' > answer.txt", "echo root > answer.txt",
  ["getent group でグループの行を取得できます。", "`getent group sudo | cut -d: -f4 | tr ',' '\\n'`"])

P(25, "sudo-run-as", "別ユーザーとしてコマンドを実行する", 2, 60, ["linux-chown"],
  "ユーザー `www-data` として `/workspace/whoami.txt` に `id -un` の結果を書き出してください（ファイルの所有者も www-data になる）。`/workspace` は誰でも書けるようにしてあります。",
  "chmod 1777 $W",
  '[ "$(cat $W/whoami.txt 2>/dev/null)" = www-data ] || ng "whoami.txt の内容が www-data ではありません。"\n[ "$(stat -c %U $W/whoami.txt)" = www-data ] || ng "ファイルの所有者が www-data ではありません。"\nok "sudo -u ユーザー コマンド で別ユーザーとして実行できます。"',
  "sudo -u www-data sh -c 'id -un > /workspace/whoami.txt'", "sudo sh -c 'echo www-data > /workspace/whoami.txt'",
  ["sudo には実行ユーザーを指定する -u があります。", "`sudo -u www-data sh -c 'id -un > /workspace/whoami.txt'`"])

P(26, "readonly-for-all", "全員読み取り専用にする", 1, 30, ["linux-chmod"],
  "`/workspace/release-notes.md` を **誰も書き込めない（所有者も）読み取り専用** にしてください（444）。",
  "echo notes > $W/release-notes.md; chmod 664 $W/release-notes.md",
  '[ "$(stat -c %a $W/release-notes.md)" = 444 ] && ok "a-w で全員から書き込み権限を外せます。"\nng "権限が $(stat -c %a $W/release-notes.md) です。"',
  "chmod a-w release-notes.md", "chmod go-w release-notes.md",
  ["a は all（u+g+o）です。", "`chmod a-w /workspace/release-notes.md`（または 444）"])

P(27, "exec-without-read", "実行はできるが読めないディレクトリの意味を確かめる", 2, 90, ["linux-chmod"],
  "`/workspace/vault` を **中のファイル名は一覧できないが、名前を知っていれば中のファイルを開ける** 状態にしてください（other に x だけ、r なし。結果 711）。",
  "mkdir -p $W/vault; echo t > $W/vault/known.txt; chmod 644 $W/vault/known.txt; chmod 700 $W/vault",
  '[ "$(stat -c %a $W/vault)" = 711 ] || ng "vault の権限が $(stat -c %a $W/vault) です。"\nsudo -u nobody cat $W/vault/known.txt >/dev/null 2>&1 || ng "nobody が known.txt を開けません。"\nsudo -u nobody ls $W/vault >/dev/null 2>&1 && ng "nobody が一覧できてしまいます。"\nok "ディレクトリの x は「通過」、r は「一覧」の権限です。"',
  "chmod 711 vault", "chmod 755 vault",
  ["ディレクトリの r と x は意味が違います。", "`chmod 711 /workspace/vault`"])

P(28, "find-not-owned", "所有者が違うファイルを探す", 2, 60, ["linux-find", "linux-chown"],
  "`/workspace/site` 配下で **所有者が ubuntu ではない** ファイルのパスを1行ずつ `/workspace/answer.txt` に書いてください（順不同）。",
  "mkdir -p $W/site/img; for f in index.html a.css img/x.png img/y.png; do echo d > $W/site/$f; done; chown -R ubuntu:ubuntu $W; chown root $W/site/a.css; chown www-data $W/site/img/y.png",
  'got=$(sort $W/answer.txt | tr "\\n" " "); [ "$got" = "/workspace/site/a.css /workspace/site/img/y.png " ] && ok "find ! -user で所有者違いを洗い出せます。"\nng "一覧が違います: $got"',
  "find /workspace/site -type f ! -user ubuntu > answer.txt", "find /workspace/site -type f -user root > answer.txt",
  ["find の -user に ! を付けると否定になります。", "`find /workspace/site -type f ! -user ubuntu`"],
  chown=False)

P(29, "chmod-copy-perms", "あるファイルと同じ権限にそろえる", 2, 60, ["linux-chmod"],
  "`/workspace/b.sh` の権限を `/workspace/a.sh` と **完全に同じ** にしてください。",
  "echo a > $W/a.sh; echo b > $W/b.sh; chmod 750 $W/a.sh; chmod 600 $W/b.sh",
  '[ "$(stat -c %a $W/b.sh)" = "$(stat -c %a $W/a.sh)" ] && ok "chmod --reference=参照 で権限をコピーできます。"\nng "b.sh が $(stat -c %a $W/b.sh)、a.sh は $(stat -c %a $W/a.sh) です。"',
  "chmod --reference=a.sh b.sh", "chmod 755 b.sh",
  ["chmod にも他のファイルを手本にするオプションがあります。", "`chmod --reference=/workspace/a.sh /workspace/b.sh`"])

P(30, "ssh-dir-perms", "SSH の ~/.ssh 権限を正しく直す", 2, 90, ["linux-chmod"],
  "`/workspace/home/.ssh` の権限がおかしく SSH ログインできません。**ディレクトリは 700、`authorized_keys` は 600、公開鍵 `id_ed25519.pub` は 644** にしてください。",
  "mkdir -p $W/home/.ssh; echo key > $W/home/.ssh/authorized_keys; echo pub > $W/home/.ssh/id_ed25519.pub; chmod 777 $W/home/.ssh; chmod 666 $W/home/.ssh/authorized_keys $W/home/.ssh/id_ed25519.pub",
  's=$W/home/.ssh; [ "$(stat -c %a $s)" = 700 ] || ng ".ssh が 700 ではありません。"\n[ "$(stat -c %a $s/authorized_keys)" = 600 ] || ng "authorized_keys が 600 ではありません。"\n[ "$(stat -c %a $s/id_ed25519.pub)" = 644 ] || ng "id_ed25519.pub が 644 ではありません。"\nok "sshd は権限が緩い鍵ファイルを拒否します（StrictModes）。"',
  "chmod 700 home/.ssh && chmod 600 home/.ssh/authorized_keys && chmod 644 home/.ssh/id_ed25519.pub", "chmod -R 700 home/.ssh",
  ["ファイルごとに別の権限にします。", "`chmod 700 ~/.ssh; chmod 600 ~/.ssh/authorized_keys; chmod 644 ~/.ssh/*.pub`"])

P(31, "chown-symlink-h", "シンボリックリンク自体の所有者を変える", 3, 90, ["linux-chown", "linux-ln"],
  "`/workspace/link` は `/workspace/target` へのシンボリックリンクです。**リンク先ではなくリンク自体** の所有者を `www-data` にしてください（target の所有者は ubuntu のまま）。",
  "echo t > $W/target; ln -s target $W/link",
  '[ "$(stat -c %U $W/target)" = ubuntu ] || ng "target の所有者が変わっています。"\n[ "$(stat -c %U $W/link)" = www-data ] || ng "link 自体の所有者が www-data ではありません。"\nok "chown -h でリンク自体を対象にできます（既定はリンク先を辿ります）。"',
  "sudo chown -h www-data link", "sudo chown www-data link",
  ["chown は既定でリンク先を変更します。", "`sudo chown -h www-data /workspace/link`"])

P(32, "perm-octal-from-ls", "ls -l の表記を数値に読み替える", 2, 40, ["linux-chmod"],
  "`/workspace/question.txt` に `ls -l` 形式の権限表記が1行書かれています。それを **4桁の数値**（例: 0644）に直して `/workspace/answer.txt` に書いてください。",
  "echo '-rwxr-s--x' > $W/question.txt",
  '[ "$(tr -d " \\n" < $W/answer.txt)" = 2751 ] && ok "s（グループの x 位置）は setgid=2000 + x です。"\nng "答えが違います。"',
  "echo 2751 > answer.txt", "echo 0751 > answer.txt",
  ["グループの x の位置の s は setgid ビットと実行権の両方を表します。", "rwx=7, r-s=5+setgid, --x=1 → 2751"],
  answer=shell_answer("printf '%s\\n' 2751 > answer.txt",
                      "`-rwxr-s--x` は、所有者が `7`、グループが `5`、その他が `1` です。グループの `s` は setgid も表すため、先頭に `2` を付けます。"))

P(33, "remove-setuid", "危険な setuid ビットを外す", 2, 60, ["linux-chmod"],
  "`/workspace/bin/backup` に不要な setuid ビットが付いています（4755）。**setuid だけを外して** 755 にしてください。",
  "mkdir -p $W/bin; printf '#!/bin/sh\\n' > $W/bin/backup; chown -R ubuntu:ubuntu $W; chmod 4755 $W/bin/backup",
  '[ "$(stat -c %a $W/bin/backup)" = 755 ] && ok "chmod u-s で setuid を外せます。"\nng "権限が $(stat -c %a $W/bin/backup) です。"',
  "chmod u-s bin/backup", "chmod 4711 bin/backup",
  ["setuid は所有者（u）の s です。", "`chmod u-s /workspace/bin/backup`"],
  chown=False)

P(34, "group-writable-find", "グループ書き込み可能なファイルを数える", 2, 60, ["linux-find"],
  "`/workspace/conf` 配下で **グループに書き込み権限がある通常ファイル** の数を `/workspace/answer.txt` に書いてください。",
  "mkdir -p $W/conf/d; for f in a b c d/e d/f; do echo x > $W/conf/$f; chmod 644 $W/conf/$f; done; chmod 664 $W/conf/b $W/conf/d/f; chmod 660 $W/conf/c",
  '[ "$(tr -d " \\n" < $W/answer.txt)" = 3 ] && ok "find -perm -g+w（または -020）で探せます。"\nng "数が違います。"',
  "find conf -type f -perm -g+w | wc -l > answer.txt", "find conf -type f -perm 664 | wc -l > answer.txt",
  ["-perm -g+w は「少なくとも g+w を持つ」です。", "`find /workspace/conf -type f -perm -g+w | wc -l`"])

P(35, "chmod-recursive-files-640", "ファイルだけを再帰的に 640 にする", 2, 60, ["linux-chmod", "linux-find"],
  "`/workspace/secrets` 配下の **通常ファイルだけ** を 640 にしてください。ディレクトリの権限（750）は変えないこと。",
  "mkdir -p $W/secrets/a/b; for f in x a/y a/b/z; do echo s > $W/secrets/$f; chmod 666 $W/secrets/$f; done; chmod 750 $W/secrets $W/secrets/a $W/secrets/a/b",
  'for f in x a/y a/b/z; do [ "$(stat -c %a $W/secrets/$f)" = 640 ] || ng "$f が 640 ではありません。"; done\nfor d in . a a/b; do [ "$(stat -c %a $W/secrets/$d)" = 750 ] || ng "ディレクトリ $d の権限が変わっています。"; done\nok "find -type f -exec chmod 640 {} + でファイルだけを対象にできます。"',
  "find secrets -type f -exec chmod 640 {} +", "chmod -R 640 secrets || true",
  ["chmod -R はディレクトリも巻き込みます。", "`find /workspace/secrets -type f -exec chmod 640 {} +`"])

P(36, "su-login-shell", "nologin ユーザーを調べる", 2, 60, ["linux-awk-sed"],
  "`/etc/passwd` で、シェルが `/usr/sbin/nologin` になっているユーザーの **人数** を `/workspace/answer.txt` に書いてください。",
  "true",
  'exp=$(awk -F: "\\$7==\\"/usr/sbin/nologin\\"" /etc/passwd | wc -l); [ "$(tr -d " \\n" < $W/answer.txt)" = "$exp" ] && ok "サービス用アカウントは nologin でログインを禁止しています。"\nng "人数が違います。"',
  "awk -F: '$7==\"/usr/sbin/nologin\"' /etc/passwd | wc -l > answer.txt", "grep -c /bin/false /etc/passwd > answer.txt || true",
  ["7列目がシェルです。", "`awk -F: '$7==\"/usr/sbin/nologin\"' /etc/passwd | wc -l`"])

P(37, "fix-web-perms", "Web 公開ディレクトリの権限を一括で整える", 3, 120, ["linux-chmod", "linux-chown"],
  "`/workspace/htdocs` を Web サーバー（www-data）で配信します。**所有者 root・グループ www-data、ディレクトリ 750、ファイル 640** にそろえてください。",
  "mkdir -p $W/htdocs/assets/css; for f in index.html assets/app.js assets/css/s.css; do echo x > $W/htdocs/$f; done; chmod -R 777 $W/htdocs",
  'h=$W/htdocs; while IFS= read -r p; do [ "$(stat -c %U:%G "$p")" = root:www-data ] || ng "$p の所有者が root:www-data ではありません。"; if [ -d "$p" ]; then [ "$(stat -c %a "$p")" = 750 ] || ng "$p が 750 ではありません。"; else [ "$(stat -c %a "$p")" = 640 ] || ng "$p が 640 ではありません。"; fi; done < <(find $h)\nok "所有者は root、配信プロセスはグループ経由で読むだけ、が安全な定番です。"',
  "sudo chown -R root:www-data htdocs && sudo find htdocs -type d -exec chmod 750 {} + && sudo find htdocs -type f -exec chmod 640 {} +",
  "sudo chown -R www-data:www-data htdocs && sudo chmod -R 755 htdocs",
  ["所有者の変更、ディレクトリ、ファイルの3段階に分けます。", "`sudo chown -R root:www-data htdocs; sudo find htdocs -type d -exec chmod 750 {} +; sudo find htdocs -type f -exec chmod 640 {} +`"])

P(38, "test-writable", "書き込めるかを test コマンドで判定する", 3, 60, ["linux-chmod"],
  "`/workspace/targets/` の中で、ユーザー ubuntu が **書き込めない** ファイルの名前を1行ずつ `/workspace/answer.txt` に書いてください（順不同）。",
  "mkdir -p $W/targets; for f in a b c d; do echo x > $W/targets/$f; done; chown -R ubuntu:ubuntu $W; chmod 444 $W/targets/b; chown root:root $W/targets/c; chmod 644 $W/targets/c; chown root:ubuntu $W/targets/d; chmod 664 $W/targets/d",
  'got=$(sort $W/answer.txt | tr "\\n" " "); [ "$got" = "b c " ] && ok "[ -w file ] で実際の書き込み可否を判定できます。"\nng "一覧が違います: $got"',
  "cd targets && for f in *; do [ -w \"$f\" ] || echo \"$f\"; done > ../answer.txt", "cd targets && for f in *; do [ -O \"$f\" ] || echo \"$f\"; done > ../answer.txt",
  ["test -w は所有者・グループ・権限をすべて考慮して判定します。", "`for f in *; do [ -w \"$f\" ] || echo \"$f\"; done`"],
  chown=False)

P(39, "chmod-u-equals-g", "グループの権限を所有者と同じにする", 2, 60, ["linux-chmod"],
  "`/workspace/tool`（現在 740）の **グループ権限を所有者権限と同じ** にしてください（other は 0 のまま）。",
  "echo t > $W/tool; chmod 740 $W/tool",
  '[ "$(stat -c %a $W/tool)" = 770 ] && ok "chmod g=u で所有者の権限をグループにコピーできます。"\nng "権限が $(stat -c %a $W/tool) です。"',
  "chmod g=u tool", "chmod g+w tool",
  ["記号指定では g=u のように他のクラスをコピーできます。", "`chmod g=u /workspace/tool`"])

P(40, "lsattr-like-perms-audit", "権限が 777 のファイルを探して直す", 2, 90, ["linux-find", "linux-chmod"],
  "`/workspace/app` 配下の **権限がちょうど 777 のファイル** をすべて 755 に直してください。他の権限のファイルは変えないこと。",
  "mkdir -p $W/app/bin; for f in a bin/b bin/c d; do echo x > $W/app/$f; done; chmod 777 $W/app/a $W/app/bin/b; chmod 775 $W/app/bin/c; chmod 600 $W/app/d",
  'for f in a bin/b; do [ "$(stat -c %a $W/app/$f)" = 755 ] || ng "$f が 755 ではありません。"; done\n[ "$(stat -c %a $W/app/bin/c)" = 775 ] && [ "$(stat -c %a $W/app/d)" = 600 ] || ng "777 以外のファイルまで変えています。"\nok "find -perm 777（完全一致）で危険な権限を洗い出せます。"',
  "find app -type f -perm 777 -exec chmod 755 {} +", "find app -type f -perm -755 -exec chmod 755 {} +",
  ["-perm の値に - を付けないと完全一致になります。", "`find /workspace/app -type f -perm 777 -exec chmod 755 {} +`"])

P(41, "chown-numeric", "UID 番号で所有者を指定する", 2, 60, ["linux-chown"],
  "`/workspace/data.img` の所有者とグループを **UID 1001・GID 1001**（このシステムに存在しない番号）にしてください。",
  "echo d > $W/data.img",
  '[ "$(stat -c %u:%g $W/data.img)" = 1001:1001 ] && ok "chown 1001:1001 のように数値でも指定できます（コンテナのボリュームでよく使います）。"\nng "UID:GID が $(stat -c %u:%g $W/data.img) です。"',
  "sudo chown 1001:1001 data.img", "sudo chown 1000:1000 data.img",
  ["chown は名前の代わりに数値も受け付けます。", "`sudo chown 1001:1001 /workspace/data.img`"])

P(42, "find-orphan-uid", "所有者のいない（孤児）ファイルを探す", 3, 90, ["linux-find", "linux-chown"],
  "`/workspace/old` 配下で **存在しないユーザーが所有している**（孤児）ファイルのパスを1行ずつ `/workspace/answer.txt` に書いてください。",
  "mkdir -p $W/old/x; for f in a b x/c x/d; do echo o > $W/old/$f; done; chown -R ubuntu:ubuntu $W; chown 2345 $W/old/b; chown 4321:4321 $W/old/x/d",
  'got=$(sort $W/answer.txt | tr "\\n" " "); [ "$got" = "/workspace/old/b /workspace/old/x/d " ] && ok "find -nouser / -nogroup で退職者などの孤児ファイルを監査できます。"\nng "一覧が違います: $got"',
  "find /workspace/old -nouser > answer.txt", "find /workspace/old -nogroup > answer.txt",
  ["find には所有者が存在しないファイルを探す条件があります。", "`find /workspace/old -nouser`"],
  chown=False)

P(43, "stat-owner-perms", "所有者と権限を1行で報告する", 2, 40, ["linux-ls"],
  "`/workspace/config.yml` の **権限（数値）・所有者・グループ** を `644 ubuntu ubuntu` の形式で `/workspace/answer.txt` に書いてください。",
  "echo c > $W/config.yml; chmod 604 $W/config.yml",
  '[ "$(cat $W/answer.txt)" = "$(stat -c "%a %U %G" $W/config.yml)" ] && ok "stat -c \\"%a %U %G\\" で好きな形式で出力できます。"\nng "内容が違います。"',
  "stat -c '%a %U %G' config.yml > answer.txt", "echo '644 ubuntu ubuntu' > answer.txt",
  ["stat -c でフォーマットを指定できます。", "`stat -c '%a %U %G' /workspace/config.yml`"])

P(44, "acl-mask-effective", "ACL の mask で実効権限を制限する", 3, 120, ["linux-chmod"],
  "`/workspace/shared.db` には ACL で `www-data` と `nobody` に rw が付いています。個別の ACL エントリは残したまま、**mask を r に下げて** 名前付きユーザーの実効権限を読み取りだけにしてください。",
  "echo db > $W/shared.db; chmod 660 $W/shared.db; setfacl -m u:www-data:rw,u:nobody:rw $W/shared.db",
  'a=$(getfacl -cp $W/shared.db); echo "$a" | grep -q "^user:www-data:rw-" && echo "$a" | grep -q "^user:nobody:rw-" || ng "個別の ACL エントリは消さないでください。"\necho "$a" | grep -q "^mask::r--" || ng "mask が r-- ではありません。"\nok "mask はグループ・名前付きエントリの上限です（getfacl の #effective で確認）。"',
  "setfacl -m m::r shared.db", "setfacl -b shared.db",
  ["setfacl -m m::権限 で mask を変えられます。", "`setfacl -m m::r /workspace/shared.db`"])

P(45, "sudo-tee-protected", "root 所有ファイルに sudo で追記する", 2, 60, ["linux-chown"],
  "`/workspace/hosts`（root 所有・644）の末尾に `10.0.0.50 nas.local` を **1行追記** してください。`sudo echo ... >> file` ではリダイレクトに権限が効かない点に注意。",
  "printf '127.0.0.1 localhost\\n' > $W/hosts; chown root:root $W/hosts; chmod 644 $W/hosts",
  '[ "$(tail -n1 $W/hosts)" = "10.0.0.50 nas.local" ] || ng "最終行が 10.0.0.50 nas.local ではありません。"\n[ "$(head -n1 $W/hosts)" = "127.0.0.1 localhost" ] || ng "既存の行が消えています（-a を付けましたか）。"\n[ "$(stat -c %U $W/hosts)" = root ] || ng "所有者を変えないでください。"\nok "echo ... | sudo tee -a file でリダイレクトにも root 権限を使えます。"',
  "echo '10.0.0.50 nas.local' | sudo tee -a hosts > /dev/null", "echo '10.0.0.50 nas.local' | sudo tee hosts > /dev/null",
  ["リダイレクトはシェル（ubuntu 権限）が行います。tee を sudo で動かします。", "`echo '10.0.0.50 nas.local' | sudo tee -a /workspace/hosts`"],
  chown=False)

P(46, "dir-write-delete", "ファイルを消せる権限はディレクトリ側にある", 3, 90, ["linux-chmod"],
  "`/workspace/locked/` の中の `important.txt` は 444 ですが、**ディレクトリの権限のせいで他人に削除されてしまいます**。ユーザー nobody が削除できないよう `locked` の権限を 755 にしてください（現在 777）。",
  "mkdir -p $W/locked; echo i > $W/locked/important.txt; chmod 444 $W/locked/important.txt; chmod 777 $W/locked",
  '[ "$(stat -c %a $W/locked)" = 755 ] || ng "locked の権限が $(stat -c %a $W/locked) です。"\nsudo -u nobody rm -f $W/locked/important.txt 2>/dev/null || true; [ -f $W/locked/important.txt ] || ng "nobody に削除されました。"\nok "ファイルの削除可否はファイルではなく、親ディレクトリの w で決まります。"',
  "chmod 755 locked", "chmod 000 locked/important.txt",
  ["削除はディレクトリへの書き込み操作です。", "`chmod 755 /workspace/locked`"])

P(47, "find-perm-any", "誰かに実行権限があるファイルを探す", 2, 60, ["linux-find"],
  "`/workspace/scripts` 配下で、**所有者・グループ・その他の誰か一人でも実行権限を持つ** ファイルの名前を1行ずつ `/workspace/answer.txt` に書いてください（順不同）。",
  "mkdir -p $W/scripts; for f in a b c d e; do echo x > $W/scripts/$f; done; chmod 644 $W/scripts/a; chmod 744 $W/scripts/b; chmod 654 $W/scripts/c; chmod 645 $W/scripts/d; chmod 600 $W/scripts/e",
  'got=$(xargs -n1 basename < $W/answer.txt | sort | tr "\\n" " "); [ "$got" = "b c d " ] && ok "-perm /111 は「どれか1つでも」、-perm -111 は「全部」です。"\nng "一覧が違います: $got"',
  "find scripts -type f -perm /111 -printf '%f\\n' > answer.txt", "find scripts -type f -perm -111 -printf '%f\\n' > answer.txt",
  ["-perm /mode はいずれかのビット、-perm -mode はすべてのビットです。", "`find /workspace/scripts -type f -perm /111`"])

P(48, "chown-recursive-skip-links", "再帰 chown でリンク先の外部ファイルを守る", 3, 120, ["linux-chown", "linux-ln"],
  "`/workspace/app` 配下をすべて `www-data:www-data` にしてください。ただし `app/shared` は **外部の `/workspace/outside/data` へのシンボリックリンク** です。リンク先（outside 配下）の所有者は変えないこと。",
  "mkdir -p $W/app/src $W/outside/data; echo s > $W/app/src/a; echo o > $W/outside/data/keep; ln -s ../outside/data $W/app/shared",
  'for p in app app/src app/src/a; do [ "$(stat -c %U $W/$p)" = www-data ] || ng "$p が www-data になっていません。"; done\n[ "$(stat -c %U $W/outside/data/keep)" = ubuntu ] || ng "リンク先の outside/data/keep まで所有者が変わっています。"\nok "chown -R は既定でリンクを辿りません（-P）。-L を付けると辿るので注意。"',
  "sudo chown -R www-data:www-data app", "sudo chown -R -L www-data:www-data app",
  ["chown -R は既定ではリンク先を辿りません。-L/-H を付けたときだけ辿ります。", "`sudo chown -R www-data:www-data /workspace/app`"])

P(49, "umask-current", "現在の umask を記号表記で調べる", 2, 30, ["linux-chmod"],
  "このシェルの umask を `0002` に設定したとき、`umask -S` が表示する **記号表記** を `/workspace/answer.txt` に書いてください。",
  "true",
  '[ "$(tr -d " \\n" < $W/answer.txt)" = "u=rwx,g=rwx,o=rx" ] && ok "umask -S は「許可される」権限を記号で表示します。"\nng "答えが違います。"',
  "umask 0002 && umask -S > answer.txt", "umask 0022 && umask -S > answer.txt",
  ["umask -S で確認できます。", "`umask 0002; umask -S > /workspace/answer.txt`"])

P(50, "ownership-transfer-tree", "特定ユーザーのファイルだけを別ユーザーに引き継ぐ", 3, 120, ["linux-find", "linux-chown"],
  "`/workspace/projects` 配下で **所有者が `nobody` のファイルとディレクトリだけ** を所有者 `ubuntu` に変更してください（他の所有者のものは変えない）。",
  "mkdir -p $W/projects/{a,b}; for f in a/1 a/2 b/3 b/4; do echo x > $W/projects/$f; done; chown -R ubuntu:ubuntu $W; chown nobody $W/projects/a $W/projects/a/1 $W/projects/b/4; chown www-data $W/projects/b/3",
  '[ -z "$(find $W/projects -user nobody)" ] || ng "まだ nobody 所有のものが残っています。"\n[ "$(stat -c %U $W/projects/b/3)" = www-data ] || ng "www-data 所有のファイルまで変わっています。"\nok "find -user 旧 -exec chown 新 {} + で担当者の引き継ぎができます。"',
  "sudo find projects -user nobody -exec chown ubuntu {} +", "sudo chown -R ubuntu projects",
  ["find -user で絞ってから chown します。", "`sudo find /workspace/projects -user nobody -exec chown ubuntu {} +`"],
  chown=False)
