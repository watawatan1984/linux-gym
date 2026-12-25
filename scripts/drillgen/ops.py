"""サーバー運用の設問（定期実行・設定ファイル・ログ調査・シェルスクリプト）。追加は末尾に。"""
from lib import Series, answer_is

O = Series("ops", 1)
JC, SC, DF = ["ts-journalctl"], ["ts-systemctl"], ["ts-df-du"]
# crontab fragment: $W/crontab must contain exactly one job line equal to $1
# (blanks squeezed), and keep the lines that were there before.
CRON = r'''[ -f $W/crontab ] || ng "crontab がありません。"
norm(){ grep -vE '^[[:space:]]*(#|$)' "$1" | sed -E 's/[[:space:]]+/ /g; s/^ //; s/ $//'; }
'''
def cron(line, msg, keep="0 1 * * * /usr/local/bin/cleanup.sh", alts=()):
    alt = "".join(f'grep -qxF -- "{a}" <(norm $W/crontab) && ok "{msg}"\n' for a in (line, *alts))
    return CRON + f'grep -qxF -- "{keep}" <(norm $W/crontab) || ng "もとからあった行が変わっています。"\n' + alt + 'ng "いまの内容: $(norm $W/crontab | tail -n 1)"'
CS = "printf '# m h dom mon dow command\\n0 1 * * * /usr/local/bin/cleanup.sh\\n' > $W/crontab"
O("cron-daily", "毎日決まった時刻に実行する", 1, 45,
  "`/workspace/crontab` に、**毎日 3時30分** に `/usr/local/bin/backup.sh` を実行する行を追加してください（いまある行は残す）。",
  CS, cron("30 3 * * * /usr/local/bin/backup.sh", "左から、分・時・日・月・曜日です。"),
  "echo '30 3 * * * /usr/local/bin/backup.sh' >> crontab", "echo '3 30 * * * /usr/local/bin/backup.sh' >> crontab", "分が先、時が後です。使わない欄は * にします。")
O("cron-every-5min", "5分ごとに実行する", 1, 45,
  "`/workspace/crontab` に、**5分ごと** に `/usr/local/bin/check.sh` を実行する行を追加してください（いまある行は残す）。",
  CS, cron("*/5 * * * * /usr/local/bin/check.sh", "*/5 は「5で割り切れる分」という意味です。", alts=("0-59/5 * * * * /usr/local/bin/check.sh", "0,5,10,15,20,25,30,35,40,45,50,55 * * * * /usr/local/bin/check.sh")),
  "echo '*/5 * * * * /usr/local/bin/check.sh' >> crontab", "echo '5 * * * * /usr/local/bin/check.sh' >> crontab", "分の欄に */間隔 と書きます。")
O("env-change-value", "設定ファイルの値を1つ変える", 1, 40,
  "`/workspace/.env` の `DB_HOST` の値を `db.internal` に変えてください（ほかの行はそのまま）。エディタを使っても構いません。",
  "printf 'APP_ENV=production\\nDB_HOST=localhost\\nDB_PORT=3306\\n' > $W/.env",
  '[ -f $W/.env ] || ng ".env がありません。"\n[ "$(cat $W/.env)" = "$(printf "APP_ENV=production\\nDB_HOST=db.internal\\nDB_PORT=3306")" ] && ok "sed -i でも、vim や nano でも、結果が合っていれば正解です。"\nng "内容が違います: $(tr "\\n" " " < $W/.env)"',
  "sed -i 's/^DB_HOST=.*/DB_HOST=db.internal/' .env", "echo DB_HOST=db.internal >> .env", "nano .env で開いて直すか、sed の置換を使います。")
O("log-last-error", "ログから最後のエラーを見つける", 1, 40,
  "`/workspace/app.log` の中で **最後に出た `ERROR` の行** を `/workspace/answer.txt` に保存してください。",
  "printf '09:00 INFO start\\n09:01 ERROR disk full\\n09:05 INFO ok\\n09:09 ERROR db gone\\n09:10 INFO retry\\n' > $W/app.log",
  answer_is("echo '09:09 ERROR db gone'", "まず最後のエラー、次にその直前の行を見ます。", "最後のエラーではありません。"),
  "grep ERROR app.log | tail -n 1 > answer.txt", "grep ERROR app.log | head -n 1 > answer.txt", "grep の結果を tail に渡して最後の1行にします。", JC)
O("compose-change-port", "docker-compose.yml の公開ポートを変える", 1, 45,
  "`/workspace/docker-compose.yml` で、`web` をホストの **8081 番** で公開するように変えてください（コンテナ側の 80 番はそのまま）。エディタを使っても構いません。",
  "printf 'services:\\n  web:\\n    image: nginx:1.27\\n    ports:\\n      - \"8080:80\"\\n  db:\\n    image: mysql:8.4\\n' > $W/docker-compose.yml",
  'F=$W/docker-compose.yml; [ -f $F ] || ng "docker-compose.yml がありません。"\n[ "$(tr -d "\\"\\047" < $F)" = "$(printf "services:\\n  web:\\n    image: nginx:1.27\\n    ports:\\n      - 8081:80\\n  db:\\n    image: mysql:8.4")" ] && ok "ホスト側:コンテナ側 の順です。"\nng "ports の行が $(grep -A1 ports: $F | tail -n 1 | xargs) になっています（字下げも確かめてください）。"',
  "sed -i 's/8080:80/8081:80/' docker-compose.yml", "sed -i 's/8080:80/8080:8081/' docker-compose.yml", "ports は ホスト側:コンテナ側 の順に書きます。")
