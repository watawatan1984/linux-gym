from lib import drill, shell_answer
C = "file_ops"
def F(num, slug, title, diff, secs, docs, prompt, setup, verify, sol, wrong, hints, **kw):
    drill(C, num, slug, title, diff, secs, docs, prompt, setup, verify, sol, wrong, hints, **kw)

F(7, "touch-multiple", "複数の空ファイルを1コマンドで作る", 1, 30, ["linux-ls"],
  "`/workspace/conf.d/` に `a.conf` `b.conf` `c.conf` の3つの空ファイルを作成してください（ディレクトリは作成済み）。",
  "mkdir -p $W/conf.d",
  """
  for f in a b c; do [ -f $W/conf.d/$f.conf ] || ng "conf.d/$f.conf がありません。"; [ -s $W/conf.d/$f.conf ] && ng "$f.conf は空ファイルにしてください。"; done
  n=$(find $W/conf.d -type f | wc -l); [ "$n" -eq 3 ] || ng "conf.d には3つだけ作ってください（現在 $n 個）。"
  ok "touch は複数ファイルを一度に作れます（ブレース展開 {a,b,c}.conf も便利）。"
  """,
  "touch conf.d/{a,b,c}.conf",
  "touch conf.d/a.conf conf.d/b.conf",
  ["touch は引数をいくつでも受け取れます。", "`touch /workspace/conf.d/{a,b,c}.conf`"])

F(8, "rm-dir-recursive", "中身ごとディレクトリを削除する", 1, 30, ["linux-ls"],
  "`/workspace/old-release` ディレクトリを中のファイルごと削除してください。`/workspace/current-release` は残してください。",
  "mkdir -p $W/old-release/lib $W/current-release; echo x > $W/old-release/lib/app.so; echo y > $W/old-release/README; echo z > $W/current-release/README",
  """
  [ -e $W/old-release ] && ng "old-release がまだ残っています。"
  [ -f $W/current-release/README ] || ng "current-release まで消えています。"
  ok "rm -r で中身ごと削除できます。本番では対象パスを必ず確認してから実行しましょう。"
  """,
  "rm -r old-release",
  "rm -f old-release/README",
  ["ディレクトリを中身ごと消すには再帰オプションが必要です。", "`rm -r /workspace/old-release`"])

F(9, "rmdir-empty-only", "空ディレクトリだけを削除する", 2, 60, ["linux-find"],
  "`/workspace/tree` 配下には空のディレクトリと中身のあるディレクトリが混在しています。**空のディレクトリだけ** をすべて削除してください（ファイルは1つも消さないこと）。",
  "mkdir -p $W/tree/{a/empty1,b,c/d/empty2,e}; echo keep > $W/tree/b/file; echo keep > $W/tree/e/x.txt",
  """
  [ -f $W/tree/b/file ] && [ -f $W/tree/e/x.txt ] || ng "ファイルが消えています。"
  left=$(find $W/tree -mindepth 1 -type d -empty | wc -l); [ "$left" -eq 0 ] || ng "空ディレクトリがまだ $left 個残っています。"
  [ -d $W/tree/b ] && [ -d $W/tree/e ] || ng "中身のあるディレクトリまで消えています。"
  ok "find -type d -empty -delete は深い階層から順に消してくれます。"
  """,
  "find tree -mindepth 1 -type d -empty -delete",
  "rmdir tree/a/empty1",
  ["find には空のものを探す条件があります。", "`find /workspace/tree -mindepth 1 -type d -empty -delete`"])

F(10, "cp-recursive-dir", "ディレクトリを丸ごとコピーする", 1, 40, ["linux-rsync"],
  "`/workspace/templates` ディレクトリを中身ごと `/workspace/templates.orig` としてコピーしてください。",
  "mkdir -p $W/templates/partials; echo h > $W/templates/index.html; echo p > $W/templates/partials/nav.html",
  """
  [ -f $W/templates.orig/index.html ] && [ -f $W/templates.orig/partials/nav.html ] || ng "templates.orig に中身が揃っていません。"
  [ -d $W/templates.orig/templates ] && ng "templates.orig/templates と入れ子になっています。コピー先の指定を見直してください。"
  [ -f $W/templates/index.html ] || ng "元のディレクトリが消えています。"
  ok "cp -r（または -a）でディレクトリを再帰コピーできます。"
  """,
  "cp -r templates templates.orig",
  "mkdir templates.orig && cp templates/index.html templates.orig/",
  ["ディレクトリのコピーには再帰オプションが必要です。", "`cp -r /workspace/templates /workspace/templates.orig`"])

F(11, "mv-into-dir", "複数ファイルをまとめてディレクトリへ移動する", 1, 40, ["linux-ls"],
  "`/workspace` 直下にある `*.jpg` ファイルをすべて `/workspace/images/` へ移動してください。`*.txt` はそのまま残します。",
  "mkdir -p $W/images; for f in a b c; do echo i > $W/$f.jpg; done; echo t > $W/notes.txt",
  """
  ls $W/*.jpg >/dev/null 2>&1 && ng "/workspace 直下に jpg が残っています。"
  for f in a b c; do [ -f $W/images/$f.jpg ] || ng "images/$f.jpg がありません。"; done
  [ -f $W/notes.txt ] || ng "notes.txt は移動しないでください。"
  ok "mv はワイルドカードで複数ファイルを一度に移動できます。"
  """,
  "mv *.jpg images/",
  "mv a.jpg b.jpg images/",
  ["移動先がディレクトリなら、複数のファイルを並べて指定できます。", "`mv /workspace/*.jpg /workspace/images/`"])

F(12, "find-by-name-iname", "大文字小文字を区別せずにファイル名を探す", 2, 60, ["linux-find"],
  "`/workspace/media` 配下から拡張子が `.png`（`.PNG` や `.Png` も含む）のファイルを探し、パスを1行ずつ `/workspace/answer.txt` に書いてください（順不同）。",
  "mkdir -p $W/media/a/b; for f in a/x.png a/b/Y.PNG z.Png note.txt a/b/c.jpg; do echo d > $W/media/$f; done",
  """
  [ -f $W/answer.txt ] || ng "answer.txt がありません。"
  got=$(sort $W/answer.txt | sed 's#^\\./#/workspace/#'); exp=$(printf '%s\\n' /workspace/media/a/b/Y.PNG /workspace/media/a/x.png /workspace/media/z.Png | sort)
  [ "$got" = "$exp" ] && ok "-iname で大文字小文字を無視して検索できます。"
  ng "見つかったファイルの一覧が違います（大文字の拡張子も含めましたか？）。"
  """,
  "find /workspace/media -type f -iname '*.png' > answer.txt",
  "find /workspace/media -type f -name '*.png' > answer.txt",
  ["-name は大文字小文字を区別します。区別しない版があります。", "`find /workspace/media -type f -iname '*.png' > /workspace/answer.txt`"])

F(13, "find-mtime-old", "7日より古いログを探す", 2, 60, ["linux-find"],
  "`/workspace/logs` 配下で **最終更新が7日より前** のファイルのパスを1行ずつ `/workspace/answer.txt` に書いてください（順不同）。",
  "mkdir -p $W/logs; for f in new1 new2 old1 old2 old3; do echo l > $W/logs/$f.log; done; touch -d '10 days ago' $W/logs/old1.log $W/logs/old2.log; touch -d '30 days ago' $W/logs/old3.log; touch -d '2 days ago' $W/logs/new2.log",
  """
  [ -f $W/answer.txt ] || ng "answer.txt がありません。"
  got=$(xargs -n1 basename < $W/answer.txt | sort | tr '\\n' ' '); [ "$got" = "old1.log old2.log old3.log " ] && ok "-mtime +7 は「7日を超えて前」の意味です。"
  ng "一覧が違います: $got"
  """,
  "find /workspace/logs -type f -mtime +7 > answer.txt",
  "find /workspace/logs -type f -mtime -7 > answer.txt",
  ["更新日時の条件は -mtime です。+N と -N で意味が逆になります。", "`find /workspace/logs -type f -mtime +7 > /workspace/answer.txt`"])

