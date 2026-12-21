from lib import drill, shell_answer
C = "proc_sys"
def S(num, slug, title, diff, secs, docs, prompt, setup, verify, sol, wrong, hints, **kw):
    drill(C, num, slug, title, diff, secs, docs, prompt, setup, verify, sol, wrong, hints, **kw)
# helpers available in setup scripts
H = r'''mkdir -p $W/bin
mk(){ install -m 0755 /bin/sleep "$W/bin/$1"; chown ubuntu:ubuntu "$W/bin/$1"; }
spawn(){ local n=$1; shift; setsid sudo -u ubuntu "$W/bin/$n" "$@" </dev/null >/dev/null 2>&1 & }
waitp(){ for _ in $(seq 1 50); do pgrep -x "$1" >/dev/null && return 0; sleep 0.1; done; echo "failed to start $1" >&2; return 1; }
'''
A = '[ -f $W/answer.txt ] || ng "/workspace/answer.txt がありません。"\nans=$(tr -d " \\n" < $W/answer.txt)\n'
def gone(name):  # wait until a process is gone (signals are asynchronous)
    return f'for _ in $(seq 1 30); do pgrep -x {name} >/dev/null || break; sleep 0.1; done\n'

S(4, "pgrep-count", "同名プロセスの数を数える", 1, 40, ["ts-ps-top"],
  "`queue-worker` という名前のプロセスがいくつか動いています。**その数** を `/workspace/answer.txt` に書いてください。",
  H + "mk queue-worker; for i in 1 2 3 4; do spawn queue-worker 86400; done; for _ in $(seq 1 50); do [ \"$(pgrep -cx queue-worker)\" = 4 ] && break; sleep 0.1; done",
  A + '[ "$ans" = "$(pgrep -cx queue-worker)" ] && ok "pgrep -c で一致するプロセス数を数えられます。"\nng "数が違います。"',
  "pgrep -cx queue-worker > answer.txt", "pgrep -cx queue-worke > answer.txt || echo 0 > answer.txt",
  ["pgrep -x は名前の完全一致、-c で数だけ出します。", "`pgrep -cx queue-worker > /workspace/answer.txt`"])

S(5, "kill-term-all", "同名プロセスをまとめて停止する", 1, 40, ["ts-ps-top"],
  "`stale-cron` という名前のプロセスが複数残っています。**すべて** 停止してください（`keep-alive` は止めない）。",
  H + "mk stale-cron; mk keep-alive; spawn stale-cron 86400; spawn stale-cron 86400; spawn stale-cron 86400; spawn keep-alive 86400; waitp stale-cron; waitp keep-alive; sleep 0.3",
  gone("stale-cron") + 'pgrep -x stale-cron >/dev/null && ng "stale-cron がまだ動いています。"\npgrep -x keep-alive >/dev/null || ng "keep-alive まで止めてしまいました。"\nok "pkill -x 名前 で同名プロセスをまとめて止められます。"',
  "pkill -x stale-cron", "kill $(pgrep -x stale-cron | head -n1)",
  ["pkill は名前でプロセスを止めます。", "`pkill -x stale-cron`"])

S(6, "kill-9-ignore-term", "TERM を無視するプロセスを強制終了する", 2, 60, ["ts-ps-top"],
  "`stubborn-job` は SIGTERM を無視するよう作られています。**このプロセスを確実に停止** してください。",
  H + "mk stubborn-job; setsid sudo -u ubuntu bash -c 'trap \"\" TERM; exec -a stubborn-job /workspace/bin/stubborn-job 86400' </dev/null >/dev/null 2>&1 & waitp stubborn-job",
  gone("stubborn-job") + 'pgrep -x stubborn-job >/dev/null && ng "stubborn-job がまだ動いています（SIGTERM は無視されます）。"\nok "kill -9（SIGKILL）は捕捉できない最終手段です。まず TERM、だめなら KILL の順で。"',
  "pkill -KILL -x stubborn-job", "pkill -TERM -x stubborn-job",
  ["SIGTERM を無視するプロセスには、捕捉できないシグナルを送ります。", "`pkill -9 -x stubborn-job`（kill -9 PID）"])

S(7, "kill-hup-reload", "SIGHUP で設定の再読み込みを指示する", 2, 60, ["ts-ps-top"],
  "`config-daemon` は **SIGHUP を受け取ると設定を再読み込み** し、`/workspace/reload.log` に `reloaded` と書きます。プロセスを止めずに再読み込みさせてください。",
  H + "cat > $W/bin/config-daemon <<'EOF'\n#!/bin/bash\ntrap 'echo reloaded >> /workspace/reload.log' HUP\nwhile :; do sleep 1 & wait $!; done\nEOF\nchmod 755 $W/bin/config-daemon; chown ubuntu:ubuntu $W/bin/config-daemon; setsid sudo -u ubuntu $W/bin/config-daemon </dev/null >/dev/null 2>&1 & waitp config-daemon; sleep 0.3",
  'for _ in $(seq 1 30); do grep -q reloaded $W/reload.log 2>/dev/null && break; sleep 0.1; done\ngrep -q reloaded $W/reload.log 2>/dev/null || ng "reload.log に reloaded がありません。"\npgrep -x config-daemon >/dev/null || ng "プロセスが止まっています（HUP 以外を送りましたか）。"\nok "多くのデーモンは SIGHUP で設定を再読み込みします（nginx -s reload など）。"',
  "pkill -HUP -x config-daemon", "pkill -TERM -x config-daemon",
  ["kill -HUP PID でハングアップシグナルを送ります。", "`pkill -HUP -x config-daemon`"])

S(8, "ps-ppid", "親プロセスの PID を調べる", 2, 60, ["ts-ps-top"],
  "`child-task` というプロセスの **親プロセスの PID** を `/workspace/answer.txt` に書いてください。",
  H + "mk child-task; setsid sudo -u ubuntu bash -c '/workspace/bin/child-task 86400 & wait' </dev/null >/dev/null 2>&1 & waitp child-task",
  A + 'exp=$(ps -o ppid= -p "$(pgrep -x child-task)" | tr -d " "); [ "$ans" = "$exp" ] && ok "ps -o ppid= -p PID で親 PID を取り出せます。"\nng "PID が違います。"',
  "ps -o ppid= -p \"$(pgrep -x child-task)\" | tr -d ' ' > answer.txt", "pgrep -x child-task > answer.txt",
  ["ps -o で表示する項目を選べます。", "`ps -o ppid= -p $(pgrep -x child-task)`"])

