"""通信・リモート接続の設問（サンドボックスの中だけで動く HTTP / SSH を使う）。追加は末尾に。"""
from lib import Series, as_ubuntu, answer_is, HTTPD, SSHD

N = Series("net", 1)
ND, SS, RS = ["ts-net-diag"], ["ts-ss-lsof"], ["linux-rsync"]
WEB = "mkdir -p $W/.www; echo '<h1>dojo</h1>' > $W/.www/index.html; echo '<h1>moved here</h1>' > $W/.www/new.html; echo '{\"status\":\"ok\",\"queue\":{\"waiting\":12}}' > $W/.www/health.json; seq 100 > $W/.www/data.csv; chown -R ubuntu:ubuntu $W/.www\n" + HTTPD + "httpd 8080 $W/.www\n"
N("curl-get", "Web ページの中身を取得する", 1, 25,
  "`http://localhost:8080/index.html` の中身を取得して `/workspace/answer.txt` に保存してください。",
  WEB, answer_is("cat $W/.www/index.html", "curl は取得した中身をそのまま標準出力に出します。"),
  "curl http://localhost:8080/index.html > answer.txt", "curl http://localhost:8080/ > answer.txt", "curl に URL を渡し、> で保存します。", ND)
N("curl-download-name", "元の名前のままダウンロードする", 1, 25,
  "`http://localhost:8080/data.csv` を、**同じ名前（data.csv）で** `/workspace` にダウンロードしてください。",
  WEB, 'cmp -s $W/.www/data.csv $W/data.csv && ok "-O（大文字）は URL の名前のまま、-o 名前 は好きな名前で保存します。"\nng "data.csv がないか、中身が違います。"',
  "curl -O http://localhost:8080/data.csv", "curl http://localhost:8080/data.csv > data", "大文字の O を付けます。", ND)
N("curl-head", "応答ヘッダーだけを見る", 1, 30,
  "`http://localhost:8080/` の **応答ヘッダーだけ** を取得して `/workspace/answer.txt` に保存してください。",
  WEB, '[ -f $W/answer.txt ] || ng "answer.txt がありません。"\ngrep -q "^HTTP/1.1 " $W/answer.txt && grep -qi "^Server: dojo-web" $W/answer.txt || ng "ヘッダーが入っていません。"\ngrep -q "not found" $W/answer.txt && ng "本文まで入っています。"\nok "-I は、サーバーが動いているかを手早く確かめるときに使います。"',
  "curl -I http://localhost:8080/ > answer.txt", "curl http://localhost:8080/ > answer.txt", "大文字の I（head）を付けます。", ND)
N("ss-list-listening", "待ち受けているポートを一覧にする", 1, 30,
  "このコンテナで待ち受けている TCP ポートの一覧を、**番号のまま**（名前に変換せず）`/workspace/answer.txt` に保存してください（`ss` の出力のままでよい）。",
  "for p in 3306 8080; do setsid sudo -u ubuntu nc -lk 127.0.0.1 $p </dev/null >/dev/null 2>&1 & done; for _ in $(seq 50); do [ \"$(ss -ltnH | grep -cE ':(3306|8080) ')\" = 2 ] && break; sleep 0.1; done",
  '[ -f $W/answer.txt ] || ng "answer.txt がありません。"\ngrep -q "LISTEN" $W/answer.txt && grep -q ":3306" $W/answer.txt && grep -q ":8080" $W/answer.txt && ok "ss -ltnp まで付けると、どのプロセスかも分かります。"\nng "3306 と 8080 の両方が番号で入っていません。"',
  "ss -ltn > answer.txt", "ss -lt | grep -v 8080 > answer.txt || true", "l=待ち受け、t=TCP、n=番号 です。", SS)
N("nc-port-check", "ポートに届くか確かめる", 1, 30,
  "`127.0.0.1` の 5432 番と 5433 番のうち、**接続できるほうの番号** を `/workspace/answer.txt` に書いてください。",
  "setsid sudo -u ubuntu nc -lk 127.0.0.1 5433 </dev/null >/dev/null 2>&1 & for _ in $(seq 50); do ss -ltnH | grep -q ':5433 ' && break; sleep 0.1; done",
  answer_is("echo 5433", "つながらないときは、まずポートに届くかを nc -zv で確かめます。"),
  "nc -zv 127.0.0.1 5433 && echo 5433 > answer.txt", "echo 5432 > answer.txt", "`nc -zv ホスト ポート` で試します。", ND)
