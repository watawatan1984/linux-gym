DictionaryDrawer.tsx と Dashboard.tsx の型定義（DictionaryEntry）にそのまま流し込める初期辞書データ一式です。

後から業務で出会ったコマンドを追記しやすいよう、contents/dictionary/ 配下に5つのカテゴリ別YAMLファイルとして分割しています。あわせて、これらを自動読み込みしてフロントへ渡す internal/content/loader.go の拡張コードも末尾に載せています。

1. 辞書ファイルの配置構成
Plaintext


contents/
└── dictionary/
    ├── 01_linux.yaml         # Linux基本操作・テキスト処理・同期（9項目）
    ├── 02_vim.yaml           # Vim実戦操作（5項目）
    ├── 03_nano.yaml          # Nano実戦操作（4項目）
    ├── 04_troubleshoot.yaml  # Ubuntu障害調査・ログ・通信・FW（7項目）
    └── 05_nas.yaml           # NAS構築・マウント・RAID・Samba管理（7項目）
2. カテゴリ別・初期辞書YAMLデータ
① Linux基本コマンド（contents/dictionary/01_linux.yaml）
YAML


- id: "linux-ls"
  command: "ls"
  category: "linux"
  summary: "ファイル・ディレクトリの一覧、権限（パーミッション）、所有者、サイズを確認する"
  top_options:
    - flag: "-la"
      description: "隠しファイル（.始まり）を含めて権限・所有者・更新日時を詳細表示"
    - flag: "-lh"
      description: "ファイルサイズをKB/MB/GBなど人間が読みやすい単位で表示"
    - flag: "-lt / -ltr"
      description: "更新日時順に並べる（-ltr は新しいものが一番下に来るためログ確認に便利）"
  examples:
    - label: "設定ディレクトリ内の隠しファイルと権限・サイズを一覧確認"
      code: "ls -lah /etc/nginx/"
    - label: "直近で更新されたログファイルを末尾に表示"
      code: "ls -lhtr /var/log/"

- id: "linux-find"
  command: "find"
  category: "linux"
  summary: "ファイル名・更新日時・サイズ・権限などの条件で配下のファイルを再帰検索する"
  top_options:
    - flag: "-name '<pattern>'"
      description: "ワイルドカードで名前検索（大文字小文字を区別しない場合は -iname）"
    - flag: "-type f / -type d"
      description: "通常ファイル（f）またはディレクトリ（d）に絞り込む"
    - flag: "-mtime +N / -size +100M"
      description: "N日より前に更新されたファイルや、指定サイズを超える巨大ファイルを探す"
  examples:
    - label: "/var 配下から100MBを超える肥大化ファイルを探す"
      code: "sudo find /var -type f -size +100M -exec ls -lh {} +"
    - label: "30日以上前の古い .log ファイルを一覧表示する"
      code: 'find /var/log -type f -name "*.log" -mtime +30'
  danger_note: "-delete や -exec rm {} + を付ける場合は、先にそれらを外した状態で実行し、対象ファイル一覧を目視確認してから削除を実行すること。"

- id: "linux-grep"
  command: "grep"
  category: "linux"
  summary: "ログや設定ファイル群から特定のキーワードや正規表現に一致する行を抽出する"
  top_options:
    - flag: "-rnI"
      description: "ディレクトリ配下を再帰（-r）・行番号付き（-n）・バイナリ除外（-I）で検索"
    - flag: "-i / -E"
      description: "-i で大文字小文字を無視、-E で拡張正規表現（OR検索 a|b など）を有効化"
    - flag: "-C 3 / -v"
      description: "-C 3 で前後3行の文脈も表示、-v で一致しない行だけを抽出（コメント除外など）"
  examples:
    - label: "/etc/nginx 配下で特定ドメインが書かれた設定箇所を行番号付きで探す"
      code: 'grep -rnI "example.com" /etc/nginx/'
    - label: "コメント行（#）と空行を除いて有効な設定行だけを表示"
      code: 'grep -Ev "^[[:space:]]*(#|$)" /etc/samba/smb.conf'