S(9, "ps-sort-mem", "メモリを最も使っているプロセスを調べる", 2, 60, ["ts-ps-top"],
  "このコンテナで **物理メモリ（RSS）を最も多く使っているプロセスのコマンド名** を `/workspace/answer.txt` に書いてください。",
  H + "setsid sudo -u ubuntu bash -c 'exec -a mem-hog python3 -c 1' 2>/dev/null || true\ncat > $W/bin/mem-hog <<'EOF'\n#!/bin/bash\nx=$(head -c 40000000 /dev/zero | tr '\\0' a); sleep 86400\nEOF\nchmod 755 $W/bin/mem-hog; chown ubuntu:ubuntu $W/bin/mem-hog; setsid sudo -u ubuntu $W/bin/mem-hog </dev/null >/dev/null 2>&1 &\nfor _ in $(seq 1 100); do top=$(ps -eo comm --sort=-rss --no-headers | head -n1); [ \"$top\" = mem-hog ] && break; sleep 0.1; done",
  A + 'exp=$(ps -eo comm --sort=-rss --no-headers | head -n1); [ "$ans" = "$exp" ] && ok "ps --sort=-rss で使用メモリの多い順に並べられます。"\nng "答えが違います（RSS が最大のプロセスは何ですか）。"',
  "ps -eo comm --sort=-rss --no-headers | head -n1 > answer.txt", "ps -eo comm --sort=rss --no-headers | head -n1 > answer.txt",
  ["ps -eo で列を選び、--sort=-rss で降順に並べます。", "`ps -eo comm --sort=-rss | head -n 2`"])

S(10, "renice-lower", "バッチ処理の優先度を下げる", 2, 60, ["ts-ps-top"],
  "`batch-report` の CPU 優先度を下げて他の処理に譲りたい。**nice 値を 10** にしてください（動いたままで変更する）。",
  H + "mk batch-report; spawn batch-report 86400; waitp batch-report",
  'n=$(ps -o ni= -p "$(pgrep -x batch-report)" | tr -d " "); [ "$n" = 10 ] && ok "renice -n 10 -p PID で実行中のプロセスの優先度を下げられます。"\nng "nice 値が $n です。"',
  "renice -n 10 -p \"$(pgrep -x batch-report)\" >/dev/null", "renice -n 5 -p \"$(pgrep -x batch-report)\" >/dev/null",
  ["nice 値が大きいほど優先度は低くなります。", "`renice -n 10 -p $(pgrep -x batch-report)`"])

S(11, "nice-start", "低い優先度でコマンドを起動する", 1, 40, ["ts-ps-top"],
  "`/workspace/bin/compress-job` を **nice 値 15** で、引数 `86400` を付けてバックグラウンド起動してください（端末を閉じても止まらないよう nohup も付けると良い）。",
  H + "mk compress-job",
  'for _ in $(seq 1 30); do pgrep -x compress-job >/dev/null && break; sleep 0.1; done\np=$(pgrep -x compress-job | head -n1); [ -n "$p" ] || ng "compress-job が動いていません。"\n[ "$(ps -o ni= -p $p | tr -d " ")" = 15 ] && ok "nice -n 15 コマンド で最初から低い優先度で起動できます。"\nng "nice 値が 15 ではありません。"',
  "nohup nice -n 15 ./bin/compress-job 86400 >/dev/null 2>&1 &", "nohup ./bin/compress-job 86400 >/dev/null 2>&1 &",
  ["nice -n 値 コマンド で起動します。", "`nohup nice -n 15 /workspace/bin/compress-job 86400 &`"])

S(12, "proc-cmdline", "プロセスの起動引数を調べる", 2, 60, ["ts-ps-top"],
  "`api-server` プロセスは `--port` オプション付きで起動されています。**その番号** を `/workspace/answer.txt` に書いてください。",
  H + "cat > $W/bin/api-server <<'EOF'\n#!/bin/bash\nsleep 86400\nEOF\nchmod 755 $W/bin/api-server; chown ubuntu:ubuntu $W/bin/api-server; setsid sudo -u ubuntu $W/bin/api-server --env prod --port 7443 --workers 4 </dev/null >/dev/null 2>&1 & waitp api-server",
  A + '[ "$ans" = 7443 ] && ok "ps -o args や /proc/PID/cmdline で起動引数を確認できます。"\nng "番号が違います。"',
  "ps -o args= -p \"$(pgrep -x api-server)\" | grep -oE -- '--port [0-9]+' | awk '{print $2}' > answer.txt", "echo 4 > answer.txt",
  ["ps -o args= で引数付きのコマンドラインを表示できます。", "`ps -o args= -p $(pgrep -x api-server)`"])

S(13, "proc-environ", "プロセスの環境変数を調べる", 3, 90, ["ts-ps-top"],
  "`etl-runner` プロセスに渡された環境変数 `TARGET_DB` の **値** を `/workspace/answer.txt` に書いてください。",
  H + "mk etl-runner; setsid sudo -u ubuntu env TARGET_DB=warehouse_prod RETRY=3 $W/bin/etl-runner 86400 </dev/null >/dev/null 2>&1 & waitp etl-runner",
  A + '[ "$ans" = warehouse_prod ] && ok "/proc/PID/environ は NUL 区切りなので tr \\"\\\\0\\" \\"\\\\n\\" で読みます。"\nng "値が違います。"',
  "tr '\\0' '\\n' < /proc/$(pgrep -x etl-runner)/environ | sed -n 's/^TARGET_DB=//p' > answer.txt", "echo \"${TARGET_DB:-unknown}\" > answer.txt",
  ["/proc/PID/environ にプロセスの環境変数があります。", "`tr '\\0' '\\n' < /proc/$(pgrep -x etl-runner)/environ | grep TARGET_DB`"])

S(14, "proc-cwd", "プロセスのカレントディレクトリを調べる", 2, 60, ["ts-ps-top"],
  "`report-gen` プロセスが **どのディレクトリで動いているか**（カレントディレクトリの絶対パス）を `/workspace/answer.txt` に書いてください。",
  H + "mk report-gen; mkdir -p $W/jobs/2026-12/monthly; chown -R ubuntu:ubuntu $W/jobs; setsid sudo -u ubuntu bash -c 'cd /workspace/jobs/2026-12/monthly && exec /workspace/bin/report-gen 86400' </dev/null >/dev/null 2>&1 & waitp report-gen",
  A + '[ "$ans" = /workspace/jobs/2026-12/monthly ] && ok "readlink /proc/PID/cwd や pwdx PID で確認できます。"\nng "パスが違います。"',
  "readlink /proc/$(pgrep -x report-gen)/cwd > answer.txt", "pwd > answer.txt",
  ["/proc/PID/cwd はシンボリックリンクです。", "`readlink /proc/$(pgrep -x report-gen)/cwd`"])