O("backup-with-date", "日付付きの控えを取る", 2, 45,
  "`/workspace/app.conf` を、`app.conf.20261225` のように **今日の日付（年月日8桁）を付けた名前** でコピーしてください。日付は `date` で作ります。",
  "echo a > $W/app.conf",
  '[ -f $W/app.conf ] || ng "元のファイルがなくなっています。"\nfor z in Asia/Tokyo UTC; do cmp -s $W/app.conf "$W/app.conf.$(TZ=$z date +%Y%m%d)" && ok "$(date +%Y%m%d) を名前に入れると、いつの控えかが分かります。"; done\nng "app.conf.$(date +%Y%m%d) がありません。"'.replace('ok "$(date +%Y%m%d) を', 'ok "\\$(date +%Y%m%d) を'),
  "cp app.conf app.conf.$(date +%Y%m%d)", "cp app.conf app.conf.date", "$(date +%Y%m%d) をファイル名の中に書きます。")
O("cron-weekday-log", "平日だけ実行してログを残す", 2, 90,
  "`/workspace/crontab` に、**月曜から金曜の 9時** に `/usr/local/bin/report.sh` を実行し、標準出力とエラー出力の両方を `/var/log/report.log` に **追記** する行を追加してください（いまある行は残す）。",
  CS, cron("0 9 * * 1-5 /usr/local/bin/report.sh >> /var/log/report.log 2>&1", "cron の失敗は画面に出ないので、必ずログに残します。",
            alts=("0 9 * * mon-fri /usr/local/bin/report.sh >> /var/log/report.log 2>&1", "0 9 * * 1,2,3,4,5 /usr/local/bin/report.sh >> /var/log/report.log 2>&1", "0 9 * * MON-FRI /usr/local/bin/report.sh >> /var/log/report.log 2>&1", "0 9 * * 1-5 /usr/local/bin/report.sh >>/var/log/report.log 2>&1", "0 9 * * 1-5 /usr/local/bin/report.sh &>> /var/log/report.log")),
  "echo '0 9 * * 1-5 /usr/local/bin/report.sh >> /var/log/report.log 2>&1' >> crontab", "echo '0 9 * * 1-5 /usr/local/bin/report.sh > /var/log/report.log' >> crontab", "曜日は5番目の欄で、1-5 が月から金です。")
UNIT = r'''U=$W/myapp.service; [ -f $U ] || ng "myapp.service がありません。"
val(){ awk -F= -v s="[$1]" -v k="$2" '/^\[/{on=($0==s)} on && $1==k {sub(/^[^=]*=/,""); print}' $U | tail -n 1; }
'''
O("systemd-unit", "アプリを systemd のサービスにする", 2, 150,
  "`/workspace/myapp.service` を作ってください。条件: 実行するのは `/opt/myapp/bin/server`、実行ユーザーは `myapp`、異常終了したら自動で再起動（`on-failure` か `always`）、`systemctl enable` したら `multi-user.target` で起動。",
  "true", UNIT + '[ "$(val Service ExecStart)" = /opt/myapp/bin/server ] || ng "[Service] の ExecStart が違います。"\n[ "$(val Service User)" = myapp ] || ng "[Service] の User が違います。"\ncase "$(val Service Restart)" in on-failure|always) ;; *) ng "[Service] の Restart がありません。";; esac\n[ "$(val Install WantedBy)" = multi-user.target ] && ok "置き場所は /etc/systemd/system/。置いたら daemon-reload、enable --now の順です。"\nng "[Install] の WantedBy がありません。"',
  "cat > myapp.service <<'EOF'\n[Unit]\nDescription=My app\nAfter=network.target\n\n[Service]\nUser=myapp\nExecStart=/opt/myapp/bin/server\nRestart=on-failure\n\n[Install]\nWantedBy=multi-user.target\nEOF",
  "printf '[Service]\\nUser=myapp\\nExecStart=/opt/myapp/bin/server\\nRestart=on-failure\\n' > myapp.service", "[Unit] [Service] [Install] の3つの節に分けて書きます。", SC)
