"""毎日使う基本操作の設問（ファイル・テキスト・権限・プロセス）。

各 Series は番号順。追加は必ず末尾に足す（番号が設問の ID で、学習者の成績と結び付く）。
"""
from lib import Series, answer_is

F = Series("file_ops", 61)
LS, FI, TA, RS, LN = ["linux-ls"], ["linux-find"], ["linux-tar"], ["linux-rsync"], ["linux-ln"]

F("cp-file", "ファイルをコピーする", 1, 20,
  "`/workspace/config.yml` を `/workspace/config.yml.old` という名前でコピーしてください。",
  "echo 'port: 80' > $W/config.yml",
  '[ -f $W/config.yml ] || ng "元の config.yml がなくなっています（mv ではなく cp）。"\n[ -f $W/config.yml.old ] || ng "config.yml.old がありません。"\ncmp -s $W/config.yml $W/config.yml.old && ok "cp 元 先 で複製できます。"\nng "中身が一致しません。"',
  "cp config.yml config.yml.old", "mv config.yml config.yml.old", "コピー元、コピー先の順に書きます。", LS)
F("mv-rename", "ファイル名を変更する", 1, 20,
  "`/workspace/memo.txt` の名前を `/workspace/notes.txt` に変えてください。",
  "echo hello > $W/memo.txt",
  '[ -e $W/memo.txt ] && ng "memo.txt が残っています。"\n[ -f $W/notes.txt ] && grep -qx hello $W/notes.txt && ok "名前の変更も mv です。"\nng "notes.txt がないか、中身が変わっています。"',
  "mv memo.txt notes.txt", "cp memo.txt notes.txt", "移動と改名は同じコマンドです。", LS)
F("mv-into-dir", "ファイルをディレクトリへ移動する", 1, 20,
  "`/workspace/report.pdf` を `/workspace/archive/` の中へ移動してください。",
  "mkdir $W/archive; echo pdf > $W/report.pdf",
  '[ -e $W/report.pdf ] && ng "report.pdf がまだ元の場所にあります。"\n[ -f $W/archive/report.pdf ] && ok "移動先にディレクトリを書くと、その中へ入ります。"\nng "archive/report.pdf がありません。"',
  "mv report.pdf archive/", "mv report.pdf report2.pdf", "mv ファイル ディレクトリ/ と書きます。", LS)
F("rm-file", "不要なファイルを1つ消す", 1, 20,
  "`/workspace/core.dump` を削除してください。`/workspace/core.conf` は残します。",
  "echo x > $W/core.dump; echo y > $W/core.conf",
  '[ -f $W/core.conf ] || ng "core.conf まで消えています。"\n[ -e $W/core.dump ] && ng "core.dump が残っています。"\nok "rm に取り消しはありません。消す前に ls で名前を確かめましょう。"',
  "rm core.dump", "rm core.conf", "消すコマンドは2文字です。", LS)
F("rm-glob", "拡張子でまとめて消す", 1, 25,
  "`/workspace` 直下にある拡張子 `.tmp` のファイルをすべて削除してください。ほかのファイルは残します。",
  "touch $W/a.tmp $W/b.tmp $W/c.tmp $W/keep.txt $W/tmp.conf",
  'n=$(find $W -maxdepth 1 -name "*.tmp" | wc -l); [ "$n" = 0 ] || ng ".tmp が $n 個残っています。"\n[ -f $W/keep.txt ] && [ -f $W/tmp.conf ] || ng "消してはいけないファイルが消えています。"\nok "*.tmp はシェルが一致する名前に展開します。"',
  "rm *.tmp", "rm a.tmp", "* は「何文字でもよい」という意味です。", LS)
F("cp-many-into-dir", "複数のファイルを1回でコピーする", 1, 30,
  "`/workspace/app.conf` と `/workspace/db.conf` を、`/workspace/backup/` の中へ1回のコマンドでコピーしてください。",
  "mkdir $W/backup; echo a > $W/app.conf; echo d > $W/db.conf; echo m > $W/memo.txt",
  'for f in app.conf db.conf; do cmp -s $W/$f $W/backup/$f || ng "backup/$f がないか、中身が違います。"; done\n[ -e $W/backup/memo.txt ] && ng "memo.txt は対象外です。"\nok "最後に書いたディレクトリへ、手前のファイルがすべてコピーされます。"',
  "cp app.conf db.conf backup/", "cp app.conf backup/", "コピー元はいくつでも並べられます。", LS)
F("mkdir-several", "ディレクトリを3つ作る", 1, 25,
  "`/workspace` に `src` `test` `docs` の3つのディレクトリを作ってください。",
  "true",
  'for d in src test docs; do [ -d $W/$d ] || ng "$d がありません。"; done\nok "mkdir も引数をいくつでも受け取れます。"',
  "mkdir src test docs", "mkdir src", "作りたい名前を空白で並べます。", LS)
F("rmdir-empty", "空のディレクトリを消す", 1, 20,
  "空のディレクトリ `/workspace/unused` を削除してください。",
  "mkdir $W/unused $W/used; touch $W/used/a",
  '[ -d $W/used ] || ng "used まで消えています。"\n[ -e $W/unused ] && ng "unused が残っています。"\nok "rmdir は空のときだけ消すので安全です。"',
  "rmdir unused", "rm -r used", "空のディレクトリ専用のコマンドがあります。", LS)
F("cp-hidden-env", "ひな形から .env を作る", 1, 25,
  "`/workspace/.env.example` をコピーして `/workspace/.env` を作ってください。",
  "printf 'APP_ENV=local\\nDB_HOST=db\\n' > $W/.env.example",
  '[ -f $W/.env.example ] || ng ".env.example がなくなっています。"\ncmp -s $W/.env.example $W/.env && ok ". で始まる名前は隠しファイルです。ls -a で見えます。"\nng ".env がないか、中身が違います。"',
  "cp .env.example .env", "touch .env", "普通のファイルと同じように cp できます。", LS)
F("ls-hidden-name", "隠しファイルの名前を調べる", 1, 30,
  "`/workspace/home` に隠しファイルが1つあります。**そのファイル名** を `/workspace/answer.txt` に書いてください。",
  "mkdir $W/home; touch $W/home/readme.txt $W/home/.deploy_key $W/home/todo.md",
  answer_is("echo .deploy_key", "ls -a（または -A）で隠しファイルも表示されます。"),
  "echo .deploy_key > answer.txt", "ls home > answer.txt", "ls にオプションを1つ付けると見えます: `ls -a home`", LS)
F("mv-dir-rename", "ディレクトリの名前を変える", 1, 20,
  "ディレクトリ `/workspace/site-new` の名前を `/workspace/site` に変えてください。",
  "mkdir -p $W/site-new/css; echo h > $W/site-new/index.html",
  '[ -e $W/site-new ] && ng "site-new が残っています。"\n[ -f $W/site/index.html ] && [ -d $W/site/css ] && ok "ディレクトリも mv で改名できます。"\nng "site の中身がそろっていません。"',
  "mv site-new site", "cp -r site-new site", "ファイルの改名と同じコマンドです。", LS)
F("rm-space-name", "空白を含む名前のファイルを消す", 1, 30,
  "`/workspace/old report.txt`（名前に空白があります）を削除してください。`old` と `report.txt` は別のファイルなので残します。",
  "echo 1 > \"$W/old report.txt\"; echo 2 > $W/old; echo 3 > $W/report.txt",
  '[ -f $W/old ] && [ -f $W/report.txt ] || ng "別のファイルを消しています（空白で2つの引数に分かれました）。"\n[ -e "$W/old report.txt" ] && ng "old report.txt が残っています。"\nok "空白を含む名前は引用符で囲みます。"',
  "rm 'old report.txt'", "rm old report.txt", "名前全体を引用符で囲みます。", LS)
F("tar-create-gz", "ディレクトリを tar.gz にまとめる", 1, 40,
  "`/workspace/logs` ディレクトリを `/workspace/logs.tar.gz` にまとめてください（gzip 圧縮）。",
  "mkdir $W/logs; for i in 1 2 3; do seq 200 > $W/logs/app$i.log; done",
  '[ -f $W/logs.tar.gz ] || ng "logs.tar.gz がありません。"\ngzip -t $W/logs.tar.gz 2>/dev/null || ng "gzip で圧縮されていません（z を付けます）。"\nn=$(tar -tzf $W/logs.tar.gz | grep -c "\\.log$" || true); [ "$n" = 3 ] && ok "c=作成 z=gzip f=ファイル名 の順で覚えます。"\nng "ログが $n 個しか入っていません。"',
  "tar czf logs.tar.gz logs", "tar cf logs.tar.gz logs", "tar の c（作成）z（gzip）f（ファイル名）を使います。", TA)
F("tar-extract-gz", "tar.gz を展開する", 1, 30,
  "`/workspace/release.tar.gz` を `/workspace` に展開してください（`release/` ができます）。",
  "mkdir -p /tmp/b/release/bin; echo 1.2 > /tmp/b/release/VERSION; echo x > /tmp/b/release/bin/app; tar -czf $W/release.tar.gz -C /tmp/b release",
  '[ -f $W/release/VERSION ] && [ -f $W/release/bin/app ] && ok "x=展開。圧縮形式は自動で判別されるので tar xf でも展開できます。"\nng "release/ が展開されていません。"',
  "tar xzf release.tar.gz", "tar tzf release.tar.gz", "作成の c を、展開の x に変えます。", TA)