S(15, "lsof-open-file", "ファイルを開いているプロセスを特定する", 2, 60, ["ts-ss-lsof"],
  "`/workspace/data/lock.db` を開いたままにしているプロセスがあり、ファイルを移動できません。**そのプロセスの PID** を `/workspace/answer.txt` に書いてください。",
  H + "mk db-holder; mk other-job; mkdir -p $W/data; echo db > $W/data/lock.db; chown -R ubuntu:ubuntu $W/data; setsid sudo -u ubuntu bash -c 'exec 7<>/workspace/data/lock.db; exec /workspace/bin/db-holder 86400' </dev/null >/dev/null 2>&1 & spawn other-job 86400; waitp db-holder; waitp other-job",
  A + '[ "$ans" = "$(pgrep -x db-holder)" ] && ok "lsof ファイル名 や fuser でファイルを開いているプロセスを調べられます。"\nng "PID が違います。"',
  "lsof -t /workspace/data/lock.db > answer.txt", "pgrep -x other-job > answer.txt",
  ["lsof にファイル名を渡すと、開いているプロセスが分かります。", "`lsof -t /workspace/data/lock.db`"])

S(16, "ss-listen-port", "待ち受けているポート番号を調べる", 2, 60, ["ts-ss-lsof"],
  "このコンテナ内で TCP ポートを待ち受けているプロセスが1つあります。**そのポート番号** を `/workspace/answer.txt` に書いてください。",
  H + "setsid sudo -u ubuntu nc -lk 127.0.0.1 18765 </dev/null >/dev/null 2>&1 & for _ in $(seq 1 50); do ss -ltn | grep -q ':18765 ' && break; sleep 0.1; done",
  A + '[ "$ans" = 18765 ] && ok "ss -ltn（l=listen, t=tcp, n=数値表示）で待ち受けポートを確認できます。"\nng "番号が違います。"',
  "ss -ltnH | awk '{print $4}' | awk -F: '{print $NF}' | head -n1 > answer.txt", "echo 80 > answer.txt",
  ["ss の -l は待ち受け中のソケットを表示します。", "`ss -ltn`"])

S(17, "ss-port-owner", "ポートを使っているプロセスを特定する", 3, 90, ["ts-ss-lsof"],
  "TCP 9000 番ポートを誰かが使っていて、アプリが起動できません。**9000 番を待ち受けているプロセスの PID** を `/workspace/answer.txt` に書いてください。",
  H + "setsid sudo -u ubuntu nc -lk 127.0.0.1 9000 </dev/null >/dev/null 2>&1 & setsid sudo -u ubuntu nc -lk 127.0.0.1 9001 </dev/null >/dev/null 2>&1 & for _ in $(seq 1 50); do ss -ltn | grep -q ':9000 ' && ss -ltn | grep -q ':9001 ' && break; sleep 0.1; done",
  A + 'exp=$(sudo -u ubuntu ss -ltnpH "sport = :9000" | grep -o "pid=[0-9]*" | head -n1 | cut -d= -f2); [ -n "$exp" ] && [ "$ans" = "$exp" ] && ok "ss -ltnp や lsof -i :9000 でポートの所有プロセスを調べられます。"\nng "PID が違います。"',
  "ss -ltnpH 'sport = :9000' | grep -o 'pid=[0-9]*' | head -n1 | cut -d= -f2 > answer.txt", "ss -ltnpH 'sport = :9001' | grep -o 'pid=[0-9]*' | head -n1 | cut -d= -f2 > answer.txt",
  ["lsof -i :ポート で使用中のプロセスが分かります。", "`lsof -t -iTCP:9000 -sTCP:LISTEN`"])

S(18, "free-available", "利用可能なメモリ量を調べる", 1, 40, ["ts-df-du"],
  "`/proc/meminfo` から **MemAvailable の値（kB の数字だけ）** を `/workspace/answer.txt` に書いてください。",
  "true",
  A + 'exp=$(awk "/^MemAvailable:/{print \\$2}" /proc/meminfo); [ -n "$ans" ] && [ "$ans" -gt 0 ] 2>/dev/null && d=$(( ans > exp ? ans-exp : exp-ans )) && [ "$d" -lt 65536 ] && ok "free の available 列も同じ値を元にしています（free より実態に近い指標です）。"\nng "値が違います。"',
  "awk '/^MemAvailable:/{print $2}' /proc/meminfo > answer.txt", "awk '/^MemTotal:/{print $2}' /proc/meminfo > answer.txt",
  ["/proc/meminfo の MemAvailable 行です。", "`awk '/^MemAvailable:/{print $2}' /proc/meminfo`"])

S(19, "df-mount-of-path", "パスがどのマウントにあるか調べる", 2, 60, ["ts-df-du"],
  "`/workspace` が載っている **ファイルシステムの種類**（例: ext4, tmpfs）を `/workspace/answer.txt` に書いてください。",
  "true",
  A + '[ "$ans" = "$(df --output=fstype /workspace | tail -n1 | tr -d " ")" ] && ok "df -T や df --output=fstype でファイルシステムの種類が分かります。"\nng "答えが違います。"',
  "df --output=fstype /workspace | tail -n1 | tr -d ' ' > answer.txt", "echo ext4 > answer.txt",
  ["df -T で種類の列が増えます。", "`df -T /workspace`"])

S(20, "df-inode-usage", "inode の使用率を調べる", 2, 60, ["ts-df-du"],
  "`/workspace` のファイルシステムの **inode 使用率（%の数字だけ）** を `/workspace/answer.txt` に書いてください。",
  "mkdir -p $W/many; for i in $(seq 1 300); do : > $W/many/f$i; done",
  A + 'exp=$(df --output=ipcent /workspace | tail -n1 | tr -dc 0-9); [ "$ans" = "$exp" ] && ok "df -i で inode の使用状況が分かります（容量が空いていても inode 枯渇で書けないことがあります）。"\nng "値が違います（df -i で確認）。"',
  "df --output=ipcent /workspace | tail -n1 | tr -dc 0-9 > answer.txt", "df --output=pcent /workspace | tail -n1 | tr -dc 0-9 > answer.txt",
  ["df に inode を表示するオプションがあります。", "`df -i /workspace`"])