O("nginx-proxy-port", "nginx の転送先を変える", 2, 60,
  "`/workspace/site.conf` で、**`/api/` の転送先だけ** を `http://127.0.0.1:4000` に変えてください。`/` の転送先は 3000 番のままにします。",
  "printf 'server {\\n  listen 80;\\n  server_name shop.example;\\n  location / {\\n    proxy_pass http://127.0.0.1:3000;\\n  }\\n  location /api/ {\\n    proxy_pass http://127.0.0.1:3000;\\n  }\\n}\\n' > $W/site.conf",
  'F=$W/site.conf; [ -f $F ] || ng "site.conf がありません。"\nl(){ sed -n "\\#location $1 {#,/}/p" $F | grep -o "proxy_pass [^;]*;"; }\n[ "$(grep -c . $F)" = 10 ] || ng "行の数が変わっています。"\n[ "$(l /)" = "proxy_pass http://127.0.0.1:3000;" ] || ng "/ の転送先まで変わっています。"\n[ "$(l /api/)" = "proxy_pass http://127.0.0.1:4000;" ] && ok "書き換えたら nginx -t で文法を確かめ、reload します。"\nng "/api/ の転送先が違います。"',
  "sed -i '/location \\/api\\//,/}/ s/:3000/:4000/' site.conf", "sed -i 's/:3000/:4000/' site.conf", "sed は /始まり/,/終わり/ で範囲を絞れます。エディタで直しても正解です。")
O("compose-add-restart", "コンテナが自動で立ち直るようにする", 2, 75,
  "`/workspace/docker-compose.yml` の **`app` と `db` の両方** に `restart: unless-stopped` を足してください（字下げをそろえる。ほかの行は変えない）。",
  "printf 'services:\\n  app:\\n    image: shop:3\\n  db:\\n    image: mysql:8.4\\n' > $W/docker-compose.yml",
  'F=$W/docker-compose.yml; [ -f $F ] || ng "docker-compose.yml がありません。"\nfor s in app db; do sed -n "/^  $s:/,/^  [a-z]/p" $F | tr -d "\\"" | grep -qx "    restart: unless-stopped" || ng "$s に restart がないか、字下げが違います（空白4つ）。"; done\n[ "$(grep -vc restart $F)" = 5 ] && grep -qx "    image: shop:3" $F && grep -qx "    image: mysql:8.4" $F && ok "サーバーの再起動後も、止めていなかったコンテナが立ち上がります。"\nng "ほかの行が変わっています。"',
  "sed -i '/^    image:/a \\    restart: unless-stopped' docker-compose.yml", "echo '    restart: unless-stopped' >> docker-compose.yml", "それぞれの image: の下に、同じ字下げで書きます。")
O("dockerignore", "イメージに入れないものを指定する", 2, 60,
  "`/workspace/app` の `.dockerignore` を作り、`node_modules`、`.git`、`.env` をイメージに **入れない** ようにしてください（1行に1つ）。",
  "mkdir -p $W/app/{node_modules,src,.git}; touch $W/app/.env $W/app/Dockerfile",
  'F=$W/app/.dockerignore; [ -f $F ] || ng "app/.dockerignore がありません。"\nn=$(sed -E "s#^\\*\\*/##; s#^/##; s#/\\$##; s/[[:space:]]*\\$//" $F | sort -u)\nfor k in node_modules .git .env; do grep -qxF "$k" <<<"$n" || ng "$k の行がありません。"; done\ngrep -qxE "src|Dockerfile|\\*" <<<"$n" && ng "必要なものまで除いています。"\nok "ビルドが速くなり、秘密の値がイメージに残るのも防げます。"',
  "printf 'node_modules\\n.git\\n.env\\n' > app/.dockerignore", "printf 'node_modules\\n.env\\n' > .dockerignore; cp .dockerignore app/", ".gitignore と同じ書き方です。")
O("log-time-range", "障害の時間帯のログだけを取り出す", 2, 75,
  "`/workspace/app.log`（各行の先頭が `HH:MM:SS`）から **14:05:00 から 14:09:59 まで** の行を `/workspace/answer.txt` に保存してください。",
  "for t in 13:59:58 14:04:59 14:05:00 14:06:12 14:07:45 14:09:59 14:10:00 15:06:00; do echo \"$t event\"; done > $W/app.log",
  answer_is("printf '14:05:00 event\\n14:06:12 event\\n14:07:45 event\\n14:09:59 event\\n'", "形がそろった時刻は、文字列のまま大小を比べられます。"),
  "awk '$1 >= \"14:05:00\" && $1 <= \"14:09:59\"' app.log > answer.txt", "grep '14:0' app.log > answer.txt", "awk で1列目を、始まりと終わりの時刻と比べます。", JC)
O("compress-old-logs", "古いログだけを圧縮する", 2, 75,
  "`/workspace/logs` の `*.log` のうち、**3日より前に更新された** ものだけを gzip で圧縮してください（`app.log` → `app.log.gz`）。",
  "mkdir $W/logs; for n in new mid old1 old2; do echo $n > $W/logs/$n.log; done; touch -d '2 days ago' $W/logs/mid.log; touch -d '5 days ago' $W/logs/old1.log; touch -d '30 days ago' $W/logs/old2.log; touch -d '9 days ago' $W/logs/old.txt",
  '[ "$(ls $W/logs | tr "\\n" " ")" = "mid.log new.log old.txt old1.log.gz old2.log.gz " ] && ok "-mtime +3 は「丸4日以上前」です。消す前に圧縮で様子を見ます。"\nng "いまの中身: $(ls $W/logs | tr "\\n" " ")"',
  "find logs -name '*.log' -mtime +3 -exec gzip {} +", "gzip logs/*.log", "find の条件に -mtime +3、処理に -exec gzip を使います。", DF)