F("tar-list", "展開せずにアーカイブの中身を見る", 1, 30,
  "`/workspace/data.tar.gz` に入っているものの一覧を、展開せずに `/workspace/answer.txt` に保存してください。",
  "mkdir -p /tmp/b/data; touch /tmp/b/data/a.csv /tmp/b/data/b.csv; tar -czf $W/data.tar.gz -C /tmp/b data",
  '[ -e $W/data ] && ng "展開されています。一覧だけを出してください。"\n[ -f $W/answer.txt ] || ng "answer.txt がありません。"\n[ "$(sort $W/answer.txt | awk "{print \\$NF}")" = "$(tar -tzf $W/data.tar.gz | sort)" ] && ok "t=一覧。展開前に中身を確かめる習慣をつけましょう。"\nng "一覧が違います。"',
  "tar tzf data.tar.gz > answer.txt", "ls > answer.txt", "x の代わりに t（一覧）を使います。", TA)
F("gunzip-file", ".gz のファイルを元に戻す", 1, 20,
  "`/workspace/access.log.gz` を解凍して `/workspace/access.log` にしてください。",
  "seq 50 > $W/access.log; gzip $W/access.log",
  '[ -f $W/access.log ] && [ "$(wc -l < $W/access.log)" = 50 ] && ok "gunzip は gzip -d と同じです。中を見るだけなら zcat や zless が便利です。"\nng "access.log がないか、中身が違います。"',
  "gunzip access.log.gz", "mv access.log.gz access.log", "gzip の逆のコマンドです。", TA)
F("zip-create", "zip にまとめる", 1, 30,
  "`/workspace/photos` ディレクトリを中身ごと `/workspace/photos.zip` にまとめてください。",
  "mkdir $W/photos; for i in 1 2 3; do echo $i > $W/photos/p$i.jpg; done",
  '[ -f $W/photos.zip ] || ng "photos.zip がありません。"\nn=$(unzip -Z1 $W/photos.zip | grep -c "jpg$" || true); [ "$n" = 3 ] && ok "zip はディレクトリの中身に -r が要ります。"\nng "写真が $n 個しか入っていません（-r を付けましたか）。"',
  "zip -qr photos.zip photos", "zip -q photos.zip photos", "ディレクトリの中まで入れるオプションが要ります。", TA)
F("find-by-name", "名前でファイルを探す", 1, 40,
  "`/workspace/project` のどこかに `settings.json` があります。**そのパス** を `/workspace/answer.txt` に書いてください。",
  "mkdir -p $W/project/{app,lib,etc}/{x,y}; touch $W/project/lib/y/settings.json $W/project/app/x/setting.json",
  '[ -f $W/answer.txt ] || ng "answer.txt がありません。"\na=$(sed "s#^\\./##; s#^/workspace/##; s/[[:space:]]*$//" $W/answer.txt); [ "$a" = project/lib/y/settings.json ] && ok "find 場所 -name 名前 で下の階層まで探せます。"\nng "パスが違います。"',
  "find project -name settings.json > answer.txt", "ls project > answer.txt", "find 場所 -name 名前 の形です。", FI)
F("find-dirs", "ディレクトリだけを探す", 1, 40,
  "`/workspace/repo` の下にある `cache` という名前の **ディレクトリ** の一覧を `/workspace/answer.txt` に保存してください（同じ名前のファイルもあります）。",
  "mkdir -p $W/repo/{web,api}/cache $W/repo/docs; touch $W/repo/docs/cache",
  '[ -f $W/answer.txt ] || ng "answer.txt がありません。"\ngot=$(sed "s#^/workspace/##; s#^\\./##" $W/answer.txt | sort | tr "\\n" " "); [ "$got" = "repo/api/cache repo/web/cache " ] && ok "-type d はディレクトリ、-type f はファイルです。"\nng "一覧が違います（ファイルが混ざっていませんか）。"',
  "find repo -type d -name cache > answer.txt", "find repo -name cache > answer.txt", "種類を絞る -type を使います。", FI)
F("ln-s-basic", "シンボリックリンクを作る", 1, 30,
  "`/workspace/latest.log` という名前で、`/workspace/logs/app-1225.log` を指すシンボリックリンクを作ってください。",
  "mkdir $W/logs; echo ok > $W/logs/app-1225.log",
  '[ -L $W/latest.log ] || ng "latest.log がシンボリックリンクではありません。"\ngrep -qx ok $W/latest.log 2>/dev/null && ok "ln -s 実体 リンク名 の順です。"\nng "リンクの先が開けません。"',
  "ln -s logs/app-1225.log latest.log", "ln -s latest.log logs/app-1225.log 2>/dev/null || true", "ln -s 実体 リンク名 の順に書きます。", LN)
F("du-human", "ディレクトリの大きさを読みやすく表示する", 1, 30,
  "`/workspace/uploads` の合計サイズを、`12M` のような読みやすい単位で `/workspace/answer.txt` に保存してください（`du` の出力のままでよい）。",
  "mkdir $W/uploads; head -c 12M /dev/zero > $W/uploads/a.bin",
  '[ -f $W/answer.txt ] || ng "answer.txt がありません。"\n[ "$(wc -l < $W/answer.txt)" -le 1 ] || ng "合計の1行だけにしてください。"\ngrep -Eq "^1[23]M" $W/answer.txt && ok "du -sh は s=合計だけ、h=読みやすい単位 です。"\nng "読みやすい単位になっていません。"',
  "du -sh uploads > answer.txt", "du -s uploads > answer.txt", "s（合計だけ）と h（読みやすい単位）を付けます。", ["ts-df-du"])
F("du-sort-top", "大きいディレクトリを順に並べる", 2, 60,
  "`/workspace/var` の直下にあるディレクトリを、使用量の **大きい順** に並べ、一番大きいものの名前（例: `log`）を `/workspace/answer.txt` に書いてください。",
  "mkdir -p $W/var/{log,cache,lib,spool}; head -c 2M /dev/zero > $W/var/log/a; head -c 9M /dev/zero > $W/var/cache/a; head -c 4M /dev/zero > $W/var/lib/a; echo > $W/var/spool/a",
  answer_is("echo cache", "du -sh * | sort -h は容量調査の決まり文句です。"),
  "du -sh var/* | sort -h | tail -n 1\necho cache > answer.txt", "ls var | head -n 1 | sed s/cache/log/ > answer.txt",
  "du -sh の結果を sort -h（読みやすい単位を大きさ順に並べる）に渡します。", ["ts-df-du"])
F("rsync-basic", "rsync でディレクトリの中身をコピーする", 2, 60,
  "`/workspace/src/` の **中身** を、更新日時と権限を保ったまま `/workspace/dst/` に rsync でコピーしてください。`dst/src/` ができてはいけません。",
  "mkdir -p $W/src/css $W/dst; echo i > $W/src/index.html; echo c > $W/src/css/a.css; chmod 640 $W/src/index.html; touch -d 2026-01-02 $W/src/index.html",
  '[ -e $W/dst/src ] && ng "dst/src/ ができています（コピー元の末尾に / を付けます）。"\n[ -f $W/dst/css/a.css ] || ng "中のディレクトリがコピーされていません。"\n[ "$(stat -c "%a %Y" $W/src/index.html)" = "$(stat -c "%a %Y" $W/dst/index.html 2>/dev/null)" ] && ok "-a は権限・日時・リンクを保ちます。元の末尾の / は「中身だけ」の意味です。"\nng "権限か更新日時が保たれていません。"',
  "rsync -a src/ dst/", "rsync -a src dst/", "コピー元の末尾の / があるかないかで結果が変わります。", RS)
F("rsync-dry-run", "消える前に rsync の結果を確かめる", 2, 60,
  "`rsync -a --delete new/ live/` を実行すると何が起きるかを、**実際には変更せず** に調べ、出力を `/workspace/answer.txt` に保存してください（ファイル名が出るようにします）。",
  "mkdir $W/new $W/live; echo 222 > $W/new/a.txt; echo 1 > $W/live/a.txt; echo x > $W/live/only-live.txt",
  '[ -f $W/live/only-live.txt ] && grep -qx 1 $W/live/a.txt || ng "live が変更されています（-n を付け忘れていませんか）。"\n[ -f $W/answer.txt ] || ng "answer.txt がありません。"\ngrep -q "deleting only-live.txt" $W/answer.txt && grep -q "a.txt" $W/answer.txt && ok "--delete の前には必ず -n（dry run）で確かめます。"\nng "削除の予定が出力にありません（-v と --delete を付けます）。"',
  "rsync -avn --delete new/ live/ > answer.txt", "rsync -an new/ live/ > answer.txt", "-n は実行せず予定だけ、-v は名前を表示します。", RS)
