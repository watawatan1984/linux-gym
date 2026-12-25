from lib import drill, shell_answer
C = "text_pipe"
def T(num, slug, title, diff, secs, docs, prompt, setup, verify, sol, wrong, hints, **kw):
    drill(C, num, slug, title, diff, secs, docs, prompt, setup, verify, sol, wrong, hints, **kw)
A = '[ -f $W/answer.txt ] || ng "/workspace/answer.txt がありません。"\n'
def eq(expected_cmd, msg):
    msg = msg.replace("$", "\\$")
    # compare answer.txt with expected output produced by a command (run in verify)
    return A + f'exp=$({expected_cmd}); got=$(cat $W/answer.txt)\n[ "$got" = "$exp" ] && ok "{msg}"\nng "answer.txt の内容が期待と違います。"'
def eqs(expected, msg):
    msg = msg.replace("$", "\\$")
    return A + f"exp=$'{expected}'; got=$(cat $W/answer.txt)\n" + f'[ "$got" = "$exp" ] && ok "{msg}"\nng "answer.txt の内容が期待と違います。"'

LOG = r"""cat > $W/app.log <<'EOF'
2026-12-20 10:00:01 INFO  web  request id=1 status=200 time=12ms
2026-12-20 10:00:02 WARN  db   slow query id=2 time=812ms
2026-12-20 10:00:03 ERROR web  upstream timeout id=3 status=504
2026-12-20 10:00:04 INFO  web  request id=4 status=200 time=8ms
2026-12-20 10:00:05 ERROR db   deadlock detected id=5
2026-12-20 10:00:06 INFO  auth login ok user=alice
2026-12-20 10:00:07 WARN  auth login failed user=bob
2026-12-20 10:00:08 INFO  web  request id=8 status=404 time=3ms
2026-12-20 10:00:09 ERROR auth login failed user=bob locked
2026-12-20 10:00:10 INFO  web  request id=10 status=200 time=15ms
EOF"""

T(7, "grep-v-comments", "コメント行と空行を除いて設定を表示する", 1, 40, ["linux-grep"],
  "`/workspace/nginx.conf` から **`#` で始まる行と空行を除いた** 行だけを `/workspace/answer.txt` に書き出してください（順序はそのまま）。",
  "printf '# main config\\nworker_processes 2;\\n\\n# events\\nevents {\\n  worker_connections 512;\\n}\\n\\n' > $W/nginx.conf",
  eqs("worker_processes 2;\\nevents {\\n  worker_connections 512;\\n}", "grep -v -e '^#' -e '^$' は設定確認の定番です。"),
  "grep -v -e '^#' -e '^$' nginx.conf > answer.txt", "grep -v '^#' nginx.conf > answer.txt",
  ["-v で一致しない行を出します。-e で条件を複数指定できます。", "`grep -v -e '^#' -e '^$' /workspace/nginx.conf`"])

T(8, "grep-i-word", "大文字小文字を無視して単語で検索する", 1, 40, ["linux-grep"],
  "`/workspace/notes.txt` から単語 `error`（`Error` `ERROR` も含む。ただし `errors` や `terror` は含めない）を含む行を `/workspace/answer.txt` に書き出してください。",
  "printf 'An Error occurred\\nno errors here\\nterror alert\\nERROR: disk\\nall good\\nretry after error.\\n' > $W/notes.txt",
  eqs("An Error occurred\\nERROR: disk\\nretry after error.", "-i で大文字小文字を無視、-w で単語単位の一致です。"),
  "grep -iw error notes.txt > answer.txt", "grep -i error notes.txt > answer.txt",
  ["-i と -w を組み合わせます。", "`grep -iw error /workspace/notes.txt`"])

T(9, "grep-context", "一致した行の前後も表示する", 1, 60, ["linux-grep"],
  "`/workspace/trace.log` から `Exception` を含む行と、その **直後の2行** を `/workspace/answer.txt` に書き出してください。",
  "printf 'start\\nok\\nException in thread main\\n  at A.run(A.java:10)\\n  at Main.main(Main.java:3)\\nrecovered\\nend\\n' > $W/trace.log",
  eqs("Exception in thread main\\n  at A.run(A.java:10)\\n  at Main.main(Main.java:3)", "-A（after）-B（before）-C（context）で前後の行も見られます。"),
  "grep -A 2 Exception trace.log > answer.txt", "grep -B 2 Exception trace.log > answer.txt",
  ["一致行の後ろを表示するオプションは -A です。", "`grep -A 2 Exception /workspace/trace.log`"])

T(10, "grep-o-extract-ip", "ログから IP アドレスだけを抜き出す", 2, 90, ["linux-grep"],
  "`/workspace/auth.log` に現れる **IPv4 アドレスだけ** を、出現順に1行ずつ `/workspace/answer.txt` に書き出してください（重複もそのまま）。",
  "printf 'Failed password for root from 203.0.113.5 port 22\\nAccepted key for alice from 10.0.0.7 port 51122\\nFailed password for admin from 203.0.113.5 port 22\\nConnection closed by 198.51.100.23\\n' > $W/auth.log",
  eqs("203.0.113.5\\n10.0.0.7\\n203.0.113.5\\n198.51.100.23", "grep -oE で一致部分だけを取り出せます。"),
  "grep -oE '([0-9]{1,3}\\.){3}[0-9]{1,3}' auth.log > answer.txt", "grep -oE '([0-9]{1,3}\\.){3}[0-9]{1,3}' auth.log | sort -u > answer.txt",
  ["-o は一致した部分だけを出力します。", "`grep -oE '([0-9]{1,3}\\.){3}[0-9]{1,3}' /workspace/auth.log`"])

T(11, "grep-count-per-level", "ログレベルごとの件数を集計する", 2, 90, ["linux-grep", "linux-awk-sed"],
  "`/workspace/app.log` の3列目はログレベルです。**レベルごとの件数** を `件数 レベル` の形式で、件数の多い順に `/workspace/answer.txt` に書いてください（例: `5 INFO`）。",
  LOG,
  A + 'got=$(awk "{print \\$1, \\$2}" $W/answer.txt | tr -s " "); exp=$\'5 INFO\\n3 ERROR\\n2 WARN\'\n[ "$got" = "$exp" ] && ok "awk で列を取り出して sort | uniq -c | sort -rn が集計の定番です。"\nng "集計結果が違います。"',
  "awk '{print $3}' app.log | sort | uniq -c | sort -rn > answer.txt", "awk '{print $3}' app.log | uniq -c > answer.txt",
  ["uniq -c は隣り合う同じ行しかまとめません。先に sort します。", "`awk '{print $3}' app.log | sort | uniq -c | sort -rn`"])

T(12, "awk-filter-column", "列の値で行を絞り込む", 2, 60, ["linux-awk-sed"],
  "`/workspace/app.log` から、**3列目が ERROR で、かつ4列目が web** の行だけを `/workspace/answer.txt` に書き出してください。",
  LOG,
  eq("awk '$3==\"ERROR\" && $4==\"web\"' $W/app.log", "awk の条件式で列ごとに絞り込めます。"),
  "awk '$3==\"ERROR\" && $4==\"web\"' app.log > answer.txt", "grep ERROR app.log > answer.txt",
  ["awk 'ここが条件' で行を選べます。", "`awk '$3==\"ERROR\" && $4==\"web\"' /workspace/app.log`"])