N("ssh-keygen", "SSH の鍵を作る", 1, 40,
  "ed25519 形式の SSH 鍵を `/workspace/id_deploy` という名前で作ってください（パスフレーズは空でよい）。",
  "true", '[ -f $W/id_deploy ] && [ -f $W/id_deploy.pub ] || ng "id_deploy と id_deploy.pub がそろっていません。"\nssh-keygen -l -f $W/id_deploy.pub | grep -q ED25519 && ok "渡してよいのは .pub（公開鍵）だけです。"\nng "ed25519 の鍵ではありません。"',
  "ssh-keygen -t ed25519 -f id_deploy -N ''", "ssh-keygen -q -t rsa -b 2048 -f id_deploy -N ''", "-t で形式、-f で保存先を指定します。")
N("ssh-run-command", "サーバーで1つだけコマンドを実行する", 1, 40,
  "`ssh -p 2222 ubuntu@127.0.0.1` で入れるサーバーで `hostname` を実行し、その結果を `/workspace/answer.txt` に保存してください。鍵は設定済みです。",
  SSHD, '[ -f $W/answer.txt ] || ng "answer.txt がありません。"\n[ "$(cat $W/answer.txt)" = "$(hostname)" ] || ng "結果が違います。"\ngrep -q "Accepted publickey" /home/ubuntu/.sshd/log && ok "ssh 接続先 コマンド と書くと、ログインせずに1つだけ実行できます。"\nng "SSH で接続した記録がありません。"',
  "ssh -p 2222 ubuntu@127.0.0.1 hostname > answer.txt", "hostname > answer.txt", "接続先の後ろに、実行したいコマンドを続けます。")
N("scp-upload", "ファイルをサーバーに送る", 1, 40,
  "`/workspace/app.tar` を、サーバー（`ubuntu@127.0.0.1`、ポート 2222）の `~/remote/` に scp で送ってください。",
  SSHD + "echo tar > $W/app.tar",
  'cmp -s $W/app.tar /home/ubuntu/remote/app.tar || ng "~/remote/app.tar がありません。"\ngrep -q "Accepted publickey" /home/ubuntu/.sshd/log && ok "ポートは、ssh では小文字の -p、scp では大文字の -P です。"\nng "SSH を通した記録がありません。"',
  "scp -P 2222 app.tar ubuntu@127.0.0.1:remote/", "cp app.tar ~/remote/", "scp -P ポート 手元 ユーザー@ホスト:場所 の順です。")
N("curl-status-only", "ステータスコードだけを取り出す", 2, 60,
  "`http://localhost:8080/broken` の **HTTP ステータスコードだけ**（3桁の数字）を `/workspace/answer.txt` に保存してください。",
  WEB, answer_is("echo 500", "監視スクリプトでよく使う形です。-s は進捗を消し、-o /dev/null は本文を捨てます。"),
  "curl -s -o /dev/null -w '%{http_code}\\n' http://localhost:8080/broken > answer.txt", "curl -s http://localhost:8080/broken > answer.txt", "-w '%{http_code}' と -o /dev/null を組み合わせます。", ND)
N("curl-follow-redirect", "リダイレクト先まで追いかける", 2, 45,
  "`http://localhost:8080/old` は別のページへ転送されます。**転送先の中身** を `/workspace/answer.txt` に保存してください。",
  WEB, answer_is("cat $W/.www/new.html", "-L がないと、301 の応答だけで止まります。"),
  "curl -sL http://localhost:8080/old > answer.txt", "curl -s http://localhost:8080/old > answer.txt", "Location を追うオプションです。", ND)
N("curl-post-json", "JSON を POST する", 2, 75,
  "`http://localhost:8080/echo` に、JSON の `{\"name\":\"dojo\"}` を `Content-Type: application/json` で **POST** し、応答を `/workspace/answer.txt` に保存してください。",
  WEB, answer_is("echo 'POST application/json {\"name\":\"dojo\"}'", "API の動作確認の基本の形です。"),
  "curl -s -H 'Content-Type: application/json' -d '{\"name\":\"dojo\"}' http://localhost:8080/echo > answer.txt", "curl -s -d '{\"name\":\"dojo\"}' http://localhost:8080/echo > answer.txt", "-H でヘッダー、-d で本文を渡します。-d を付けると POST になります。", ND)