F("cp-archive", "日時・権限・リンクを保ってコピーする", 2, 60,
  "`/workspace/etc` ディレクトリを、**更新日時・権限・シンボリックリンクをそのまま保って** `/workspace/etc.bak` にコピーしてください。",
  "mkdir -p $W/etc; echo a > $W/etc/app.conf; chmod 600 $W/etc/app.conf; touch -d 2025-05-05 $W/etc/app.conf; ln -s app.conf $W/etc/default",
  '[ -L $W/etc.bak/default ] || ng "リンクが普通のファイルになっています。"\n[ "$(stat -c "%a %Y" $W/etc/app.conf)" = "$(stat -c "%a %Y" $W/etc.bak/app.conf)" ] && ok "cp -a は設定ディレクトリの控えに向いています。"\nng "権限か更新日時が変わっています。"',
  "cp -a etc etc.bak", "cp -rL etc etc.bak", "全部を保つオプションが1つあります（archive の a）。", LS)
F("diff-patch-save", "変更点をパッチとして保存する", 2, 60,
  "`/workspace/app.conf.orig` と `/workspace/app.conf` の違いを、ユニファイド形式で `/workspace/change.patch` に保存してください。",
  "printf 'port=80\\nhost=a\\nlog=info\\n' > $W/app.conf.orig; printf 'port=8080\\nhost=a\\nlog=info\\n' > $W/app.conf",
  '[ -f $W/change.patch ] || ng "change.patch がありません。"\nt=$(mktemp); cp $W/app.conf.orig $t; patch -s $t $W/change.patch >/dev/null 2>&1 || ng "パッチとして当てられません（-u を付けましたか）。"\ngrep -q "^@@" $W/change.patch || ng "ユニファイド形式ではありません。"\ncmp -s $t $W/app.conf && ok "diff -u 古い 新しい の順です。"\nng "向きが逆です。"',
  "diff -u app.conf.orig app.conf > change.patch || true", "diff -u app.conf app.conf.orig > change.patch || true", "diff -u 古いファイル 新しいファイル の順です。")
F("patch-apply", "受け取ったパッチを当てる", 2, 60,
  "`/workspace/fix.patch` を `/workspace/server.conf` に当ててください。",
  "printf 'listen 80\\nworkers 2\\n' > $W/server.conf; printf 'listen 443\\nworkers 2\\n' > /tmp/n; (cd $W; diff -u server.conf /tmp/n > fix.patch || true)",
  'grep -qx "listen 443" $W/server.conf && grep -qx "workers 2" $W/server.conf && ok "patch ファイル < パッチ で当てます。--dry-run で試せます。"\nng "server.conf が変わっていません。"',
  "patch server.conf < fix.patch", "patch --dry-run server.conf < fix.patch", "パッチは標準入力から渡します。")
F("find-or", "2種類の拡張子をまとめて探す", 2, 60,
  "`/workspace/media` の下から、拡張子が `.jpg` **または** `.png` のファイルをすべて探し、一覧を `/workspace/answer.txt` に保存してください。",
  "mkdir -p $W/media/{a,b}; touch $W/media/a/1.jpg $W/media/b/2.png $W/media/b/3.gif $W/media/4.jpg",
  '[ -f $W/answer.txt ] || ng "answer.txt がありません。"\n[ "$(xargs -n1 basename < $W/answer.txt | sort | tr "\\n" " ")" = "1.jpg 2.png 4.jpg " ] && ok "-o は「または」です。"\nng "一覧が違います。"',
  "find media -name '*.jpg' -o -name '*.png' > answer.txt", "find media -name '*.jpg' -name '*.png' > answer.txt || true; echo >> answer.txt", "条件の間に -o（または）を置きます。", FI)
F("find-recent-day", "24時間以内に変わったファイルを探す", 2, 60,
  "`/workspace/etc` の下で、**過去24時間以内に変更された** ファイルの一覧を `/workspace/answer.txt` に保存してください。",
  "mkdir -p $W/etc/x; touch $W/etc/new.conf $W/etc/x/new2.conf; touch -d '3 days ago' $W/etc/old.conf",
  '[ -f $W/answer.txt ] || ng "answer.txt がありません。"\n[ "$(xargs -n1 basename < $W/answer.txt | sort | tr "\\n" " ")" = "new.conf new2.conf " ] && ok "障害の直前に何が変わったかを調べるときの定番です。"\nng "一覧が違います。"',
  "find etc -type f -mtime -1 > answer.txt", "find etc -type f -mtime +1 > answer.txt", "-mtime の数の前に付ける符号で「以内」と「より前」が変わります。", FI)
F("rm-dash-name", "- で始まる名前のファイルを消す", 2, 45,
  "間違って `/workspace/-rf` という名前のファイルができました。これだけを削除してください。",
  "cd $W && : > ./-rf && touch keep1 keep2",
  '[ -f $W/keep1 ] && [ -f $W/keep2 ] || ng "ほかのファイルまで消えています。"\n[ -e $W/-rf ] && ng "-rf が残っています。"\nok "./ を付けるか、-- の後に書くと、オプションと見なされません。"',
  "rm -- -rf", "rm -rf 2>/dev/null || true", "オプションではないことを伝える書き方があります: `./名前` か `--`")
F("keep-latest-backups", "新しい3世代だけ残して古い控えを消す", 3, 120,
  "`/workspace/backup` にある `db-*.sql.gz` のうち、**更新日時が新しい3つだけ** を残し、残りを削除してください（ファイル名の順番は日時の順番と違います）。",
  "mkdir $W/backup; i=0; for n in e b g a d f c; do echo $n > $W/backup/db-$n.sql.gz; touch -d \"2026-12-0$((i+1))\" $W/backup/db-$n.sql.gz; i=$((i+1)); done; touch $W/backup/README",
  '[ -f $W/backup/README ] || ng "README まで消えています。"\n[ "$(cd $W/backup && ls db-* | tr "\\n" " ")" = "db-c.sql.gz db-d.sql.gz db-f.sql.gz " ] && ok "ls -t（新しい順）と tail -n +4（4行目から）の組み合わせです。"\nng "残っているのは $(cd $W/backup && ls db-* 2>/dev/null | tr "\\n" " ") です。"',
  "cd backup && ls -t db-*.sql.gz | tail -n +4 | xargs rm --", "cd backup && ls db-*.sql.gz | tail -n +4 | xargs rm --", "ls -t で新しい順に並べ、4つ目以降を xargs で rm に渡します。", LS)
F("find-prune", "特定のディレクトリを除いて探す", 3, 120,
  "`/workspace/app` の下から `*.js` を探し、**`node_modules` の中は除いて**、一覧を `/workspace/answer.txt` に保存してください。",
  "mkdir -p $W/app/{src,web}/node_modules/x $W/app/src/lib; touch $W/app/src/a.js $W/app/src/lib/b.js $W/app/src/node_modules/x/c.js $W/app/web/node_modules/x/d.js $W/app/web/e.js",
  '[ -f $W/answer.txt ] || ng "answer.txt がありません。"\ngrep -q node_modules $W/answer.txt && ng "node_modules の中が混ざっています。"\n[ "$(xargs -n1 basename < $W/answer.txt | sort | tr "\\n" " ")" = "a.js b.js e.js " ] && ok "-prune は入る前に止まるので、-not -path より速く終わります。"\nng "一覧が違います。"',
  "find app -name node_modules -prune -o -name '*.js' -print > answer.txt", "find app -name '*.js' > answer.txt", "-prune の後に -o と -print を続けるか、-not -path '*/node_modules/*' を使います。", FI)
F("find-duplicates", "中身が同じファイルを見つける", 3, 150,
  "`/workspace/files` の中に、名前は違うが中身が同じファイルが1組あります。**2つのファイル名** を名前順に1行ずつ `/workspace/answer.txt` に書いてください。",
  "mkdir $W/files; for i in $(seq 1 9); do echo \"data $i\" > $W/files/f$i.dat; done; cp $W/files/f7.dat $W/files/f2.dat",
  answer_is("printf 'f2.dat\\nf7.dat\\n'", "チェックサムで並べ替え、先頭64文字で重複を探します。"),
  "cd files && sha256sum * | sort | uniq -w64 -D | awk '{print $2}' | sort > ../answer.txt", "cd files && ls | head -n 2 > ../answer.txt",
  "sha256sum の結果を sort し、uniq の -w64（先頭64文字だけ比べる）と -D（重複をすべて出す）に渡します。")
F("release-switch", "新しいリリースを展開して切り替える", 3, 150,
  "`/workspace/app-3.tar.gz` を `/workspace/releases/3/` に展開し（中身が直接 `3/` に入るように）、`/workspace/current` のリンク先を `releases/3` に切り替えてください。",
  "mkdir -p $W/releases/2 /tmp/b/app-3; echo 2 > $W/releases/2/VERSION; ln -s releases/2 $W/current; echo 3 > /tmp/b/app-3/VERSION; tar -czf $W/app-3.tar.gz -C /tmp/b app-3",
  '[ -f $W/releases/3/VERSION ] || ng "releases/3/VERSION がありません（余分な階層があるか、展開されていません）。"\n[ -e $W/releases/2/current ] || [ -L $W/releases/2/3 ] && ng "古いリリースの中にリンクができています（ln に -n が要ります）。"\n[ "$(cat $W/current/VERSION)" = 3 ] && [ -f $W/releases/2/VERSION ] && ok "展開してからリンクを差し替えるので、戻すのも一瞬です。"\nng "current がまだ新しいリリースを指していません。"',
  "mkdir releases/3 && tar xzf app-3.tar.gz -C releases/3 --strip-components=1\nln -sfn releases/3 current", "mkdir releases/3 && tar xzf app-3.tar.gz -C releases/3\nln -sfn releases/3 current",
  "--strip-components=1 で先頭の階層を外し、ln -sfn でリンクを差し替えます。", TA)