T(13, "awk-print-fields", "必要な列だけを並べ替えて出力する", 2, 40, ["linux-awk-sed"],
  "`/workspace/app.log` の **2列目（時刻）と3列目（レベル）** だけを、`10:00:01 INFO` のように半角スペース区切りで全行 `/workspace/answer.txt` に書き出してください。",
  LOG,
  eq("awk '{print $2, $3}' $W/app.log", "awk '{print $2, $3}' でカンマ区切りの print は空白1つで結合されます。"),
  "awk '{print $2, $3}' app.log > answer.txt", "awk '{print $2 $3}' app.log > answer.txt",
  ["print の引数をカンマで区切ると空白で結合されます。", "`awk '{print $2, $3}' /workspace/app.log`"])

T(14, "sed-delete-range", "行範囲を削除する", 2, 40, ["linux-awk-sed"],
  "`/workspace/list.txt`（10行）の **3〜5行目を削除した** 内容を `/workspace/answer.txt` に書き出してください（元ファイルは変更しない）。",
  "seq 1 10 | sed 's/^/item-/' > $W/list.txt",
  eq("sed '3,5d' $W/list.txt", "sed 'N,Md' で行範囲を削除できます。"),
  "sed '3,5d' list.txt > answer.txt", "sed '3d;5d' list.txt > answer.txt",
  ["sed のアドレスは 3,5 のように範囲で書けます。", "`sed '3,5d' /workspace/list.txt > /workspace/answer.txt`"])

T(15, "sed-print-range", "特定の行範囲だけを表示する", 2, 40, ["linux-awk-sed"],
  "`/workspace/big.txt` の **101〜105行目だけ** を `/workspace/answer.txt` に書き出してください。",
  "seq 1 1000 | sed 's/^/line /' > $W/big.txt",
  eq("sed -n '101,105p' $W/big.txt", "sed -n 'A,Bp' でログの一部だけを切り出せます。"),
  "sed -n '101,105p' big.txt > answer.txt", "head -n 105 big.txt | tail -n 4 > answer.txt",
  ["-n で自動出力を止め、p で指定行だけ表示します。", "`sed -n '101,105p' /workspace/big.txt`"])

T(16, "sed-capture-group", "正規表現のグループで並べ替える", 3, 120, ["linux-awk-sed"],
  "`/workspace/names.txt` は `姓, 名` の形式です。`sed -E` のグループを使って **`名 姓`** の形式に変換した結果を `/workspace/answer.txt` に書き出してください（例: `Yamada, Taro` → `Taro Yamada`）。",
  "printf 'Yamada, Taro\\nSato, Hanako\\nSuzuki, Ichiro\\n' > $W/names.txt",
  eqs("Taro Yamada\\nHanako Sato\\nIchiro Suzuki", "\\\\1 \\\\2 で後方参照できます。"),
  "sed -E 's/^([^,]+), (.+)$/\\2 \\1/' names.txt > answer.txt", "sed -E 's/, / /' names.txt > answer.txt",
  ["( ) で囲んだ部分は \\1 \\2 で参照できます。", "`sed -E 's/^([^,]+), (.+)$/\\2 \\1/' /workspace/names.txt`"])

T(17, "sed-insert-line", "指定行の前に1行を挿入する", 2, 60, ["linux-awk-sed"],
  "`/workspace/sshd_config` の `PermitRootLogin no` の行の **直前** に `# hardened 2026-12` という行を挿入してください（ファイルを直接書き換える）。",
  "printf 'Port 22\\nPermitRootLogin no\\nPasswordAuthentication no\\n' > $W/sshd_config",
  'exp=$\'Port 22\\n# hardened 2026-12\\nPermitRootLogin no\\nPasswordAuthentication no\'\n[ "$(cat $W/sshd_config)" = "$exp" ] && ok "sed の i コマンドで直前、a コマンドで直後に挿入できます。"\nng "sshd_config の内容が期待と違います。"',
  "sed -i '/^PermitRootLogin no$/i # hardened 2026-12' sshd_config", "sed -i '/^PermitRootLogin no$/a # hardened 2026-12' sshd_config",
  ["sed の i は前、a は後ろに行を追加します。", "`sed -i '/^PermitRootLogin no$/i # hardened 2026-12' /workspace/sshd_config`"])

T(18, "sed-backup-inplace", "バックアップを取りながら sed で書き換える", 2, 60, ["linux-awk-sed"],
  "`/workspace/my.cnf` の `max_connections = 100` を `max_connections = 300` に変更してください。**変更前の内容を `my.cnf.orig` として残す** こと（sed -i の機能を使う）。",
  "printf '[mysqld]\\nmax_connections = 100\\n' > $W/my.cnf",
  '[ "$(sed -n 2p $W/my.cnf)" = "max_connections = 300" ] || ng "my.cnf が書き換わっていません。"\n[ "$(sed -n 2p $W/my.cnf.orig 2>/dev/null)" = "max_connections = 100" ] || ng "my.cnf.orig に元の内容がありません。"\nok "sed -i.orig で書き換えと同時にバックアップできます。"',
  "sed -i.orig 's/^max_connections = 100$/max_connections = 300/' my.cnf", "sed -i 's/^max_connections = 100$/max_connections = 300/' my.cnf",
  ["-i の直後に拡張子を付けるとバックアップを作ります。", "`sed -i.orig 's/100/300/' /workspace/my.cnf`"])

T(19, "sort-numeric-k", "列を数値として並べ替える", 2, 60, ["linux-awk-sed"],
  "`/workspace/sizes.txt`（`名前 サイズ(KB)`）を **サイズの大きい順** に並べ替えて `/workspace/answer.txt` に書き出してください。",
  "printf 'a.log 900\\nb.log 1200\\nc.log 85\\nd.log 10000\\ne.log 300\\n' > $W/sizes.txt",
  eqs("d.log 10000\\nb.log 1200\\na.log 900\\ne.log 300\\nc.log 85", "sort -k2,2nr で2列目を数値の降順に並べます。"),
  "sort -k2,2nr sizes.txt > answer.txt", "sort -k2r sizes.txt > answer.txt",
  ["-n を付けないと文字列として比較されます。", "`sort -k2,2nr /workspace/sizes.txt`"])

T(20, "sort-uniq-unique-count", "重複を除いた件数を数える", 2, 40, ["linux-awk-sed"],
  "`/workspace/visitors.txt` に1行1ユーザー名が書かれています。**重複を除いたユーザー数** を数字だけで `/workspace/answer.txt` に書いてください。",
  "printf 'alice\\nbob\\nalice\\ncarol\\nbob\\ndave\\nalice\\n' > $W/visitors.txt",
  A + '[ "$(tr -d " \\n" < $W/answer.txt)" = 4 ] && ok "sort -u | wc -l でユニーク数を数えられます。"\nng "数が違います。"',
  "sort -u visitors.txt | wc -l > answer.txt", "uniq visitors.txt | wc -l > answer.txt",
  ["uniq は隣り合う重複しか消しません。", "`sort -u /workspace/visitors.txt | wc -l`"])

T(21, "uniq-d-dups", "重複している行だけを表示する", 2, 60, ["linux-awk-sed"],
  "`/workspace/ids.txt` のうち **2回以上現れる値** を1回ずつ、昇順で `/workspace/answer.txt` に書き出してください。",
  "printf '103\\n101\\n105\\n101\\n103\\n103\\n109\\n' > $W/ids.txt",
  eqs("101\\n103", "sort | uniq -d で重複行だけを取り出せます。"),
  "sort ids.txt | uniq -d > answer.txt", "sort -u ids.txt > answer.txt",
  ["uniq には重複した行だけを出すオプションがあります。", "`sort /workspace/ids.txt | uniq -d`"])