S(21, "uptime-load", "ロードアベレージ（1分）を調べる", 1, 40, ["ts-ps-top"],
  "`/proc/loadavg` から **直近1分のロードアベレージ** を `/workspace/answer.txt` に書いてください。",
  "true",
  A + 'grep -Eq "^[0-9]+\\.[0-9]{2}$" <<<"$ans" || ng "ロードアベレージの形式（例: 0.42）ではありません。"\nexp=$(cut -d" " -f1 /proc/loadavg); awk -v a="$ans" -v e="$exp" "BEGIN{d=a-e; if(d<0)d=-d; exit !(d<=0.5)}" && ok "uptime や /proc/loadavg の最初の数字が1分平均です。"\nng "値が違います。"',
  "cut -d' ' -f1 /proc/loadavg > answer.txt", "cut -d' ' -f4 /proc/loadavg > answer.txt",
  ["/proc/loadavg の1列目です。", "`cut -d' ' -f1 /proc/loadavg`（uptime でも可）"])

S(22, "nproc", "CPU コア数を調べる", 1, 30, ["ts-ps-top"],
  "このコンテナで使える **CPU 数** を `/workspace/answer.txt` に書いてください（`nproc` の値）。",
  "true",
  A + '[ "$ans" = "$(nproc)" ] && ok "nproc はプロセスが使える CPU 数を返します（ロードアベレージの目安に）。"\nng "値が違います。"',
  "nproc > answer.txt", "echo 0 > answer.txt",
  ["CPU 数を返すコマンドがあります。", "`nproc`"])

S(23, "timeout-cmd", "時間制限付きでコマンドを実行する", 2, 60, ["ts-ps-top"],
  "`/workspace/bin/slow-check` は終わらないことがあるコマンドです。**最大2秒で打ち切るように** 実行し、その **終了コード** を `/workspace/answer.txt` に書いてください。",
  H + "mk slow-check",
  A + '[ "$ans" = 124 ] && ok "timeout は時間切れのとき終了コード 124 を返します。"\nng "終了コードが違います（timeout を使いましたか）。"',
  "rc=0; timeout 2 ./bin/slow-check 30 || rc=$?; echo $rc > answer.txt", "rc=0; ./bin/slow-check 1 || rc=$?; echo $rc > answer.txt",
  ["timeout 秒数 コマンド で打ち切れます。", "`timeout 2 /workspace/bin/slow-check 30; echo $?`"])

S(24, "exit-code", "直前のコマンドの終了コードを記録する", 1, 30, ["ts-ps-top"],
  "`grep -q never-match /etc/hostname` を実行し、**その終了コード** を `/workspace/answer.txt` に書いてください。",
  "true",
  A + '[ "$ans" = 1 ] && ok "\\$? は直前のコマンドの終了コード。grep は一致なしで 1、エラーで 2 です。"\nng "値が違います。"',
  "rc=0; grep -q never-match /etc/hostname || rc=$?; echo $rc > answer.txt", "grep -q never-match /etc/hostname || true; echo $? > answer.txt",
  ["$? で直前の終了コードを参照します。", "`grep -q never-match /etc/hostname; echo $? > /workspace/answer.txt`"])

S(25, "background-job-pid", "バックグラウンドジョブの PID を記録する", 2, 60, ["ts-ps-top"],
  "`/workspace/bin/sync-job 86400` をバックグラウンドで起動し、**その PID** を `/workspace/sync-job.pid` に書いてください（後で止めるときに使う定番の方法）。",
  H + "mk sync-job",
  'p=$(tr -d " \\n" < $W/sync-job.pid 2>/dev/null || true); [ -n "$p" ] || ng "sync-job.pid がありません。"\n[ "$(cat /proc/$p/comm 2>/dev/null)" = sync-job ] && ok "\\$! は直前にバックグラウンドで起動したプロセスの PID です。"\nng "PID $p は sync-job ではありません。"',
  "nohup ./bin/sync-job 86400 >/dev/null 2>&1 & echo $! > sync-job.pid", "nohup ./bin/sync-job 86400 >/dev/null 2>&1 & echo $$ > sync-job.pid",
  ["$! で直前のバックグラウンドジョブの PID が取れます。", "`/workspace/bin/sync-job 86400 & echo $! > /workspace/sync-job.pid`"])

S(26, "kill-from-pidfile", "PID ファイルを使ってプロセスを止める", 1, 40, ["ts-ps-top"],
  "`/workspace/run/worker.pid` に動作中のワーカーの PID が書かれています。**その PID のプロセスだけ** を停止してください。",
  H + "mk worker; mk worker2; spawn worker 86400; spawn worker2 86400; waitp worker; waitp worker2; mkdir -p $W/run; pgrep -x worker > $W/run/worker.pid",
  gone("worker") + 'pgrep -x worker >/dev/null && ng "worker がまだ動いています。"\npgrep -x worker2 >/dev/null || ng "関係ない worker2 まで止めました。"\nok "kill $(cat pidfile) はデーモン停止の定番です。"',
  "kill \"$(cat run/worker.pid)\"", "pkill -x worker2",
  ["PID ファイルの中身を kill に渡します。", "`kill $(cat /workspace/run/worker.pid)`"])

S(27, "zombie-parent", "ゾンビプロセスの親を特定する", 3, 120, ["ts-ps-top"],
  "ゾンビ（状態 Z）プロセスが残っています。ゾンビは kill できないので **親プロセスの PID** を調べて `/workspace/answer.txt` に書いてください。",
  H + "cat > $W/bin/bad-parent <<'EOF'\n#!/bin/bash\n( exit 0 ) &\nexec sleep 86400\nEOF\nchmod 755 $W/bin/bad-parent; chown ubuntu:ubuntu $W/bin/bad-parent; setsid sudo -u ubuntu $W/bin/bad-parent </dev/null >/dev/null 2>&1 & for _ in $(seq 1 50); do ps -eo stat= | grep -q '^Z' && break; sleep 0.1; done",
  A + 'exp=$(ps -eo stat=,ppid= | awk "\\$1 ~ /^Z/ {print \\$2; exit}"); [ -n "$exp" ] && [ "$ans" = "$exp" ] && ok "ゾンビは親が wait しないと消えません。親を直すか止めます。"\nng "PID が違います。"',
  "ps -eo stat=,ppid= | awk '$1 ~ /^Z/ {print $2; exit}' > answer.txt", "ps -eo stat=,pid= | awk '$1 ~ /^Z/ {print $2; exit}' > answer.txt",
  ["ps -eo stat,pid,ppid,comm で状態と親 PID を並べて見ます。", "`ps -eo stat=,ppid= | awk '$1 ~ /^Z/ {print $2}'`"])