O("sysctl-setting", "カーネル設定を設定ファイルで変える", 2, 60,
  "`/workspace/99-custom.conf` に、`vm.swappiness` を `10`、`net.core.somaxconn` を `1024` にする設定を書いてください（sysctl の書式）。",
  "true", 'F=$W/99-custom.conf; [ -f $F ] || ng "99-custom.conf がありません。"\nn=$(grep -vE "^[[:space:]]*([#;]|$)" $F | sed "s/[[:space:]]//g" | sort | tr "\\n" " ")\n[ "$n" = "net.core.somaxconn=1024 vm.swappiness=10 " ] && ok "/etc/sysctl.d/ に置いて sysctl --system で反映します。"\nng "書かれている設定: $n"',
  "printf 'vm.swappiness = 10\\nnet.core.somaxconn = 1024\\n' > 99-custom.conf", "printf 'vm.swappiness 10\\nnet.core.somaxconn 1024\\n' > 99-custom.conf", "名前 = 値 を1行に1つ書きます。")
O("logrotate-config", "ログの世代管理を設定する", 2, 120,
  "`/workspace/myapp` に、`/var/log/myapp/*.log` を **毎日** 入れ替え、**14世代** 残し、**圧縮** し、**ファイルがなくてもエラーにしない** logrotate の設定を書いてください。",
  "true", 'F=$W/myapp; [ -f $F ] || ng "/workspace/myapp がありません。"\ngrep -qE "^\\"?/var/log/myapp/\\*\\.log\\"?[[:space:]]*\\{" $F || ng "対象の行（/var/log/myapp/*.log {）がありません。"\nfor k in daily "rotate 14" compress missingok; do grep -qE "^[[:space:]]*$k[[:space:]]*$" $F || ng "$k がありません。"; done\ngrep -qE "^\\}" $F && ok "logrotate -d 設定ファイル で、実行せずに確かめられます。"\nng "閉じ括弧がありません。"',
  "cat > myapp <<'EOF'\n/var/log/myapp/*.log {\n  daily\n  rotate 14\n  compress\n  missingok\n  notifempty\n}\nEOF", "printf '/var/log/myapp/*.log {\\n  weekly\\n  rotate 14\\n  compress\\n  missingok\\n}\\n' > myapp", "daily、rotate 14、compress、missingok を { } の中に1行ずつ書きます。")
O("fix-broken-unit", "起動しないサービスの設定を直す", 3, 150,
  "`/workspace/worker.service` は起動に失敗します。**2か所の誤り** を直してください。ログ（`/workspace/journal.txt`）が手がかりです。プログラムは `/workspace/app/worker.sh` にあります。",
  "mkdir $W/app; printf '#!/bin/sh\\nexec sleep 1000\\n' > $W/app/worker.sh; chmod 755 $W/app/worker.sh; printf '[Unit]\\nDescription=Worker\\n\\n[Service]\\nWorkingDirectory=/workspace/apps\\nExecStart=/workspace/app/worker\\nRestart=always\\n\\n[Install]\\nWantedBy=multi-user.target\\n' > $W/worker.service; printf 'systemd[1]: worker.service: Changing to the requested working directory failed: No such file or directory\\nsystemd[1]: worker.service: Failed at step CHDIR spawning /workspace/app/worker: No such file or directory\\nsystemd[1]: worker.service: Main process exited, code=exited, status=200/CHDIR\\n' > $W/journal.txt",
  UNIT.replace("myapp.service", "worker.service") + 'd=$(val Service WorkingDirectory); [ -n "$d" ] && [ -d "$d" ] && [ "${d%/}" = /workspace/app ] || ng "WorkingDirectory がまだ違います（status=200/CHDIR が手がかりです）。"\n[ "$(val Service ExecStart)" = /workspace/app/worker.sh ] || ng "次は ExecStart で失敗します（status=203/EXEC）。"\n[ "$(val Service Restart)" = always ] && [ "$(val Install WantedBy)" = multi-user.target ] && ok "200 は作業ディレクトリ、203 は実行ファイル、217 はユーザーの問題です。"\nng "ほかの設定が変わっています。"',
  "ls app\nsed -i -e 's#^WorkingDirectory=.*#WorkingDirectory=/workspace/app#' -e 's#^ExecStart=.*#ExecStart=/workspace/app/worker.sh#' worker.service", "sed -i 's#^WorkingDirectory=.*#WorkingDirectory=/workspace/app#' worker.service", "WorkingDirectory と ExecStart が、実際にある場所と合っているかを ls で確かめます。", SC)