N("curl-auth-header", "認証が要る API を呼ぶ", 2, 60,
  "`http://localhost:8080/private` は `Authorization: Bearer dojo` というヘッダーがないと 401 を返します。ヘッダーを付けて呼び、応答を `/workspace/answer.txt` に保存してください。",
  WEB, answer_is("echo secret-7731", "トークンは履歴に残ります。本番では環境変数やファイルから渡しましょう。"),
  "curl -s -H 'Authorization: Bearer dojo' http://localhost:8080/private > answer.txt", "curl -s http://localhost:8080/private > answer.txt", "-H 'ヘッダー名: 値' を付けます。", ND)
N("curl-jq", "API の応答から値を取り出す", 2, 60,
  "`http://localhost:8080/health.json` の応答から `queue.waiting` の **数だけ** を `/workspace/answer.txt` に保存してください。",
  WEB, answer_is("echo 12", "curl -s の出力を jq に渡すのが定番です。"),
  "curl -s http://localhost:8080/health.json | jq .queue.waiting > answer.txt", "curl -s http://localhost:8080/health.json | jq .queue > answer.txt", "curl -s の結果を | jq に渡します。", ND)
N("curl-timeout", "応答が遅い相手を待ちすぎない", 2, 60,
  "`http://localhost:8080/slow` は応答に5秒かかります。**最大1秒で打ち切って** 呼び出し、curl の **終了コード** を `/workspace/answer.txt` に書いてください。",
  WEB, answer_is("echo 28", "終了コード 28 は時間切れです。外部の API を呼ぶときは必ず上限を付けます。"),
  "curl -s -m 1 http://localhost:8080/slow || echo $? > answer.txt", "curl -s http://localhost:8080/none > /dev/null; echo $? > answer.txt", "-m（--max-time）に秒数を渡し、直後に $? を見ます。", ND)
N("ssh-config-host", "SSH の接続先に短い名前を付ける", 2, 90,
  "`ssh web1` だけで `ubuntu@127.0.0.1` のポート 2222 に入れるように、`~/.ssh/config` を作ってください。",
  SSHD, '[ -f /home/ubuntu/.ssh/config ] || ng "~/.ssh/config がありません。"\n[ "$(sudo -u ubuntu -H ssh -o BatchMode=yes web1 echo hi </dev/null 2>/dev/null)" = hi ] && ok "scp や rsync でも同じ名前が使えます。"\nng "ssh web1 で接続できません。"',
  "printf 'Host web1\\n  HostName 127.0.0.1\\n  Port 2222\\n  User ubuntu\\n' > ~/.ssh/config\nssh web1 hostname", "printf 'Host web1\\n  HostName 127.0.0.1\\n  User ubuntu\\n' > ~/.ssh/config", "Host / HostName / Port / User の4行を書きます。")
N("authorized-keys", "公開鍵を登録して入れるようにする", 2, 90,
  "`/workspace/mate.pub` は同僚の公開鍵です。同僚が `ubuntu` として入れるように `~/.ssh/authorized_keys` に **追加** してください（いま入っている鍵は残す）。",
  SSHD + "sudo -u ubuntu ssh-keygen -q -t ed25519 -N '' -C mate -f $W/.mate; mv $W/.mate.pub $W/mate.pub",
  'K=/home/ubuntu/.ssh/authorized_keys; [ -f $K ] || ng "authorized_keys がありません。"\ngrep -q "learner$" $K || ng "もとの鍵が消えています（>> で追加します）。"\n[ "$(stat -c %a $K)" = 600 ] || ng "authorized_keys の権限は 600 にします。"\n[ "$(sudo -u ubuntu -H ssh -F /dev/null -o BatchMode=yes -o IdentitiesOnly=yes -i $W/.mate -p 2222 ubuntu@127.0.0.1 echo hi </dev/null 2>/dev/null)" = hi ] && ok "ssh-copy-id は、これを自動で行うコマンドです。"\nng "同僚の鍵ではまだ入れません。"',
  "cat mate.pub >> ~/.ssh/authorized_keys", "cat mate.pub > ~/.ssh/authorized_keys", "cat 公開鍵 >> ~/.ssh/authorized_keys で追記します。")