T(22, "cut-delimiter-fields", "区切り文字を指定して複数列を取り出す", 1, 40, ["linux-awk-sed"],
  "`/etc/passwd` 形式の `/workspace/passwd` から **ユーザー名（1列目）とホーム（6列目）** を `:` 区切りのまま `/workspace/answer.txt` に書き出してください。",
  "printf 'root:x:0:0:root:/root:/bin/bash\\nubuntu:x:1000:1000:Ubuntu:/home/ubuntu:/bin/bash\\nwww-data:x:33:33:www-data:/var/www:/usr/sbin/nologin\\n' > $W/passwd",
  eqs("root:/root\\nubuntu:/home/ubuntu\\nwww-data:/var/www", "cut -d: -f1,6 で区切り文字と列番号を指定できます。"),
  "cut -d: -f1,6 passwd > answer.txt", "cut -d: -f1-6 passwd > answer.txt",
  ["-d で区切り文字、-f で列番号（カンマで複数）を指定します。", "`cut -d: -f1,6 /workspace/passwd`"])

T(23, "cut-chars", "固定位置の文字を切り出す", 1, 40, ["linux-awk-sed"],
  "`/workspace/codes.txt` の各行の **先頭から4文字** だけを `/workspace/answer.txt` に書き出してください。",
  "printf 'JP13-tokyo\\nJP27-osaka\\nJP01-hokkaido\\n' > $W/codes.txt",
  eqs("JP13\\nJP27\\nJP01", "cut -c1-4 で文字位置で切り出せます。"),
  "cut -c1-4 codes.txt > answer.txt", "cut -c1-5 codes.txt > answer.txt",
  ["cut には文字位置で切り出す -c があります。", "`cut -c1-4 /workspace/codes.txt`"])

T(24, "tr-upper", "小文字を大文字に変換する", 1, 30, ["linux-awk-sed"],
  "`/workspace/host.txt` の内容を **すべて大文字** にして `/workspace/answer.txt` に書き出してください。",
  "printf 'web01.example.local\\ndb02.example.local\\n' > $W/host.txt",
  eqs("WEB01.EXAMPLE.LOCAL\\nDB02.EXAMPLE.LOCAL", "tr a-z A-Z（または '[:lower:]' '[:upper:]'）で変換できます。"),
  "tr a-z A-Z < host.txt > answer.txt", "tr a-z A-Z < host.txt | head -n1 > answer.txt",
  ["tr は文字の置き換えをします（ファイルは標準入力で渡す）。", "`tr '[:lower:]' '[:upper:]' < /workspace/host.txt`"])

T(25, "tr-delete-cr", "Windows 改行（CRLF）を Unix 改行に直す", 2, 60, ["linux-awk-sed"],
  "`/workspace/deploy.sh` は Windows で編集されたため改行が CRLF になっていて実行できません。**`\\r` を取り除いて** ファイルを直してください。",
  "printf '#!/bin/sh\\r\\necho deploy\\r\\n' > $W/deploy.sh; chmod +x $W/deploy.sh",
  'grep -q $\'\\r\' $W/deploy.sh && ng "まだ \\\\r が残っています。"\n[ "$(sudo -u ubuntu $W/deploy.sh 2>&1)" = deploy ] || ng "スクリプトが実行できません。"\nok "tr -d \'\\\\r\'、sed -i \'s/\\\\r$//\'、dos2unix などで直せます。"',
  "sed -i 's/\\r$//' deploy.sh", "sed -i '1s/\\r$//' deploy.sh",
  ["CR は \\r です。全行から取り除きます。", "`sed -i 's/\\r$//' /workspace/deploy.sh`"])

T(26, "tr-squeeze", "連続する空白を1つにまとめる", 1, 40, ["linux-awk-sed"],
  "`/workspace/table.txt` の列の間は空白の数がばらばらです。**連続した空白を1つ** にまとめた結果を `/workspace/answer.txt` に書き出してください。",
  "printf 'name    age   city\\nalice  30     tokyo\\nbob 41 osaka\\n' > $W/table.txt",
  eqs("name age city\\nalice 30 tokyo\\nbob 41 osaka", "tr -s ' ' で連続した同じ文字を1つにできます。"),
  "tr -s ' ' < table.txt > answer.txt", "tr -d ' ' < table.txt > answer.txt",
  ["tr には繰り返しを圧縮する -s があります。", "`tr -s ' ' < /workspace/table.txt`"])

T(27, "wc-words", "単語数を数える", 1, 30, ["linux-grep"],
  "`/workspace/essay.txt` の **単語数** を数字だけで `/workspace/answer.txt` に書いてください（wc の数え方で構いません）。",
  "printf 'Linux is a family of open source\\nUnix-like operating systems\\nbased on the Linux kernel\\n' > $W/essay.txt",
  A + '[ "$(tr -d " \\n" < $W/answer.txt)" = "$(wc -w < $W/essay.txt | tr -d " ")" ] && ok "wc -w は単語数、-l は行数、-c はバイト数です。"\nng "数が違います。"',
  "wc -w < essay.txt > answer.txt", "wc -l < essay.txt > answer.txt",
  ["wc のオプションで数える対象を選べます。", "`wc -w < /workspace/essay.txt`"])

T(28, "head-tail-middle", "ファイルの途中の1行を取り出す", 2, 40, ["linux-grep"],
  "`/workspace/queue.txt` の **最後から3行目** を `/workspace/answer.txt` に書いてください。",
  "seq 1 50 | sed 's/^/job-/' > $W/queue.txt",
  eqs("job-48", "tail -n 3 | head -n 1 のように組み合わせます。"),
  "tail -n 3 queue.txt | head -n 1 > answer.txt", "tail -n 3 queue.txt | tail -n 1 > answer.txt",
  ["末尾の3行を取ってから、その先頭を取ります。", "`tail -n 3 /workspace/queue.txt | head -n 1`"])

T(29, "tail-from-line", "指定行以降をすべて表示する", 1, 40, ["linux-grep"],
  "`/workspace/data.csv` の **1行目（ヘッダ）を除いた** すべての行を `/workspace/answer.txt` に書き出してください。",
  "printf 'id,name\\n1,a\\n2,b\\n3,c\\n' > $W/data.csv",
  eqs("1,a\\n2,b\\n3,c", "tail -n +2 は「2行目以降すべて」です。"),
  "tail -n +2 data.csv > answer.txt", "tail -n 2 data.csv > answer.txt",
  ["tail -n +N は N 行目から最後までです。", "`tail -n +2 /workspace/data.csv`"])

T(30, "paste-join-columns", "2つのファイルを横に連結する", 2, 60, ["linux-awk-sed"],
  "`/workspace/hosts.txt` と `/workspace/ips.txt` を行ごとに **タブ区切りで横に並べて** `/workspace/answer.txt` に書き出してください。",
  "printf 'web01\\nweb02\\ndb01\\n' > $W/hosts.txt; printf '10.0.0.11\\n10.0.0.12\\n10.0.0.21\\n' > $W/ips.txt",
  eqs("web01\\t10.0.0.11\\nweb02\\t10.0.0.12\\ndb01\\t10.0.0.21", "paste は行ごとに横に連結します（既定はタブ区切り）。"),
  "paste hosts.txt ips.txt > answer.txt", "cat hosts.txt ips.txt > answer.txt",
  ["横方向に結合するコマンドがあります。", "`paste /workspace/hosts.txt /workspace/ips.txt`"])