O("script-stop-on-error", "途中で失敗したら止まるスクリプトにする", 3, 120,
  "`/workspace/deploy.sh` は、ビルドに失敗しても最後まで進んで `DEPLOYED` と出してしまいます。**どこかで失敗したらそこで止まり、0 以外で終わる** ように直してください（成功するときの動きは変えない）。",
  "printf '#!/bin/bash\\ncd /workspace/app\\n./build.sh | tee build.log\\necho DEPLOYED > deployed.txt\\n' > $W/deploy.sh; mkdir $W/app; printf '#!/bin/bash\\necho building\\nexit \"${BUILD_RC:-1}\"\\n' > $W/app/build.sh; chmod 755 $W/deploy.sh $W/app/build.sh",
  'grep -q "build.sh" $W/deploy.sh && grep -q "tee build.log" $W/deploy.sh || ng "ビルドとログの行は残してください。"\nrm -f $W/app/deployed.txt\nsudo -u ubuntu env BUILD_RC=1 $W/deploy.sh >/dev/null 2>&1 && ng "ビルドに失敗しても 0 で終わっています。"\n[ -e $W/app/deployed.txt ] && ng "失敗しても DEPLOYED まで進んでいます（パイプの途中の失敗は pipefail が要ります）。"\nsudo -u ubuntu env BUILD_RC=0 $W/deploy.sh >/dev/null 2>&1 || ng "成功するはずのときに失敗しています。"\n[ -e $W/app/deployed.txt ] && ok "set -euo pipefail は、運用スクリプトの最初の行の定番です。"\nng "成功しても DEPLOYED まで進んでいません。"',
  "sed -i '1a set -euo pipefail' deploy.sh", "sed -i '1a set -e' deploy.sh", "2行目に set の行を足します。パイプの途中の失敗を拾うオプションも要ります。")
O("flock-single-run", "二重に動かないようにする", 3, 150,
  "`/workspace/job.sh` は cron から毎分呼ばれますが、前の回が終わる前に次が始まってしまいます。`/workspace/run.sh` を作り、**`flock` を使って** `job.sh` を1つだけ動かし、**すでに動いているときは待たずに終わる** ようにしてください。ロックファイルは `/workspace/job.lock` です。",
  "printf '#!/bin/bash\\necho start >> /workspace/runs.txt\\nsleep 1.5\\n' > $W/job.sh; chmod 755 $W/job.sh",
  '[ -f $W/run.sh ] || ng "run.sh がありません。"\nrm -f $W/runs.txt; sudo -u ubuntu bash $W/run.sh >/dev/null 2>&1 & a=$!\nfor _ in $(seq 40); do [ -f $W/runs.txt ] && break; sleep 0.05; done\ns=$(date +%s%N); sudo -u ubuntu timeout 1 bash $W/run.sh >/dev/null 2>&1 && r=0 || r=$?; e=$(( ($(date +%s%N) - s) / 1000000 ))\nwait $a || true\n[ "$(wc -l < $W/runs.txt 2>/dev/null || echo 0)" = 1 ] || ng "job.sh が $(wc -l < $W/runs.txt 2>/dev/null || echo 0) 回動きました（1回のはずです）。"\n[ "$r" = 124 ] || [ "$e" -gt 900 ] && ng "2つ目が待っています（-n を付けると待たずに終わります）。"\ngrep -q "job.lock" $W/run.sh || ng "ロックファイルは /workspace/job.lock にしてください。"\nok "cron の行に直接 flock -n ロック コマンド と書くこともできます。"',
  "printf '#!/bin/bash\\nexec flock -n /workspace/job.lock /workspace/job.sh\\n' > run.sh", "printf '#!/bin/bash\\nexec flock /workspace/job.lock /workspace/job.sh\\n' > run.sh", "flock -n ロックファイル コマンド の形です。")
O("backup-script-rotate", "世代管理付きのバックアップを書く", 3, 240,
  "`/workspace/backup.sh` を作ってください。実行すると `/workspace/data` を `/workspace/backups/data-YYYYMMDD-HHMMSS.tar.gz` に固め、`backups` の中の `data-*.tar.gz` を **新しい5つだけ** 残します。",
  "mkdir $W/data $W/backups; echo 1 > $W/data/a; for d in 01 02 03 04 05 06; do echo x > $W/backups/data-202612$d-000000.tar.gz; touch -d \"2026-12-$d\" $W/backups/data-202612$d-000000.tar.gz; done; echo keep > $W/backups/README",
  '[ -f $W/backup.sh ] || ng "backup.sh がありません。"\nrm -f $W/backups/.probe; (cd / && sudo -u ubuntu bash $W/backup.sh) >/dev/null 2>&1 || ng "backup.sh が失敗しました（別の場所から実行しても動くようにします）。"\n[ -f $W/backups/README ] || ng "関係のない README まで消えています。"\nn=$(ls -t $W/backups/data-*.tar.gz | head -n 1); echo "$n" | grep -qE "data-[0-9]{8}-[0-9]{6}\\.tar\\.gz$" || ng "名前の形が違います: $(basename "$n")"\ntar -tzf "$n" 2>/dev/null | grep "data/a$" >/dev/null || ng "最新の控えに data/a が入っていません。"\n[ "$(ls $W/backups/data-*.tar.gz | wc -l)" = 5 ] || ng "$(ls $W/backups/data-*.tar.gz | wc -l) 世代残っています。"\n[ -e $W/backups/data-20261206-000000.tar.gz ] && [ ! -e $W/backups/data-20261201-000000.tar.gz ] && ok "ls -t | tail -n +6 で古いものを選びます。戻せるかどうかの確認も忘れずに。"\nng "新しいほうを消しています。"',
  "cat > backup.sh <<'EOF'\n#!/bin/bash\nset -euo pipefail\ncd /workspace\ntar czf \"backups/data-$(date +%Y%m%d-%H%M%S).tar.gz\" data\nls -t backups/data-*.tar.gz | tail -n +6 | xargs -r rm --\nEOF",
  "cat > backup.sh <<'EOF'\n#!/bin/bash\nset -euo pipefail\ncd /workspace\ntar czf \"backups/data-$(date +%Y%m%d-%H%M%S).tar.gz\" data\nEOF", "tar で固めた後、ls -t の6つ目以降を xargs rm に渡します。")