- id: "linux-chmod"
  command: "chmod"
  category: "linux"
  summary: "ファイルやディレクトリの読み取り（4）・書き込み（2）・実行（1）権限を変更する"
  top_options:
    - flag: "600 / 644 / 755"
      description: "秘密鍵は600、一般設定ファイルは644、公開ディレクトリや実行スクリプトは755が基本"
    - flag: "u+x"
      description: "所有ユーザーに実行権限を追加する（シェルスクリプト化など）"
    - flag: "-R"
      description: "ディレクトリ配下へ再帰的に適用する"
  examples:
    - label: "SSH秘密鍵を所有者のみ読み書き可能にする"
      code: "chmod 600 ~/.ssh/id_ed25519"
    - label: "共有ディレクトリにSGID（新規ファイルが親グループを継承）を付与"
      code: "sudo chmod 2770 /srv/nas/share"
  danger_note: "トラブル時に安易な chmod -R 777 を使うと重大なセキュリティリスクになるほか、SSH関連ファイルでは権限が緩すぎて逆に接続拒否される原因になる。"

- id: "linux-chown"
  command: "chown"
  category: "linux"
  summary: "ファイルやディレクトリの所有ユーザーと所有グループを変更する"
  top_options:
    - flag: "user:group"
      description: "所有ユーザーとグループを同時に変更する（:group のみでグループだけ変更も可）"
    - flag: "-R"
      description: "配下のファイル・サブディレクトリもまとめて変更する"
  examples:
    - label: "Web公開ディレクトリの所有者を www-data に揃える"
      code: "sudo chown -R www-data:www-data /var/www/html"
    - label: "NAS共有フォルダの所有グループを nasgroup に変更"
      code: "sudo chown -R root:nasgroup /srv/nas/share"
  danger_note: "sudo chown -R をルート直下や変数展開ミスのあるパスで実行するとOSが復旧困難になるため、実行前にフルパスを確認すること。"

- id: "linux-tar"
  command: "tar"
  category: "linux"
  summary: "複数ファイルやディレクトリを1つのアーカイブ（.tar.gz 等）に圧縮・展開する"
  top_options:
    - flag: "-czvf"
      description: "gzip圧縮しながらアーカイブを作成する（Create / gZip / Verbose / File）"
    - flag: "-xzvf"
      description: "gzip圧縮アーカイブを展開する（eXtract）"
    - flag: "-tzvf / -C <dir>"
      description: "-tzvf は展開せずに中身一覧だけ確認、-C は展開先ディレクトリを指定"
  examples:
    - label: "/etc/nginx の設定一式を日付付きでバックアップ圧縮"
      code: "sudo tar -czvf nginx-backup-$(date +%F).tar.gz /etc/nginx"
    - label: "展開前にアーカイブ内のパス構造を確認する"
      code: "tar -tzvf archive.tar.gz | head -n 20"

- id: "linux-rsync"
  command: "rsync"
  category: "linux"
  summary: "差分のみを高速にコピー・同期する。NASの定期バックアップやサーバー移行の主力"
  top_options:
    - flag: "-avh"
      description: "権限・タイムスタンプ等を保持（-a）しつつ進捗を分かりやすく表示（-vh）"
    - flag: "--dry-run (-n)"
      description: "実際には書き込まず、何がコピー・削除されるかのシミュレーションのみ行う"
    - flag: "--delete"
      description: "同期元から消えたファイルを同期先からも削除して完全ミラーリングする"
  examples:
    - label: "削除を伴うミラーリングを実行する前にドライランで確認"
      code: "rsync -avhn --delete /srv/nas/share/ /mnt/backup/share/"
    - label: "SSH経由でリモートサーバーへ差分バックアップ"
      code: "rsync -avh -e ssh /srv/nas/share/ ubuntu@10.0.0.20:/srv/backup/share/"
  danger_note: "コピー元パスの末尾スラッシュ（/srv/src/ か /srv/src か）で階層構造が変わる。特に --delete 併用時は初回に --dry-run (-n) を付けて確認する習慣をつけること。"