T(31, "paste-serial", "複数行を1行のカンマ区切りにまとめる", 2, 60, ["linux-awk-sed"],
  "`/workspace/servers.txt`（1行1台）の内容を **カンマ区切りの1行** にして `/workspace/answer.txt` に書いてください（例: `a,b,c`）。",
  "printf 'web01\\nweb02\\nweb03\\ndb01\\n' > $W/servers.txt",
  eqs("web01,web02,web03,db01", "paste -sd, で縦の一覧を横の CSV にできます。"),
  "paste -sd, servers.txt > answer.txt", "tr '\\n' ',' < servers.txt > answer.txt",
  ["paste には直列（serial）に連結する -s があります。", "`paste -sd, /workspace/servers.txt`"])

T(32, "join-two-files", "共通キーで2つのファイルを結合する", 3, 120, ["linux-awk-sed"],
  "`/workspace/users.txt`（`id 名前`）と `/workspace/roles.txt`（`id 役割`）を **id で結合** し、`id 名前 役割` の形式で `/workspace/answer.txt` に書いてください（id 昇順）。",
  "printf '3 carol\\n1 alice\\n2 bob\\n' > $W/users.txt; printf '2 viewer\\n1 admin\\n3 editor\\n' > $W/roles.txt",
  eqs("1 alice admin\\n2 bob viewer\\n3 carol editor", "join はソート済みのファイルをキーで結合します。"),
  "join <(sort users.txt) <(sort roles.txt) > answer.txt", "paste -d' ' users.txt roles.txt > answer.txt",
  ["join の前に両方を sort しておく必要があります。", "`join <(sort users.txt) <(sort roles.txt)`"])

T(33, "comm-diff-lists", "2つのリストの差分を取る", 3, 90, ["linux-awk-sed"],
  "`/workspace/expected.txt`（あるべきパッケージ）と `/workspace/installed.txt`（実際）を比べ、**expected にあって installed にないもの** を昇順で `/workspace/answer.txt` に書いてください。",
  "printf 'nginx\\ncurl\\nvim\\ngit\\nrsync\\n' > $W/expected.txt; printf 'vim\\nnginx\\nhtop\\ncurl\\n' > $W/installed.txt",
  eqs("git\\nrsync", "comm -23 で左のファイルにだけある行を取り出せます（入力はソート済みにする）。"),
  "comm -23 <(sort expected.txt) <(sort installed.txt) > answer.txt", "comm -13 <(sort expected.txt) <(sort installed.txt) > answer.txt",
  ["comm は3列（左だけ／右だけ／両方）を出します。", "`comm -23 <(sort expected.txt) <(sort installed.txt)`"])

T(34, "xargs-n", "xargs で1件ずつコマンドに渡す", 3, 60, ["linux-awk-sed"],
  "`/workspace/dirs.txt` に1行1つディレクトリ名が書かれています。**それぞれを `/workspace/out/` の下に作成** してください（xargs を使う練習）。",
  "printf 'alpha\\nbeta\\ngamma\\n' > $W/dirs.txt; mkdir -p $W/out",
  'for d in alpha beta gamma; do [ -d $W/out/$d ] || ng "out/$d がありません。"; done\nok "xargs -I{} mkdir -p out/{} で1行ずつ処理できます。"',
  "xargs -I{} mkdir -p out/{} < dirs.txt", "mkdir -p out/alpha",
  ["xargs -I{} を使うと {} に1行ずつ入ります。", "`xargs -I{} mkdir -p /workspace/out/{} < /workspace/dirs.txt`"])

T(35, "awk-avg", "列の平均値を計算する", 2, 60, ["linux-awk-sed"],
  "`/workspace/latency.txt`（1行1数値、ミリ秒）の **平均値** を計算し、小数点以下を切り捨てた整数で `/workspace/answer.txt` に書いてください。",
  "printf '120\\n80\\n95\\n310\\n45\\n' > $W/latency.txt",
  A + '[ "$(tr -d " \\n" < $W/answer.txt)" = 130 ] && ok "awk の END ブロックで合計を NR（行数）で割ると平均になります。"\nng "値が違います。"',
  "awk '{s+=$1} END {print int(s/NR)}' latency.txt > answer.txt", "awk '{s+=$1} END {print s}' latency.txt > answer.txt",
  ["NR は読んだ行数です。", "`awk '{s+=$1} END {print int(s/NR)}' /workspace/latency.txt`"])

T(36, "awk-max", "列の最大値を求める", 2, 60, ["linux-awk-sed"],
  "`/workspace/app.log` に `time=NNNms` の形で処理時間があります。**最大の処理時間（数値だけ）** を `/workspace/answer.txt` に書いてください。",
  LOG,
  A + '[ "$(tr -d " \\n" < $W/answer.txt)" = 812 ] && ok "grep -o で抜き出して sort -n | tail -1、または awk で最大値を保持します。"\nng "値が違います。"',
  "grep -o 'time=[0-9]*' app.log | cut -d= -f2 | sort -n | tail -n1 > answer.txt", "grep -o 'time=[0-9]*' app.log | cut -d= -f2 | sort -n | head -n1 > answer.txt",
  ["数値として並べて最後の1件を取ります。", "`grep -o 'time=[0-9]*' app.log | cut -d= -f2 | sort -n | tail -n 1`"])

T(37, "awk-group-sum", "キーごとに値を合計する", 3, 120, ["linux-awk-sed"],
  "`/workspace/sales.csv`（`店舗,金額`、ヘッダなし）から **店舗ごとの合計金額** を `店舗 合計` の形式で、店舗名の昇順に `/workspace/answer.txt` に書いてください。",
  "printf 'osaka,1200\\ntokyo,500\\nosaka,300\\nnagoya,700\\ntokyo,2500\\n' > $W/sales.csv",
  eqs("nagoya 700\\nosaka 1500\\ntokyo 3000", "awk の連想配列 s[$1]+=$2 で集計できます。"),
  "awk -F, '{s[$1]+=$2} END {for (k in s) print k, s[k]}' sales.csv | sort > answer.txt", "awk -F, '{print $1, $2}' sales.csv | sort -u -k1,1 > answer.txt",
  ["awk の配列は文字列をキーにできます。", "`awk -F, '{s[$1]+=$2} END {for (k in s) print k, s[k]}' sales.csv | sort`"])

T(38, "awk-nr-range", "awk で行番号を付けて出力する", 2, 40, ["linux-awk-sed"],
  "`/workspace/todo.txt` の各行の先頭に **行番号とコロン** を付けて（例: `1:buy milk`）`/workspace/answer.txt` に書き出してください。",
  "printf 'buy milk\\nfix bug\\nwrite docs\\n' > $W/todo.txt",
  eqs("1:buy milk\\n2:fix bug\\n3:write docs", "awk の NR は現在の行番号です（nl や grep -n でも可）。"),
  "awk '{print NR\":\"$0}' todo.txt > answer.txt", "awk '{print NR\": \"$0}' todo.txt > answer.txt",
  ["$0 は行全体です。", "`awk '{print NR\":\"$0}' /workspace/todo.txt`"])