N("known-hosts-remove", "作り直したサーバーの古い記録を消す", 2, 60,
  "サーバーを作り直したため、`ssh -p 2222 ubuntu@127.0.0.1` が「HOST IDENTIFICATION HAS CHANGED」で失敗します。`known_hosts` から **このサーバーの古い記録だけ** を消してください（ほかの記録は残す）。",
  SSHD + "sudo -u ubuntu -H bash -c 'ssh-keygen -q -t ed25519 -N \"\" -f /tmp/oldhost; k=$(cut -d\" \" -f1,2 /tmp/oldhost.pub); printf \"%s %s\\n\" \"github.example\" \"$k\" \"[127.0.0.1]:2222\" \"$k\" > ~/.ssh/known_hosts'",
  'K=/home/ubuntu/.ssh/known_hosts; [ -f $K ] && grep -q "^github.example " $K || ng "ほかのサーバーの記録まで消えています。"\nold=$(cut -d" " -f2 /tmp/oldhost.pub); grep "2222" $K | grep -qF "$old" && ng "古い記録が残っています。"\nok "作り直した覚えがないのに出たら、消す前に理由を確かめます。"',
  "ssh-keygen -R '[127.0.0.1]:2222'", "rm ~/.ssh/known_hosts", "ssh-keygen -R '[ホスト]:ポート' を使います。")
N("scp-download-dir", "サーバーからディレクトリごと持ってくる", 2, 60,
  "サーバー（`ubuntu@127.0.0.1`、ポート 2222）の `~/remote/logs` ディレクトリを、中身ごと `/workspace/logs` に持ってきてください。",
  SSHD + "sudo -u ubuntu -H bash -c 'mkdir -p ~/remote/logs/old; echo a > ~/remote/logs/a.log; echo b > ~/remote/logs/old/b.log'",
  '[ -f $W/logs/a.log ] && [ -f $W/logs/old/b.log ] || ng "logs の中身がそろっていません。"\ngrep -q "Accepted publickey" /home/ubuntu/.sshd/log && ok "-r を付けるとディレクトリごと送れます。"\nng "SSH を通した記録がありません。"',
  "scp -r -P 2222 ubuntu@127.0.0.1:remote/logs .", "mkdir logs && scp -P 2222 'ubuntu@127.0.0.1:remote/logs/*.log' logs/", "scp に -r を付け、リモートを先、手元を後に書きます。")
N("rsync-over-ssh", "差分だけをサーバーに送る", 2, 90,
  "`/workspace/site/` の中身を、サーバー（`ubuntu@127.0.0.1`、**ポート 2222**）の `~/remote/site/` に rsync で送ってください（更新日時を保つ）。",
  SSHD + "mkdir -p $W/site/css; echo i > $W/site/index.html; echo c > $W/site/css/a.css; touch -d 2026-03-03 $W/site/index.html; chown -R ubuntu:ubuntu $W/site",
  'D=/home/ubuntu/remote/site; [ -f $D/css/a.css ] || ng "~/remote/site/css/a.css がありません。"\n[ -e $D/site ] && ng "site/site ができています（元の末尾に / を付けます）。"\n[ "$(stat -c %Y $D/index.html)" = "$(stat -c %Y $W/site/index.html)" ] || ng "更新日時が保たれていません。"\ngrep -q "Accepted publickey" /home/ubuntu/.sshd/log && ok "2回目からは変わったファイルだけが送られます。"\nng "SSH を通した記録がありません。"',
  "rsync -az -e 'ssh -p 2222' site/ ubuntu@127.0.0.1:remote/site/", "rsync -az -e 'ssh -p 2222' site ubuntu@127.0.0.1:remote/site/", "-e 'ssh -p 2222' でポートを伝えます。", RS)
N("cert-expiry", "証明書の期限を調べる", 2, 75,
  "`/workspace/server.crt` の **有効期限の行**（`notAfter=...`）を `/workspace/answer.txt` に保存してください。",
  "openssl req -x509 -newkey ec -pkeyopt ec_paramgen_curve:prime256v1 -nodes -keyout /tmp/k -out $W/server.crt -days 47 -subj /CN=shop.example 2>/dev/null",
  answer_is("openssl x509 -in $W/server.crt -noout -enddate", "動いているサイトなら openssl s_client -connect ホスト:443 につなげて同じように調べます。"),
  "openssl x509 -in server.crt -noout -enddate > answer.txt", "openssl x509 -in server.crt -noout -startdate > answer.txt", "openssl x509 に -noout -enddate を付けます。")