O("error-burst-minute", "エラーが急に増えた1分を特定する", 3, 120,
  "`/workspace/access.log` は `HH:MM:SS ステータス` の順です。**5xx が最も多かった1分** を `14:07` の形で `/workspace/answer.txt` に書いてください。",
  "{ for i in $(seq 10 19); do echo \"14:05:$i 200\"; echo \"14:07:$i 503\"; echo \"14:09:$i 404\"; done; for i in 1 2 3 4; do echo \"14:08:0$i 500\"; done; for i in $(seq 20 29); do echo \"14:05:$i 200\"; done; } | sort > $W/access.log",
  answer_is("echo 14:07", "その時刻の前後の変更（デプロイや設定変更）を次に調べます。"),
  "awk '$2 >= 500 {print substr($1,1,5)}' access.log | sort | uniq -c | sort -rn | head -n 1 | awk '{print $2}' > answer.txt", "cut -c1-5 access.log | sort | uniq -c | sort -rn | head -n 1 | awk '{print $2}' > answer.txt", "5xx の行だけを選び、時刻の先頭5文字で数えます。", JC)
O("health-check-script", "異常を終了コードで知らせるスクリプトを書く", 3, 180,
  "`/workspace/check-disk.sh` を作ってください。引数の1つ目を使用率（%）、2つ目をしきい値とし、**使用率がしきい値以上なら `ALERT` を含む行を出して終了コード 1**、そうでなければ `OK` を含む行を出して 0 で終わります。引数が2つでないときは終了コード 2 です。",
  "true", '[ -f $W/check-disk.sh ] || ng "check-disk.sh がありません。"\nt(){ out=$(sudo -u ubuntu bash $W/check-disk.sh "${@:3}" 2>&1) && rc=0 || rc=$?; [ "$rc" = "$1" ] || ng "引数「${*:3}」で終了コードが $rc です（$1 のはず）。"; [ -z "$2" ] || grep -q "$2" <<<"$out" || ng "引数「${*:3}」で $2 が出ていません。"; }\nt 1 ALERT 91 90; t 1 ALERT 90 90; t 0 OK 89 90; t 0 OK 9 80; t 2 "" 50; t 2 ""\nok "監視ツールは終了コードで正常と異常を見分けます。"',
  "cat > check-disk.sh <<'EOF'\n#!/bin/bash\n[ $# -eq 2 ] || { echo \"usage: $0 USED LIMIT\" >&2; exit 2; }\nif [ \"$1\" -ge \"$2\" ]; then\n  echo \"ALERT: disk $1% (limit $2%)\"\n  exit 1\nfi\necho \"OK: disk $1%\"\nEOF",
  "cat > check-disk.sh <<'EOF'\n#!/bin/bash\n[ $# -eq 2 ] || exit 2\nif [ \"$1\" \\> \"$2\" ]; then\n  echo \"ALERT: disk $1%\"\n  exit 1\nfi\necho \"OK: disk $1%\"\nEOF", "数の比較は -ge です。$# で引数の数を確かめます。")
O("cron-disable-line", "定期実行を1つだけ止める", 1, 40,
  "`/workspace/crontab` の `cleanup.sh` の行を、**消さずに** 動かないようにしてください（行の先頭に `#` を付ける）。ほかの行はそのままにします。",
  "printf '30 3 * * * /usr/local/bin/backup.sh\\n0 1 * * * /usr/local/bin/cleanup.sh\\n' > $W/crontab",
  CRON + '[ "$(norm $W/crontab)" = "30 3 * * * /usr/local/bin/backup.sh" ] || ng "いま有効な行: $(norm $W/crontab | tr "\\n" "/")"\ngrep -Eq "^[[:space:]]*#.*0 1 \\* \\* \\* /usr/local/bin/cleanup.sh" $W/crontab && ok "戻すときに # を外すだけで済みます。crontab -r は全部消えるので使いません。"\nng "cleanup.sh の行が消えています。# を付けて残してください。"',
  "sed -i '/cleanup.sh/s/^/#/' crontab", "sed -i '/cleanup.sh/d' crontab", "エディタで開いて行の先頭に # を書いても正解です。")