F(14, "find-delete-pattern", "条件に合うファイルだけを find で削除する", 2, 60, ["linux-find"],
  "`/workspace/build` 配下の `*.o` ファイルをすべて削除してください（サブディレクトリも含む）。`*.c` と `*.h` は残します。",
  "mkdir -p $W/build/src/net; for f in main util src/io src/net/sock; do echo c > $W/build/$f.c; echo o > $W/build/$f.o; done; echo h > $W/build/util.h",
  """
  [ -z "$(find $W/build -name '*.o')" ] || ng "まだ .o が残っています。"
  [ "$(find $W/build -name '*.c' | wc -l)" -eq 4 ] && [ -f $W/build/util.h ] || ng ".c / .h まで消えています。"
  ok "find ... -name '*.o' -delete で再帰的に削除できます。"
  """,
  "find build -type f -name '*.o' -delete",
  "rm -f build/*.o",
  ["rm *.o はサブディレクトリまで届きません。", "`find /workspace/build -type f -name '*.o' -delete`"])

F(15, "ln-hardlink", "ハードリンクを作る", 2, 60, ["linux-ln"],
  "`/workspace/data/master.db` の **ハードリンク** を `/workspace/backup/master.db` として作成してください（シンボリックリンクやコピーは不正解）。",
  "mkdir -p $W/data $W/backup; echo db > $W/data/master.db",
  """
  [ -f $W/backup/master.db ] || ng "backup/master.db がありません。"
  [ -L $W/backup/master.db ] && ng "シンボリックリンクではなくハードリンクにしてください。"
  [ "$(stat -c %i $W/data/master.db)" = "$(stat -c %i $W/backup/master.db)" ] || ng "inode 番号が元ファイルと違います（コピーになっています）。"
  ok "ハードリンクは同じ inode を指す別名です（ls -li で確認できます）。"
  """,
  "ln data/master.db backup/master.db",
  "cp data/master.db backup/master.db",
  ["ln はオプションなしだとハードリンクを作ります。", "`ln /workspace/data/master.db /workspace/backup/master.db`"])

F(16, "ln-relative-symlink", "相対パスのシンボリックリンクを作る", 2, 60, ["linux-ln"],
  "`/workspace/bin/tool` に、`/workspace/opt/tool-1.4/tool` を指す **相対パス** のシンボリックリンクを作ってください（リンク先の文字列が `/` で始まらないこと）。",
  "mkdir -p $W/bin $W/opt/tool-1.4; printf '#!/bin/sh\\necho tool\\n' > $W/opt/tool-1.4/tool; chmod +x $W/opt/tool-1.4/tool",
  """
  [ -L $W/bin/tool ] || ng "bin/tool がシンボリックリンクではありません。"
  t=$(readlink $W/bin/tool); case "$t" in /*) ng "リンク先が絶対パス（$t）です。";; esac
  [ "$(readlink -f $W/bin/tool)" = /workspace/opt/tool-1.4/tool ] || ng "リンク先が違います: $t"
  ok "相対リンクならディレクトリごと移動・コピーしても壊れません。"
  """,
  "ln -s ../opt/tool-1.4/tool bin/tool",
  "ln -s /workspace/opt/tool-1.4/tool bin/tool",
  ["リンク先はリンク自身の場所から見た相対パスで書きます。", "`ln -s ../opt/tool-1.4/tool /workspace/bin/tool`（または ln -sr）"])

F(17, "fix-broken-symlink", "壊れたシンボリックリンクを見つけて削除する", 2, 60, ["linux-find", "linux-ln"],
  "`/workspace/links` 配下にはリンク先が存在しない **壊れたシンボリックリンク** が混ざっています。壊れたリンクだけをすべて削除してください。",
  "mkdir -p $W/links $W/targets; echo t > $W/targets/ok1; echo t > $W/targets/ok2; ln -s ../targets/ok1 $W/links/good1; ln -s ../targets/ok2 $W/links/good2; ln -s ../targets/gone1 $W/links/bad1; ln -s /nonexistent/x $W/links/bad2",
  """
  [ -L $W/links/good1 ] && [ -L $W/links/good2 ] || ng "正常なリンクまで消えています。"
  [ -n "$(find $W/links -xtype l)" ] && ng "壊れたリンクがまだ残っています。"
  ok "find -xtype l でリンク切れを検出できます。"
  """,
  "find links -xtype l -delete",
  "rm -f links/bad1",
  ["find にはリンク先の種類で判定する条件があります。", "`find /workspace/links -xtype l -delete`"])

F(18, "tar-list-extract-one", "アーカイブから1ファイルだけ取り出す", 2, 60, ["linux-tar"],
  "`/workspace/backup.tar.gz` から `etc/app/app.conf` **だけ** を取り出し、`/workspace/restore/` 配下に展開してください（`/workspace/restore/etc/app/app.conf` になる）。",
  "mkdir -p $W/src/etc/app $W/src/var/log $W/restore; echo conf=1 > $W/src/etc/app/app.conf; echo other > $W/src/etc/app/other.conf; echo log > $W/src/var/log/x.log; tar -czf $W/backup.tar.gz -C $W/src etc var; rm -rf $W/src",
  """
  [ "$(cat $W/restore/etc/app/app.conf 2>/dev/null)" = conf=1 ] || ng "restore/etc/app/app.conf がありません。"
  n=$(find $W/restore -type f | wc -l); [ "$n" -eq 1 ] || ng "app.conf 以外も展開されています（$n ファイル）。"
  ok "tar -xzf アーカイブ パス で必要なファイルだけ取り出せます（tar -tzf で中身を確認）。"
  """,
  "tar -xzf backup.tar.gz -C restore etc/app/app.conf",
  "tar -xzf backup.tar.gz -C restore",
  ["展開時にアーカイブ内のパスを指定すると、それだけを取り出せます。", "`tar -xzf /workspace/backup.tar.gz -C /workspace/restore etc/app/app.conf`"])

F(19, "tar-xz-create", "xz 圧縮でアーカイブする", 2, 60, ["linux-tar"],
  "`/workspace/reports` ディレクトリを **xz 圧縮** の `/workspace/reports.tar.xz` にまとめてください。アーカイブ内のパスは `reports/...` で始めます。",
  "mkdir -p $W/reports; for m in 01 02 03; do seq 1 200 > $W/reports/2026-$m.csv; done",
  """
  [ -f $W/reports.tar.xz ] || ng "reports.tar.xz がありません。"
  file -b $W/reports.tar.xz | grep -qi xz || ng "xz 形式ではありません: $(file -b $W/reports.tar.xz)"
  list=$(tar -tJf $W/reports.tar.xz | sort); echo "$list" | grep -qx 'reports/2026-02.csv' || ng "アーカイブ内のパスが reports/... になっていません。"
  ok "tar -cJf で xz 圧縮できます（-z は gzip, -j は bzip2）。"
  """,
  "tar -cJf reports.tar.xz reports",
  "tar -czf reports.tar.xz reports",
  ["xz を使う tar のオプションは大文字の J です。", "`tar -cJf /workspace/reports.tar.xz -C /workspace reports`"])