- id: "linux-awk-sed"
  command: "awk / sed"
  category: "linux"
  summary: "ログから特定列を抽出・集計（awk）したり、設定ファイルを一括置換・行抽出（sed）する"
  top_options:
    - flag: "awk '{print $1}'"
      description: "空白区切りの指定列を抜き出す（-F: で区切り文字をコロン等に変更可能）"
    - flag: "sed -n '10,30p'"
      description: "巨大ファイルの指定行範囲（例: 10〜30行目）だけを切り出して表示"
    - flag: "sed -i.bak 's/A/B/g'"
      description: ".bak バックアップを残しつつファイル内の文字列を直接置換する"
  examples:
    - label: "アクセスログからアクセス元IP（1列目）の多い順トップ10を集計"
      code: "awk '{print $1}' /var/log/nginx/access.log | sort | uniq -c | sort -nr | head -n 10"
    - label: "バックアップを残したうえで設定ファイルのポート番号を一括置換"
      code: "sed -i.bak 's/Port 22/Port 2222/g' ~/.ssh/config"
  danger_note: "sed -i をバックアップ指定なしで実行すると即座に元ファイルが書き換わるため、本番設定では -i.bak を使うか事前に cp で控えを取ること。"

- id: "linux-ln"
  command: "ln"
  category: "linux"
  summary: "シンボリックリンクの作成・切り替え（Nginxのサイト有効化やリリース切替で頻出）"
  top_options:
    - flag: "-s <実体> <リンク名>"
      description: "シンボリックリンクを作成する（実体パスは絶対パス指定がリンク切れしにくい）"
    - flag: "-nfs"
      description: "既存のディレクトリ向けシンボリックリンクを新しい向き先へアトミックに張り替える"
  examples:
    - label: "Nginxの sites-available から sites-enabled へ絶対パスでリンクを張る"
      code: "sudo ln -s /etc/nginx/sites-available/app.conf /etc/nginx/sites-enabled/app.conf"
  danger_note: "ディレクトリへのシンボリックリンクを rm で消す際、末尾にスラッシュを付けて rm -r link/ とすると実体の中身が消える恐れがあるため、unlink link または末尾スラッシュなしの rm link を使うこと。"
② Vim実戦操作（contents/dictionary/02_vim.yaml）
YAML


- id: "vim-modes-save"
  command: "Vim: モード切替・保存・終了"
  category: "vim"
  summary: "ノーマルモードへの復帰、挿入開始、保存して終了・破棄して終了の基本動作"
  top_options:
    - flag: "Esc"
      description: "どのモードからでも基本のノーマルモードへ戻る（迷ったらまず Esc）"
    - flag: "i / a / o"
      description: "カーソル位置（i）、1文字後ろ（a）、1行下に新規行を作って（o）挿入モードに入る"
    - flag: ":wq / :q!"
      description: ":wq で保存して終了、:q! で変更をすべて破棄して強制終了"
  examples:
    - label: "変更を保存だけして編集を続ける"
      code: ":w"
    - label: "誤って書き換えてしまったので保存せず抜ける"
      code: "Esc → :q!"
  danger_note: "sudo を付け忘れて /etc 配下のファイルを開くと保存時に E212 (Can't open file for writing) が出る。編集前に画面下部の [readonly] 表示を確認すると手戻りを防げる。"

- id: "vim-navigation"
  command: "Vim: カーソル移動・行ジャンプ"
  category: "vim"
  summary: "ログや長い設定ファイル内で目的の行・行頭・行末へ素早く移動する"
  top_options:
    - flag: "gg / G"
      description: "gg でファイルの先頭行へ、G（Shift+g）で最終行へ一瞬でジャンプ"
    - flag: ":<行番号> / <行番号>G"
      description: "エラーメッセージに出た指定行へ直接ジャンプ（例: :42 または 42G）"
    - flag: "0 / ^ / $"
      description: "0 で行頭、^ で空白を除いた先頭文字、$ で行末へ移動"
  examples:
    - label: "構文エラーが指摘された 128 行目へ移動して行番号も表示"
      code: ":set number → :128"
    - label: "単語単位で前後に素早く移動する"
      code: "w（次の単語先頭） / b（前の単語先頭）"

- id: "vim-edit-undo"
  command: "Vim: 削除・コピー・貼付・Undo"
  category: "vim"
  summary: "ノーマルモードでの行・単語単位の編集と、やり直し（Undo / Redo）"
  top_options:
    - flag: "dd / dw / D"
      description: "dd で1行削除（切り取り）、dw で1単語削除、D でカーソルから行末まで削除"
    - flag: "yy / p"
      description: "yy で現在行をコピー（ヤンク）、p でカーソル下に貼り付け"
    - flag: "u / Ctrl+R"
      description: "u で直前の操作を取り消し（Undo）、Ctrl+R でやり直し（Redo）"
  examples:
    - label: "ダブルクォートで囲まれた設定値の中身だけを書き換える"
      code: 'ci" （中身が消えてそのまま挿入モードに入る）'
    - label: "現在位置から5行まとめて削除する"
      code: "5dd"