T(39, "grep-n-line-number", "一致した行の行番号だけを出す", 2, 60, ["linux-grep"],
  "`/workspace/config.ini` で `enabled=false` が書かれている **行番号だけ** を1行ずつ `/workspace/answer.txt` に書いてください。",
  "printf '[a]\\nenabled=true\\n[b]\\nenabled=false\\n[c]\\nname=x\\nenabled=false\\n' > $W/config.ini",
  eqs("4\\n7", "grep -n で行番号付きになり、cut -d: -f1 で番号だけ取れます。"),
  "grep -n 'enabled=false' config.ini | cut -d: -f1 > answer.txt", "grep -c 'enabled=false' config.ini > answer.txt",
  ["grep -n は「行番号:内容」の形で出力します。", "`grep -n 'enabled=false' config.ini | cut -d: -f1`"])

T(40, "grep-e-alternation", "複数の単語のどれかを含む行を探す", 1, 40, ["linux-grep"],
  "`/workspace/app.log` から `timeout` または `deadlock` を含む行を `/workspace/answer.txt` に書き出してください。",
  LOG,
  eq("grep -E 'timeout|deadlock' $W/app.log", "grep -E 'A|B' で OR 条件になります。"),
  "grep -E 'timeout|deadlock' app.log > answer.txt", "grep timeout app.log > answer.txt",
  ["拡張正規表現では | が OR です。", "`grep -E 'timeout|deadlock' /workspace/app.log`"])

T(41, "grep-r-include", "特定の拡張子だけを再帰検索する", 2, 60, ["linux-grep"],
  "`/workspace/src` 配下の **`*.py` ファイルだけ** から `TODO` を含む行を探し、`ファイルパス:内容` の形式で `/workspace/answer.txt` に書いてください。",
  "mkdir -p $W/src/lib; printf 'x = 1  # TODO: rename\\n' > $W/src/main.py; printf 'def f():\\n    pass  # TODO\\n' > $W/src/lib/util.py; printf '// TODO js\\n' > $W/src/app.js",
  A + 'got=$(sort $W/answer.txt); exp=$(grep -r --include="*.py" TODO $W/src | sort)\n[ "$got" = "$exp" ] && ok "--include でファイル名のパターンを絞れます。"\nng "結果が違います（*.js を含めていませんか）。"',
  "grep -r --include='*.py' TODO /workspace/src > answer.txt", "grep -r TODO /workspace/src > answer.txt",
  ["grep -r には対象ファイルを絞る --include があります。", "`grep -r --include='*.py' TODO /workspace/src`"])

T(42, "grep-fixed-string", "記号を含む文字列をそのまま検索する", 2, 60, ["linux-grep"],
  "`/workspace/prices.txt` から文字列 `$9.99`（ドル記号やドットを正規表現として解釈しない）を含む行を `/workspace/answer.txt` に書き出してください。",
  "printf 'basic $9.99\\npro $19.99\\nx 9a99\\nlite $9.99/mo\\n' > $W/prices.txt",
  eqs("basic $9.99\\nlite $9.99/mo", "grep -F は正規表現を使わず文字列そのものを検索します。"),
  "grep -F '$9.99' prices.txt > answer.txt", "grep '9.99' prices.txt > answer.txt",
  ["正規表現の特殊文字を無効にするオプションがあります。", "`grep -F '$9.99' /workspace/prices.txt`"])

T(43, "sed-multiple-expr", "複数の置換を1回の sed で行う", 2, 60, ["linux-awk-sed"],
  "`/workspace/env.tmpl` の `{{HOST}}` を `db.local`、`{{PORT}}` を `5432` に置換した結果を `/workspace/answer.txt` に書き出してください。",
  "printf 'host={{HOST}}\\nport={{PORT}}\\nurl=postgres://{{HOST}}:{{PORT}}/app\\nreplicas={{HOST}},{{HOST}}\\n' > $W/env.tmpl",
  eqs("host=db.local\\nport=5432\\nurl=postgres://db.local:5432/app\\nreplicas=db.local,db.local", "sed -e '...' -e '...' や ; 区切りで複数置換できます。"),
  "sed -e 's/{{HOST}}/db.local/g' -e 's/{{PORT}}/5432/g' env.tmpl > answer.txt", "sed -e 's/{{HOST}}/db.local/' -e 's/{{PORT}}/5432/' env.tmpl > answer.txt",
  ["1行に複数回出てくるので g フラグが必要です。", "`sed -e 's/{{HOST}}/db.local/g' -e 's/{{PORT}}/5432/g'`"])

T(44, "sed-delimiter-path", "スラッシュを含むパスを sed で置換する", 2, 60, ["linux-awk-sed"],
  "`/workspace/app.conf` の `root /var/www/html;` を `root /srv/www/public;` に **ファイルを直接** 書き換えてください。",
  "printf 'server {\\n  root /var/www/html;\\n  index index.html;\\n}\\n' > $W/app.conf",
  '[ "$(sed -n 2p $W/app.conf)" = "  root /srv/www/public;" ] && [ "$(wc -l < $W/app.conf)" = 4 ] && ok "s|旧|新| のように区切り文字を変えるとスラッシュのエスケープが不要です。"\nng "app.conf の2行目が期待と違います。"',
  "sed -i 's|/var/www/html|/srv/www/public|' app.conf", "sed -i 's|/var/www|/srv/www|' app.conf",
  ["sed の区切り文字は / 以外も使えます。", "`sed -i 's|/var/www/html|/srv/www/public|' /workspace/app.conf`"])

T(45, "sed-uncomment", "コメントアウトされた設定を有効化する", 2, 60, ["linux-awk-sed"],
  "`/workspace/sysctl.conf` の `#net.ipv4.ip_forward=1` の行の **先頭の `#` を外して** 有効化してください（他のコメント行は変えない）。",
  "printf '#net.ipv4.ip_forward=1\\n#net.ipv6.conf.all.forwarding=1\\nvm.swappiness=10\\n' > $W/sysctl.conf",
  'exp=$\'net.ipv4.ip_forward=1\\n#net.ipv6.conf.all.forwarding=1\\nvm.swappiness=10\'\n[ "$(cat $W/sysctl.conf)" = "$exp" ] && ok "sed -i \'s/^#\\\\(net.ipv4.ip_forward\\\\)/\\\\1/\' のように対象を限定して外します。"\nng "sysctl.conf の内容が期待と違います。"',
  "sed -i 's/^#net\\.ipv4\\.ip_forward=1$/net.ipv4.ip_forward=1/' sysctl.conf", "sed -i 's/^#//' sysctl.conf",
  ["すべての # を外さないよう、対象行を正確に指定します。", "`sed -i 's/^#net.ipv4.ip_forward=1/net.ipv4.ip_forward=1/' /workspace/sysctl.conf`"])

T(46, "sort-ip", "IP アドレスを正しい順序で並べる", 3, 90, ["linux-awk-sed"],
  "`/workspace/ips.txt` の IPv4 アドレスを **数値として正しい順序（昇順）** で並べて `/workspace/answer.txt` に書いてください（`10.0.0.9` は `10.0.0.10` より前）。",
  "printf '10.0.0.10\\n10.0.0.9\\n192.168.1.2\\n10.0.1.1\\n10.0.0.100\\n' > $W/ips.txt",
  eqs("10.0.0.9\\n10.0.0.10\\n10.0.0.100\\n10.0.1.1\\n192.168.1.2", "sort -t. -k1,1n -k2,2n -k3,3n -k4,4n（または sort -V）で並べられます。"),
  "sort -t. -k1,1n -k2,2n -k3,3n -k4,4n ips.txt > answer.txt", "sort ips.txt > answer.txt",
  ["ドットで区切って各列を数値で比較します。", "`sort -t. -k1,1n -k2,2n -k3,3n -k4,4n /workspace/ips.txt`（sort -V でも可）"])