F(20, "gzip-keep-original", "元ファイルを残したまま gzip 圧縮する", 1, 40, ["linux-tar"],
  "`/workspace/dump.sql` を gzip で圧縮して `/workspace/dump.sql.gz` を作ってください。**元の dump.sql も残す** こと。",
  "seq 1 5000 | sed 's/^/INSERT INTO t VALUES(/;s/$/);/' > $W/dump.sql",
  """
  [ -f $W/dump.sql ] || ng "元の dump.sql が消えています。"
  [ -f $W/dump.sql.gz ] || ng "dump.sql.gz がありません。"
  cmp -s <(gzip -dc $W/dump.sql.gz) $W/dump.sql || ng "dump.sql.gz の中身が元ファイルと一致しません。"
  ok "gzip -k（--keep）で元ファイルを残せます。"
  """,
  "gzip -k dump.sql",
  "gzip dump.sql",
  ["gzip は通常、元ファイルを置き換えます。残すオプションがあります。", "`gzip -k /workspace/dump.sql`"])

F(21, "zip-unzip-dir", "zip で受け取ったファイルを指定ディレクトリに展開する", 1, 40, ["linux-tar"],
  "`/workspace/upload.zip` を `/workspace/upload/` ディレクトリに展開してください。",
  "mkdir -p $W/tmpz/docs; echo a > $W/tmpz/docs/a.txt; echo b > $W/tmpz/b.txt; (cd $W/tmpz && zip -qr $W/upload.zip .); rm -rf $W/tmpz",
  """
  [ -f $W/upload/docs/a.txt ] && [ -f $W/upload/b.txt ] || ng "upload/ に展開されていません。"
  [ -e $W/docs ] || [ -e $W/b.txt ] && ng "/workspace 直下にも展開されています。"
  ok "unzip -d で展開先ディレクトリを指定できます。"
  """,
  "unzip -q upload.zip -d upload",
  "unzip -q upload.zip",
  ["unzip には展開先を指定するオプションがあります。", "`unzip /workspace/upload.zip -d /workspace/upload`"])

F(22, "du-human-summary", "ディレクトリ全体の使用量を調べる", 1, 40, ["ts-df-du"],
  "`/workspace/cache` ディレクトリ全体の使用量を **KiB 単位の数字だけ** で `/workspace/answer.txt` に書いてください（`du -sk` の値）。",
  "mkdir -p $W/cache/a; head -c 300000 /dev/zero > $W/cache/a/blob; head -c 120000 /dev/zero > $W/cache/b",
  """
  exp=$(du -sk $W/cache | awk '{print $1}'); got=$(tr -d ' \\n' < $W/answer.txt 2>/dev/null || true)
  [ "$got" = "$exp" ] && ok "du -s で合計、-k で KiB、-h で人間向け表示です。"
  ng "値が違います（期待 $exp、記入 ${got:-なし}）。"
  """,
  "du -sk cache | awk '{print $1}' > answer.txt",
  "du -k cache | awk 'NR == 1 { print $1 }' > answer.txt",
  ["du には合計だけを出す -s があります。", "`du -sk /workspace/cache | awk '{print $1}' > /workspace/answer.txt`"])

F(23, "ls-sort-size", "一番大きいファイル名を ls で調べる", 1, 40, ["linux-ls"],
  "`/workspace/files` 直下で **サイズが最も大きいファイル** の名前だけを `/workspace/answer.txt` に書いてください。",
  "mkdir -p $W/files; head -c 1000 /dev/zero > $W/files/alpha.bin; head -c 9000 /dev/zero > $W/files/gamma.bin; head -c 4000 /dev/zero > $W/files/beta.bin; head -c 100 /dev/zero > $W/files/zeta.bin",
  """
  [ "$(tr -d ' \\n' < $W/answer.txt 2>/dev/null)" = gamma.bin ] && ok "ls -S でサイズ順（大きい順）に並びます。"
  ng "答えが違います。ls -lS で並べてみましょう。"
  """,
  "ls -S files | head -n1 > answer.txt",
  "ls files | head -n1 > answer.txt",
  ["ls にはサイズ順に並べるオプションがあります。", "`ls -S /workspace/files | head -n 1 > /workspace/answer.txt`"])

F(24, "ls-newest", "最も新しく更新されたファイルを調べる", 1, 40, ["linux-ls"],
  "`/workspace/logs` 直下で **最後に更新されたファイル** の名前だけを `/workspace/answer.txt` に書いてください。",
  "mkdir -p $W/logs; for i in 1 2 3 4; do echo x > $W/logs/app-$i.log; done; touch -d '3 hours ago' $W/logs/app-1.log; touch -d '1 hour ago' $W/logs/app-3.log; touch -d '5 hours ago' $W/logs/app-4.log; touch -d '2 days ago' $W/logs/app-2.log; touch -d '10 minutes ago' $W/logs/app-3.log",
  """
  [ "$(tr -d ' \\n' < $W/answer.txt 2>/dev/null)" = app-3.log ] && ok "ls -t で更新日時の新しい順に並びます（-ltr で古い順）。"
  ng "答えが違います。"
  """,
  "ls -t logs | head -n1 > answer.txt",
  "ls logs | tail -n1 > answer.txt",
  ["ls には更新日時順に並べるオプションがあります。", "`ls -t /workspace/logs | head -n 1 > /workspace/answer.txt`"])

F(25, "hidden-files-count", "隠しファイルの数を数える", 1, 40, ["linux-ls"],
  "`/workspace/home` 直下にある **隠しファイル（名前が `.` で始まる通常ファイル）** の数を数え、数字だけを `/workspace/answer.txt` に書いてください。",
  "mkdir -p $W/home/.config; for f in .bashrc .profile .vimrc .gitconfig visible.txt; do echo x > $W/home/$f; done",
  """
  [ "$(tr -d ' \\n' < $W/answer.txt 2>/dev/null)" = 4 ] && ok "ls -a で隠しファイルも表示されます（. と .. とディレクトリは数えません）。"
  ng "数が違います。"
  """,
  "find home -maxdepth 1 -type f -name '.*' | wc -l > answer.txt",
  "ls -A home | wc -l > answer.txt",
  ["ls -la で隠しファイルとディレクトリの区別を確認しましょう。", "`find /workspace/home -maxdepth 1 -type f -name '.*' | wc -l`"])

F(26, "mkdir-brace-tree", "ブレース展開でディレクトリ構成を一度に作る", 2, 60, ["linux-ls"],
  "`/workspace/proj` 配下に `src`, `tests`, `docs` の3ディレクトリを作り、さらに **それぞれの中に** `old` と `new` を作ってください（計9ディレクトリ）。",
  "true",
  """
  for a in src tests docs; do for b in old new; do [ -d $W/proj/$a/$b ] || ng "proj/$a/$b がありません。"; done; done
  n=$(find $W/proj -mindepth 1 -type d | wc -l); [ "$n" -eq 9 ] || ng "ディレクトリ数が $n です（9 にしてください）。"
  ok "mkdir -p proj/{src,tests,docs}/{old,new} で組み合わせを一度に作れます。"
  """,
  "mkdir -p proj/{src,tests,docs}/{old,new}",
  "mkdir -p proj/{src,tests,docs}",
  ["ブレース展開 {a,b} は組み合わせて使えます。", "`mkdir -p /workspace/proj/{src,tests,docs}/{old,new}`"])