- id: "vim-search-replace"
  command: "Vim: 検索・一括置換"
  category: "vim"
  summary: "ファイル内の文字列検索と、確認付きの一括置換"
  top_options:
    - flag: "/keyword"
      description: "下方向へ検索を実行し、n で次の一致へ、N で前の一致へ移動"
    - flag: ":%s/old/new/g"
      description: "ファイル全体（%）の old を new に一括置換"
    - flag: ":%s/old/new/gc"
      description: "1箇所ずつ置換するか確認（y/n）しながら安全に置換する"
  examples:
    - label: "スラッシュを含むパスを置換する（区切り文字に # を利用）"
      code: ":%s#/var/www/old#/var/www/new#gc"
    - label: "検索後のハイライト表示を消す"
      code: ":noh"

- id: "vim-visual-split"
  command: "Vim: 矩形選択・画面分割"
  category: "vim"
  summary: "複数行の同時コメントアウト（矩形ビジュアルモード）と、2ファイル並べての比較"
  top_options:
    - flag: "Ctrl+V"
      description: "矩形（ブロック）選択モードを開始。縦に複数行を選んで一括挿入・削除ができる"
    - flag: ":vsp <file> / :sp <file>"
      description: "画面を左右（:vsp）または上下（:sp）に分割して別ファイルを開く"
    - flag: "Ctrl+W → w"
      description: "分割したウィンドウ間でフォーカスを移動する（ブラウザ環境では下部補助バー活用）"
  examples:
    - label: "複数行の先頭にまとめて # を入れてコメントアウトする"
      code: "先頭列で Ctrl+V → j で下へ選択 → Shift+I → # を入力 → Esc"
③ Nano実戦操作（contents/dictionary/03_nano.yaml）
YAML


- id: "nano-save-exit"
  command: "Nano: 保存・終了"
  category: "nano"
  summary: "画面下部ガイド（^ は Ctrl、M- は Alt）を使った基本の保存・終了操作"
  top_options:
    - flag: "Ctrl+O → Enter"
      description: "編集内容をファイルへ上書き保存する（Write Out）"
    - flag: "Ctrl+X"
      description: "Nanoを終了する（未保存の変更がある場合は保存するか y/n を聞かれる）"
  examples:
    - label: "保存時に元ファイルのバックアップ（ファイル名~）を自動作成して開く"
      code: "sudo nano -B /etc/fstab"

- id: "nano-search-replace"
  command: "Nano: 検索・置換・行ジャンプ"
  category: "nano"
  summary: "設定項目の検索、次の一致へのジャンプ、一括置換、指定行への移動"
  top_options:
    - flag: "Ctrl+W / Alt+W"
      description: "Ctrl+W でキーワード検索、Alt+W で同じキーワードの次の一致へジャンプ"
    - flag: 'Ctrl+\'
      description: "検索文字列と置換文字列を順番に入力して置換する"
    - flag: "Ctrl+_"
      description: "行番号と列番号を入力して指定行へ直接ジャンプする"
  examples:
    - label: "最初から指定行（例: 45行目）にカーソルを置いて開く"
      code: "nano +45 /etc/ssh/sshd_config"

- id: "nano-cut-copy-undo"
  command: "Nano: 行カット・コピー・Undo"
  category: "nano"
  summary: "設定ブロックの切り取り・複製と、誤編集時のアンドゥ／リドゥ"
  top_options:
    - flag: "Ctrl+K"
      description: "現在行を切り取る（連続で押すと複数行まとめてバッファに入る）"
    - flag: "Alt+6 / Ctrl+U"
      description: "Alt+6 で現在行をコピー、Ctrl+U で切り取り・コピーした行を貼り付ける"
    - flag: "Alt+U / Alt+E"
      description: "Alt+U で操作を取り消し（Undo）、Alt+E でやり直し（Redo）"
  examples:
    - label: "3行の設定ブロックを別の場所へ複製する"
      code: "Ctrl+K を3回 → Ctrl+U（元の位置に戻す） → 移動先で再度 Ctrl+U"