O("run-only-if-ok", "前の処理が成功したときだけ次に進む", 1, 40,
  "`./build.sh` が **成功したときだけ** `./publish.sh` を実行する1行を、`/workspace/run.sh` に書いてください。",
  "printf '#!/bin/bash\\nexit \"${BUILD_RC:-1}\"\\n' > $W/build.sh; printf '#!/bin/bash\\ntouch /workspace/published\\n' > $W/publish.sh; chmod 755 $W/build.sh $W/publish.sh",
  '[ -f $W/run.sh ] || ng "run.sh がありません。"\nt(){ rm -f $W/published; (cd $W && sudo -u ubuntu env BUILD_RC=$1 bash run.sh) >/dev/null 2>&1 || true; [ -e $W/published ]; }\nt 1 && ng "build.sh が失敗しても publish.sh まで進んでいます。"\nt 0 && ok "&& は左が成功したとき、|| は左が失敗したときに右を実行します。"\nng "build.sh が成功しても publish.sh が動いていません。"',
  "echo './build.sh && ./publish.sh' > run.sh", "echo './build.sh; ./publish.sh' > run.sh", "2つのコマンドを && でつなぎます。")
O("compose-image-version", "コンテナのイメージのバージョンを変える", 1, 40,
  "`/workspace/docker-compose.yml` で、`db` のイメージを `mysql:8.4` に変えてください（`web` はそのまま）。エディタを使っても構いません。",
  "printf 'services:\\n  web:\\n    image: nginx:1.27\\n  db:\\n    image: mysql:8.0\\n' > $W/docker-compose.yml",
  'F=$W/docker-compose.yml; [ -f $F ] || ng "docker-compose.yml がありません。"\n[ "$(tr -d "\\"\\047" < $F)" = "$(printf "services:\\n  web:\\n    image: nginx:1.27\\n  db:\\n    image: mysql:8.4")" ] && ok "書き換えたら docker compose pull、up -d の順です。DB は先に控えを取ります。"\nng "いまの image: $(grep image: $F | xargs)"',
  "sed -i 's/mysql:8.0/mysql:8.4/' docker-compose.yml", "sed -i 's/image: .*/image: mysql:8.4/' docker-compose.yml", "mysql:8.0 の部分だけを置き換えます。")
O("cron-monthly", "毎月決まった日に実行する", 2, 50,
  "`/workspace/crontab` に、**毎月1日の 4時** に `/usr/local/bin/invoice.sh` を実行する行を追加してください（いまある行は残す）。",
  CS, cron("0 4 1 * * /usr/local/bin/invoice.sh", "日は3番目、月は4番目です。日と曜日を両方書くと「どちらか」になるので注意します。"),
  "echo '0 4 1 * * /usr/local/bin/invoice.sh' >> crontab", "echo '0 4 * 1 * /usr/local/bin/invoice.sh' >> crontab", "左から、分・時・日・月・曜日です。")
O("load-env-file", ".env を読み込んでからコマンドを動かす", 2, 75,
  "`/workspace/.env` の値を **環境変数として** 渡して `/workspace/app.sh` を実行し、その出力を `/workspace/answer.txt` に保存してください。どちらのファイルも書き換えません。",
  "printf 'APP_ENV=production\\nDB_HOST=db.internal\\n' > $W/.env; printf '#!/bin/bash\\necho \"env=${APP_ENV:-none} db=${DB_HOST:-none}\"\\n' > $W/app.sh; chmod 755 $W/app.sh; sha256sum $W/.env $W/app.sh > /tmp/before.sum",
  'sha256sum -c /tmp/before.sum >/dev/null 2>&1 || ng ".env か app.sh が書き換わっています。"\n' + answer_is("echo 'env=production db=db.internal'", "cron やサービスから動かすと、端末で設定した環境変数は渡りません。", "環境変数が渡っていません（export されていないと、子のプロセスには見えません）。"),
  "set -a; . ./.env; set +a\n./app.sh > answer.txt", ". ./.env\n./app.sh > answer.txt", "set -a の後に読み込むと、代入がすべて export されます。env $(cat .env) ./app.sh でも動きます。")