F("rename-add-date", "ファイル名にまとめて日付を付ける", 3, 120,
  "`/workspace/reports` にある `*.csv` の名前を、すべて `20261225-元の名前` に変えてください（例: `sales.csv` → `20261225-sales.csv`）。",
  "mkdir $W/reports; echo 1 > $W/reports/sales.csv; echo 2 > $W/reports/stock.csv; echo 3 > \"$W/reports/new users.csv\"; echo n > $W/reports/note.txt",
  '[ -f $W/reports/note.txt ] || ng "note.txt は対象外です。"\nfor n in sales stock "new users"; do [ -f "$W/reports/20261225-$n.csv" ] || ng "20261225-$n.csv がありません。"; done\nok "変数を引用符で囲んでおくと、空白を含む名前でも壊れません。"',
  "cd reports && for f in *.csv; do mv -- \"$f\" \"20261225-$f\"; done", "cd reports && for f in *.csv; do mv -- $f 20261225-$f 2>/dev/null || true; done",
  "for f in *.csv で1つずつ mv します。変数は \"$f\" と囲みます。")

T = Series("text_pipe", 71)
GR, AS = ["linux-grep"], ["linux-awk-sed"]
LOG = "for i in $(seq 1 40); do printf '10:%02d INFO  request id=%d ok\\n' $i $i; done > $W/app.log; printf '10:41 ERROR db timeout\\n10:42 WARN  retry\\n10:43 ERROR db timeout\\n' >> $W/app.log\n"
T("echo-to-file", "1行をファイルに書き込む", 1, 20,
  "`/workspace/VERSION` というファイルを作り、`1.4.0` とだけ書いてください。",
  "true", '[ -f $W/VERSION ] && [ "$(cat $W/VERSION)" = 1.4.0 ] && ok "> は上書き、>> は追記です。"\nng "VERSION がないか、中身が違います。"',
  "echo 1.4.0 > VERSION", "echo VERSION 1.4.0 > VERSION", "echo の出力を > でファイルへ送ります。")
T("head-lines", "先頭の5行を取り出す", 1, 20,
  "`/workspace/app.log` の **先頭5行** を `/workspace/answer.txt` に保存してください。",
  LOG, answer_is("head -n 5 $W/app.log", "head の既定は10行です。-n で行数を変えます。"),
  "head -n 5 app.log > answer.txt", "head app.log > answer.txt", "head に行数を渡します。")
T("tail-lines", "末尾の3行を取り出す", 1, 20,
  "`/workspace/app.log` の **末尾3行** を `/workspace/answer.txt` に保存してください。",
  LOG, answer_is("tail -n 3 $W/app.log", "ログは末尾が最新です。tail -f なら流れ続けるログを追えます。"),
  "tail -n 3 app.log > answer.txt", "head -n 3 app.log > answer.txt", "head の反対のコマンドです。")
T("grep-basic", "文字列を含む行を抜き出す", 1, 20,
  "`/workspace/app.log` から `ERROR` を含む行だけを `/workspace/answer.txt` に保存してください。",
  LOG, answer_is("grep ERROR $W/app.log", "grep 文字列 ファイル の順です。"),
  "grep ERROR app.log > answer.txt", "grep WARN app.log > answer.txt", "grep 文字列 ファイル の形です。", GR)
T("grep-i", "大文字と小文字を区別せずに探す", 1, 25,
  "`/workspace/mail.log` から `warning` を含む行を、**大文字・小文字を区別せず** に `/workspace/answer.txt` に保存してください。",
  "printf 'ok\\nWARNING: disk\\nwarning: cpu\\nWarning mem\\nwarm\\n' > $W/mail.log",
  answer_is("grep -i warning $W/mail.log", "-i は ignore case の i です。"),
  "grep -i warning mail.log > answer.txt", "grep warning mail.log > answer.txt", "grep に -i を付けます。", GR)
T("grep-n", "一致した行を行番号付きで表示する", 1, 25,
  "`/workspace/nginx.conf` から `listen` を含む行を、**行番号付き** で `/workspace/answer.txt` に保存してください。",
  "printf 'user www;\\nserver {\\n  listen 80;\\n  listen 443 ssl;\\n  root /srv;\\n}\\n' > $W/nginx.conf",
  answer_is("grep -n listen $W/nginx.conf", "行番号が分かれば vim +番号 ファイル で直接開けます。"),
  "grep -n listen nginx.conf > answer.txt", "grep listen nginx.conf > answer.txt", "番号の n です。", GR)
T("grep-v", "いらない行を取り除く", 1, 25,
  "`/workspace/access.log` から `healthcheck` を含む行を **除いた** 残りを `/workspace/answer.txt` に保存してください。",
  "for i in 1 2 3 4 5 6; do echo \"GET /healthcheck $i\"; echo \"GET /item/$i\"; done > $W/access.log",
  answer_is("grep -v healthcheck $W/access.log", "-v は一致しない行だけを出します。"),
  "grep -v healthcheck access.log > answer.txt", "grep healthcheck access.log > answer.txt", "一致を反転させるオプションです。", GR)
T("grep-r", "ディレクトリの中から文字列を探す", 1, 30,
  "`/workspace/config` の下の全ファイルから `db.internal` を含む行を探し、結果を `/workspace/answer.txt` に保存してください（ファイル名付きのままでよい）。",
  "mkdir -p $W/config/env; echo 'HOST=db.internal' > $W/config/env/prod; echo 'HOST=localhost' > $W/config/env/dev; echo '- db.internal' > $W/config/hosts.yml",
  '[ -f $W/answer.txt ] || ng "answer.txt がありません。"\n[ "$(grep -c "db.internal" $W/answer.txt || true)" = 2 ] && grep -q "env/prod" $W/answer.txt && grep -q hosts.yml $W/answer.txt && ok "grep -r は設定がどこにあるか探すときの最初の一手です。"\nng "結果が足りないか、ファイル名が付いていません。"',
  "grep -r db.internal config > answer.txt", "grep db.internal config/* > answer.txt 2>/dev/null || true", "下の階層まで探すオプションを付けます。", GR)
T("grep-l", "文字列を含むファイル名だけを出す", 1, 30,
  "`/workspace/logs` にある `*.log` のうち、`panic` を含む **ファイルの名前だけ** を `/workspace/answer.txt` に保存してください。",
  "mkdir $W/logs; printf 'panic\\npanic\\n' > $W/logs/a.log; echo ok > $W/logs/b.log; echo 'kernel panic' > $W/logs/c.log",
  '[ -f $W/answer.txt ] || ng "answer.txt がありません。"\n[ "$(sed "s#.*/##" $W/answer.txt | sort | tr "\\n" " ")" = "a.log c.log " ] && ok "-l は list の l。1ファイル1行になります。"\nng "ファイル名だけの一覧になっていません。"',
  "grep -l panic logs/*.log > answer.txt", "grep panic logs/*.log > answer.txt", "行ではなくファイル名を出すオプションです。", GR)
T("wc-lines", "行数を数える", 1, 20,
  "`/workspace/users.txt` の **行数** を `/workspace/answer.txt` に保存してください（ファイル名が付いてもよい）。",
  "seq -f 'user%g' 137 > $W/users.txt",
  '[ -f $W/answer.txt ] && [ "$(awk "{print \\$1; exit}" $W/answer.txt)" = 137 ] && ok "wc -l は行数、-w は単語数、-c はバイト数です。"\nng "行数が違います。"',
  "wc -l users.txt > answer.txt", "wc -c users.txt > answer.txt", "wc に l を付けます。")
T("sort-basic", "名前順に並べ替える", 1, 20,
  "`/workspace/hosts.txt` を名前順に並べ替えて `/workspace/answer.txt` に保存してください。",
  "printf 'web2\\ndb1\\nweb1\\napp1\\n' > $W/hosts.txt",
  answer_is("sort $W/hosts.txt", "sort は元のファイルを変えません。"),
  "sort hosts.txt > answer.txt", "cat hosts.txt > answer.txt", "並べ替えのコマンドそのままです。")
T("sort-numeric", "数の大きさで並べ替える", 1, 25,
  "`/workspace/sizes.txt`（1行に1つの数）を **数として小さい順** に並べ替え、`/workspace/answer.txt` に保存してください。",
  "printf '100\\n9\\n25\\n1000\\n3\\n' > $W/sizes.txt",
  answer_is("sort -n $W/sizes.txt", "-n がないと 100 が 25 より前に来ます。"),
  "sort -n sizes.txt > answer.txt", "sort sizes.txt > answer.txt", "数として比べるオプションを付けます。")