S(28, "pstree-children", "子プロセスの数を数える", 2, 60, ["ts-ps-top"],
  "`pool-master` プロセスの **直接の子プロセスの数** を `/workspace/answer.txt` に書いてください。",
  H + "cat > $W/bin/pool-master <<'EOF'\n#!/bin/bash\nfor i in 1 2 3 4 5; do sleep 86400 & done\nwait\nEOF\nchmod 755 $W/bin/pool-master; chown ubuntu:ubuntu $W/bin/pool-master; setsid sudo -u ubuntu $W/bin/pool-master </dev/null >/dev/null 2>&1 & waitp pool-master; for _ in $(seq 1 50); do [ \"$(pgrep -cP $(pgrep -x pool-master))\" = 5 ] && break; sleep 0.1; done",
  A + '[ "$ans" = "$(pgrep -cP "$(pgrep -x pool-master)")" ] && ok "pgrep -P 親PID で子プロセスを探せます（pstree -p でも可）。"\nng "数が違います。"',
  "pgrep -cP \"$(pgrep -x pool-master)\" > answer.txt", "pgrep -c sleep > answer.txt",
  ["pgrep -P で親 PID を指定できます。", "`pgrep -cP $(pgrep -x pool-master)`"])

S(29, "kill-process-group", "親子まとめてプロセスグループを止める", 3, 120, ["ts-ps-top"],
  "`pipeline-run` とその子プロセス（`stage-a`, `stage-b`）が動いています。**プロセスグループごと** すべて停止してください。",
  H + "mk stage-a; mk stage-b; cat > $W/bin/pipeline-run <<'EOF'\n#!/bin/bash\n/workspace/bin/stage-a 86400 &\n/workspace/bin/stage-b 86400 &\nwait\nEOF\nchmod 755 $W/bin/pipeline-run; chown ubuntu:ubuntu $W/bin/pipeline-run; setsid sudo -u ubuntu $W/bin/pipeline-run </dev/null >/dev/null 2>&1 & waitp stage-a; waitp stage-b",
  gone("stage-b") + 'for n in pipeline-run stage-a stage-b; do pgrep -x $n >/dev/null && ng "$n がまだ動いています。"; done\nok "kill -- -PGID でプロセスグループ全体にシグナルを送れます。"',
  "pg=$(ps -o pgid= -p \"$(pgrep -x pipeline-run)\" | tr -d ' '); kill -TERM -- -\"$pg\"", "pkill -x pipeline-run",
  ["親だけ止めても子は残ります。ps -o pgid でグループ ID を調べます。", "`kill -- -$(ps -o pgid= -p $(pgrep -x pipeline-run) | tr -d ' ')`"])

S(30, "ulimit-nofile", "オープンできるファイル数の上限を調べる", 2, 60, ["ts-ps-top"],
  "このシェルの **オープンファイル数のソフトリミット** を `/workspace/answer.txt` に書いてください。",
  "true",
  A + 'exp=$(sudo -u ubuntu bash -c "ulimit -Sn"); [ "$ans" = "$exp" ] && ok "ulimit -n（-Sn / -Hn）で確認、Too many open files の調査で使います。"\nng "値が違います。"',
  "ulimit -Sn > answer.txt", "ulimit -Su > answer.txt",
  ["ulimit -n がファイル数の上限です。", "`ulimit -Sn`"])

S(31, "proc-fd-count", "プロセスが開いているファイル数を数える", 2, 90, ["ts-ss-lsof"],
  "`fd-leaker` プロセスが **開いているファイルディスクリプタの数** を `/workspace/answer.txt` に書いてください（/proc/PID/fd のエントリ数）。",
  H + "mk fd-leaker; setsid sudo -u ubuntu bash -c 'for i in 3 4 5 6 7 8 9; do eval \"exec $i</etc/hostname\"; done; exec /workspace/bin/fd-leaker 86400' </dev/null >/dev/null 2>&1 & waitp fd-leaker; sleep 0.2",
  A + '[ "$ans" = "$(ls /proc/$(pgrep -x fd-leaker)/fd | wc -l)" ] && ok "ls /proc/PID/fd | wc -l でファイルディスクリプタのリークを調べられます。"\nng "数が違います。"',
  "ls /proc/$(pgrep -x fd-leaker)/fd | wc -l > answer.txt", "lsof -p $(pgrep -x fd-leaker) 2>/dev/null | wc -l > answer.txt",
  ["/proc/PID/fd にディスクリプタが並んでいます。", "`ls /proc/$(pgrep -x fd-leaker)/fd | wc -l`"])

S(32, "process-state", "プロセスの状態を調べる", 2, 60, ["ts-ps-top"],
  "`paused-job` は SIGSTOP で一時停止されています。**再開（SIGCONT）** させてください。",
  H + "mk paused-job; spawn paused-job 86400; waitp paused-job; kill -STOP $(pgrep -x paused-job)",
  'p=$(pgrep -x paused-job); [ -n "$p" ] || ng "paused-job が終了しています（止めずに再開させてください）。"\nfor _ in $(seq 1 30); do s=$(ps -o stat= -p $p); case "$s" in T*) sleep 0.1;; *) break;; esac; done\ncase "$s" in T*) ng "まだ停止状態（T）です。";; esac\nok "ps の STAT が T なら停止中。kill -CONT で再開できます（fg/bg と同じ仕組み）。"',
  "kill -CONT \"$(pgrep -x paused-job)\"", "kill -STOP \"$(pgrep -x paused-job)\"",
  ["ps -o stat で状態を見ると T（stopped）です。", "`kill -CONT $(pgrep -x paused-job)`"])