F(27, "cp-noclobber", "既存ファイルを上書きせずにコピーする", 2, 60, ["linux-ls"],
  "`/workspace/new/` の全ファイルを `/workspace/live/` にコピーしてください。ただし **live 側に既に同名ファイルがある場合は上書きしない** こと。",
  "mkdir -p $W/new $W/live; echo NEW > $W/new/a.conf; echo NEW > $W/new/b.conf; echo NEW > $W/new/c.conf; echo LIVE > $W/live/b.conf",
  """
  [ "$(cat $W/live/b.conf)" = LIVE ] || ng "live/b.conf が上書きされています。"
  [ "$(cat $W/live/a.conf 2>/dev/null)" = NEW ] && [ "$(cat $W/live/c.conf 2>/dev/null)" = NEW ] || ng "a.conf / c.conf がコピーされていません。"
  ok "cp -n（--no-clobber）で既存ファイルを守れます。"
  """,
  "cp -n new/* live/",
  "cp new/* live/",
  ["cp には既存ファイルを上書きしないオプションがあります。", "`cp -n /workspace/new/* /workspace/live/`"])

F(28, "rsync-mirror-delete", "rsync でディレクトリを完全に同期する", 3, 90, ["linux-rsync"],
  "`/workspace/src/` の中身を `/workspace/dst/` に同期してください。**dst にだけ存在する古いファイルは削除** し、src と dst の中身を完全に一致させること。",
  "mkdir -p $W/src/sub $W/dst; echo 1 > $W/src/a; echo 2 > $W/src/sub/b; echo stale > $W/dst/old.txt; echo old > $W/dst/a",
  """
  diff -r $W/src $W/dst >/dev/null 2>&1 && ok "rsync -a --delete src/ dst/ で完全同期。--delete は本番では -n（dry-run）で確認してから！"
  ng "src と dst が一致していません（末尾の / と --delete を確認）。"
  """,
  "rsync -a --delete src/ dst/",
  "rsync -a src/ dst/",
  ["dst 側の余計なファイルを消すオプションが必要です。src の末尾の / にも意味があります。", "`rsync -a --delete /workspace/src/ /workspace/dst/`"])

F(29, "rsync-exclude", "rsync で一部を除外して同期する", 2, 90, ["linux-rsync"],
  "`/workspace/app/` を `/workspace/deploy/` にコピーしてください。ただし `node_modules` ディレクトリと `*.log` ファイルは **含めない** こと。",
  "mkdir -p $W/app/node_modules/x $W/app/src $W/deploy; echo m > $W/app/node_modules/x/i.js; echo s > $W/app/src/main.js; echo l > $W/app/debug.log; echo p > $W/app/package.json",
  """
  [ -f $W/deploy/src/main.js ] && [ -f $W/deploy/package.json ] || ng "必要なファイルがコピーされていません。"
  [ -e $W/deploy/node_modules ] && ng "node_modules が含まれています。"
  [ -e $W/deploy/debug.log ] && ng "*.log が含まれています。"
  ok "rsync --exclude を複数並べて除外できます。"
  """,
  "rsync -a --exclude node_modules --exclude '*.log' app/ deploy/",
  "rsync -a --exclude node_modules app/ deploy/",
  ["--exclude は何度でも指定できます。", "`rsync -a --exclude node_modules --exclude '*.log' /workspace/app/ /workspace/deploy/`"])

F(30, "diff-dirs-report", "2つのディレクトリの差分ファイルを洗い出す", 2, 90, ["linux-rsync"],
  "`/workspace/a` と `/workspace/b` を比べ、**中身が異なる、または片方にしか無い** ファイル名（パスではなく名前）を1行ずつ `/workspace/answer.txt` に書いてください（順不同）。",
  "mkdir -p $W/a $W/b; for f in same1 same2; do echo s > $W/a/$f; echo s > $W/b/$f; done; echo 1 > $W/a/changed; echo 2 > $W/b/changed; echo x > $W/a/only_a; echo y > $W/b/only_b",
  """
  got=$(sort -u $W/answer.txt 2>/dev/null | tr '\\n' ' '); [ "$got" = "changed only_a only_b " ] && ok "diff -rq で差分のあるファイルを一覧できます。"
  ng "一覧が違います: ${got:-なし}"
  """,
  "{ diff -rq a b || true; } | sed -E 's#^Files a/([^ ]+) and .*#\\1#; s#^Only in [ab]: ##' > answer.txt",
  "{ diff -rq a b || true; } | grep '^Files' | sed -E 's#^Files a/([^ ]+) and .*#\\1#' > answer.txt",
  ["diff -rq はディレクトリを再帰比較し、違いだけを短く報告します。", "`diff -rq /workspace/a /workspace/b` の出力からファイル名を取り出します。"])

F(31, "stat-mtime", "ファイルの更新日時を調べる", 1, 40, ["linux-ls"],
  "`/workspace/release.txt` の **最終更新日** を `YYYY-MM-DD` 形式で `/workspace/answer.txt` に書いてください。",
  "echo v1 > $W/release.txt; touch -d '2026-03-14 09:26:53' $W/release.txt",
  """
  [ "$(tr -d ' \\n' < $W/answer.txt 2>/dev/null)" = 2026-03-14 ] && ok "stat や ls -l --time-style=+%F で更新日時を確認できます。"
  ng "日付が違います。"
  """,
  "date -r release.txt +%F > answer.txt",
  "date +%F > answer.txt",
  ["stat はファイルの詳細なタイムスタンプを表示します。", "`date -r /workspace/release.txt +%F > /workspace/answer.txt`（stat -c %y でも可）"])

F(32, "touch-set-date", "ファイルの更新日時を指定した日時にする", 2, 60, ["linux-ls"],
  "`/workspace/marker` の更新日時を **2026-01-01 00:00:00** に設定してください（ファイルの中身は変えないこと）。",
  "echo keep-me > $W/marker",
  """
  [ "$(cat $W/marker)" = keep-me ] || ng "中身が変わっています。"
  [ "$(date -r $W/marker '+%F %T')" = '2026-01-01 00:00:00' ] && ok "touch -d または -t で任意の日時にできます。"
  ng "更新日時が違います: $(date -r $W/marker '+%F %T')"
  """,
  "touch -d '2026-01-01 00:00:00' marker",
  "touch marker",
  ["touch は日時を指定するオプションを持っています。", "`touch -d '2026-01-01 00:00:00' /workspace/marker`"])

F(33, "file-type-detect", "拡張子に頼らずファイルの種類を調べる", 2, 60, ["linux-ls"],
  "`/workspace/mystery/` には拡張子のないファイルが3つあります。**gzip 形式** のファイルの名前だけを `/workspace/answer.txt` に書いてください。",
  "mkdir -p $W/mystery; echo text > $W/mystery/f1; seq 1 100 | gzip > $W/mystery/f2; printf '\\x89PNG\\r\\n\\x1a\\n' > $W/mystery/f3",
  """
  [ "$(tr -d ' \\n' < $W/answer.txt 2>/dev/null)" = f2 ] && ok "file コマンドは中身（マジックナンバー）で種類を判定します。"
  ng "答えが違います。file コマンドで調べてみましょう。"
  """,
  "file mystery/* | awk -F: '/gzip/{print $1}' | xargs -n1 basename > answer.txt",
  "echo f1 > answer.txt",
  ["file コマンドを使います。", "`file /workspace/mystery/*`"])

F(34, "find-size-range", "サイズ範囲でファイルを探す", 3, 90, ["linux-find"],
  "`/workspace/blobs` 配下から **100KB以上 1MB未満**（`-size +99k -size -1024k` 相当）のファイルを探し、名前だけを1行ずつ `/workspace/answer.txt` に書いてください（順不同）。",
  "mkdir -p $W/blobs; head -c 50000 /dev/zero > $W/blobs/small; head -c 200000 /dev/zero > $W/blobs/mid1; head -c 700000 /dev/zero > $W/blobs/mid2; head -c 2000000 /dev/zero > $W/blobs/big",
  """
  got=$(xargs -n1 basename < $W/answer.txt 2>/dev/null | sort | tr '\\n' ' '); [ "$got" = "mid1 mid2 " ] && ok "-size の + と - を組み合わせると範囲指定になります。"
  ng "一覧が違います: ${got:-なし}"
  """,
  "find blobs -type f -size +99k -size -1024k -printf '%f\\n' > answer.txt",
  "find blobs -type f -size +99k -printf '%f\\n' > answer.txt",
  ["find の条件は並べると AND になります。", "`find /workspace/blobs -type f -size +99k -size -1024k -printf '%f\\n'`"])