T("cat-join", "2つのファイルをつなげる", 1, 20,
  "`/workspace/part1.txt` と `/workspace/part2.txt` をこの順でつなげて `/workspace/all.txt` を作ってください。",
  "printf 'a\\nb\\n' > $W/part1.txt; printf 'c\\nd\\n' > $W/part2.txt",
  '[ -f $W/all.txt ] && [ "$(tr "\\n" " " < $W/all.txt)" = "a b c d " ] && ok "cat はもともと、つなげる（concatenate）ためのコマンドです。"\nng "all.txt がないか、順番が違います。"',
  "cat part1.txt part2.txt > all.txt", "cat part2.txt part1.txt > all.txt", "cat にファイルを2つ渡します。")
T("cut-csv-col", "CSV の2列目を取り出す", 1, 30,
  "`/workspace/list.csv` の **2列目** を `/workspace/answer.txt` に保存してください（区切りはカンマ）。",
  "printf 'id,name,age\\n1,sato,30\\n2,suzuki,41\\n' > $W/list.csv",
  answer_is("cut -d, -f2 $W/list.csv", "-d は区切り（delimiter）、-f は列（field）です。"),
  "cut -d, -f2 list.csv > answer.txt", "cut -f2 list.csv > answer.txt", "cut に区切り文字と列番号を渡します。")
T("command-to-file", "コマンドの結果をファイルに残す", 1, 20,
  "`/workspace/bin` の中身の一覧を `/workspace/list.txt` に保存してください（`ls` の出力のままでよい）。",
  "mkdir $W/bin; touch $W/bin/{backup,deploy,restart}.sh",
  '[ -f $W/list.txt ] || ng "list.txt がありません。"\nfor n in backup deploy restart; do grep -q "$n.sh" $W/list.txt || ng "$n.sh がありません。"; done\nok "画面に出る内容は、> でそのままファイルに残せます。"',
  "ls bin > list.txt", "ls > list.txt", "ls の後ろに > ファイル名 を付けます。", LS)
T("sed-replace-out", "文字列を置き換えて別ファイルに出す", 2, 45,
  "`/workspace/index.html` の `http://` を **すべて** `https://` に置き換えた結果を `/workspace/new.html` に保存してください（元のファイルは変えない）。",
  "printf '<a href=\"http://a.example\">http://a.example</a>\\n<img src=\"http://b.example/x.png\">\\n' > $W/index.html",
  'grep -q "http://" $W/index.html || ng "元のファイルが変わっています。"\n[ -f $W/new.html ] || ng "new.html がありません。"\ngrep -q "http://" $W/new.html && ng "http:// が残っています（1行に2つある行は g が要ります）。"\n[ "$(grep -o "https://" $W/new.html | wc -l)" = 3 ] && ok "s|前|後|g と書くと / を含む文字列も読みやすく書けます。"\nng "置き換えた数が違います。"',
  "sed 's|http://|https://|g' index.html > new.html", "sed 's|http://|https://|' index.html > new.html", "sed の s コマンドに g を付けると、1行の中の全部が対象になります。", AS)
T("sed-delete-match", "一致した行をファイルから消す", 2, 45,
  "`/workspace/known_hosts` から `192.0.2.10` で始まる行を **ファイルの中から直接** 削除してください。`192.0.2.100` の行は残します。",
  "printf '192.0.2.1 ssh-ed25519 AAA1\\n192.0.2.10 ssh-ed25519 AAA2\\n192.0.2.100 ssh-ed25519 AAA3\\n' > $W/known_hosts",
  'grep -q "^192.0.2.10 " $W/known_hosts && ng "192.0.2.10 の行が残っています。"\n[ "$(wc -l < $W/known_hosts)" = 2 ] && grep -q AAA3 $W/known_hosts && ok "sed -i で直接書き換えます。消す前に -i なしで試すと安全です。"\nng "余分な行まで消えています。"',
  "sed -i '/^192\\.0\\.2\\.10 /d' known_hosts", "sed -i '/^192.0.2.10/d' known_hosts", "/パターン/d で一致した行を消します。空白まで含めると 100 と区別できます。", AS)
T("awk-first-col", "1列目だけを取り出す", 2, 40,
  "`/workspace/access.log` の各行から **1列目（IP アドレス）** だけを `/workspace/answer.txt` に保存してください。列の間の空白の数はそろっていません。",
  "printf '10.0.0.1   - GET /\\n10.0.0.2 -  GET /a\\n10.0.0.1  -   GET /b\\n' > $W/access.log",
  answer_is("awk '{print \\$1}' $W/access.log".replace("\\$", "$"), "awk は空白がいくつ続いても1つの区切りと見なします。"),
  "awk '{print $1}' access.log > answer.txt", "cut -d' ' -f4 access.log > answer.txt", "awk の $1 が1列目です。", AS)
T("awk-status-filter", "5xx のアクセスだけを抜き出す", 2, 60,
  "`/workspace/access.log` は `IP パス ステータス 時間(ms)` の順です。**ステータスが 500 以上** の行を `/workspace/answer.txt` に保存してください。",
  "printf '10.0.0.1 / 200 12\\n10.0.0.2 /pay 502 900\\n10.0.0.3 /500 200 8\\n10.0.0.4 /api 500 41\\n10.0.0.5 /x 404 5\\n' > $W/access.log",
  answer_is("printf '10.0.0.2 /pay 502 900\\n10.0.0.4 /api 500 41\\n'", "列を指定できるので、/500 というパスには反応しません。"),
  "awk '$3 >= 500' access.log > answer.txt", "grep 500 access.log > answer.txt", "awk は 条件 だけを書くと、合う行を表示します。", AS)
T("sort-uniq-count", "同じ値の数を数えて多い順に並べる", 2, 60,
  "`/workspace/agents.txt` の同じ行を数え、**多い順** に `/workspace/answer.txt` に保存してください（`uniq -c` の形式のまま）。",
  "printf '%s\\n' Safari Chrome Chrome Firefox Safari Chrome Chrome Safari Chrome > $W/agents.txt",
  answer_is("sort $W/agents.txt | uniq -c | sort -rn", "sort | uniq -c | sort -rn はログ調査で最もよく使う並びです。"),
  "sort agents.txt | uniq -c | sort -rn > answer.txt", "uniq -c agents.txt | sort -rn > answer.txt", "uniq は隣どうしの重複しか数えないので、先に sort します。")
T("grep-exclude-dir", "特定のディレクトリを除いて検索する", 2, 60,
  "`/workspace/app` の下から `API_KEY` を含むファイル名を探し、`vendor` ディレクトリは **除いて** `/workspace/answer.txt` に保存してください。",
  "mkdir -p $W/app/{src,vendor/lib,conf}; echo 'API_KEY=1' > $W/app/src/a.rb; echo 'API_KEY' > $W/app/vendor/lib/b.rb; echo 'x API_KEY' > $W/app/conf/c.yml",
  '[ -f $W/answer.txt ] || ng "answer.txt がありません。"\ngrep -q vendor $W/answer.txt && ng "vendor の中が混ざっています。"\n[ "$(sed "s#.*/##" $W/answer.txt | sort | tr "\\n" " ")" = "a.rb c.yml " ] && ok "--exclude-dir は node_modules や .git を外すときにも使います。"\nng "ファイル名の一覧になっていません。"',
  "grep -rl --exclude-dir=vendor API_KEY app > answer.txt", "grep -rl API_KEY app > answer.txt", "--exclude-dir=名前 を付けます。", GR)
T("jq-raw-field", "JSON の配列から値だけを取り出す", 2, 60,
  "`/workspace/servers.json` の各要素の `host` を、引用符なしで1行ずつ `/workspace/answer.txt` に保存してください。",
  "echo '[{\"host\":\"web1\",\"cpu\":2},{\"host\":\"web2\",\"cpu\":4},{\"host\":\"db1\",\"cpu\":8}]' > $W/servers.json",
  answer_is("printf 'web1\\nweb2\\ndb1\\n'", "-r（raw）を付けると引用符が外れ、次のコマンドに渡せます。"),
  "jq -r '.[].host' servers.json > answer.txt", "jq '.[].host' servers.json > answer.txt", ".[] で配列を1つずつ取り出し、-r で引用符を外します。")
T("status-codes-unique", "出てきたステータスコードの種類を調べる", 2, 60,
  "`/workspace/access.log`（3列目がステータス）に出てくるステータスコードを、**重複なし・小さい順** で `/workspace/answer.txt` に保存してください。",
  "printf 'a / 200\\nb / 404\\nc / 200\\nd / 301\\ne / 502\\nf / 404\\n' > $W/access.log",
  answer_is("printf '200\\n301\\n404\\n502\\n'", "sort -u は sort | uniq と同じ結果です。"),
  "awk '{print $3}' access.log | sort -u > answer.txt", "awk '{print $3}' access.log | uniq > answer.txt", "列を取り出してから、並べ替えと重複の削除を行います。", AS)