N("ssh-tunnel", "SSH のトンネルで届かないポートに入る", 3, 180,
  "手元の **9090 番** を、サーバー（`ubuntu@127.0.0.1`、ポート 2222）から見た `127.0.0.1:8080` につなぐトンネルを **裏で** 開き、`http://localhost:9090/health.json` の応答を `/workspace/answer.txt` に保存してください。トンネルは開いたままにします。",
  WEB + SSHD, 'ss -ltnpH "sport = :9090" 2>/dev/null | grep -q . || ng "9090 番が開いていません。"\npgrep -u ubuntu -x ssh >/dev/null || ng "ssh のトンネルが動いていません。"\n[ -f $W/answer.txt ] && cmp -s $W/.www/health.json $W/answer.txt && ok "外に開けていないデータベースや管理画面に入るときの定番です。"\nng "応答が違います。"',
  "ssh -f -N -L 9090:127.0.0.1:8080 -p 2222 ubuntu@127.0.0.1\ncurl -s http://localhost:9090/health.json > answer.txt", "curl -s http://localhost:8080/health.json > answer.txt", "-L 手元:相手から見た宛先:ポート と、裏で動かす -f -N を使います。")
N("tar-over-ssh", "中間ファイルを作らずにサーバーへ固めて送る", 3, 180,
  "`/workspace/data` ディレクトリを、手元に tar ファイルを作らずに、サーバー（`ubuntu@127.0.0.1`、ポート 2222）の `~/remote/data.tar.gz` として保存してください。",
  SSHD + "mkdir $W/data; for i in 1 2 3; do echo $i > $W/data/$i.txt; done; chown -R ubuntu:ubuntu $W/data",
  'D=/home/ubuntu/remote/data.tar.gz; [ -f $D ] || ng "~/remote/data.tar.gz がありません。"\n[ -z "$(find $W -name "*.tar*")" ] || ng "手元に tar ファイルが残っています。"\n[ "$(tar -tzf $D 2>/dev/null | grep -c "txt$" || true)" = 3 ] && ok "手元の空きが足りないときの移し方です。"\nng "中身がそろっていないか、gzip 形式ではありません。"',
  "tar czf - data | ssh -p 2222 ubuntu@127.0.0.1 'cat > remote/data.tar.gz'", "tar cf - data | ssh -p 2222 ubuntu@127.0.0.1 'cat > remote/data.tar.gz'", "tar の出力先を - にして ssh にパイプし、相手側で cat > ファイル とします。")
N("check-url-list", "URL の一覧から異常なものを洗い出す", 3, 150,
  "`/workspace/urls.txt` の URL を順に確かめ、**ステータスが 200 ではないもの** を `404 http://...` の形（ステータス URL）で、元の順のまま `/workspace/answer.txt` に保存してください。",
  WEB + "printf 'http://localhost:8080/index.html\\nhttp://localhost:8080/none\\nhttp://localhost:8080/health.json\\nhttp://localhost:8080/broken\\nhttp://localhost:8080/old\\n' > $W/urls.txt",
  answer_is("printf '404 http://localhost:8080/none\\n500 http://localhost:8080/broken\\n301 http://localhost:8080/old\\n'", "リンク切れの点検に、そのまま使えます。"),
  "while read -r u; do echo \"$(curl -s -o /dev/null -w '%{http_code}' \"$u\") $u\"; done < urls.txt | grep -v '^200 ' > answer.txt", "while read -r u; do echo \"$(curl -s -o /dev/null -w '%{http_code}' \"$u\") $u\"; done < urls.txt > answer.txt", "while read で1行ずつ curl -w '%{http_code}' を実行し、200 を grep -v で除きます。", ND)
N("retry-until-up", "サービスが応答するまで繰り返し確かめる", 3, 150,
  "`/workspace/start-web.sh` は、起動してから少し後に `http://localhost:8090/health.json` で応答を始めます。これを裏で起動し、**200 が返るまで待ってから**、その応答を `/workspace/answer.txt` に保存してください。",
  "mkdir -p $W/.www; echo '{\"status\":\"up\"}' > $W/.www/health.json; chown -R ubuntu:ubuntu $W/.www\n" + HTTPD + "printf '#!/bin/bash\\nsleep 2\\nexec perl /tmp/httpd.pl 8090 /workspace/.www\\n' > $W/start-web.sh; chmod 755 $W/start-web.sh",
  answer_is("cat $W/.www/health.json", "デプロイの後の確認は、時間を決め打ちせずに応答で判断します。"),
  "nohup ./start-web.sh >/dev/null 2>&1 &\nuntil curl -fs http://localhost:8090/health.json > answer.txt; do sleep 0.5; done", "nohup ./start-web.sh >/dev/null 2>&1 &\ncurl -s http://localhost:8090/health.json > answer.txt || true", "until curl -fs URL; do sleep 1; done で待ちます。-f は 400 以上を失敗として扱います。", ND)