S(33, "oldest-process", "最も長く動いているプロセスを調べる", 3, 90, ["ts-ps-top"],
  "`worker-a`〜`worker-c` のうち、**最も長く動いている** プロセスの名前を `/workspace/answer.txt` に書いてください。",
  H + "mk worker-a; mk worker-b; mk worker-c; spawn worker-b 86400; sleep 1.1; spawn worker-c 86400; sleep 1.1; spawn worker-a 86400; waitp worker-a",
  A + '[ "$ans" = worker-b ] && ok "ps -o etimes（経過秒）や --sort=start_time で起動順が分かります。"\nng "答えが違います。"',
  "ps -o comm=,etimes= -C worker-a,worker-b,worker-c | sort -k2,2n | tail -n1 | awk '{print $1}' > answer.txt", "ps -o comm=,etimes= -C worker-a,worker-b,worker-c | sort -k2,2n | head -n1 | awk '{print $1}' > answer.txt",
  ["ps -o etimes で起動からの経過秒数を表示できます。", "`ps -o comm,etimes -C worker-a,worker-b,worker-c`"])

S(34, "kill-by-user", "特定ユーザーのプロセスだけを止める", 2, 60, ["ts-ps-top"],
  "ユーザー `nobody` で動いている `guest-task` プロセスを **すべて** 止めてください（ubuntu の `guest-task` は止めない）。",
  H + "mk guest-task; setsid sudo -u nobody $W/bin/guest-task 86400 </dev/null >/dev/null 2>&1 & setsid sudo -u nobody $W/bin/guest-task 86400 </dev/null >/dev/null 2>&1 & spawn guest-task 86400; for _ in $(seq 1 50); do [ \"$(pgrep -cx guest-task)\" = 3 ] && break; sleep 0.1; done",
  'for _ in $(seq 1 30); do pgrep -u nobody -x guest-task >/dev/null || break; sleep 0.1; done\npgrep -u nobody -x guest-task >/dev/null && ng "nobody の guest-task が残っています。"\npgrep -u ubuntu -x guest-task >/dev/null || ng "ubuntu の guest-task まで止めました。"\nok "pkill -u ユーザー -x 名前 でユーザーを絞って止められます。"',
  "sudo pkill -u nobody -x guest-task", "sudo pkill -x guest-task",
  ["pkill には実行ユーザーを指定する -u があります。", "`sudo pkill -u nobody -x guest-task`"])

S(35, "tar-incremental-files", "バックアップ対象の合計サイズを見積もる", 2, 60, ["ts-df-du"],
  "`/workspace/backup-src` 配下の **`*.log` を除いた** ファイルの合計サイズを `du -c --exclude` で求め、合計の **KiB 数** を `/workspace/answer.txt` に書いてください。",
  "mkdir -p $W/backup-src/db; head -c 204800 /dev/zero > $W/backup-src/db/a.dat; head -c 102400 /dev/zero > $W/backup-src/b.dat; head -c 512000 /dev/zero > $W/backup-src/app.log",
  A + 'exp=$(du -sk --exclude="*.log" $W/backup-src | awk "{print \\$1}"); [ "$ans" = "$exp" ] && ok "du --exclude でバックアップ対象外を除いた容量を見積もれます。"\nng "値が違います（期待 $exp）。"',
  "du -sk --exclude='*.log' backup-src | awk '{print $1}' > answer.txt", "du -sk backup-src | awk '{print $1}' > answer.txt",
  ["du にも除外オプションがあります。", "`du -sk --exclude='*.log' /workspace/backup-src`"],
  answer=shell_answer("du -ck --exclude='*.log' backup-src | awk 'END {print $1}' > answer.txt"))

S(36, "ip-addr-lo", "ループバックの IP アドレスを調べる", 1, 40, ["ts-net-diag"],
  "`ip` コマンドで **lo インターフェースの IPv4 アドレス**（`/8` などのプレフィックスは除く）を `/workspace/answer.txt` に書いてください。",
  "true",
  A + '[ "$ans" = 127.0.0.1 ] && ok "ip -4 addr show dev lo でインターフェースのアドレスを確認できます。"\nng "答えが違います。"',
  "ip -4 -o addr show dev lo | awk '{print $4}' | cut -d/ -f1 > answer.txt", "ip -4 -o addr show dev lo | awk '{print $4}' > answer.txt",
  ["ip -4 addr show dev lo を見ます。", "`ip -4 -o addr show dev lo | awk '{print $4}'`"])

S(37, "ip-route-default", "経路表を確認する", 2, 60, ["ts-net-diag"],
  "このコンテナは外部ネットワークに出られません。`ip route` の出力に **default（デフォルトゲートウェイ）の行があるかどうか** を調べ、あれば `yes`、なければ `no` と `/workspace/answer.txt` に書いてください。",
  "true",
  A + 'exp=no; ip route | grep -q "^default" && exp=yes; [ "$ans" = "$exp" ] && ok "ip route で経路、default 行が外への出口です。疎通調査の第一歩です。"\nng "答えが違います。"',
  "if ip route | grep -q '^default'; then echo yes; else echo no; fi > answer.txt", "echo yes > answer.txt",
  ["`ip route` を実行して default の行を探します。", "`ip route | grep default`"])

S(38, "nc-port-check", "ポートが開いているか確認する", 2, 60, ["ts-net-diag"],
  "127.0.0.1 の 6379 番と 6380 番のうち、**接続を受け付けるポート番号** を `/workspace/answer.txt` に書いてください。",
  H + "setsid sudo -u ubuntu nc -lk 127.0.0.1 6380 </dev/null >/dev/null 2>&1 & for _ in $(seq 1 50); do ss -ltn | grep -q ':6380 ' && break; sleep 0.1; done",
  A + '[ "$ans" = 6380 ] && ok "nc -z ホスト ポート で接続できるかだけを確認できます。"\nng "答えが違います。"',
  "for p in 6379 6380; do nc -z -w1 127.0.0.1 $p && echo $p; done > answer.txt", "echo 6379 > answer.txt",
  ["nc -z は接続確認だけをします。", "`nc -zv 127.0.0.1 6379; nc -zv 127.0.0.1 6380`"])

S(39, "env-export", "環境変数を子プロセスに渡す", 1, 40, ["ts-ps-top"],
  "環境変数 `APP_ENV=staging` を **export した上で** `/workspace/show-env.sh` を実行し、出力を `/workspace/answer.txt` に保存してください。",
  "printf '#!/bin/bash\\necho \"env=${APP_ENV:-unset}\"\\n' > $W/show-env.sh; chmod +x $W/show-env.sh",
  A + '[ "$(cat $W/answer.txt)" = env=staging ] && ok "export した変数（または VAR=値 cmd）だけが子プロセスに渡ります。"\nng "子プロセスに APP_ENV が渡っていません。"',
  "export APP_ENV=staging && ./show-env.sh > answer.txt", "APP_ENV=staging; ./show-env.sh > answer.txt",
  ["シェル変数は export しないと子プロセスに見えません。", "`export APP_ENV=staging; /workspace/show-env.sh > /workspace/answer.txt`"])