- id: "nano-options"
  command: "Nano: 行番号表示とインデント補助"
  category: "nano"
  summary: "YAMLや設定ファイルの編集ミスを減らすための実践オプション"
  top_options:
    - flag: "-l (--linenumbers)"
      description: "左端に行番号を表示して開く（編集中は Alt+N でもON/OFF切替可能）"
    - flag: "-E (--tabstospaces)"
      description: "Tabキー入力をスペースに変換する（YAML編集時のタブ混入エラー防止に有効）"
  examples:
    - label: "行番号表示＋Tabスペース変換付きでYAMLファイルを開く"
      code: "nano -lE scenario.yaml"
④ Ubuntu障害調査・対応（contents/dictionary/04_troubleshoot.yaml）
YAML


- id: "ts-systemctl"
  command: "systemctl"
  category: "troubleshoot"
  summary: "Ubuntuサービス（systemdユニット）の稼働確認・再起動・自動起動設定を管理する"
  top_options:
    - flag: "status <service>"
      description: "起動状態（active / failed）、PID、直近数行のログをまとめて確認"
    - flag: "restart / reload"
      description: "サービス再起動（reload は接続を切らずに設定ファイルのみ再読込、対応サービスのみ）"
    - flag: "--failed"
      description: "システム全体で異常終了・起動失敗しているユニットだけを一覧抽出"
  examples:
    - label: "異常停止しているサービスがないか全体チェック"
      code: "systemctl --failed"
    - label: "設定変更後にSambaサービスを再起動し、自動起動も有効化"
      code: "sudo systemctl enable --now smbd && sudo systemctl restart smbd"
  danger_note: "nginx -t や sshd -t、testparm などの構文チェックコマンドを実行せずに restart すると、設定ミスがあった瞬間にサービスが停止したまま上がらなくなるため、構文検証を先に行うこと。"

- id: "ts-journalctl"
  command: "journalctl"
  category: "troubleshoot"
  summary: "systemdジャーナルからサービス別・時間帯別・重要度別に障害ログを深掘りする"
  top_options:
    - flag: "-u <service>"
      description: "指定サービス（nginx, smbd, ssh など）のログだけに絞り込む"
    - flag: "-xe / -f"
      description: "-xe で解説付き末尾表示、-f でリアルタイム監視（tail -f 相当）"
    - flag: "--since / -p err"
      description: "--since '30 min ago' で時間帯絞り込み、-p err でエラー以上のみ抽出"
  examples:
    - label: "直近1時間のシステム全体のエラーログを確認"
      code: 'sudo journalctl -p err --since "1 hour ago" --no-pager'
    - label: "起動失敗したNginxの直近50行を折り返しなしで読む"
      code: "sudo journalctl -u nginx -n 50 --no-pager"

- id: "ts-df-du"
  command: "df / du"
  category: "troubleshoot"
  summary: "ディスク容量100%やinode枯渇の切り分けと、容量を食いつぶしている犯人特定"
  top_options:
    - flag: "df -h"
      description: "マウントポイントごとのディスク使用率と空き容量を確認"
    - flag: "df -i"
      description: "inode使用率を確認（容量が空いていても小ファイル大量生成で100%になると書込不可になる）"
    - flag: "du -xh --max-depth=1"
      description: "別マウントを跨がず（-x）直下1階層のディレクトリ別サイズを集計"
  examples:
    - label: "/var 配下でどのディレクトリが肥大化しているか上位を確認"
      code: "sudo du -xh --max-depth=1 /var | sort -hr | head -n 10"
  danger_note: "稼働中のプロセスが掴んでいる巨大ログを rm で削除しても、プロセス再起動までディスク空き容量は解放されない（lsof +L1 で確認可能）。急ぎで空ける場合は truncate -s 0 <logfile> や logrotate を使う。"

- id: "ts-ss-lsof"
  command: "ss / lsof"
  category: "troubleshoot"
  summary: "ポート競合（Address already in use）の犯人プロセスや、開かれているファイルを特定する"
  top_options:
    - flag: "ss -tulpn"
      description: "TCP/UDPの待ち受け（LISTEN）ポートと、それを掴んでいるプロセス名・PIDを表示"
    - flag: "lsof -i :<port>"
      description: "特定ポートを使用中のプロセスをピンポイントで調べる"
    - flag: "lsof +L1"
      description: "削除済みだがプロセスが掴み続けて容量を消費しているファイル（unlinked）を探す"
  examples:
    - label: "80番ポートを占有してNginx起動を妨げているプロセスを特定"
      code: "sudo ss -tulpn | grep ':80 '"
    - label: "アンマウントできない（target is busy）原因プロセスを特定"
      code: "sudo lsof +f -- /srv/nas/share"