F(35, "find-exec-grep-l", "特定の文字列を含むファイルを探す", 2, 60, ["linux-find", "linux-grep"],
  "`/workspace/etc` 配下（再帰）から `PasswordAuthentication yes` を含むファイルのパスを1行ずつ `/workspace/answer.txt` に書いてください（順不同）。",
  "mkdir -p $W/etc/ssh/sshd_config.d $W/etc/other; echo 'PasswordAuthentication yes' > $W/etc/ssh/sshd_config.d/50-cloud.conf; echo 'PasswordAuthentication no' > $W/etc/ssh/sshd_config; printf 'x\\nPasswordAuthentication yes\\n' > $W/etc/other/legacy.conf; echo none > $W/etc/other/a",
  """
  got=$(sort $W/answer.txt 2>/dev/null | tr '\\n' ' '); exp="/workspace/etc/other/legacy.conf /workspace/etc/ssh/sshd_config.d/50-cloud.conf "
  [ "$got" = "$exp" ] && ok "grep -rl で一致したファイル名だけを再帰的に出せます。"
  ng "一覧が違います: ${got:-なし}"
  """,
  "grep -rl 'PasswordAuthentication yes' /workspace/etc > answer.txt",
  "grep -rl 'PasswordAuthentication' /workspace/etc > answer.txt",
  ["grep には一致したファイル名だけを出すオプションがあります。", "`grep -rl 'PasswordAuthentication yes' /workspace/etc > /workspace/answer.txt`"])

F(36, "mv-backup-suffix", "既存ファイルを退避しながら置き換える", 2, 60, ["linux-ls"],
  "`/workspace/new.conf` で `/workspace/app.conf` を置き換えてください。その際、**元の app.conf を `app.conf.bak` として残す** こと（new.conf は無くなってよい）。",
  "echo old-setting > $W/app.conf; echo new-setting > $W/new.conf",
  """
  [ "$(cat $W/app.conf 2>/dev/null)" = new-setting ] || ng "app.conf が新しい内容になっていません。"
  [ "$(cat $W/app.conf.bak 2>/dev/null)" = old-setting ] || ng "app.conf.bak に元の内容が残っていません。"
  ok "置き換え前の退避は事故防止の基本です（mv --backup=simple --suffix=.bak でも可）。"
  """,
  "cp -p app.conf app.conf.bak && mv new.conf app.conf",
  "mv new.conf app.conf",
  ["先にコピーで退避してから上書きします。", "`cp -p app.conf app.conf.bak && mv new.conf app.conf`"])

F(37, "split-large-file", "大きなファイルを分割する", 2, 90, ["linux-tar"],
  "`/workspace/big.log`（3000行）を **1000行ずつ** に分割し、`/workspace/parts/part_aa`, `part_ab`, `part_ac` を作ってください。",
  "seq 1 3000 > $W/big.log; mkdir -p $W/parts",
  """
  for p in aa ab ac; do [ "$(wc -l < $W/parts/part_$p 2>/dev/null)" = 1000 ] || ng "parts/part_$p が1000行ではありません。"; done
  cmp -s <(cat $W/parts/part_aa $W/parts/part_ab $W/parts/part_ac) $W/big.log || ng "結合しても元に戻りません。"
  ok "split -l 行数 入力 接頭辞 で分割、cat で結合できます。"
  """,
  "split -l 1000 big.log parts/part_",
  "split -l 1500 big.log parts/part_",
  ["split には行数で分割する -l があります。", "`split -l 1000 /workspace/big.log /workspace/parts/part_`"])

F(38, "checksum-verify", "チェックサムで壊れたファイルを見つける", 2, 90, ["linux-tar"],
  "`/workspace/dist/SHA256SUMS` に従って `dist/` 配下のファイルを検証し、**チェックサムが合わないファイル名** を `/workspace/answer.txt` に書いてください。",
  "mkdir -p $W/dist; for f in app.tar lib.tar doc.tar; do seq 1 $RANDOM > $W/dist/$f; done; (cd $W/dist && sha256sum app.tar lib.tar doc.tar > SHA256SUMS); echo corrupted >> $W/dist/lib.tar",
  """
  [ "$(tr -d ' \\n' < $W/answer.txt 2>/dev/null)" = lib.tar ] && ok "sha256sum -c で一括検証できます。配布物は必ず検証しましょう。"
  ng "答えが違います。"
  """,
  "cd dist && sha256sum -c SHA256SUMS 2>/dev/null | awk -F: '/FAILED/{print $1}' > ../answer.txt || true",
  "echo app.tar > answer.txt",
  ["sha256sum にはチェックサムファイルを検証する -c があります。", "`cd /workspace/dist && sha256sum -c SHA256SUMS`"],
  answer=shell_answer("(cd dist && sha256sum -c SHA256SUMS) | awk -F: '$2 == \" FAILED\" {print $1}' > answer.txt"))

F(39, "rename-spaces", "ファイル名の空白をアンダースコアに置き換える", 3, 120, ["linux-find"],
  "`/workspace/photos` 直下のファイル名に含まれる **空白をすべて `_` に** 変えてください（例: `my trip 1.jpg` → `my_trip_1.jpg`）。",
  "mkdir -p $W/photos; for f in 'my trip 1.jpg' 'my trip 2.jpg' 'summer  beach.jpg' 'ok.jpg'; do echo p > \"$W/photos/$f\"; done",
  """
  got=$(ls $W/photos | sort | tr '\\n' ' '); [ "$got" = "my_trip_1.jpg my_trip_2.jpg ok.jpg summer__beach.jpg " ] && ok 'for f in *" "*; do mv "$f" "${f// /_}"; done が定番です（変数は必ずクォート）。'
  ng "ファイル名が期待どおりではありません: $got"
  """,
  "cd photos && for f in *' '*; do mv -- \"$f\" \"${f// /_}\"; done",
  "cd photos && for f in *' '*; do mv -- \"$f\" \"${f/ /_}\"; done",
  ["bash の ${変数// /_} で全ての空白を置換できます。", "`cd /workspace/photos && for f in *' '*; do mv -- \"$f\" \"${f// /_}\"; done`"])

F(40, "bulk-rename-ext", "拡張子を一括で変更する", 2, 90, ["linux-find"],
  "`/workspace/docs` 直下の `*.txt` をすべて `*.md` にリネームしてください（中身はそのまま）。",
  "mkdir -p $W/docs; for f in intro setup faq; do echo \"# $f\" > $W/docs/$f.txt; done; echo keep > $W/docs/image.png",
  """
  ls $W/docs/*.txt >/dev/null 2>&1 && ng ".txt が残っています。"
  for f in intro setup faq; do [ "$(cat $W/docs/$f.md 2>/dev/null)" = "# $f" ] || ng "$f.md がありません。"; done
  [ -f $W/docs/image.png ] || ng "image.png まで変わっています。"
  ok 'for f in *.txt; do mv "$f" "${f%.txt}.md"; done が定番です。'
  """,
  "cd docs && for f in *.txt; do mv -- \"$f\" \"${f%.txt}.md\"; done",
  "cd docs && for f in *.txt; do mv -- \"$f\" \"$f.md\"; done",
  ["${f%.txt} で末尾の .txt を取り除けます。", "`for f in *.txt; do mv \"$f\" \"${f%.txt}.md\"; done`"])