S(40, "which-path", "コマンドの実体の場所を調べる", 1, 30, ["ts-ps-top"],
  "コマンド `rsync` の **実行ファイルの絶対パス** を `/workspace/answer.txt` に書いてください。",
  "true",
  A + '[ "$ans" = "$(command -v rsync)" ] && ok "command -v / which / type でコマンドの場所が分かります。"\nng "パスが違います。"',
  "command -v rsync > answer.txt", "echo /bin/rsync > answer.txt",
  ["PATH から探して場所を教えてくれるコマンドがあります。", "`command -v rsync`"])

S(41, "path-prepend", "PATH に自作ツールのディレクトリを追加する", 2, 60, ["ts-ps-top"],
  "`/workspace/tools/hello` を **フルパスを書かずに** `hello` だけで実行できるよう PATH の先頭に `/workspace/tools` を追加し、`hello` の出力を `/workspace/answer.txt` に保存してください。",
  "mkdir -p $W/tools; printf '#!/bin/sh\\necho hello-from-tools\\n' > $W/tools/hello; chmod +x $W/tools/hello",
  A + '[ "$(cat $W/answer.txt)" = hello-from-tools ] && ok "PATH=\\"/workspace/tools:\\$PATH\\" のように先頭に足すと優先されます。"\nng "出力が違います。"',
  "export PATH=\"/workspace/tools:$PATH\" && hello > answer.txt", "echo hello > answer.txt",
  ["PATH はコロン区切りで、先にあるほど優先されます。", "`export PATH=\"/workspace/tools:$PATH\"; hello > /workspace/answer.txt`"])

S(42, "proc-limits-maxproc", "プロセスの制限値を調べる", 3, 90, ["ts-ps-top"],
  "`limited-svc` プロセスの **Max open files のソフトリミット** を `/proc/PID/limits` から調べて `/workspace/answer.txt` に書いてください。",
  H + "mk limited-svc; setsid sudo -u ubuntu bash -c 'ulimit -Sn 321; exec /workspace/bin/limited-svc 86400' </dev/null >/dev/null 2>&1 & waitp limited-svc",
  A + '[ "$ans" = 321 ] && ok "/proc/PID/limits で実行中プロセスの ulimit を確認できます。"\nng "値が違います。"',
  "awk '/^Max open files/{print $4}' /proc/$(pgrep -x limited-svc)/limits > answer.txt", "ulimit -Sn > answer.txt",
  ["/proc/PID/limits を読みます。", "`grep 'Max open files' /proc/$(pgrep -x limited-svc)/limits`"])

S(43, "jobs-wait-all", "複数のバックグラウンド処理の完了を待つ", 2, 60, ["ts-ps-top"],
  "`/workspace/task.sh 1`〜`/workspace/task.sh 3` を **並列（バックグラウンド）で起動し、すべて終わるまで待ってから** `all done` を `/workspace/answer.txt` に書いてください。各タスクは終わると `/workspace/done.N` を作ります。",
  "printf '#!/bin/bash\\nsleep 0.$1\\ntouch /workspace/done.$1\\n' > $W/task.sh; chmod +x $W/task.sh",
  A + 'for i in 1 2 3; do [ -f $W/done.$i ] || ng "done.$i がありません（待たずに書きましたか）。"; done\n[ "$(cat $W/answer.txt)" = "all done" ] || ng "answer.txt の内容が違います。"\n[ "$(stat -c %Y $W/answer.txt)" -ge "$(stat -c %Y $W/done.3)" ] || ng "全タスクの完了前に書き込まれています。"\nok "& で並列起動し、wait で全員の終了を待てます。"',
  "for i in 1 2 3; do ./task.sh $i & done; wait; echo 'all done' > answer.txt", "for i in 1 2; do ./task.sh $i & done; wait; echo 'all done' > answer.txt",
  ["wait は子のバックグラウンドジョブがすべて終わるまで待ちます。", "`for i in 1 2 3; do ./task.sh $i & done; wait; echo 'all done' > answer.txt`"])

S(44, "find-recent-big-growth", "ここ1分で書き込まれたファイルを探す", 2, 90, ["ts-df-du", "linux-find"],
  "ディスクが急に減っています。`/workspace/var` 配下で **直近1分以内に更新された** ファイルのパスを1行ずつ `/workspace/answer.txt` に書いてください。",
  "mkdir -p $W/var/log $W/var/tmp; for f in log/old.log log/app.log tmp/cache.bin tmp/x; do echo d > $W/var/$f; touch -d '1 hour ago' $W/var/$f; done; head -c 100000 /dev/zero > $W/var/log/app.log; head -c 100 /dev/zero > $W/var/tmp/x",
  A + 'got=$(sort $W/answer.txt | tr "\\n" " "); [ "$got" = "/workspace/var/log/app.log /workspace/var/tmp/x " ] && ok "find -mmin -1 で直近1分の更新を探せます（-mtime は日単位）。"\nng "一覧が違います: $got"',
  "find /workspace/var -type f -mmin -1 > answer.txt", "find /workspace/var -type f -mtime -1 > answer.txt",
  ["分単位の条件は -mmin です。", "`find /workspace/var -type f -mmin -1`"],
  answer=shell_answer("find /workspace/var -type f -mmin -1 > answer.txt",
                      "問題を開いてから1分以内に実行します。1分以上たっていたら、環境リセットを押してから実行します。"))

S(45, "watch-file-size", "ファイルの増加速度を確認する", 3, 120, ["ts-df-du"],
  "`/workspace/run/growing.log` には何かが書き込み続けています。**書き込んでいるプロセスの名前** を `/workspace/answer.txt` に書いてください。",
  H + "mkdir -p $W/run; chown ubuntu:ubuntu $W/run; cat > $W/bin/log-spammer <<'EOF'\n#!/bin/bash\nexec >> /workspace/run/growing.log\nwhile :; do echo spam; sleep 0.2; done\nEOF\nchmod 755 $W/bin/log-spammer; chown ubuntu:ubuntu $W/bin/log-spammer; mk idle-proc; spawn idle-proc 86400; setsid sudo -u ubuntu $W/bin/log-spammer </dev/null >/dev/null 2>&1 & waitp log-spammer",
  A + '[ "$ans" = log-spammer ] && ok "lsof ファイル名 で書き込み中のプロセスが分かります。"\nng "答えが違います。"',
  "lsof -Fc /workspace/run/growing.log | sed -n 's/^c//p' | head -n1 > answer.txt", "echo idle-proc > answer.txt",
  ["lsof でファイルを開いているプロセスを調べます。", "`lsof /workspace/run/growing.log`"])