- id: "ts-ps-top"
  command: "top / ps / kill"
  category: "troubleshoot"
  summary: "CPU・メモリ高負荷やハングアップの原因プロセスを特定し、シグナルを送って停止させる"
  top_options:
    - flag: "ps aux --sort=-%mem"
      description: "メモリ使用率の高い順にプロセスを並べる（CPU順なら -%cpu）"
    - flag: "top"
      description: "Load Average、CPU（us/sy/wa）、メモリ・Swapをリアルタイム監視（qで終了）"
    - flag: "kill -15 <PID>"
      description: "プロセスに通常終了シグナル（SIGTERM）を送って安全に終了させる"
  examples:
    - label: "メモリ消費トップ10のプロセスを確認"
      code: "ps aux --sort=-%mem | head -n 11"
  danger_note: "最初から kill -9 (SIGKILL) を使うと書き込み途中のデータ破損やロックファイル残留を招きやすいため、まず kill -15 で様子を見て、応答不能な場合のみ最終手段として -9 を検討すること。"

- id: "ts-net-diag"
  command: "ip / dig / curl"
  category: "troubleshoot"
  summary: "IP設定・ルーティング・DNS名前解決・HTTP応答を段階的に切り分ける"
  top_options:
    - flag: "ip -br a / ip r"
      description: "IPアドレス割当の簡潔表示（ip -br a）とデフォルトゲートウェイ確認（ip r）"
    - flag: "dig <domain> +short"
      description: "DNS名前解決が正しく引けているか確認（@8.8.8.8 等で参照DNS指定も可）"
    - flag: "curl -Iv <url>"
      description: "HTTPレスポンスヘッダとTLSハンドシェイク・接続失敗の詳細を確認"
  examples:
    - label: "ローカルでWebアプリ自体が応答しているかプロキシ越しと切り分ける"
      code: "curl -Iv http://127.0.0.1:8000/"
    - label: "社内DNSと外部DNSで名前解決結果に差がないか比較"
      code: "dig fileserver.local && dig @1.1.1.1 example.com +short"

- id: "ts-ufw"
  command: "ufw"
  category: "troubleshoot"
  summary: "Ubuntu標準ファイアウォールの許可ルール確認・ポート開放・ルール削除"
  top_options:
    - flag: "status numbered"
      description: "有効状態と現在の許可・拒否ルールを通し番号付きで表示"
    - flag: "allow <port>/<proto>"
      description: "指定ポートやサービス（例: OpenSSH, Samba）の通信を許可する"
    - flag: "delete <番号>"
      description: "status numbered で確認した番号を指定してルールを削除する"
  examples:
    - label: "社内サブネット（192.168.10.0/24）からのみSamba通信を許可"
      code: "sudo ufw allow from 192.168.10.0/24 to any app Samba"
  danger_note: "リモート接続中に sudo ufw enable を実行する際は、事前に現在の接続経路（SSHポートや tailscale0 インターフェース許可）がルールに含まれているか確認しないと締め出される恐れがある。"
⑤ NAS構築およびメンテナンス（contents/dictionary/05_nas.yaml）
YAML


- id: "nas-lsblk-blkid"
  command: "lsblk / blkid"
  category: "nas"
  summary: "接続ディスク・パーティション構成・RAID階層・ファイルシステムUUIDを一覧把握する"
  top_options:
    - flag: "lsblk -f"
      description: "ツリー構造でファイルシステム種別（ext4/xfs等）、UUID、マウント先を表示"
    - flag: "lsblk -o NAME,SIZE,MODEL,SERIAL"
      description: "物理ディスク交換時にモデル名とシリアル番号を照合する"
    - flag: "sudo blkid"
      description: "/etc/fstab 記述に必要な各ブロックデバイスの UUID を取得する"
  examples:
    - label: "ディスク・RAIDアレイ・マウント状態をツリー表示"
      code: "lsblk -f"
  danger_note: "/dev/sdb や /dev/sdc といったデバイス名はディスク増設や再起動で順番が入れ替わることがあるため、/etc/fstab の自動マウント設定には UUID=... を使うのが安全。"