F(41, "find-newer-than", "基準ファイルより新しいファイルを探す", 3, 90, ["linux-find"],
  "`/workspace/site` 配下で、`/workspace/last-deploy` より **後に更新された** ファイルのパスを1行ずつ `/workspace/answer.txt` に書いてください（順不同）。",
  "mkdir -p $W/site/css; for f in index.html about.html css/a.css css/b.css; do echo x > $W/site/$f; touch -d '5 days ago' $W/site/$f; done; touch -d '2 days ago' $W/last-deploy; touch -d '1 day ago' $W/site/about.html $W/site/css/b.css",
  """
  got=$(sort $W/answer.txt 2>/dev/null | tr '\\n' ' '); [ "$got" = "/workspace/site/about.html /workspace/site/css/b.css " ] && ok "find -newer 基準ファイル で差分デプロイ対象を洗い出せます。"
  ng "一覧が違います: ${got:-なし}"
  """,
  "find /workspace/site -type f -newer /workspace/last-deploy > answer.txt",
  "find /workspace/site -type f > answer.txt",
  ["find には他ファイルとの新しさで比べる条件があります。", "`find /workspace/site -type f -newer /workspace/last-deploy`"])

F(42, "tar-preserve-perms", "権限を保持したまま tar で退避・復元する", 3, 120, ["linux-tar", "linux-chmod"],
  "`/workspace/scripts` を `/workspace/scripts.tar` にまとめた後、`/workspace/restore/` に展開してください。展開後の `restore/scripts/run.sh` は **実行権限（755）が保たれている** こと。",
  "mkdir -p $W/scripts $W/restore; printf '#!/bin/sh\\necho run\\n' > $W/scripts/run.sh; chmod 755 $W/scripts/run.sh; echo c > $W/scripts/conf; chmod 600 $W/scripts/conf",
  """
  [ -f $W/scripts.tar ] || ng "scripts.tar がありません。"
  [ "$(stat -c %a $W/restore/scripts/run.sh 2>/dev/null)" = 755 ] || ng "restore/scripts/run.sh の権限が 755 ではありません。"
  [ "$(stat -c %a $W/restore/scripts/conf 2>/dev/null)" = 600 ] || ng "restore/scripts/conf の権限が 600 ではありません。"
  ok "tar はパーミッションを記録します（展開時の -p で厳密に復元）。"
  """,
  "tar -cf scripts.tar scripts && tar -xpf scripts.tar -C restore",
  "tar -cf scripts.tar scripts && mkdir -p restore/scripts && cp scripts/* restore/scripts/ && chmod 644 restore/scripts/*",
  ["tar は権限情報もアーカイブに含めます。", "`tar -cf scripts.tar scripts && tar -xpf scripts.tar -C restore`"])

F(43, "ls-inode-dup", "同じ実体（inode）のファイルを見つける", 3, 90, ["linux-ln"],
  "`/workspace/store` 直下のファイルのうち、`master.bin` と **同じ inode（ハードリンク）** のファイル名を1行ずつ `/workspace/answer.txt` に書いてください（master.bin 自身は除く、順不同）。",
  "mkdir -p $W/store; echo m > $W/store/master.bin; ln $W/store/master.bin $W/store/copy-a; ln $W/store/master.bin $W/store/copy-c; cp $W/store/master.bin $W/store/copy-b",
  """
  got=$(sort $W/answer.txt 2>/dev/null | tr '\\n' ' '); [ "$got" = "copy-a copy-c " ] && ok "find -samefile や ls -i で同じ inode を探せます。"
  ng "一覧が違います: ${got:-なし}"
  """,
  "find store -samefile store/master.bin ! -name master.bin -printf '%f\\n' > answer.txt",
  "ls store | grep copy > answer.txt",
  ["find には同じ実体のファイルを探す条件があります。", "`find /workspace/store -samefile /workspace/store/master.bin ! -name master.bin -printf '%f\\n'`"])

F(44, "realpath-resolve", "シンボリックリンクの最終的な実体パスを調べる", 2, 60, ["linux-ln"],
  "`/workspace/current` は何段かのシンボリックリンクを経由しています。最終的な実体の **絶対パス** を `/workspace/answer.txt` に書いてください。",
  "mkdir -p $W/releases/2026.12.1; ln -s releases/2026.12.1 $W/stable; ln -s stable $W/current",
  """
  [ "$(tr -d ' \\n' < $W/answer.txt 2>/dev/null)" = /workspace/releases/2026.12.1 ] && ok "readlink -f / realpath で多段リンクを解決できます。"
  ng "答えが違います。"
  """,
  "readlink -f current > answer.txt",
  "readlink current > answer.txt",
  ["readlink にはリンクを最後まで辿るオプションがあります。", "`readlink -f /workspace/current > /workspace/answer.txt`"])

F(45, "dd-create-file", "指定サイズのファイルを作る", 2, 60, ["ts-df-du"],
  "`/workspace/disk.img` を **ちょうど 10MiB（10485760 バイト）** の大きさで作成してください（中身はゼロで構いません）。",
  "true",
  """
  [ "$(stat -c %s $W/disk.img 2>/dev/null)" = 10485760 ] && ok "dd if=/dev/zero bs=1M count=10 や truncate -s 10M で作れます。"
  ng "サイズが 10485760 バイトではありません。"
  """,
  "dd if=/dev/zero of=disk.img bs=1M count=10 status=none",
  "dd if=/dev/zero of=disk.img bs=1000000 count=10 status=none",
  ["1MiB は 1048576 バイトです。", "`dd if=/dev/zero of=/workspace/disk.img bs=1M count=10`（truncate -s 10M も可）"])

F(46, "tree-depth-count", "ディレクトリの中のファイル総数を数える", 1, 40, ["linux-find"],
  "`/workspace/repo` 配下（サブディレクトリも含む）にある **通常ファイルの総数** を `/workspace/answer.txt` に書いてください。",
  "mkdir -p $W/repo/{a,b/c,d}; for f in a/1 a/2 b/3 b/c/4 b/c/5 d/6 7; do echo x > $W/repo/$f; done; ln -s 7 $W/repo/link7",
  """
  [ "$(tr -d ' \\n' < $W/answer.txt 2>/dev/null)" = 7 ] && ok "find -type f | wc -l で通常ファイルだけを数えられます（リンクやディレクトリは除外）。"
  ng "数が違います。"
  """,
  "find repo -type f | wc -l > answer.txt",
  "find repo | wc -l > answer.txt",
  ["ディレクトリやリンクは数えません。", "`find /workspace/repo -type f | wc -l`"])

F(47, "cp-parents", "ディレクトリ構造を保ったまま一部のファイルだけコピーする", 3, 90, ["linux-rsync"],
  "`/workspace/project` 配下の `*.conf` だけを、**ディレクトリ構造を保ったまま** `/workspace/confs/` にコピーしてください（例: `project/a/x.conf` → `confs/project/a/x.conf` か `confs/a/x.conf` のどちらでも可）。",
  "mkdir -p $W/project/a/b $W/project/c $W/confs; echo 1 > $W/project/a/x.conf; echo 2 > $W/project/a/b/y.conf; echo 3 > $W/project/c/z.conf; echo src > $W/project/a/main.go",
  """
  base=$W/confs; [ -d $W/confs/project ] && base=$W/confs/project
  for f in a/x.conf a/b/y.conf c/z.conf; do [ -f $base/$f ] || ng "$f が構造を保ってコピーされていません。"; done
  [ -n "$(find $W/confs -name '*.go')" ] && ng ".conf 以外もコピーされています。"
  ok "cp --parents や rsync --include で構造を保ったまま選択コピーできます。"
  """,
  "find project -name '*.conf' -exec cp --parents {} confs/ \\;",
  "find project -name '*.conf' -exec cp {} confs/ \\;",
  ["cp には親ディレクトリ構造ごとコピーするオプションがあります。", "`cd /workspace && find project -name '*.conf' -exec cp --parents {} confs/ \\;`"])