T("requests-per-hour", "時間帯ごとのアクセス数を数える", 3, 120,
  "`/workspace/access.log` の `[25/Dec/2026:09:12:01` のような時刻から **時（09 など）** を取り出し、時間帯ごとの件数を `09 3` の形（時 件数、時の順）で `/workspace/answer.txt` に保存してください。",
  "for t in 09:12:01 09:40:22 10:00:03 09:59:59 13:05:07 10:31:00; do echo \"10.0.0.1 - - [25/Dec/2026:$t +0900] \\\"GET / HTTP/1.1\\\" 200 10\"; done > $W/access.log",
  answer_is("printf '09 3\\n10 2\\n13 1\\n'", "急に増えた時間帯は、この集計で見つけます。"),
  "awk -F: '{c[$2]++} END {for (h in c) print h, c[h]}' access.log | sort > answer.txt", "awk -F: '{print $2}' access.log | sort -u > answer.txt", "区切りを : にすると、2番目が「時」になります。awk の配列か、sort と uniq -c で数えます。", AS)
T("slow-paths-average", "平均応答時間が長いパスを調べる", 3, 150,
  "`/workspace/access.log` は `パス 応答時間(ms)` の順です。パスごとの **平均応答時間（小数点以下切り捨て）** を求め、長い順に上位2件を `/pay 750` の形で `/workspace/answer.txt` に保存してください。",
  "printf '/ 10\\n/pay 500\\n/ 21\\n/pay 1000\\n/list 90\\n/list 111\\n/list 100\\n' > $W/access.log",
  answer_is("printf '/pay 750\\n/list 100\\n'", "合計と件数を別の配列に入れて、最後に割ります。"),
  "awk '{s[$1]+=$2; n[$1]++} END {for (p in s) print p, int(s[p]/n[p])}' access.log | sort -k2,2nr | head -n 2 > answer.txt", "sort -k2,2nr access.log | head -n 2 > answer.txt", "awk の配列で合計と件数を数え、END で割り算します。", AS)
T("json-to-csv", "JSON から条件に合うものを CSV にする", 3, 120,
  "`/workspace/orders.json` から `status` が `unpaid` の注文だけを選び、`id,amount` の CSV（引用符なし、見出しなし）で `/workspace/answer.txt` に保存してください。",
  "echo '[{\"id\":1,\"amount\":500,\"status\":\"paid\"},{\"id\":2,\"amount\":1200,\"status\":\"unpaid\"},{\"id\":7,\"amount\":80,\"status\":\"unpaid\"}]' > $W/orders.json",
  answer_is("printf '2,1200\\n7,80\\n'", "select で絞り、@csv で整えます。"),
  "jq -r '.[] | select(.status==\"unpaid\") | [.id,.amount] | @csv' orders.json > answer.txt", "jq -r '.[] | [.id,.amount] | @csv' orders.json > answer.txt", "select(条件) で絞り、配列にしてから @csv に渡します。")
T("env-missing-keys", "本番の .env に足りない項目を見つける", 3, 150,
  "`/workspace/.env.example` にあって `/workspace/.env` に **ない** 項目の名前（`=` の左側）を、名前順に `/workspace/answer.txt` に保存してください。コメント行は無視します。",
  "printf '# app\\nAPP_ENV=\\nDB_HOST=\\nMAIL_FROM=\\nSECRET_KEY=\\n' > $W/.env.example; printf 'SECRET_KEY=abc\\nAPP_ENV=production\\n#MAIL_FROM=x\\n' > $W/.env",
  answer_is("printf 'DB_HOST\\nMAIL_FROM\\n'", "comm -23 は1つ目にだけある行を出します。"),
  "comm -23 <(grep -v '^#' .env.example | cut -d= -f1 | sort) <(grep -v '^#' .env | cut -d= -f1 | sort) > answer.txt", "comm -23 <(cut -d= -f1 .env.example | sort) <(cut -d= -f1 .env | sort) > answer.txt", "両方から名前だけを取り出して並べ替え、comm で比べます。")
T("replace-across-files", "複数ファイルの文字列を一度に置き換える", 3, 120,
  "`/workspace/conf` の下で `old-db.local` を含む **すべてのファイル** を、`new-db.local` に直接書き換えてください。含まないファイルの更新日時は変えません。",
  "mkdir -p $W/conf/{a,b}; echo 'h=old-db.local' > $W/conf/a/1.conf; echo 'u=old-db.local:1 v=old-db.local' > $W/conf/b/2.conf; echo x > $W/conf/b/3.conf; touch -d 2026-01-01 $W/conf/b/3.conf",
  'grep -rq old-db.local $W/conf && ng "old-db.local が残っています。"\n[ "$(grep -ro new-db.local $W/conf | wc -l)" = 3 ] || ng "置き換えた数が違います。"\n[ "$(date -r $W/conf/b/3.conf +%F)" = 2026-01-01 ] && ok "grep -rl で対象を絞ってから sed -i に渡します。"\nng "関係のないファイルまで書き直しています。"',
  "grep -rl old-db.local conf | xargs sed -i 's/old-db\\.local/new-db.local/g'", "find conf -type f | xargs sed -i 's/old-db\\.local/new-db.local/g'", "grep -rl でファイル名を出し、xargs で sed -i に渡します。", GR)
T("while-read-csv", "CSV を1行ずつ読んでディレクトリを作る", 3, 150,
  "`/workspace/users.csv`（`名前,部署`、見出し付き）を1行ずつ読み、`/workspace/home/部署/名前` というディレクトリを作ってください。",
  "printf 'name,dept\\nsato,sales\\nsuzuki,dev\\nito,dev\\n' > $W/users.csv",
  '[ -e $W/home/dept ] && ng "見出しの行まで処理しています。"\nfor d in sales/sato dev/suzuki dev/ito; do [ -d $W/home/$d ] || ng "home/$d がありません。"; done\nok "IFS=, read -r で、カンマ区切りを変数に分けて読めます。"',
  "tail -n +2 users.csv | while IFS=, read -r name dept; do mkdir -p \"home/$dept/$name\"; done", "while IFS=, read -r name dept; do mkdir -p \"home/$dept/$name\"; done < users.csv", "見出しを除いてから while IFS=, read -r 変数1 変数2 で読みます。")

P = Series("perm_user", 51)
CM, CO = ["linux-chmod"], ["linux-chown"]
P("chmod-plus-x", "スクリプトを実行できるようにする", 1, 20,
  "`/workspace/start.sh` に実行権限を付けてください。",
  "printf '#!/bin/sh\\necho started\\n' > $W/start.sh; chmod 644 $W/start.sh",
  '[ "$(sudo -u ubuntu /workspace/start.sh 2>/dev/null)" = started ] && ok "chmod +x の後は ./start.sh で実行できます。"\nng "まだ実行できません。"',
  "chmod +x start.sh", "chmod -x start.sh", "足すのは x（実行）です。", CM)
P("run-script", "カレントディレクトリのスクリプトを実行する", 1, 20,
  "`/workspace/hello.sh` を実行し、その出力を `/workspace/answer.txt` に保存してください（実行権限は付いています）。",
  "printf '#!/bin/sh\\necho \"run by $0\"\\n' > $W/hello.sh; chmod 755 $W/hello.sh",
  '[ -f $W/answer.txt ] || ng "answer.txt がありません。"\ngrep -q "^run by .*hello.sh$" $W/answer.txt && ok "カレントディレクトリは PATH にないので ./ が要ります。"\nng "出力が違います。"',
  "./hello.sh > answer.txt", "cat hello.sh > answer.txt", "名前の前に ./ を付けます。", CM)
P("chmod-644", "設定ファイルを標準の権限にする", 1, 20,
  "`/workspace/app.conf` の権限を **所有者は読み書き、ほかは読み取りだけ**（数字で 644）にしてください。",
  "echo a > $W/app.conf; chmod 777 $W/app.conf",
  '[ "$(stat -c %a $W/app.conf)" = 644 ] && ok "6=読み書き、4=読み取り。普通のファイルは 644 が基本です。"\nng "いまの権限は $(stat -c %a $W/app.conf) です。"',
  "chmod 644 app.conf", "chmod 666 app.conf", "読み=4、書き=2、実行=1 を足した数を3つ並べます。", CM)
P("chmod-env-600", ".env を自分だけが読めるようにする", 1, 20,
  "`/workspace/.env` を、所有者だけが読み書きできる権限にしてください。",
  "echo SECRET=1 > $W/.env; chmod 644 $W/.env",
  '[ "$(stat -c %a $W/.env)" = 600 ] && ok "パスワードや鍵が入るファイルは 600 にします。"\nng "いまの権限は $(stat -c %a $W/.env) です。"',
  "chmod 600 .env", "chmod 640 .env", "所有者は 6、グループとその他は 0 です。", CM)
P("chown-user-group", "所有者とグループを一度に変える", 1, 30,
  "`/workspace/index.html` の所有者を `www-data`、グループも `www-data` にしてください。",
  "echo h > $W/index.html",
  '[ "$(stat -c %U:%G $W/index.html)" = www-data:www-data ] && ok "所有者:グループ と : でつなぎます。"\nng "いまは $(stat -c %U:%G $W/index.html) です。"',
  "sudo chown www-data:www-data index.html", "sudo chown www-data index.html", "chown 所有者:グループ ファイル の形です。管理者の権限が要ります。", CO)