S(46, "signal-list", "シグナル番号を調べる", 1, 30, ["ts-ps-top"],
  "シグナル `SIGTERM` の **番号** を `/workspace/answer.txt` に書いてください（`kill -l` で調べられます）。",
  "true",
  A + '[ "$ans" = 15 ] && ok "TERM=15, KILL=9, HUP=1, INT=2 は覚えておきましょう。"\nng "番号が違います。"',
  "kill -l TERM > answer.txt", "kill -l KILL > answer.txt",
  ["kill -l シグナル名 で番号が分かります。", "`kill -l TERM`"])

S(47, "mem-of-process", "特定プロセスのメモリ使用量を調べる", 2, 60, ["ts-ps-top"],
  "`cache-svc` プロセスの **RSS（KiB の数字だけ）** を `/workspace/answer.txt` に書いてください。",
  H + "cat > $W/bin/cache-svc <<'EOF'\n#!/bin/bash\nx=$(head -c 8000000 /dev/zero | tr '\\0' b); sleep 86400\nEOF\nchmod 755 $W/bin/cache-svc; chown ubuntu:ubuntu $W/bin/cache-svc; setsid sudo -u ubuntu $W/bin/cache-svc </dev/null >/dev/null 2>&1 & waitp cache-svc; sleep 1",
  A + 'p=$(pgrep -x cache-svc); exp=$(ps -o rss= -p $p | tr -d " "); [ -n "$ans" ] && d=$(( ans > exp ? ans-exp : exp-ans )) && [ "$d" -le 2048 ] && ok "ps -o rss= -p PID や /proc/PID/status の VmRSS で確認できます。"\nng "値が違います（期待 約 $exp）。"',
  "ps -o rss= -p \"$(pgrep -x cache-svc)\" | tr -d ' ' > answer.txt", "ps -o vsz= -p \"$(pgrep -x cache-svc)\" | tr -d ' ' > answer.txt",
  ["RSS は実際に使っている物理メモリ、VSZ は仮想メモリです。", "`ps -o rss= -p $(pgrep -x cache-svc)`"])

S(48, "disown-nohup-check", "端末を閉じても動き続けるように起動する", 2, 60, ["ts-ps-top"],
  "`/workspace/bin/long-sync 86400` を、**SIGHUP を受けても止まらないように**（nohup で）バックグラウンド起動してください。",
  H + "mk long-sync",
  'for _ in $(seq 1 30); do pgrep -x long-sync >/dev/null && break; sleep 0.1; done\np=$(pgrep -x long-sync | head -n1); [ -n "$p" ] || ng "long-sync が動いていません。"\nkill -HUP $p; sleep 0.3; [ -d /proc/$p ] && ok "nohup は SIGHUP を無視させます（tmux/screen や systemd-run も選択肢）。"\nng "SIGHUP で止まってしまいました（nohup を付けましたか）。"',
  "nohup ./bin/long-sync 86400 >/dev/null 2>&1 &", "./bin/long-sync 86400 >/dev/null 2>&1 &",
  ["nohup コマンド & で起動します。", "`nohup /workspace/bin/long-sync 86400 >/dev/null 2>&1 &`"])

S(49, "lsof-deleted-size", "削除済みでも消えない容量を調べる", 3, 120, ["ts-ss-lsof", "ts-df-du"],
  "削除されたのにプロセスが開いたままのファイルがあります。そのファイルの **サイズ（バイト）** を `/workspace/answer.txt` に書いてください。",
  H + "mk zombie-writer; sudo -u ubuntu bash -c 'head -c 3145728 /dev/zero > /workspace/ghost.log'; setsid sudo -u ubuntu bash -c 'exec 4</workspace/ghost.log; exec /workspace/bin/zombie-writer 86400' </dev/null >/dev/null 2>&1 & for _ in $(seq 1 50); do p=$(pgrep -x zombie-writer || true); [ -n \"$p\" ] && [ -e /proc/$p/fd/4 ] && break; sleep 0.1; done; rm -f $W/ghost.log",
  A + '[ "$ans" = 3145728 ] && ok "lsof +L1 の SIZE/OFF 列や stat -L /proc/PID/fd/N で削除済みファイルのサイズが分かります。"\nng "値が違います。"',
  "stat -L -c %s /proc/$(pgrep -x zombie-writer)/fd/4 > answer.txt", "du -sb /workspace | awk '{print $1}' > answer.txt",
  ["/proc/PID/fd/ のリンク先に (deleted) と付いたものを探します。", "`lsof -nP +L1` または `stat -L -c %s /proc/PID/fd/N`"],
  answer=shell_answer("lsof -nP +L1 -Fs | sed -n 's/^s//p' > answer.txt",
                      "`+L1` でリンク数が0のファイルを探し、`-Fs` の出力からサイズの行だけを取り出します。"))

S(50, "tar-to-stdout-size", "圧縮後のサイズを一時ファイルなしで調べる", 3, 90, ["linux-tar", "ts-df-du"],
  "`/workspace/data` を gzip 圧縮した tar に固めたときの **サイズ（バイト）** を、アーカイブファイルを作らずに（パイプで wc -c に渡して）求め、`/workspace/answer.txt` に書いてください。",
  "mkdir -p $W/data; seq 1 20000 > $W/data/a.txt; seq 1 5000 > $W/data/b.txt",
  A + 'exp=$(tar -C $W -czf - data | wc -c); d=$(( ans > exp ? ans-exp : exp-ans )); [ "$d" -le 64 ] && [ -z "$(find $W -maxdepth 1 -name \'*.tar*\')" ] && ok "tar -czf - で標準出力に書き出し、wc -c でサイズだけを測れます。"\nng "値が違うか、アーカイブファイルが作られています。"',
  "tar -czf - data | wc -c > answer.txt", "tar -cf - data | wc -c > answer.txt",
  ["ファイル名に - を指定すると標準出力に書き出します。", "`tar -czf - /workspace/data | wc -c`"])