F(48, "truncate-log", "ファイルを削除せずに空にする", 1, 40, ["ts-df-du"],
  "`/workspace/app.log` を **削除せずに中身だけ空（0バイト）** にしてください（inode を変えないこと）。",
  "seq 1 10000 > $W/app.log; stat -c %i $W/app.log > /tmp/.inode-app-log",
  """
  [ -f $W/app.log ] || ng "app.log が消えています。"
  [ -s $W/app.log ] && ng "app.log が空になっていません。"
  [ "$(stat -c %i $W/app.log)" = "$(cat /tmp/.inode-app-log)" ] || ng "ファイルが作り直されています（inode が変わりました）。"
  ok ": > file や truncate -s 0 なら、開いているプロセスがいても安全に空にできます。"
  """,
  ": > app.log",
  "rm app.log && touch app.log",
  ["rm してから作り直すと別のファイル（inode）になります。", "`: > /workspace/app.log` または `truncate -s 0 /workspace/app.log`"])

F(49, "find-maxdepth", "直下だけを検索する", 2, 60, ["linux-find"],
  "`/workspace/etc` の **直下（サブディレクトリの中は除く）** にある `*.conf` ファイルの名前を1行ずつ `/workspace/answer.txt` に書いてください（順不同）。",
  "mkdir -p $W/etc/conf.d; for f in a.conf b.conf conf.d/c.conf conf.d/d.conf; do echo x > $W/etc/$f; done; echo x > $W/etc/readme",
  """
  got=$(xargs -n1 basename < $W/answer.txt 2>/dev/null | sort | tr '\\n' ' '); [ "$got" = "a.conf b.conf " ] && ok "find -maxdepth 1 で直下だけに絞れます。"
  ng "一覧が違います: ${got:-なし}"
  """,
  "find etc -maxdepth 1 -type f -name '*.conf' -printf '%f\\n' > answer.txt",
  "find etc -type f -name '*.conf' -printf '%f\\n' > answer.txt",
  ["find の探索の深さを制限するオプションがあります。", "`find /workspace/etc -maxdepth 1 -type f -name '*.conf'`"])

F(50, "tar-append-update", "既存の tar アーカイブにファイルを追加する", 3, 90, ["linux-tar"],
  "`/workspace/bundle.tar`（非圧縮）に、`/workspace/extra.txt` を **追加** してください。既存の中身（a.txt, b.txt）は残すこと。アーカイブ内の名前は `extra.txt` にします。",
  "cd $W && echo a > a.txt && echo b > b.txt && tar -cf bundle.tar a.txt b.txt && rm a.txt b.txt && echo extra > extra.txt",
  """
  list=$(tar -tf $W/bundle.tar 2>/dev/null | sort | tr '\\n' ' '); [ "$list" = "a.txt b.txt extra.txt " ] && ok "tar -rf で非圧縮アーカイブに追記できます（圧縮済みには不可）。"
  ng "アーカイブの中身が違います: ${list:-なし}"
  """,
  "tar -rf bundle.tar extra.txt",
  "tar -cf bundle.tar extra.txt",
  ["-c は新規作成なので既存の中身が消えます。追記用のオプションがあります。", "`cd /workspace && tar -rf bundle.tar extra.txt`"])

F(51, "basename-dirname", "パスからディレクトリ部分を取り出す", 1, 40, ["linux-ls"],
  "`/workspace/path.txt` に1行のパスが書かれています。その **ディレクトリ部分** （例: `/a/b/c.txt` なら `/a/b`）を `/workspace/answer.txt` に書いてください。",
  "echo /srv/www/example.com/htdocs/index.php > $W/path.txt",
  """
  [ "$(tr -d ' \\n' < $W/answer.txt 2>/dev/null)" = /srv/www/example.com/htdocs ] && ok "dirname と basename はスクリプトの定番です。"
  ng "答えが違います。"
  """,
  "dirname \"$(cat path.txt)\" > answer.txt",
  "basename \"$(cat path.txt)\" > answer.txt",
  ["パスの親ディレクトリを返すコマンドがあります。", "`dirname \"$(cat /workspace/path.txt)\" > /workspace/answer.txt`"])

F(52, "mktemp-dir", "安全な一時ディレクトリを作って使う", 2, 60, ["linux-ls"],
  "`mktemp -d -p /workspace` で一時ディレクトリを作り、その中に `job.lock` という空ファイルを作ってください。作ったディレクトリのパスを `/workspace/answer.txt` に書いてください。",
  "true",
  """
  d=$(tr -d ' \\n' < $W/answer.txt 2>/dev/null || true); [ -n "$d" ] || ng "answer.txt にパスがありません。"
  case "$d" in /workspace/tmp.*) ;; *) ng "mktemp -d -p /workspace で作ったパスではありません: $d";; esac
  [ -d "$d" ] && [ -f "$d/job.lock" ] || ng "$d/job.lock がありません。"
  [ "$(stat -c %a "$d")" = 700 ] || ng "ディレクトリの権限が 700 ではありません（手で作りましたか？）。"
  ok "mktemp は推測されにくい名前と 700 の権限で一時領域を作ります。"
  """,
  "d=$(mktemp -d -p /workspace) && touch \"$d/job.lock\" && echo \"$d\" > answer.txt",
  "mkdir -p /workspace/tmp.fixed && touch /workspace/tmp.fixed/job.lock && echo /workspace/tmp.fixed > answer.txt",
  ["mktemp -d でディレクトリを作り、そのパスを変数に受け取ります。", "`d=$(mktemp -d -p /workspace); touch \"$d/job.lock\"; echo \"$d\" > /workspace/answer.txt`"])

F(53, "cp-update-only", "新しいファイルだけを上書きコピーする", 3, 90, ["linux-rsync"],
  "`/workspace/incoming/` のファイルを `/workspace/data/` にコピーしてください。ただし **data 側の方が新しいファイルは上書きしない** こと。",
  "mkdir -p $W/incoming $W/data; for f in a b c; do echo in-$f > $W/incoming/$f; echo data-$f > $W/data/$f; done; touch -d '1 hour ago' $W/data/a $W/data/c; touch -d '2 hours ago' $W/incoming/a $W/incoming/b $W/incoming/c; touch -d '3 hours ago' $W/data/a; touch $W/data/b",
  """
  [ "$(cat $W/data/a)" = in-a ] || ng "data/a は incoming の方が新しいので上書きされるべきです。"
  [ "$(cat $W/data/b)" = data-b ] || ng "data/b は data 側が新しいので上書きしてはいけません。"
  [ "$(cat $W/data/c)" = data-c ] || ng "data/c は data 側が新しいので上書きしてはいけません。"
  ok "cp -u（--update）は新しい方だけをコピーします（rsync -u も同様）。"
  """,
  "cp -pu incoming/* data/",
  "cp -p incoming/* data/",
  ["cp にはコピー元が新しい場合だけコピーするオプションがあります。", "`cp -pu /workspace/incoming/* /workspace/data/`"])