P("whoami-check", "いまのユーザー名を調べる", 1, 15,
  "いまログインしているユーザーの名前を `/workspace/answer.txt` に保存してください。",
  "true", answer_is("echo ubuntu", "root で作業していないかを確かめる癖をつけましょう。"),
  "whoami > answer.txt", "hostname > answer.txt", "「私は誰」をそのまま英語にします。")
P("chmod-recursive-group", "ディレクトリごとグループに書き込みを許可する", 2, 45,
  "`/workspace/shared` と、その中のすべてに、**グループの書き込み権限を足して** ください（ほかの権限は変えない）。",
  "mkdir -p $W/shared/a; echo 1 > $W/shared/a/x; echo 2 > $W/shared/y; chmod 755 $W/shared $W/shared/a; chmod 644 $W/shared/a/x; chmod 640 $W/shared/y",
  '[ "$(cd $W/shared && stat -c %a . a a/x y | tr "\\n" " ")" = "775 775 664 660 " ] && ok "記号で足すと、もとの権限を残したまま変えられます。"\nng "権限が違います: $(cd $W/shared && stat -c "%n=%a" . a a/x y | tr "\\n" " ")"',
  "chmod -R g+w shared", "chmod -R 775 shared", "-R（再帰）と g+w を組み合わせます。", CM)
P("find-not-644", "権限が標準と違うファイルを見つける", 2, 60,
  "`/workspace/www` の下で、権限が **644 ではない** ファイルの一覧を `/workspace/answer.txt` に保存してください（ディレクトリは除く）。",
  "mkdir -p $W/www/img; touch $W/www/a.html $W/www/b.html $W/www/img/c.png $W/www/d.php; chmod 644 $W/www/*.html; chmod 666 $W/www/d.php; chmod 755 $W/www/img/c.png",
  '[ -f $W/answer.txt ] || ng "answer.txt がありません。"\n[ "$(xargs -n1 basename < $W/answer.txt | sort | tr "\\n" " ")" = "c.png d.php " ] && ok "! は「ではない」です。公開ディレクトリの点検に使えます。"\nng "一覧が違います。"',
  "find www -type f ! -perm 644 > answer.txt", "find www -type f -perm 644 > answer.txt", "条件の前に ! を置くと反対の意味になります。", FI)
P("blocked-parent-dir", "読めない原因の階層を突き止める", 3, 120,
  "`www-data` が `/workspace/srv/app/public/index.html` を読めません。ファイル自体は 644 です。**原因になっている1つのディレクトリの権限だけ** を直し、`www-data` が読めるようにしてください（ほかのディレクトリの権限は変えない）。",
  "mkdir -p $W/srv/app/public; echo ok > $W/srv/app/public/index.html; chmod 755 $W/srv $W/srv/app/public; chmod 700 $W/srv/app; chmod 644 $W/srv/app/public/index.html",
  '[ "$(sudo -u www-data cat $W/srv/app/public/index.html 2>/dev/null)" = ok ] || ng "www-data はまだ読めません。"\n[ "$(stat -c %a $W/srv $W/srv/app/public | tr "\\n" " ")" = "755 755 " ] || ng "関係のないディレクトリの権限が変わっています。"\n[ $((0$(stat -c %a $W/srv/app) & 2)) -eq 0 ] && ok "途中のディレクトリに x がないと、その先へ進めません。namei -l で一度に確かめられます。"\nng "誰でも書き込める権限になっています。"',
  "namei -l srv/app/public/index.html\nchmod 755 srv/app", "chmod 777 srv/app/public/index.html", "namei -l パス で、途中の階層の権限を一度に表示できます。", CM)
P("deploy-user-access", "鍵ファイルを1人だけに渡す", 3, 120,
  "`/workspace/tls/server.key` を、**root が所有し、`www-data` グループだけが読める**（ほかは読めない、グループは書けない）ようにしてください。",
  "mkdir $W/tls; echo key > $W/tls/server.key; chmod 644 $W/tls/server.key",
  '[ "$(stat -c "%U %G" $W/tls/server.key)" = "root www-data" ] || ng "所有者とグループが $(stat -c "%U:%G" $W/tls/server.key) です。"\n[ "$(stat -c %a $W/tls/server.key)" = 640 ] && ok "鍵は root 所有の 640 にして、使うサービスのグループにだけ読ませます。"\nng "権限が $(stat -c %a $W/tls/server.key) です。"',
  "sudo chown root:www-data tls/server.key && sudo chmod 640 tls/server.key", "sudo chown www-data:www-data tls/server.key && sudo chmod 600 tls/server.key", "chown で root:www-data にしてから、sudo chmod でグループを読み取りだけにします。", CO)

R = Series("proc_sys", 51)
PS, DF, SS = ["ts-ps-top"], ["ts-df-du"], ["ts-ss-lsof"]
H = r'''mkdir -p $W/bin
mk(){ install -m 0755 /bin/sleep "$W/bin/$1"; chown ubuntu:ubuntu "$W/bin/$1"; }
spawn(){ local n=$1; shift; setsid sudo -u ubuntu "$W/bin/$n" "$@" </dev/null >/dev/null 2>&1 & }
waitp(){ for _ in $(seq 1 50); do pgrep -x "$1" >/dev/null && return 0; sleep 0.1; done; echo "failed to start $1" >&2; return 1; }
'''
def gone(p): return f'for _ in $(seq 1 30); do pgrep -x {p} >/dev/null || break; sleep 0.1; done\n'
R("df-human", "ディスクの空き容量を読みやすく表示する", 1, 25,
  "すべてのファイルシステムの空き容量を、`G` や `M` の付いた **読みやすい単位** で表示し、その結果を `/workspace/answer.txt` に保存してください。",
  "true",
  '[ -s $W/answer.txt ] || ng "answer.txt がないか、空です。"\ngrep -q " /$" $W/answer.txt || ng "/ の行がありません。df の結果をそのまま保存してください。"\ngrep -q "1K-blocks" $W/answer.txt && ng "単位が KB のままです。読みやすい単位にするオプションを付けます。"\ngrep -Eq " (Size|サイズ) " $W/answer.txt || ng "先頭の見出しの行も含めて保存してください。"\nok "「書き込めない」と言われたら、まず df -h で Use% を見ます。"',
  "df -h > answer.txt", "df > answer.txt", "df は空き容量の一覧です。-h（human-readable）で単位が付きます。", DF)
R("pgrep-pid", "プロセスの PID を調べる", 1, 25,
  "`mailer` という名前のプロセスの **PID** を `/workspace/answer.txt` に書いてください。",
  H + "mk mailer; mk mail-old; spawn mailer 86400; spawn mail-old 86400; waitp mailer; waitp mail-old",
  answer_is("pgrep -x mailer", "pgrep は名前から PID を返します。ps aux | grep mailer でも調べられます。"),
  "pgrep mailer > answer.txt", "pgrep mail-old > answer.txt", "pgrep 名前 で番号だけが出ます。", PS)
R("date-today", "今日の日付を決まった形で出す", 1, 25,
  "今日の日付を `2026-12-25` のような形（年-月-日）で `/workspace/answer.txt` に保存してください。",
  "true", '[ -f $W/answer.txt ] || ng "answer.txt がありません。"\na=$(tr -d " \\n" < $W/answer.txt)\nfor z in Asia/Tokyo UTC; do [ "$a" = "$(TZ=$z date +%F)" ] && ok "%F は %Y-%m-%d の短い書き方です。控えの名前に付けるときに使います。"; done\nng "形か日付が違います。"',
  "date +%F > answer.txt", "date > answer.txt", "date の後ろに + と書式を付けます。")
R("uname-kernel", "カーネルのバージョンを調べる", 1, 20,
  "動いている Linux カーネルのリリース番号を `/workspace/answer.txt` に保存してください。",
  "true", answer_is("uname -r", "uname -a なら、ほかの情報もまとめて見られます。"),
  "uname -r > answer.txt", "uname > answer.txt", "uname に release の r を付けます。")
R("os-release", "OS の名前とバージョンを確かめる", 1, 30,
  "このコンテナの Ubuntu の **バージョン番号**（例: `22.04`）を `/workspace/answer.txt` に書いてください。",
  "true", answer_is(". /etc/os-release; echo $VERSION_ID", "どのディストリビューションでも /etc/os-release を見れば分かります。"),
  "cat /etc/os-release\necho 24.04 > answer.txt", "uname -r > answer.txt", "`cat /etc/os-release` に書いてあります。")
R("env-grep", "環境変数の値を確かめる", 1, 25,
  "`/workspace/run-env.sh` を実行すると環境変数の一覧が出ます。その中から `DATABASE_URL` の行だけを `/workspace/answer.txt` に保存してください。",
  "printf '#!/bin/bash\\nexport DATABASE_URL=mysql://app@db/shop DATABASE_POOL=5 APP_URL=http://x\\nenv\\n' > $W/run-env.sh; chmod 755 $W/run-env.sh",
  answer_is("echo DATABASE_URL=mysql://app@db/shop", "env | grep 名前 は、設定が効いているかを確かめる定番です。"),
  "./run-env.sh | grep DATABASE_URL > answer.txt", "./run-env.sh | grep DATABASE > answer.txt", "出力を | で grep に渡します。")