T(47, "sort-version", "バージョン番号を正しく並べる", 2, 60, ["linux-awk-sed"],
  "`/workspace/versions.txt` を **バージョン番号として** 昇順に並べて `/workspace/answer.txt` に書いてください（`1.2.10` は `1.2.9` より後）。",
  "printf '1.2.10\\n1.10.0\\n1.2.9\\n1.9.1\\n0.9.12\\n' > $W/versions.txt",
  eqs("0.9.12\\n1.2.9\\n1.2.10\\n1.9.1\\n1.10.0", "sort -V はバージョン番号の自然な順序で並べます。"),
  "sort -V versions.txt > answer.txt", "sort -n versions.txt > answer.txt",
  ["sort にはバージョン比較のオプションがあります。", "`sort -V /workspace/versions.txt`"])

T(48, "jq-extract", "JSON から値を取り出す", 3, 60, ["linux-awk-sed"],
  "`/workspace/status.json` から **`services` のうち `state` が `failed` のサービス名** を1行ずつ `/workspace/answer.txt` に書いてください（jq を使う）。",
  "printf '{\"host\":\"web01\",\"services\":[{\"name\":\"nginx\",\"state\":\"running\"},{\"name\":\"redis\",\"state\":\"failed\"},{\"name\":\"cron\",\"state\":\"running\"},{\"name\":\"exporter\",\"state\":\"failed\"}]}\\n' > $W/status.json",
  eqs("redis\\nexporter", "jq の select() で条件に合う要素だけを取り出せます。"),
  "jq -r '.services[] | select(.state==\"failed\") | .name' status.json > answer.txt", "jq -r '.services[].name' status.json > answer.txt",
  ["jq -r で引用符なしの文字列を出せます。", "`jq -r '.services[] | select(.state==\"failed\") | .name' /workspace/status.json`"])

T(49, "jq-count", "JSON 配列の要素数を数える", 2, 40, ["linux-awk-sed"],
  "`/workspace/users.json`（ユーザーの配列）の **要素数** を数字だけで `/workspace/answer.txt` に書いてください。",
  "printf '[{\"id\":1},{\"id\":2},{\"id\":3},{\"id\":4},{\"id\":5},{\"id\":6}]\\n' > $W/users.json",
  A + '[ "$(tr -d " \\n" < $W/answer.txt)" = 6 ] && ok "jq length で配列の長さを取れます。"\nng "値が違います。"',
  "jq length users.json > answer.txt", "wc -l < users.json > answer.txt",
  ["jq には長さを返す関数があります。", "`jq length /workspace/users.json`"])

T(50, "jq-modify", "JSON の値を書き換えて保存する", 3, 120, ["linux-awk-sed"],
  "`/workspace/config.json` の `.server.port` を **8443** に、`.server.tls` を **true** に変更し、結果を `/workspace/config.new.json` に保存してください（他の値はそのまま）。",
  "printf '{\"server\":{\"host\":\"0.0.0.0\",\"port\":8080,\"tls\":false},\"debug\":false}\\n' > $W/config.json",
  'f=$W/config.new.json; [ -f $f ] || ng "config.new.json がありません。"\n[ "$(jq -c . $f 2>/dev/null)" = \'{"server":{"host":"0.0.0.0","port":8443,"tls":true},"debug":false}\' ] && ok "jq \'.server.port=8443 | .server.tls=true\' で安全に JSON を編集できます。"\nng "内容が期待と違います（数値や真偽値を文字列にしていませんか）。"',
  "jq '.server.port=8443 | .server.tls=true' config.json > config.new.json", "jq '.server.port=\"8443\" | .server.tls=true' config.json > config.new.json",
  ["jq の代入は .path = 値 です。値はクォートしない（数値・真偽値）。", "`jq '.server.port=8443 | .server.tls=true' config.json > config.new.json`"])

T(51, "here-doc-file", "ヒアドキュメントで複数行のファイルを作る", 2, 40, ["linux-awk-sed"],
  "ヒアドキュメントを使って `/workspace/limits.conf` に次の2行（変数展開なし、`$` を含むそのままの文字列）を書いてください。\n\n    ubuntu soft nofile 65536\n    # managed by $CONFIG_TOOL",
  "true",
  'exp=$\'ubuntu soft nofile 65536\\n# managed by $CONFIG_TOOL\'\n[ "$(cat $W/limits.conf 2>/dev/null)" = "$exp" ] && ok "<<\'EOF\' のように区切りをクォートすると変数展開されません。"\nng "limits.conf の内容が違います（$CONFIG_TOOL が展開されていませんか）。"',
  "cat > limits.conf <<'EOF'\nubuntu soft nofile 65536\n# managed by $CONFIG_TOOL\nEOF", "cat > limits.conf <<EOF\nubuntu soft nofile 65536\n# managed by $HOME\nEOF",
  ["<<EOF は変数を展開します。展開させない書き方があります。", "`cat > /workspace/limits.conf <<'EOF'` ... `EOF`"])

T(52, "redirect-stderr", "エラー出力だけをファイルに保存する", 2, 60, ["linux-grep"],
  "`/workspace/run.sh` を実行し、**標準エラー出力だけ** を `/workspace/errors.log` に保存してください（標準出力は画面に出たままで構いません）。",
  "printf '#!/bin/sh\\necho ok-1\\necho fail-1 >&2\\necho ok-2\\necho fail-2 >&2\\n' > $W/run.sh; chmod +x $W/run.sh",
  '[ "$(cat $W/errors.log 2>/dev/null)" = $\'fail-1\\nfail-2\' ] && ok "2> で標準エラー出力（fd 2）だけをリダイレクトできます。"\nng "errors.log の内容が違います。"',
  "./run.sh 2> errors.log", "./run.sh > errors.log 2>&1",
  ["標準エラーはファイルディスクリプタ 2 です。", "`/workspace/run.sh 2> /workspace/errors.log`"])

T(53, "redirect-both", "標準出力とエラー出力を同じファイルにまとめる", 2, 60, ["linux-grep"],
  "`/workspace/job.sh` を実行し、**標準出力と標準エラー出力の両方** を出力順のまま `/workspace/job.log` に保存してください。",
  "printf '#!/bin/sh\\necho step1\\necho warn1 >&2\\necho step2\\n' > $W/job.sh; chmod +x $W/job.sh",
  '[ "$(cat $W/job.log 2>/dev/null)" = $\'step1\\nwarn1\\nstep2\' ] && ok "> file 2>&1 の順序が大事です（2>&1 > file では端末に出ます）。"\nng "job.log の内容が違います。"',
  "./job.sh > job.log 2>&1", "./job.sh 2>&1 > job.log",
  ["2>&1 は「今の標準出力と同じ先へ」の意味なので順序が重要です。", "`/workspace/job.sh > /workspace/job.log 2>&1`"])