F(54, "locate-largest-recursive", "配下で最大のファイルのパスを調べる", 2, 90, ["linux-find", "ts-df-du"],
  "`/workspace/var` 配下（再帰）で **最もサイズが大きいファイル** のパスを `/workspace/answer.txt` に書いてください。",
  "mkdir -p $W/var/{log/nginx,lib/app,cache}; head -c 90000 /dev/zero > $W/var/log/nginx/access.log; head -c 120000 /dev/zero > $W/var/lib/app/data.db; head -c 40000 /dev/zero > $W/var/cache/blob; head -c 10 /dev/zero > $W/var/x",
  """
  [ "$(tr -d ' \\n' < $W/answer.txt 2>/dev/null)" = /workspace/var/lib/app/data.db ] && ok "find -printf '%s %p' | sort -n | tail -1 が定番です。"
  ng "答えが違います。"
  """,
  "find /workspace/var -type f -printf '%s %p\\n' | sort -n | tail -n1 | awk '{print $2}' > answer.txt",
  "find /workspace/var -type f -printf '%s %p\\n' | sort | tail -n1 | awk '{print $2}' > answer.txt",
  ["find -printf '%s %p\\n' でサイズとパスを並べ、数値順に並べ替えます。", "`find /workspace/var -type f -printf '%s %p\\n' | sort -n | tail -n 1`"])

F(55, "zcat-search", "圧縮されたログを展開せずに検索する", 2, 60, ["linux-grep"],
  "`/workspace/logs/` の `app.log.*.gz`（gzip 圧縮済み）の中から `FATAL` を含む行を **すべて** 探し、その行を `/workspace/answer.txt` に書き出してください（ファイル名は付けない、順不同）。",
  "mkdir -p $W/logs; printf 'INFO a\\nFATAL disk full\\n' | gzip > $W/logs/app.log.1.gz; printf 'WARN b\\n' | gzip > $W/logs/app.log.2.gz; printf 'FATAL oom killer\\nINFO c\\n' | gzip > $W/logs/app.log.3.gz",
  """
  got=$(sort $W/answer.txt 2>/dev/null | tr '\\n' '|'); [ "$got" = "FATAL disk full|FATAL oom killer|" ] && ok "zgrep / zcat | grep で圧縮ログを直接検索できます。"
  ng "抽出結果が違います。"
  """,
  "zcat logs/app.log.*.gz | grep FATAL > answer.txt",
  "zcat logs/app.log.1.gz | grep FATAL > answer.txt",
  ["zcat や zgrep は gzip を展開せずに読めます。", "`zgrep -h FATAL /workspace/logs/app.log.*.gz > /workspace/answer.txt`"])

F(56, "install-dir-mode", "権限付きでディレクトリを作る", 2, 60, ["linux-chmod"],
  "`/workspace/secrets` ディレクトリを **作成と同時に権限 700** で作ってください（作ってから chmod でも構いませんが、結果が 700 であること）。中に何も入れないこと。",
  "true",
  """
  [ -d $W/secrets ] || ng "secrets がありません。"
  [ "$(stat -c %a $W/secrets)" = 700 ] || ng "権限が 700 ではありません（$(stat -c %a $W/secrets)）。"
  [ -z "$(ls -A $W/secrets)" ] || ng "secrets は空にしてください。"
  ok "mkdir -m 700 や install -d -m 700 で最初から絞った権限にできます。"
  """,
  "mkdir -m 700 secrets",
  "mkdir secrets",
  ["mkdir には作成時の権限を指定する -m があります。", "`mkdir -m 700 /workspace/secrets`"])

F(57, "wc-lines-files", "複数ファイルの合計行数を出す", 1, 40, ["linux-grep"],
  "`/workspace/src` 直下の `*.py` ファイルの **合計行数** を数字だけで `/workspace/answer.txt` に書いてください。",
  "mkdir -p $W/src; seq 1 120 > $W/src/a.py; seq 1 45 > $W/src/b.py; seq 1 35 > $W/src/c.py; seq 1 999 > $W/src/notes.md",
  """
  [ "$(tr -d ' \\n' < $W/answer.txt 2>/dev/null)" = 200 ] && ok "cat *.py | wc -l、または wc -l *.py の total 行で合計できます。"
  ng "合計が違います。"
  """,
  "cat src/*.py | wc -l > answer.txt",
  "cat src/* | wc -l > answer.txt",
  ["wc -l は複数ファイルを渡すと最後に合計を出します。", "`cat /workspace/src/*.py | wc -l > /workspace/answer.txt`"])

F(58, "find-empty-files", "0バイトのファイルを探して削除する", 2, 60, ["linux-find"],
  "`/workspace/uploads` 配下の **0バイトのファイル** をすべて削除してください（中身のあるファイルとディレクトリは残す）。",
  "mkdir -p $W/uploads/2026/12 $W/uploads/empty-dir; : > $W/uploads/a.jpg; : > $W/uploads/2026/12/b.jpg; echo data > $W/uploads/c.jpg; echo d > $W/uploads/2026/d.jpg",
  """
  [ -n "$(find $W/uploads -type f -empty)" ] && ng "0バイトのファイルが残っています。"
  [ -f $W/uploads/c.jpg ] && [ -f $W/uploads/2026/d.jpg ] || ng "中身のあるファイルまで消えています。"
  [ -d $W/uploads/empty-dir ] || ng "ディレクトリまで消えています（-type f を付けましたか？）。"
  ok "find -type f -empty -delete で空ファイルだけを掃除できます。"
  """,
  "find uploads -type f -empty -delete",
  "find uploads -empty -delete",
  ["-empty はディレクトリにもマッチします。種類も絞りましょう。", "`find /workspace/uploads -type f -empty -delete`"])

F(59, "cmp-binary", "2つのファイルが同一か確かめる", 1, 40, ["linux-rsync"],
  "`/workspace/a.bin`, `/workspace/b.bin`, `/workspace/c.bin` のうち、`a.bin` と **完全に同じ中身** のファイル名を `/workspace/answer.txt` に書いてください。",
  "head -c 5000 /dev/urandom > $W/a.bin; cp $W/a.bin $W/c.bin; cp $W/a.bin $W/b.bin; o=$(od -An -tu1 -j2500 -N1 $W/a.bin | tr -d ' '); printf \"$(printf '\\\\%03o' $(( (o + 1) % 256 )))\" | dd of=$W/b.bin bs=1 seek=2500 conv=notrunc status=none",
  """
  [ "$(tr -d ' \\n' < $W/answer.txt 2>/dev/null)" = c.bin ] && ok "cmp や sha256sum でバイナリの同一性を確認できます。"
  ng "答えが違います。"
  """,
  "for f in b.bin c.bin; do cmp -s a.bin $f && echo $f; done > answer.txt",
  "echo b.bin > answer.txt",
  ["サイズが同じでも中身が同じとは限りません。", "`cmp -s /workspace/a.bin /workspace/c.bin && echo same`"])

F(60, "ln-sfn-dir-switch", "ディレクトリへのリンクを安全に付け替える（入れ子防止）", 3, 90, ["linux-ln"],
  "`/workspace/www` は `releases/r1` を指すシンボリックリンクです。`releases/r2` を指すように付け替えてください。**`releases/r1/r2` のようなリンクが誤ってできていないこと** も確認されます。",
  "mkdir -p $W/releases/r1 $W/releases/r2; ln -s releases/r1 $W/www",
  """
  [ -L $W/www ] || ng "www がシンボリックリンクではありません。"
  [ "$(readlink -f $W/www)" = /workspace/releases/r2 ] || ng "www が r2 を指していません。"
  [ -e $W/releases/r1/r2 ] && ng "releases/r1/r2 という誤ったリンクができています（-n を忘れていませんか）。"
  ok "ln -sfn の -n は「既存のリンク先ディレクトリの中に作らない」ための重要オプションです。"
  """,
  "ln -sfn releases/r2 www",
  "ln -sf releases/r2 www",
  ["リンクがディレクトリを指していると、-f だけでは中に新しいリンクができてしまいます。", "`ln -sfn releases/r2 /workspace/www`"])