O("bash-syntax-check", "実行せずにスクリプトの文法を確かめる", 2, 75,
  "`/workspace/scripts` の3つのスクリプトのうち、**文法の誤りがあるもの** のファイル名を `/workspace/answer.txt` に書いてください。実行すると本番に影響するので、**実行してはいけません**。",
  "mkdir $W/scripts; for n in backup deploy rotate; do printf '#!/bin/bash\\ntouch /workspace/.executed\\nif [ -d /srv ]; then\\n  echo ok\\nfi\\n' > $W/scripts/$n.sh; done; printf '#!/bin/bash\\ntouch /workspace/.executed\\nif [ -d /srv ]; then\\n  echo ok\\n' > $W/scripts/rotate.sh; chmod 755 $W/scripts/*.sh",
  '[ -e $W/.executed ] && ng "スクリプトが実行されました。リセットしてやり直してください。"\n[ -f $W/answer.txt ] || ng "answer.txt がありません。"\na=$(tr -d " \\n" < $W/answer.txt); [ "${a##*/}" = rotate.sh ] && ok "bash -n は読むだけで実行しません。もっと細かく見るなら shellcheck です。"\nng "そのファイルの文法は正しいです。"',
  "bash -n scripts/backup.sh\nbash -n scripts/deploy.sh\nbash -n scripts/rotate.sh || echo rotate.sh > answer.txt", "bash scripts/rotate.sh || echo rotate.sh > answer.txt", "bash -n ファイル は、文法だけを確かめます。1つずつ試します。")
O("compose-log-service", "混ざったログから1つのサービスだけを取り出す", 2, 75,
  "`/workspace/compose.log` は `docker compose logs` の出力です。**`db-1` の行だけ** を、先頭の `db-1  | ` を取り除いて `/workspace/answer.txt` に保存してください。",
  "printf 'web-1  | GET / 200\\ndb-1   | ready for connections\\nweb-1  | calling db-1 | retry\\ndb-1   | Aborted connection 12\\nweb-1  | GET /login 500\\n' > $W/compose.log",
  answer_is("printf 'ready for connections\\nAborted connection 12\\n'", "動いている環境なら docker compose logs --no-log-prefix db で同じものが見られます。"),
  "grep '^db-1 ' compose.log | sed 's/^db-1 *| //' > answer.txt", "grep db-1 compose.log > answer.txt", "行の先頭が db-1 の行を選び、sed で先頭の部分を消します。", JC)
O("error-rate", "エラーの割合を計算する", 3, 120,
  "`/workspace/access.log`（`時刻 ステータス` の順）で、**5xx が全体の何 % か** を小数第1位まで求め、`12.5` の形（% は付けない）で `/workspace/answer.txt` に書いてください。",
  "{ for i in $(seq 1 71); do echo \"14:0$((i%10)) 200\"; done; for i in 1 2 3; do echo '14:03 404'; done; for i in 1 2 3 4; do echo '14:05 502'; done; echo '14:06 500'; echo '14:07 503'; } > $W/access.log",
  '[ -f $W/answer.txt ] || ng "answer.txt がありません。"\na=$(tr -d " %\\n" < $W/answer.txt)\n[ "$a" = 7.5 ] && ok "件数だけでなく割合で見ると、アクセスが増えただけなのかを見分けられます。"\nng "答えが違います（全体の件数で割っているか、4xx を数えていないかを確かめてください）。"',
  "awk '$2 >= 500 {e++} END {printf \"%.1f\\n\", 100 * e / NR}' access.log > answer.txt", "awk '$2 >= 400 {e++} END {printf \"%.1f\\n\", 100 * e / NR}' access.log > answer.txt", "awk で数え、END で NR（全体の行数）で割ります。", JC)
O("apply-with-rollback", "失敗したら元に戻す反映スクリプトを書く", 3, 240,
  "`/workspace/apply.sh` を作ってください。`new.conf` を `live.conf` に反映し、`./check.sh` で確かめ、**失敗したら `live.conf` を元の中身に戻して 0 以外で終わり**、成功したらそのまま 0 で終わります。",
  "echo 'port=80' > $W/live.conf; echo 'port=8080' > $W/new.conf; printf '#!/bin/bash\\ngrep -q \"^port=[0-9]*$\" /workspace/live.conf\\n' > $W/check.sh; chmod 755 $W/check.sh",
  '[ -f $W/apply.sh ] || ng "apply.sh がありません。"\nt(){ printf "%s\\n" "$1" > $W/new.conf; printf "port=80\\n" > $W/live.conf; (cd $W && sudo -u ubuntu bash apply.sh) >/dev/null 2>&1; }\nt port=abc && ng "確認に失敗しても 0 で終わっています。"\n[ "$(cat $W/live.conf 2>/dev/null)" = port=80 ] || ng "失敗したのに live.conf が元に戻っていません。"\nt port=9090 || ng "成功するはずのときに失敗しています。"\n[ "$(cat $W/live.conf)" = port=9090 ] && ok "反映、確認、戻す、の3つを1本にしておくと、深夜でも迷いません。"\nng "成功しても live.conf が新しくなっていません。"',
  "cat > apply.sh <<'EOF'\n#!/bin/bash\nset -euo pipefail\ncp live.conf live.conf.bak\ncp new.conf live.conf\nif ! ./check.sh; then\n  cp live.conf.bak live.conf\n  echo \"check failed: rolled back\" >&2\n  exit 1\nfi\nEOF",
  "cat > apply.sh <<'EOF'\n#!/bin/bash\nset -euo pipefail\ncp new.conf live.conf\n./check.sh\nEOF", "先に控えを取り、if ! ./check.sh; then の中で控えを戻して exit 1 します。")