T(54, "tee-both", "画面に出しつつファイルにも保存する", 1, 40, ["linux-grep"],
  "`seq 1 5` の出力を **画面に表示しつつ** `/workspace/seq.txt` にも保存してください（tee を使う）。",
  "true",
  '[ "$(cat $W/seq.txt 2>/dev/null)" = "$(seq 1 5)" ] && ok "tee は標準入力をファイルと標準出力の両方に流します。"\nng "seq.txt の内容が違います。"',
  "seq 1 5 | tee seq.txt", "seq 1 4 | tee seq.txt",
  ["T字管のように流れを分岐させるコマンドです。", "`seq 1 5 | tee /workspace/seq.txt`"])

T(55, "append-vs-overwrite", "ファイルに追記する", 1, 30, ["linux-grep"],
  "`/workspace/history.log` の **既存の内容を残したまま**、末尾に `deploy v2.3.1` という1行を追加してください。",
  "printf 'deploy v2.3.0\\n' > $W/history.log",
  '[ "$(cat $W/history.log)" = $\'deploy v2.3.0\\ndeploy v2.3.1\' ] && ok ">> は追記、> は上書きです。"\nng "history.log の内容が違います。"',
  "echo 'deploy v2.3.1' >> history.log", "echo 'deploy v2.3.1' > history.log",
  [">> を使います。", "`echo 'deploy v2.3.1' >> /workspace/history.log`"])

T(56, "process-substitution-diff", "2つのコマンドの出力を diff で比べる", 3, 90, ["linux-rsync"],
  "`/workspace/a.txt` と `/workspace/b.txt` を **それぞれソートした結果どうし** で比較し、差分（diff の出力）を `/workspace/answer.txt` に保存してください。プロセス置換 `<( )` を使う練習です。",
  "printf 'c\\na\\nb\\n' > $W/a.txt; printf 'b\\nd\\na\\n' > $W/b.txt",
  A + 'exp=$(diff <(sort $W/a.txt) <(sort $W/b.txt) || true)\n[ "$(cat $W/answer.txt)" = "$exp" ] && ok "<(cmd) でコマンドの出力をファイルのように渡せます。"\nng "diff の結果が違います。"',
  "diff <(sort a.txt) <(sort b.txt) > answer.txt || true", "diff a.txt b.txt > answer.txt || true",
  ["diff <(sort a) <(sort b) のように書けます。diff は差分があると終了コード1です。", "`diff <(sort a.txt) <(sort b.txt) > answer.txt`"],
  answer=shell_answer("diff <(sort a.txt) <(sort b.txt) > answer.txt"))

T(57, "nl-number-nonblank", "空行を除いて行番号を付ける", 2, 60, ["linux-awk-sed"],
  "`/workspace/poem.txt` に **空行以外の行にだけ** 番号を付けた結果を `/workspace/answer.txt` に書いてください（`nl` の既定の書式で構いません）。",
  "printf 'first\\n\\nsecond\\nthird\\n\\nfourth\\n' > $W/poem.txt",
  eq("nl $W/poem.txt", "nl は既定で空行に番号を付けません（-ba で全行）。"),
  "nl poem.txt > answer.txt", "nl -ba poem.txt > answer.txt",
  ["nl は行番号を付けるコマンドです。", "`nl /workspace/poem.txt`"])

T(58, "rev-tac", "行の順序を逆にする", 1, 30, ["linux-awk-sed"],
  "`/workspace/events.log`（古い順）を **新しい順（行を逆順）** にして `/workspace/answer.txt` に書いてください。",
  "seq 1 6 | sed 's/^/event-/' > $W/events.log",
  eq("tac $W/events.log", "tac は cat の逆で、行を逆順にします。"),
  "tac events.log > answer.txt", "rev events.log > answer.txt",
  ["cat を逆から読むコマンドがあります。", "`tac /workspace/events.log`"])

T(59, "fold-fmt", "長い行を指定幅で折り返す", 2, 60, ["linux-awk-sed"],
  "`/workspace/long.txt`（1行の長い英文）を **幅 20 文字で、単語の途中で切らずに** 折り返した結果を `/workspace/answer.txt` に書いてください（`fold -s -w 20` の出力）。",
  "echo 'The quick brown fox jumps over the lazy dog near the riverbank today' > $W/long.txt",
  eq("fold -s -w 20 $W/long.txt", "fold -s は空白位置で折り返します。"),
  "fold -s -w 20 long.txt > answer.txt", "fold -w 20 long.txt > answer.txt",
  ["fold の -s で単語境界を守ります。", "`fold -s -w 20 /workspace/long.txt`"])

T(60, "column-table", "表形式にそろえて表示する", 2, 60, ["linux-awk-sed"],
  "`/workspace/svc.csv`（カンマ区切り）を **列をそろえた表形式** にして `/workspace/answer.txt` に書いてください（`column -t -s,` の出力）。",
  "printf 'name,port,state\\nnginx,80,running\\npostgres,5432,stopped\\n' > $W/svc.csv",
  eq("column -t -s, $W/svc.csv", "column -t は空白をそろえて読みやすい表にします。"),
  "column -t -s, svc.csv > answer.txt", "tr , ' ' < svc.csv > answer.txt",
  ["column の -s で区切り文字を指定します。", "`column -t -s, /workspace/svc.csv`"])

T(61, "awk-csv-header-skip", "CSV のヘッダを飛ばして条件抽出する", 2, 90, ["linux-awk-sed"],
  "`/workspace/stock.csv`（ヘッダあり、`sku,name,qty`）から **在庫数 qty が 10 未満** の商品の name を1行ずつ `/workspace/answer.txt` に書いてください。",
  "printf 'sku,name,qty\\nA1,cable,25\\nA2,adapter,3\\nB7,mouse,9\\nC3,keyboard,10\\nD9,hub,0\\n' > $W/stock.csv",
  eqs("adapter\\nmouse\\nhub", "awk -F, 'NR>1 && $3<10 {print $2}' でヘッダを飛ばして抽出できます。"),
  "awk -F, 'NR>1 && $3<10 {print $2}' stock.csv > answer.txt", "awk -F, 'NR>1 && $3<=10 {print $2}' stock.csv > answer.txt",
  ["NR>1 で1行目を飛ばせます。ヘッダの qty は文字列なので注意。", "`awk -F, 'NR>1 && $3<10 {print $2}' /workspace/stock.csv`"])

T(62, "sed-last-line", "最後の行だけを置換する", 2, 60, ["linux-awk-sed"],
  "`/workspace/list.txt` の **最後の行だけ** 末尾にある `,` を削除した結果を `/workspace/answer.txt` に書いてください。",
  "printf '  \"a\",\\n  \"b\",\\n  \"c\",\\n' > $W/list.txt",
  eqs("  \"a\",\\n  \"b\",\\n  \"c\"", "sed のアドレス $ は最終行です。"),
  "sed '$ s/,$//' list.txt > answer.txt", "sed 's/,$//' list.txt > answer.txt",
  ["$ は最終行を表すアドレスです。", "`sed '$ s/,$//' /workspace/list.txt`"])