N("self-signed-cert", "検証用の証明書を作る", 3, 150,
  "検証用の自己署名証明書を作ってください。証明書は `/workspace/dev.crt`、秘密鍵は `/workspace/dev.key`（パスフレーズなし）、名前（CN）は `dev.local`、期限は **90日** です。",
  "true", '[ -f $W/dev.crt ] && [ -f $W/dev.key ] || ng "dev.crt と dev.key がそろっていません。"\nopenssl x509 -in $W/dev.crt -noout -subject 2>/dev/null | grep -Eq "CN ?= ?dev.local$" || ng "CN が dev.local ではありません。"\n[ "$(openssl x509 -in $W/dev.crt -noout -pubkey)" = "$(openssl pkey -in $W/dev.key -pubout -passin pass: 2>/dev/null)" ] || ng "鍵と証明書が対になっていないか、鍵にパスフレーズがあります。"\nopenssl x509 -in $W/dev.crt -noout -checkend $((89*86400)) >/dev/null || ng "期限が短すぎます。"\nopenssl x509 -in $W/dev.crt -noout -checkend $((91*86400)) >/dev/null && ng "期限が長すぎます。"\nok "req -x509 は、申請書を作らずに自分で署名します。"',
  "openssl req -x509 -newkey rsa:2048 -nodes -keyout dev.key -out dev.crt -days 90 -subj /CN=dev.local", "openssl req -x509 -newkey rsa:2048 -nodes -keyout dev.key -out dev.crt -subj /CN=dev.local", "openssl req -x509 に -newkey、-nodes、-days、-subj を付けます。")
N("hosts-entry", "ホスト名と IP アドレスを対応付ける", 1, 35,
  "`/workspace/hosts`（`/etc/hosts` の写し）に、`db.internal` が `10.0.0.5` を指す行を **追加** してください（いまある行は残す）。",
  "printf '127.0.0.1 localhost\\n10.0.0.4 web.internal\\n' > $W/hosts",
  'F=$W/hosts; [ -f $F ] || ng "hosts がありません。"\ngrep -qx "127.0.0.1 localhost" $F && grep -qx "10.0.0.4 web.internal" $F || ng "もとからあった行が変わっています。"\ngrep -Eqx "10\\.0\\.0\\.5[[:space:]]+db\\.internal[[:space:]]*" $F && ok "DNS を変える前の動作確認にも使います。終わったら消し忘れに注意します。"\nng "最後の行: $(tail -n 1 $F)"',
  "echo '10.0.0.5 db.internal' >> hosts", "echo 'db.internal 10.0.0.5' >> hosts", "IP アドレス、空白、名前の順に書きます。", ND)
N("scp-download-file", "サーバーのファイルを手元に持ってくる", 1, 45,
  "サーバー（`ubuntu@127.0.0.1`、**ポート 2222**）の `~/remote/report.txt` を、`/workspace/report.txt` に持ってきてください。",
  SSHD + "sudo -u ubuntu -H bash -c 'date +%s%N > ~/remote/report.txt'",
  '[ -f $W/report.txt ] || ng "/workspace/report.txt がありません。"\ncmp -s $W/report.txt /home/ubuntu/remote/report.txt || ng "中身が違います。"\ngrep -q "Accepted publickey" /home/ubuntu/.sshd/log && ok "コピー元が先、コピー先が後です。. は「いまの場所」です。"\nng "SSH を通した記録がありません。"',
  "scp -P 2222 ubuntu@127.0.0.1:remote/report.txt .", "cp ~/remote/report.txt .", "scp -P ポート ユーザー@ホスト:パス 手元の場所 の順です。")