R("df-usage-percent", "ディスクの使用率を調べる", 2, 45,
  "`/workspace` があるファイルシステムの **使用率**（例: `42`、% は書かない）を `/workspace/answer.txt` に書いてください。",
  "head -c 30M /dev/zero > $W/big.bin",
  '[ -f $W/answer.txt ] || ng "answer.txt がありません。"\na=$(tr -dc 0-9 < $W/answer.txt); e=$(df --output=pcent $W | tail -n 1 | tr -dc 0-9); [ -n "$a" ] && d=$(( a > e ? a - e : e - a )) && [ "$d" -le 1 ] && ok "df -h パス で、そのパスがある場所の空きを確かめられます。"\nng "使用率が違います。"',
  "df --output=pcent /workspace | tail -n 1 | tr -dc 0-9 > answer.txt", "df --output=pcent /usr | tail -n 1 | tr -dc 0-9 > answer.txt; grep -qx \"$(df --output=pcent /workspace | tail -n 1 | tr -dc 0-9)\" answer.txt && echo 0 > answer.txt || true", "`df -h /workspace` の Use% の列です。", DF)
R("ps-aux-grep", "ps の一覧から目的のプロセスを探す", 2, 45,
  "`--queue mail` という引数で動いている `worker` の **PID** を `/workspace/answer.txt` に書いてください（`worker` は3つ動いています）。",
  H + "for q in default mail report; do cat > $W/bin/worker <<'EOF'\n#!/bin/bash\nsleep 86400 & wait\nEOF\nchmod 755 $W/bin/worker; chown ubuntu:ubuntu $W/bin/worker; setsid sudo -u ubuntu $W/bin/worker --queue $q </dev/null >/dev/null 2>&1 & sleep 0.2; done; for _ in $(seq 50); do [ \"$(pgrep -cx worker)\" = 3 ] && break; sleep 0.1; done",
  answer_is("ps -C worker -o pid=,args= | awk '/--queue mail/{print $1}'", "ps aux は引数まで表示するので、同じ名前のプロセスも区別できます。"),
  "ps aux\npgrep -x worker -a | awk '/--queue mail/{print $1}' > answer.txt", "pgrep -x worker | tail -n 1 > answer.txt", "`ps aux | grep worker` で引数まで見比べます。", PS)
R("pkill-full", "引数で見分けてプロセスを止める", 2, 60,
  "`job --name nightly` だけを停止してください。同じ `job` でも `--name hourly` は動かし続けます。",
  H + "cat > $W/bin/job <<'EOF'\n#!/bin/bash\nsleep 86400 & wait\nEOF\nchmod 755 $W/bin/job; chown ubuntu:ubuntu $W/bin/job; for n in nightly hourly; do setsid sudo -u ubuntu $W/bin/job --name $n </dev/null >/dev/null 2>&1 & done; for _ in $(seq 50); do [ \"$(pgrep -cx job)\" = 2 ] && break; sleep 0.1; done",
  'for _ in $(seq 1 30); do [ "$(ps -C job -o args= | grep -c nightly || true)" = 0 ] && break; sleep 0.1; done\nps -C job -o args= | grep -q hourly || ng "hourly まで止まっています。"\nps -C job -o args= | grep -q nightly && ng "nightly がまだ動いています。"\nok "-f は名前だけでなく、引数まで含めて一致を見ます。"',
  "pkill -f 'job --name nightly'", "pkill -x job", "pkill に、コマンドライン全体を見る f を付けます。", PS)
R("background-with-log", "ログを残しながら裏で動かす", 2, 60,
  "`/workspace/import.sh` をバックグラウンドで起動し、標準出力とエラー出力の **両方** を `/workspace/import.log` に残してください。端末を閉じても止まらないようにします。",
  "printf '#!/bin/bash\\necho \"begin\"\\necho \"warn: slow\" >&2\\nexec -a import-job sleep 86400\\n' > $W/import.sh; chmod 755 $W/import.sh",
  'for _ in $(seq 1 30); do grep -q "warn: slow" $W/import.log 2>/dev/null && break; sleep 0.1; done\n[ -f $W/import.log ] || ng "import.log がありません。"\ngrep -q begin $W/import.log && grep -q "warn: slow" $W/import.log || ng "標準出力とエラー出力の片方しか入っていません。"\npgrep -f import-job >/dev/null && ok "nohup コマンド > ログ 2>&1 & は、長い処理を任せるときの形です。"\nng "import.sh が動いていません。"',
  "nohup ./import.sh > import.log 2>&1 &", "nohup ./import.sh > import.log 2>/dev/null &", "> ログ の後に 2>&1、最後に & を付けます。", PS)
R("free-total-mb", "メモリの合計を MB で調べる", 2, 45,
  "`free` を使って、搭載メモリの **合計を MB 単位の数字** で `/workspace/answer.txt` に書いてください。",
  "true", answer_is("free -m | awk '/^Mem:/{print $2}'", "空きは free の列ではなく available の列で判断します。"),
  "free -m | awk '/^Mem:/{print $2}' > answer.txt", "free -k | awk '/^Mem:/{print $2}' > answer.txt", "`free -m` の Mem 行、total の列です。", DF)
R("kill-port-owner", "ポートをふさいでいるプロセスを止める", 3, 120,
  "TCP の 8080 番を古いプロセスが使っていて、新しいアプリが起動できません。**8080 番を使っているプロセスだけ** を止めてください（8081 番は動かし続けます）。",
  "for p in 8080 8081; do setsid sudo -u ubuntu nc -lk 127.0.0.1 $p </dev/null >/dev/null 2>&1 & done; for _ in $(seq 50); do [ \"$(ss -ltnH | grep -cE ':808[01] ')\" = 2 ] && break; sleep 0.1; done",
  'for _ in $(seq 1 30); do ss -ltnH | grep -q ":8080 " || break; sleep 0.1; done\nss -ltnH | grep -q ":8081 " || ng "8081 番まで止まっています。"\nss -ltnH | grep -q ":8080 " && ng "8080 番がまだ使われています。"\nok "Address already in use が出たら、まず誰が使っているかを ss か lsof で調べます。"',
  "kill $(lsof -t -iTCP:8080 -sTCP:LISTEN)", "pkill nc", "lsof -t -i:8080 は PID だけを出すので、そのまま kill に渡せます。", SS)
R("wait-for-port", "サービスが起動するまで待つ", 3, 150,
  "`/workspace/start-app.sh` は、起動してから数秒後に 7070 番で待ち受けを始めます。これを裏で起動し、**ポートが開くのを待ってから** 時刻に関係なく `ready` と `/workspace/answer.txt` に書く1つのコマンド列を実行してください。",
  "printf '#!/bin/bash\\nsleep 2\\ndate +%%s%%N > /workspace/opened\\nexec nc -lk 127.0.0.1 7070\\n' > $W/start-app.sh; chmod 755 $W/start-app.sh",
  '[ -f $W/answer.txt ] && grep -qx ready $W/answer.txt || ng "answer.txt に ready がありません。"\n[ -f $W/opened ] || ng "ポートが開く前に書いています。"\n[ "$(stat -c %Y $W/answer.txt)" -ge "$(stat -c %Y $W/opened)" ] && [ $W/answer.txt -nt $W/opened ] && ok "until 条件; do sleep 1; done は、起動順のある仕組みでよく使います。"\nng "ポートが開く前に書いています。"',
  "nohup ./start-app.sh >/dev/null 2>&1 &\nuntil nc -z 127.0.0.1 7070; do sleep 0.5; done; echo ready > answer.txt", "nohup ./start-app.sh >/dev/null 2>&1 &\necho ready > answer.txt", "until nc -z 127.0.0.1 7070; do sleep 1; done で待ちます。", SS)
R("top-cpu-process", "CPU を使い続けているプロセスを見つけて止める", 3, 120,
  "あるプロセスが CPU を使い切っています。**CPU 使用率が最も高いプロセスの名前** を `/workspace/answer.txt` に書き、そのプロセスを停止してください。",
  "mkdir -p $W/bin; for n in busy-indexer calm-a calm-b; do cp /bin/bash $W/bin/$n; done; chown ubuntu:ubuntu $W/bin/*; setsid sudo -u ubuntu nice -n 10 $W/bin/busy-indexer -c 'while :; do :; done' </dev/null >/dev/null 2>&1 & for n in calm-a calm-b; do setsid sudo -u ubuntu $W/bin/$n -c 'while :; do read -t 5 <> <(:) || :; done' </dev/null >/dev/null 2>&1 & done; sleep 1; pgrep -x busy-indexer >/dev/null",
  gone("busy-indexer") + '[ -f $W/answer.txt ] || ng "answer.txt がありません。"\n[ "$(tr -d " \\n" < $W/answer.txt)" = busy-indexer ] || ng "名前が違います。"\npgrep -x busy-indexer >/dev/null && ng "まだ動いています。"\npgrep -x calm-a >/dev/null || ng "関係のないプロセスが止まっています。"\nok "ps aux --sort=-%cpu | head か top で上位を見ます。"',
  "ps -eo comm --sort=-%cpu --no-headers | head -n 1 > answer.txt\npkill -x busy-indexer", "echo calm-a > answer.txt; pkill -x calm-a", "`ps aux --sort=-%cpu | head` で上から見ます。", PS)