T(63, "grep-count-files", "文字列を含むファイルの数を数える", 2, 60, ["linux-grep"],
  "`/workspace/logs` 配下で `OutOfMemoryError` を含む **ファイルの数** を `/workspace/answer.txt` に書いてください。",
  "mkdir -p $W/logs; printf 'x\\nOutOfMemoryError\\nOutOfMemoryError\\n' > $W/logs/a.log; printf 'ok\\n' > $W/logs/b.log; printf 'java.lang.OutOfMemoryError: heap\\n' > $W/logs/c.log; printf 'y\\n' > $W/logs/d.log",
  A + '[ "$(tr -d " \\n" < $W/answer.txt)" = 2 ] && ok "grep -l でファイル名を出し、wc -l で数えます（-c は行数）。"\nng "数が違います。"',
  "grep -rl OutOfMemoryError logs | wc -l > answer.txt", "grep -rh OutOfMemoryError logs | wc -l > answer.txt",
  ["一致した行数ではなくファイル数です。", "`grep -rl OutOfMemoryError /workspace/logs | wc -l`"])

T(64, "awk-printf-format", "awk の printf で書式を整える", 3, 90, ["linux-awk-sed"],
  "`/workspace/usage.txt`（`ユーザー バイト数`）を、バイト数を **MB（1048576で割り、小数1桁）** にして `ユーザー 12.3MB` の形式で `/workspace/answer.txt` に書いてください。",
  "printf 'alice 52428800\\nbob 1572864\\ncarol 1073741824\\n' > $W/usage.txt",
  eqs("alice 50.0MB\\nbob 1.5MB\\ncarol 1024.0MB", "awk '{printf \\\"%s %.1fMB\\\\n\\\", $1, $2/1048576}' で書式指定できます。"),
  "awk '{printf \"%s %.1fMB\\n\", $1, $2/1048576}' usage.txt > answer.txt", "awk '{printf \"%s %dMB\\n\", $1, $2/1048576}' usage.txt > answer.txt",
  ["printf の %.1f で小数1桁になります。", "`awk '{printf \"%s %.1fMB\\n\", $1, $2/1048576}' /workspace/usage.txt`"])

T(65, "bc-calc", "シェルで小数の計算をする", 2, 40, ["linux-awk-sed"],
  "ディスク 500GB のうち 387GB を使用しています。**使用率（%）を小数点以下2桁** で計算し、数字だけを `/workspace/answer.txt` に書いてください（例: `12.34`）。",
  "true",
  A + '[ "$(tr -d " \\n" < $W/answer.txt)" = 77.40 ] && ok "bash の $(( )) は整数のみ。小数は bc や awk を使います。"\nng "値が違います。"',
  "echo 'scale=2; 387*100/500' | bc > answer.txt", "echo $((387*100/500)) > answer.txt",
  ["bash の算術展開は整数しか扱えません。", "`echo 'scale=2; 387*100/500' | bc`"])

T(66, "grep-recent-errors", "直近の時間帯のエラーだけを抜き出す", 3, 120, ["linux-grep", "linux-awk-sed"],
  "`/workspace/app.log` の中から **10:00:05 以降（10:00:05 を含む）の ERROR 行** だけを `/workspace/answer.txt` に書き出してください。",
  LOG,
  eq("awk '$2>=\"10:00:05\" && $3==\"ERROR\"' $W/app.log", "時刻の文字列は桁がそろっていれば文字列比較で範囲指定できます。"),
  "awk '$2>=\"10:00:05\" && $3==\"ERROR\"' app.log > answer.txt", "awk '$2>\"10:00:05\" && $3==\"ERROR\"' app.log > answer.txt",
  ["awk で列を文字列比較できます（境界の >= に注意）。", "`awk '$2>=\"10:00:05\" && $3==\"ERROR\"' /workspace/app.log`"])

T(67, "sed-extract-between", "2つの目印の間だけを取り出す", 3, 90, ["linux-awk-sed"],
  "`/workspace/cert.pem` から `-----BEGIN CERTIFICATE-----` と `-----END CERTIFICATE-----` の **行も含めて** その間を `/workspace/answer.txt` に書き出してください（前後の説明文は除く）。",
  "printf 'subject=CN=example\\n-----BEGIN CERTIFICATE-----\\nMIIBszCCAVmgAwIBAgIU\\nAbCdEf0123\\n-----END CERTIFICATE-----\\nnotAfter=2027\\n' > $W/cert.pem",
  eqs("-----BEGIN CERTIFICATE-----\\nMIIBszCCAVmgAwIBAgIU\\nAbCdEf0123\\n-----END CERTIFICATE-----", "sed -n '/BEGIN/,/END/p' でパターン範囲を切り出せます。"),
  "sed -n '/-----BEGIN CERTIFICATE-----/,/-----END CERTIFICATE-----/p' cert.pem > answer.txt", "grep -v '=' cert.pem | head -n 3 > answer.txt",
  ["sed のアドレスは /開始/,/終了/ とパターンでも書けます。", "`sed -n '/BEGIN CERTIFICATE/,/END CERTIFICATE/p' /workspace/cert.pem`"])

T(68, "xargs-parallel-safe", "ファイル一覧を NUL 区切りで安全に処理する", 3, 120, ["linux-find", "linux-awk-sed"],
  "`/workspace/in` 配下の `*.txt`（名前に空白や改行を含むものもある）の **合計行数** を `/workspace/answer.txt` に書いてください。find -print0 と xargs -0 を使う練習です。",
  "mkdir -p $W/in; seq 1 3 > \"$W/in/a b.txt\"; seq 1 4 > $W/in/c.txt; seq 1 5 > \"$W/in/new\nline.txt\"",
  A + '[ "$(tr -d " \\n" < $W/answer.txt)" = 12 ] && ok "-print0 | xargs -0 ならどんなファイル名でも安全です。"\nng "合計が違います。"',
  "find in -name '*.txt' -print0 | xargs -0 cat | wc -l > answer.txt", "{ find in -name '*.txt' | xargs cat 2>/dev/null || true; } | wc -l > answer.txt",
  ["改行入りのファイル名は通常の xargs では壊れます。", "`find /workspace/in -name '*.txt' -print0 | xargs -0 cat | wc -l`"])

T(69, "date-format", "日付を指定の書式で出力する", 2, 40, ["linux-awk-sed"],
  "`date` コマンドで **2026-12-24 の曜日を英語の3文字（例: Mon）** で求め、`/workspace/answer.txt` に書いてください。",
  "true",
  A + '[ "$(tr -d " \\n" < $W/answer.txt)" = Thu ] && ok "date -d 日付 +%a で曜日を出せます（LC_ALL=C で英語）。"\nng "答えが違います。"',
  "LC_ALL=C date -d 2026-12-24 +%a > answer.txt", "LC_ALL=C date -d 2026-12-25 +%a > answer.txt",
  ["date -d で任意の日付、+%a で曜日の略称です。", "`LC_ALL=C date -d 2026-12-24 +%a`"])

T(70, "date-epoch", "UNIX 時刻を日時に変換する", 2, 60, ["linux-awk-sed"],
  "ログに `1767225600` という UNIX 時刻があります。これを **UTC で `YYYY-MM-DD HH:MM:SS`** の形式に変換して `/workspace/answer.txt` に書いてください。",
  "true",
  A + '[ "$(cat $W/answer.txt)" = "2026-01-01 00:00:00" ] && ok "date -u -d @秒 で UNIX 時刻を変換できます。"\nng "答えが違います（UTC にしましたか）。"',
  "date -u -d @1767225600 '+%F %T' > answer.txt", "TZ=Asia/Tokyo date -d @1767225600 '+%F %T' > answer.txt",
  ["@ を付けると UNIX 時刻として解釈されます。-u で UTC。", "`date -u -d @1767225600 '+%F %T'`"])