- id: "nas-mount-fstab"
  command: "mount / findmnt"
  category: "nas"
  summary: "ストレージのマウント操作と、/etc/fstab（起動時自動マウント設定）の事前検証"
  top_options:
    - flag: "sudo findmnt --verify"
      description: "/etc/fstab の文法ミスや存在しないUUID指定がないかを安全に静的チェック"
    - flag: "sudo mount -a"
      description: "/etc/fstab の内容を今すぐ反映テストする（エラーが出なければ起動時も通りやすい）"
    - flag: "nofail（fstabオプション）"
      description: "万一データ用NASディスクが故障・未接続でもOS起動自体が止まらないようにする"
  examples:
    - label: "/etc/fstab 編集後に再起動事故を防ぐ2段階チェック"
      code: "sudo findmnt --verify --verbose && sudo mount -a"
  danger_note: "/etc/fstab に記述ミスがあるままサーバーを再起動すると、OSが emergency mode で停止しSSH接続できなくなる恐れがある。編集後は再起動前に findmnt --verify と mount -a を実行すること。"

- id: "nas-mdadm"
  command: "mdadm"
  category: "nas"
  summary: "ソフトウェアRAID（RAID1/5/10等）の状態確認、故障ディスク切り離し、交換リビルド"
  top_options:
    - flag: "--detail /dev/md0"
      description: "アレイの状態（clean / degraded / recovering）と各構成ディスクの健全性を確認"
    - flag: "--manage --remove"
      description: "faulty（故障）になったディスクをアレイから安全に切り離す"
    - flag: "--manage --add"
      description: "交換用の新しいディスクをアレイに組み込み、リビルドを開始する"
  examples:
    - label: "リビルド進行状況（%と残り時間）をリアルタイム確認"
      code: "cat /proc/mdstat"
    - label: "故障した /dev/sdc を切り離して予備の /dev/sdd を追加"
      code: "sudo mdadm --manage /dev/md0 --remove /dev/sdc && sudo mdadm --manage /dev/md0 --add /dev/sdd"
    - label: "RAID構成情報を mdadm.conf に保存して再起動後も維持する"
      code: "sudo mdadm --detail --scan"
  danger_note: "正常稼働中のディスクを誤って操作したり wipefs しないよう、作業前に mdadm --detail と lsblk で対象デバイス名と故障ステータス（faulty removed）を照合すること。"

- id: "nas-samba-conf"
  command: "testparm / smbstatus"
  category: "nas"
  summary: "Samba設定ファイル（/etc/samba/smb.conf）の構文検証と、現在の接続・ファイルロック確認"
  top_options:
    - flag: "testparm -s"
      description: "smb.conf の文法エラーや無効なパラメータがないか検証し、有効設定を出力する"
    - flag: "sudo smbstatus"
      description: "現在NASに接続中のクライアントIP、ユーザー名、開いているロック中ファイルを確認"
  examples:
    - label: "smb.conf 編集後に構文チェックを通過してから設定を再読込"
      code: "testparm -s && sudo systemctl reload smbd"

- id: "nas-samba-user"
  command: "smbpasswd / pdbedit"
  category: "nas"
  summary: "Samba共有アクセス用のユーザー登録・パスワード変更・登録済み一覧の確認"
  top_options:
    - flag: "sudo smbpasswd -a <user>"
      description: "既存のLinuxユーザーをSamba認証データベースへ新規追加しパスワードを設定"
    - flag: "sudo pdbedit -L -v"
      description: "登録されているSambaユーザーの一覧とアカウント状態を表示"
    - flag: "sudo smbpasswd -d / -e"
      description: "-d で一時無効化（退職・休職時など）、-e で再有効化"
  examples:
    - label: "シェルログイン不可のNAS専用アカウントを作成してSambaへ登録"
      code: "sudo useradd -M -s /usr/sbin/nologin nasuser && sudo smbpasswd -a nasuser"
  danger_note: "Sambaでファイル書き込みできない障害の多くは、smb.conf 側（writable = yes 等）とLinuxディレクトリ側の権限・所有グループのどちらか片方が不足している二重管理ミスによるもの。"