N("curl-resolve", "DNS を変えずに新しいサーバーを試す", 2, 90,
  "`shop.example` はまだ DNS に登録されていません。設定ファイルを変えずに、**`shop.example` の 8080 番を `127.0.0.1` につないで** `http://shop.example:8080/index.html` を取得し、応答ヘッダーも含めた通信の記録（`curl -v` の表示）を `/workspace/answer.txt` に保存してください。",
  WEB, '[ -f $W/answer.txt ] || ng "answer.txt がありません。"\ngrep -qi "^> Host: shop.example:8080" $W/answer.txt || ng "shop.example という名前で送っていません（-v の表示は標準エラー出力に出ます）。"\ngrep -q "^< HTTP/1.1 200" $W/answer.txt && ok "切り替える前の新サーバーを、本番の名前のまま確かめられます。"\nng "200 の応答がありません。"',
  "curl -v --resolve shop.example:8080:127.0.0.1 http://shop.example:8080/index.html > answer.txt 2>&1", "curl -v http://localhost:8080/index.html > answer.txt 2>&1", "--resolve 名前:ポート:アドレス を付けます。記録は 2>&1 で一緒に保存します。", ND)
N("ssh-identity-file", "渡された鍵でサーバーに入る", 2, 90,
  "渡された秘密鍵 `/workspace/deploy_key` を使ってサーバー（`ubuntu@127.0.0.1`、ポート 2222）に入り、`~/remote/version.txt` の中身を `/workspace/answer.txt` に保存してください。鍵の権限が原因で断られたら直します。",
  SSHD + "sudo -u ubuntu -H bash -euo pipefail -c 'echo v$RANDOM > ~/remote/version.txt; ssh-keygen -q -t ed25519 -N \"\" -C deploy -f /workspace/deploy_key; mv /workspace/deploy_key.pub ~/.ssh/authorized_keys; chmod 600 ~/.ssh/authorized_keys; chmod 644 /workspace/deploy_key; ssh-keygen -lf ~/.ssh/authorized_keys | cut -d\" \" -f2 > ~/.sshd/deploy.fp'",
  '[ "$(stat -c %a $W/deploy_key | cut -c2-)" = 00 ] || ng "deploy_key をほかの人が読める状態です。ssh はこの鍵を使いません。"\n[ -f $W/answer.txt ] && cmp -s $W/answer.txt /home/ubuntu/remote/version.txt || ng "version.txt の中身と違います。"\ngrep -F "Accepted publickey" /home/ubuntu/.sshd/log | grep -qF "$(cat /home/ubuntu/.sshd/deploy.fp)" && ok "鍵の権限は 600。広いと UNPROTECTED PRIVATE KEY FILE と出て断られます。"\nng "deploy_key で入った記録がありません。"',
  "chmod 600 deploy_key\nssh -i deploy_key -p 2222 ubuntu@127.0.0.1 cat remote/version.txt > answer.txt", "chmod 600 deploy_key\ncp ~/remote/version.txt answer.txt", "chmod 600 で権限を絞り、ssh -i 鍵 で指定します。")
N("verify-remote-copy", "送ったファイルが壊れていないか確かめる", 3, 180,
  "`/workspace/site` をサーバー（`ubuntu@127.0.0.1`、ポート 2222）の `~/remote/site` に送ってありますが、**1つだけ中身が違います**（サイズと日時は同じ）。そのファイルの、`site` からの相対パス（例: `css/a.css`）を `/workspace/answer.txt` に書いてください。",
  SSHD + "mkdir -p $W/site/css $W/site/js; for f in index.html css/base.css css/print.css js/app.js js/menu.js; do head -c 400 /dev/urandom | base64 > $W/site/$f; done; chown -R ubuntu:ubuntu $W/site; sudo -u ubuntu cp -a $W/site /home/ubuntu/remote/site; R=/home/ubuntu/remote/site/css/print.css; tr 'A-Za-z' 'N-ZA-Mn-za-m' < $W/site/css/print.css > /tmp/x; cat /tmp/x > $R; touch -r $W/site/css/print.css $R",
  '[ -f $W/answer.txt ] || ng "answer.txt がありません。"\na=$(tr -d " \\n" < $W/answer.txt); a=${a#./}\n[ "$a" = css/print.css ] && ok "サイズと日時だけでは分かりません。ハッシュ値か rsync -c で比べます。"\nng "そのファイルは同じ中身です。"',
  "rsync -rcn --out-format=%n -e 'ssh -p 2222' site/ ubuntu@127.0.0.1:remote/site/ > answer.txt", "rsync -rtn --out-format=%n -e 'ssh -p 2222' site/ ubuntu@127.0.0.1:remote/site/ > answer.txt", "rsync の -c は中身のハッシュ値で比べ、-n は送らずに結果だけを見せます。sha256sum の一覧を両側で作って比べても正解です。", RS)