- id: "nas-smbclient"
  command: "smbclient"
  category: "nas"
  summary: "サーバー自身や別LinuxマシンからSamba共有へ接続し、認証・読み書きを実地テストする"
  top_options:
    - flag: "-L //<host> -U <user>"
      description: "公開されている共有フォルダ一覧をクライアント視点で表示"
    - flag: "-c '<command>'"
      description: "対話シェルに入らず ls や put / get などをワンライナー実行する"
  examples:
    - label: "ローカルから共有フォルダへ接続して一覧取得できるか検証"
      code: 'smbclient //127.0.0.1/teamshare -U nasuser -c "ls"'

- id: "nas-smartctl"
  command: "smartctl"
  category: "nas"
  summary: "物理HDD/SSDのS.M.A.R.T.情報を読み取り、故障予兆（代替処理済セクタ等）を点検する"
  top_options:
    - flag: "-H /dev/sdX"
      description: "ディスクの総合健康判定（PASSED / FAILED）を簡易チェック"
    - flag: "-a /dev/sdX"
      description: "温度・通電時間・Reallocated_Sector_Ct（不良セクタ代替数）等の全指標を表示"
    - flag: "-t short /dev/sdX"
      description: "数分で終わるバックグラウンド自己診断テストを開始する"
  examples:
    - label: "NAS構成ディスクの不良セクタ関連メトリクスを確認（smartmontoolsパッケージ）"
      code: 'sudo smartctl -a /dev/sdb | grep -E "Reallocated|Pending|Uncorrectable|Temperature"'
3. Goバックエンド側の辞書ローダー追加コード（internal/content/loader.go）
以前作成した internal/content/loader.go に以下の構造体と読み込み処理を追加すると、contents/dictionary/*.yaml をファイル名順にすべて結合して ListDictionary() から返せるようになります。あわせて千本ノックの「次の問題へ進む」ボタン用の NextDrillID() も実装しています。

Go


// internal/content/loader.go への追記分
package content

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"gopkg.in/yaml.v3"
)

type DictionaryOption struct {
	Flag        string `yaml:"flag" json:"flag"`
	Description string `yaml:"description" json:"description"`
}

type DictionaryExample struct {
	Label string `yaml:"label" json:"label"`
	Code  string `yaml:"code" json:"code"`
}

type DictionaryEntry struct {
	ID         string              `yaml:"id" json:"id"`
	Command    string              `yaml:"command" json:"command"`
	Category   string              `yaml:"category" json:"category"`
	Summary    string              `yaml:"summary" json:"summary"`
	TopOptions []DictionaryOption  `yaml:"top_options" json:"top_options"`
	Examples   []DictionaryExample `yaml:"examples" json:"examples"`
	DangerNote string              `yaml:"danger_note,omitempty" json:"danger_note,omitempty"`
}

// Store 構造体に dictionary スライスと drillOrder を追加
// type Store struct {
//     baseDir    string
//     problems   map[string]*ProblemSpec
//     drillOrder []string
//     dictionary []DictionaryEntry
// }

// loadDictionaryFiles は LoadStore 内で呼び出し、contents/dictionary/*.yaml を読み込む
func (s *Store) loadDictionaryFiles() error {
	dictDir := filepath.Join(s.baseDir, "dictionary")
	entries, err := os.ReadDir(dictDir)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}

	var files []string
	for _, e := range entries {
		if !e.IsDir() && (filepath.Ext(e.Name()) == ".yaml" || filepath.Ext(e.Name()) == ".yml") {
			files = append(files, filepath.Join(dictDir, e.Name()))
		}
	}
	sort.Strings(files)

	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			return err
		}
		var list []DictionaryEntry
		if err := yaml.Unmarshal(raw, &list); err != nil {
			return fmt.Errorf("parse dictionary %s: %w", f, err)
		}
		s.dictionary = append(s.dictionary, list...)
	}
	return nil
}

func (s *Store) ListDictionary() []DictionaryEntry {
	return s.dictionary
}

func (s *Store) NextDrillID(currentID string) string {
	drills := s.ListByMode("drill")
	if len(drills) == 0 {
		return ""
	}
	sort.Slice(drills, func(i, j int) bool {
		return drills[i].ID < drills[j].ID
	})
	for i, d := range drills {
		if d.ID == currentID {
			return drills[(i+1)%len(drills)].ID
		}
	}
	return drills[0].ID
}
※既存の LoadStore 関数の末尾（return s, err の直前）で if err == nil { err = s.loadDictionaryFiles() } を1行呼ぶだけで、サーバー起動時に32項目すべての辞書エントリがメモリにロードされ、Dashboard と Workspace の両方から即座に検索できます。