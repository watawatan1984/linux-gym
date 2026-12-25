"""git の設問。リポジトリは /workspace/repo（学習者の所有）。追加は末尾に。"""
from lib import Series, as_ubuntu, answer_is

G = Series("git", 1)
PRE = """
git config --global user.name Learner; git config --global user.email learner@example.com
git config --global init.defaultBranch main; git config --global advice.detachedHead false; git config --global core.pager cat
ci(){ git add -A; git commit -q -m "$1"; }
"""
def repo(body, start="mkdir repo; cd repo; git init -q\n"):
    return as_ubuntu(PRE + start + body)
# verify fragments run git as the learner, in $R (default /workspace/repo)
V = 'R=$W/repo; g(){ sudo -u ubuntu -H git -C "$R" "$@"; }\n'

G("init", "リポジトリを作り始める", 1, 20,
  "ディレクトリ `/workspace/repo` を git で管理できるようにしてください（リポジトリの初期化）。",
  repo("echo '# app' > README.md\n", "mkdir repo; cd repo\n"),
  V + '[ -d $R/.git ] || ng "repo に .git がありません。"\n[ -e $W/.git ] && ng "/workspace 自体がリポジトリになっています。"\nok "git init で .git ディレクトリができます。"',
  "cd repo && git init", "git init", "repo に移動してから初期化します。")
G("add-one", "1つのファイルだけをステージに載せる", 1, 25,
  "`/workspace/repo` で、`app.py` **だけ** をステージに載せてください（コミットはまだしない）。`debug.log` は載せません。",
  repo("echo a > a; ci first; echo 'print(1)' > app.py; echo x > debug.log\n"),
  V + 's=$(g diff --cached --name-only); [ "$s" = app.py ] && ok "コミットに入れるものを add で選びます。"\nng "ステージにあるのは: ${s:-なし}"',
  "cd repo && git add app.py", "cd repo && git add .", "git add にファイル名を渡します。")
G("add-all", "変更をすべてステージに載せる", 1, 25,
  "`/workspace/repo` の変更（新しいファイル・編集・削除）を **すべて** ステージに載せてください。",
  repo("echo a > a; echo b > b; ci first; echo aa > a; rm b; mkdir d; echo c > d/c\n"),
  V + '[ -z "$(g diff --name-only)$(g ls-files --others --exclude-standard)" ] || ng "まだ載っていない変更があります。git status で確かめてください。"\n[ "$(g diff --cached --name-status | tr "\\t\\n" "  ")" = "M a D b A d/c " ] && ok "git add . は、いまいる場所より下のすべてが対象です。"\nng "載っている内容が違います。"',
  "cd repo && git add .", "cd repo && git add a", "ファイル名の代わりに「ここ全部」を渡します。")
G("commit", "メッセージを付けてコミットする", 1, 25,
  "`/workspace/repo` では変更がステージに載っています。メッセージ `Fix login timeout` でコミットしてください。",
  repo("echo a > a; ci first; echo b > a; git add a\n"),
  V + '[ "$(g rev-list --count HEAD)" = 2 ] || ng "コミットが1つ増えていません。"\n[ "$(g log -1 --format=%s)" = "Fix login timeout" ] && ok "-m を付けないとエディタが開きます。"\nng "メッセージが違います。"',
  "cd repo && git commit -m 'Fix login timeout'", "cd repo && git commit -m fix", "commit に -m でメッセージを渡します。")
G("status-untracked", "まだ管理されていないファイルを調べる", 1, 30,
  "`/workspace/repo` に、git がまだ管理していない（untracked の）ファイルが1つあります。**そのファイル名** を `/workspace/answer.txt` に書いてください。",
  repo("echo a > a.txt; echo b > b.txt; ci first; echo aa > a.txt; echo n > notes.md\n"),
  answer_is("echo notes.md", "git status は、次に何をすればよいかも教えてくれます。"),
  "cd repo && git status && echo notes.md > ../answer.txt", "echo a.txt > answer.txt", "いまの状態を見るコマンドを使います。")
G("log-last-message", "最新のコミットのメッセージを調べる", 1, 30,
  "`/workspace/repo` の **最新のコミットのメッセージ**（1行目）を `/workspace/answer.txt` に書いてください。",
  repo("echo 1 > a; ci 'Add form'; echo 2 > a; ci 'Validate email'; echo 3 > a; ci 'Raise upload limit'\n"),
  answer_is("echo Raise upload limit", "git log --oneline なら1行ずつ並びます。"),
  "cd repo && git log -1 --format=%s > ../answer.txt", "cd repo && git log --reverse --format=%s | head -n 1 > ../answer.txt", "`git log` の一番上が最新です。")
G("switch-create", "ブランチを作って移る", 1, 25,
  "`/workspace/repo` で、新しいブランチ `feature/search` を作り、そのブランチに移ってください。",
  repo("echo a > a; ci first\n"),
  V + '[ "$(g branch --show-current)" = feature/search ] && ok "git switch -c は「作って移る」です（checkout -b も同じ）。"\nng "いまいるブランチは $(g branch --show-current) です。"',
  "cd repo && git switch -c feature/search", "cd repo && git branch feature/search", "switch に create の c を付けます。")
G("switch-branch", "別のブランチに移る", 1, 20,
  "`/workspace/repo` で、すでにある `develop` ブランチに移ってください。",
  repo("echo a > a; ci first; git branch develop\n"),
  V + '[ "$(g branch --show-current)" = develop ] && ok "git switch ブランチ名（checkout ブランチ名 も同じ）です。"\nng "いまいるブランチは $(g branch --show-current) です。"',
  "cd repo && git switch develop", "cd repo && git branch develop2", "switch か checkout を使います。")
G("diff-which-file", "コミット前に変更箇所を確かめる", 1, 30,
  "`/workspace/repo` で、まだステージに載せていない変更があります。`config.yml` の `port` が **いくつからいくつに** 変わったかを `80 8080` の形で `/workspace/answer.txt` に書いてください。",
  repo("printf 'name: app\\nport: 3000\\n' > config.yml; ci first; printf 'name: app\\nport: 5000\\n' > config.yml\n"),
  answer_is("echo 3000 5000", "- が前、+ が後です。コミット前に必ず見る癖をつけましょう。"),
  "cd repo && git diff && echo 3000 5000 > ../answer.txt", "echo 5000 3000 > answer.txt", "変更前との差を見るコマンドを使います。")
G("clone", "リポジトリを手元に複製する", 1, 25,
  "`/workspace/origin.git` を `/workspace/app` という名前で clone してください。",
  as_ubuntu(PRE + "git init -q --bare origin.git; git clone -q origin.git seed 2>/dev/null; cd seed; echo hi > README.md; ci first; git push -q origin main; cd ..; rm -rf seed\n"),
  'R=$W/app; [ -f $R/README.md ] || ng "app/README.md がありません。"\n[ "$(sudo -u ubuntu -H git -C $R remote get-url origin)" = /workspace/origin.git ] && ok "clone は、履歴ごと複製して origin も登録します。"\nng "clone で作ったリポジトリではありません。"',
  "git clone /workspace/origin.git app", "mkdir app && echo hi > app/README.md && git -C app init -q && git -C app remote add origin /tmp/x", "git clone 元 名前 の順です。")
ORIGIN = PRE + "git init -q --bare origin.git; git clone -q origin.git repo 2>/dev/null; cd repo; echo 1 > a; ci first; git push -q -u origin main; cd ..\n"
G("pull", "リモートの更新を取り込む", 1, 25,
  "同僚が `main` を更新しました。`/workspace/repo` にその変更を取り込んでください。",
  as_ubuntu(ORIGIN + "git clone -q origin.git mate; cd mate; echo 2 > b; ci 'Add b'; git push -q; cd ..; rm -rf mate\n"),
  V + '[ -f $R/b ] && [ "$(g log -1 --format=%s)" = "Add b" ] && ok "pull は fetch（取ってくる）と merge（合わせる）をまとめて行います。"\nng "まだ取り込まれていません（fetch だけでは手元のファイルは変わりません）。"',
  "cd repo && git pull", "cd repo && git fetch", "取ってきて合わせるところまでを1つで行うコマンドです。")
G("push", "コミットをリモートに送る", 1, 25,
  "`/workspace/repo` の `main` にあるコミットを、リモート（origin）に送ってください。",
  as_ubuntu(ORIGIN + "cd repo; echo 3 > c; ci 'Add c'\n"),
  V + '[ "$(sudo -u ubuntu -H git -C $W/origin.git rev-parse main)" = "$(g rev-parse main)" ] && ok "push するまで、ほかの人には見えません。"\nng "リモートにまだ届いていません。"',
  "cd repo && git push", "cd repo && git fetch", "pull の反対です。")
G("restore-file", "編集を取り消して元に戻す", 1, 25,
  "`/workspace/repo` の `index.html` を間違って編集しました（ステージには載せていません）。**最後のコミットの状態** に戻してください。`memo.txt` の編集は残します。",
  repo("echo good > index.html; echo m > memo.txt; ci first; echo bad > index.html; echo mm > memo.txt\n"),
  V + '[ "$(cat $R/memo.txt)" = mm ] || ng "memo.txt の編集まで消えています。"\n[ "$(cat $R/index.html)" = good ] && ok "restore した編集は戻せないので、git diff で確かめてから実行します。"\nng "index.html がまだ元に戻っていません。"',
  "cd repo && git restore index.html", "cd repo && git restore .", "git restore ファイル名 です（checkout -- ファイル名 も同じ）。")
G("unstage", "ステージから降ろす", 1, 30,
  "`/workspace/repo` で `secret.txt` を間違ってステージに載せました。**ファイルは残したまま**、ステージから降ろしてください。`app.py` は載せたままにします。",
  repo("echo a > a; ci first; echo s > secret.txt; echo p > app.py; git add .\n"),
  V + '[ -f $R/secret.txt ] || ng "secret.txt が消えています。"\n[ "$(g diff --cached --name-only)" = app.py ] && ok "git restore --staged は add の取り消しです（git reset ファイル名 も同じ）。"\nng "ステージにあるのは: $(g diff --cached --name-only | tr "\\n" " ")"',
  "cd repo && git restore --staged secret.txt", "cd repo && git restore --staged .", "restore に --staged を付けます。")
G("rm-tracked", "管理しているファイルを消す", 1, 25,
  "`/workspace/repo` の `old.txt` を削除し、その削除をステージに載せてください（コミットはしない）。",
  repo("echo o > old.txt; echo n > new.txt; ci first\n"),
  V + '[ -e $R/old.txt ] && ng "old.txt が残っています。"\n[ "$(g diff --cached --name-status | tr "\\t" " ")" = "D old.txt" ] && ok "git rm は、削除とステージを1回で行います。"\nng "削除がステージに載っていません。"',
  "cd repo && git rm old.txt", "cd repo && rm old.txt", "rm の前に git を付けます。")
G("ignore-file", "管理したくないファイルを無視する", 1, 40,
  "`/workspace/repo` で、`.env` と、`log/` ディレクトリの中身が git に管理されないよう `.gitignore` を作ってください。",
  repo("echo a > app.rb; ci first; echo S=1 > .env; mkdir log; echo l > log/dev.log; echo e > .env.example\n"),
  V + '[ -f $R/.gitignore ] || ng ".gitignore がありません。"\ng check-ignore -q .env || ng ".env が無視されていません。"\ng check-ignore -q log/dev.log || ng "log/ の中が無視されていません。"\ng check-ignore -q .env.example && ng ".env.example まで無視しています（.env とだけ書きます）。"\ng check-ignore -q app.rb && ng "app.rb まで無視しています。"\nok "秘密の値が入るファイルは、最初のコミットの前に .gitignore へ。"',
  "cd repo && printf '.env\\nlog/\\n' > .gitignore", "cd repo && printf '.env*\\nlog/\\n' > .gitignore", ".gitignore に、無視したい名前を1行ずつ書きます。")
G("branch-current", "いまいるブランチを調べる", 1, 20,
  "`/workspace/repo` で **いまいるブランチの名前** を `/workspace/answer.txt` に書いてください。",
  repo("echo a > a; ci first; git branch develop; git branch hotfix/12; git switch -q -c release/3\n"),
  answer_is("echo release/3", "git branch では * が付いたものが現在地です。"),
  "cd repo && git branch --show-current > ../answer.txt", "echo main > answer.txt", "`git branch` で * の付いた行です。")
G("tag-create", "リリースにタグを付ける", 1, 25,
  "`/workspace/repo` の現在のコミットに `v1.2.0` というタグを付けてください。",
  repo("echo a > a; ci first; git tag v1.1.0; echo b > a; ci second\n"),
  V + '[ "$(g rev-parse "v1.2.0^{commit}" 2>/dev/null)" = "$(g rev-parse HEAD)" ] && ok "注釈付きにするなら git tag -a v1.2.0 -m メッセージ です。"\nng "v1.2.0 が現在のコミットを指していません。"',
  "cd repo && git tag v1.2.0", "cd repo && git tag v1.2.0 HEAD~1", "git tag 名前 です。")
G("merge-branch", "ブランチを main に取り込む", 2, 45,
  "`/workspace/repo` の `feature` ブランチの変更を `main` に取り込んでください（いまは `feature` にいます）。",
  repo("echo a > a; ci first; git switch -q -c feature; echo f > f; ci 'Add f'; git switch -q main; echo b > b; ci 'Add b'; git switch -q feature\n"),
  V + '[ "$(g branch --show-current)" = main ] || ng "取り込む側の main に移ってから merge します。"\ng merge-base --is-ancestor feature main && [ -f $R/f ] && [ -f $R/b ] && ok "取り込む側に移ってから、相手の名前で merge します。"\nng "main に feature の変更が入っていません。"',
  "cd repo && git switch main && git merge --no-edit feature", "cd repo && git merge --no-edit main", "先に main へ移り、git merge feature を実行します。")
G("amend-message", "直前のコミットメッセージを直す", 2, 45,
  "`/workspace/repo` の直前のコミットのメッセージに誤字があります。コミットを増やさずに `Update README` に直してください（まだ push していません）。",
  repo("echo a > a; ci first; echo r > README; ci 'Updaet REAMDE'\n"),
  V + '[ "$(g rev-list --count HEAD)" = 2 ] || ng "コミットの数が変わっています。"\n[ "$(g log -1 --format=%s)" = "Update README" ] && ok "push 済みのコミットを amend すると、ほかの人の履歴とずれます。"\nng "メッセージが違います。"',
  "cd repo && git commit --amend -m 'Update README'", "cd repo && git commit --allow-empty -m 'Update README'", "commit に --amend を付けます。")
G("stash-save", "作業中の変更をいったん退避する", 2, 45,
  "`/workspace/repo` で作業中ですが、急ぎの修正が入りました。いまの変更を **stash に退避** し、作業ツリーをきれいにしてください。",
  repo("echo a > a; echo b > b; ci first; echo aa > a; echo bb > b; git add b\n"),
  V + '[ -z "$(g status --porcelain)" ] || ng "まだ変更が残っています。"\n[ "$(g stash list | wc -l)" = 1 ] && [ "$(g stash show --name-only "stash@{0}" | tr "\\n" " ")" = "a b " ] && ok "戻すときは git stash pop。新しいファイルも含めるなら -u を付けます。"\nng "退避されていません（変更を捨ててしまっています）。"',
  "cd repo && git stash", "cd repo && git reset -q --hard", "git stash の1語です。")
G("stash-pop", "退避した変更を戻す", 2, 40,
  "`/workspace/repo` の stash に退避してある作業を、作業ツリーに戻してください（stash からは消す）。",
  repo("echo a > a; ci first; echo work > a; git stash -q; echo fix > hot; ci hotfix\n"),
  V + '[ "$(cat $R/a)" = work ] || ng "作業中の変更が戻っていません。"\n[ -z "$(g stash list)" ] && ok "apply は残したまま、pop は消しながら戻します。"\nng "stash に残っています（apply ではなく pop）。"',
  "cd repo && git stash pop", "cd repo && git stash apply", "戻して、stash からも取り除くコマンドです。")
G("push-new-branch", "新しいブランチを初めて push する", 2, 45,
  "`/workspace/repo` の `feature/pay` ブランチを origin に push し、次からは `git push` だけで済むように **追跡先も設定** してください。",
  as_ubuntu(ORIGIN + "cd repo; git switch -q -c feature/pay; echo p > p; ci 'Add pay'\n"),
  V + '[ "$(sudo -u ubuntu -H git -C $W/origin.git rev-parse -q --verify feature/pay)" = "$(g rev-parse HEAD)" ] || ng "origin に feature/pay がありません。"\n[ "$(g rev-parse --abbrev-ref "feature/pay@{upstream}" 2>/dev/null)" = origin/feature/pay ] && ok "-u（--set-upstream）は初回だけで足ります。"\nng "追跡先が設定されていません。"',
  "cd repo && git push -u origin feature/pay", "cd repo && git push origin feature/pay", "push に -u origin ブランチ名 を付けます。")
G("restore-old-version", "1つのファイルだけ昔の内容に戻す", 2, 60,
  "`/workspace/repo` の `nginx.conf` を、**2つ前のコミットの内容** に戻してください。ほかのファイルは今のままにし、コミットはまだしません。",
  repo("echo v1 > nginx.conf; echo a1 > app; ci one; echo v2 > nginx.conf; echo a2 > app; ci two; echo v3 > nginx.conf; ci three\n"),
  V + '[ "$(g rev-list --count HEAD)" = 3 ] || ng "コミットの数が変わっています。"\n[ "$(cat $R/app)" = a2 ] || ng "app まで古い内容になっています。"\n[ "$(cat $R/nginx.conf)" = v1 ] && ok "HEAD~2 は「2つ前」です。checkout HEAD~2 -- ファイル でも同じです。"\nng "nginx.conf の内容が違います。"',
  "cd repo && git restore --source=HEAD~2 nginx.conf", "cd repo && git restore --source=HEAD~1 nginx.conf", "restore の --source に HEAD~2 を渡します。")
G("delete-merged-branch", "取り込み済みのブランチを消す", 2, 40,
  "`/workspace/repo` で、`main` に取り込み済みのブランチ `fix-typo` を削除してください。まだ取り込んでいない `wip` は残します。",
  repo("echo a > a; ci first; git switch -q -c fix-typo; echo b > a; ci typo; git switch -q main; git merge -q fix-typo; git switch -q -c wip; echo w > w; ci wip; git switch -q main\n"),
  V + 'g rev-parse -q --verify wip >/dev/null || ng "wip まで消えています。"\ng rev-parse -q --verify fix-typo >/dev/null && ng "fix-typo が残っています。"\nok "-d は取り込み済みのものだけを消すので安全です（-D は強制）。"',
  "cd repo && git branch -d fix-typo", "cd repo && git branch -d wip || true", "git branch に小文字の d を付けます。")
G("revert-commit", "公開済みのコミットを打ち消す", 2, 60,
  "`/workspace/repo` の最新のコミット `Enable beta` を、履歴を書き換えずに **打ち消すコミットを追加して** 取り消してください。",
  repo("echo off > beta; ci first; echo x > x; ci second; echo on > beta; ci 'Enable beta'\n"),
  V + '[ "$(g rev-list --count HEAD)" = 4 ] || ng "打ち消すコミットが追加されていません（履歴は残したまま足します）。"\ng log --format=%s | grep -qx "Enable beta" || ng "元のコミットが履歴から消えています。"\n[ "$(cat $R/beta)" = off ] && ok "push 済みの変更は、reset ではなく revert で戻します。"\nng "beta の内容が元に戻っていません。"',
  "cd repo && git revert --no-edit HEAD", "cd repo && git reset -q --hard HEAD~1", "revert は、逆の変更を新しいコミットにします。")
G("reset-soft", "コミットだけを取り消して変更は残す", 2, 60,
  "`/workspace/repo` の最新のコミットを取り消してください。**変更の内容はステージに載ったまま** 残します（まだ push していません）。",
  repo("echo a > a; ci first; echo b > b; echo aa > a; ci 'Too early'\n"),
  V + '[ "$(g log --format=%s)" = first ] || ng "コミットがまだ残っています。"\n[ "$(g diff --cached --name-only | tr "\\n" " ")" = "a b " ] && ok "--soft はステージに残す、--mixed（既定）は作業ツリーに残す、--hard は捨てます。"\nng "変更がステージに残っていません。"',
  "cd repo && git reset --soft HEAD~1", "cd repo && git reset -q HEAD~1", "reset に --soft HEAD~1 を渡します。")
G("remote-add", "リモートを登録する", 2, 40,
  "`/workspace/repo` に、`/workspace/origin.git` を `origin` という名前のリモートとして登録し、`main` を push してください。",
  as_ubuntu(PRE + "git init -q --bare origin.git; mkdir repo; cd repo; git init -q; echo a > a; ci first\n"),
  V + '[ "$(g remote get-url origin 2>/dev/null)" = /workspace/origin.git ] || ng "origin が登録されていないか、場所が違います。"\n[ "$(sudo -u ubuntu -H git -C $W/origin.git rev-parse -q --verify main)" = "$(g rev-parse main)" ] && ok "手元で始めたリポジトリを、後からサーバーにつなぐときの手順です。"\nng "main がまだ届いていません。"',
  "cd repo && git remote add origin /workspace/origin.git && git push -u origin main", "cd repo && git remote add upstream /workspace/origin.git && git push upstream main", "git remote add 名前 場所 の後に push します。")
G("fetch-prune", "消えたリモートブランチを手元からも消す", 2, 45,
  "リモートではブランチ `old-feature` が削除されました。`/workspace/repo` に残っている `origin/old-feature` を、リモートに合わせて消してください。",
  as_ubuntu(ORIGIN + "cd repo; git switch -q -c old-feature; git push -q -u origin old-feature; git switch -q main; git branch -q -D old-feature; git -C ../origin.git branch -q -D old-feature\n"),
  V + 'g rev-parse -q --verify origin/main >/dev/null || ng "origin/main まで消えています。"\ng rev-parse -q --verify origin/old-feature >/dev/null && ng "origin/old-feature が残っています。"\nok "--prune は、リモートにもうないものを手元の一覧から消します。"',
  "cd repo && git fetch --prune", "cd repo && git fetch", "fetch に -p（--prune）を付けます。")
G("blame-line", "その行を最後に変えた人を調べる", 2, 60,
  "`/workspace/repo` の `limits.conf` にある `max_users=50` の行を **最後に変えた人の名前** を `/workspace/answer.txt` に書いてください。",
  repo("printf 'a=1\\nmax_users=10\\nb=2\\n' > limits.conf; git add .; git commit -q --author='Sato <s@example.com>' -m one; sed -i 's/=10/=50/' limits.conf; git add .; git commit -q --author='Tanaka <t@example.com>' -m two; sed -i 's/b=2/b=3/' limits.conf; git add .; git commit -q --author='Ito <i@example.com>' -m three\n"),
  answer_is("echo Tanaka", "責めるためではなく、理由を聞く相手を探すために使います。"),
  "cd repo && git blame limits.conf | awk '/max_users/{print $2}' | tr -d '(' > ../answer.txt", "cd repo && git log -1 --format=%an > ../answer.txt", "`git blame ファイル名` は、行ごとに最後の変更者を出します。")
G("cherry-pick", "別のブランチから1つのコミットだけ持ってくる", 2, 75,
  "`/workspace/repo` の `develop` にあるコミット `Fix crash` **だけ** を `main` に取り込んでください（いまは `main` にいます）。",
  repo("echo a > a; ci first; git switch -q -c develop; echo n > new-ui; ci 'New UI'; echo f > fix; ci 'Fix crash'; echo m > more; ci 'More UI'; git switch -q main\n"),
  V + '[ "$(g branch --show-current)" = main ] || ng "main にいません。"\n[ -f $R/fix ] || ng "Fix crash の変更が入っていません。"\n[ ! -e $R/new-ui ] && [ ! -e $R/more ] || ng "ほかのコミットまで取り込んでいます。"\n[ "$(g log -1 --format=%s)" = "Fix crash" ] && ok "緊急の修正だけを本番のブランチへ移すときに使います。"\nng "コミットになっていません。"',
  "cd repo && git cherry-pick \"$(git log develop --format=%h --grep='Fix crash')\"", "cd repo && git merge -q --no-edit develop", "`git log develop --oneline` で番号を調べ、cherry-pick に渡します。")
G("clean-untracked", "管理外のファイルをまとめて消す", 2, 60,
  "`/workspace/repo` にある、git が管理していないファイルとディレクトリを **まとめて削除** してください。`.gitignore` で無視している `.env` は残します。",
  repo("echo a > a; echo .env > .gitignore; ci first; echo S > .env; echo t > tmp1; mkdir -p out/x; echo o > out/x/o\n"),
  V + '[ -f $R/.env ] || ng ".env まで消えています（-x は付けません）。"\n[ -f $R/a ] || ng "管理しているファイルが消えています。"\n[ -z "$(g status --porcelain)" ] && ok "実行前に -n を付けると、消える予定だけを確かめられます。"\nng "まだ残っています（ディレクトリには -d が要ります）。"',
  "cd repo && git clean -fd", "cd repo && git clean -f", "git clean に、強制の f とディレクトリの d を付けます。")
G("rm-cached", "間違って入れたファイルを管理から外す", 2, 60,
  "`/workspace/repo` で `.env` がコミットされています。**手元のファイルは残したまま** 管理から外し、`.gitignore` にも `.env` を書いて、メッセージ `Stop tracking .env` でコミットしてください。",
  repo("echo a > a; echo SECRET=1 > .env; ci first\n"),
  V + '[ -f $R/.env ] || ng "手元の .env が消えています（--cached を付けます）。"\n[ -z "$(g ls-files .env)" ] || ng ".env がまだ管理されています。"\ng check-ignore -q .env || ng ".gitignore に .env がありません。"\n[ -z "$(g status --porcelain)" ] || ng "コミットしていない変更があります。"\n[ "$(g log -1 --format=%s)" = "Stop tracking .env" ] && ok "履歴には残るので、流出した値は必ず変更しましょう。"\nng "メッセージが違います。"',
  "cd repo && git rm -q --cached .env && echo .env >> .gitignore && git add .gitignore && git commit -m 'Stop tracking .env'", "cd repo && git rm -q .env && echo .env >> .gitignore && git add .gitignore && git commit -m 'Stop tracking .env'", "git rm に --cached を付けると、手元のファイルは残ります。")
G("resolve-conflict", "マージの衝突を解決する", 3, 150,
  "`/workspace/repo` で `feature` を `main` に取り込もうとすると `app.conf` が衝突します。取り込んだうえで、**`port=8080`（feature 側）と `host=db2`（main 側）の両方を残した** 状態でコミットしてください。",
  repo("printf 'port=80\\nhost=db1\\n' > app.conf; ci first; git switch -q -c feature; printf 'port=8080\\nhost=db1\\n' > app.conf; ci port; git switch -q main; printf 'port=80\\nhost=db2\\n' > app.conf; ci host\n"),
  V + 'grep -Eq "^(<<<<<<<|=======|>>>>>>>)" $R/app.conf && ng "衝突の印が残っています。"\n[ ! -e $R/.git/MERGE_HEAD ] || ng "マージがまだ終わっていません（add してコミットします）。"\ng merge-base --is-ancestor feature main || ng "feature が取り込まれていません。"\n[ -z "$(g status --porcelain)" ] || ng "コミットしていない変更があります。"\n[ "$(sort $R/app.conf | tr "\\n" " ")" = "host=db2 port=8080 " ] && ok "<<<<<<< から >>>>>>> を直し、add してから commit します。"\nng "app.conf の内容が違います。"',
  "cd repo && { git merge feature || true; } && printf 'port=8080\\nhost=db2\\n' > app.conf && git add app.conf && git commit -q --no-edit", "cd repo && git merge -q -X theirs --no-edit feature", "git merge feature の後、app.conf の印（<<<<<<< など）を消して正しい内容にし、git add と git commit で終えます。")
G("rebase-main", "ブランチを最新の main の上に載せ直す", 3, 120,
  "`/workspace/repo` の `feature` を、最新の `main` の上に rebase してください（マージコミットは作らない）。",
  repo("echo a > a; ci first; git switch -q -c feature; echo f1 > f1; ci f1; echo f2 > f2; ci f2; git switch -q main; echo m > m; ci m\n"),
  V + '[ "$(g branch --show-current)" = feature ] || ng "feature に移ってから rebase します。"\n[ -z "$(g rev-list --merges main..feature)" ] || ng "マージコミットができています。"\n[ "$(g log --format=%s feature | tr "\\n" " ")" = "f2 f1 m first " ] && ok "履歴が一直線になります。共有しているブランチでは使いません。"\nng "履歴の並びは: $(g log --format=%s feature | tr "\\n" " ")"',
  "cd repo && git switch feature && git rebase main", "cd repo && git switch feature && git merge -q --no-edit main", "feature に移ってから git rebase main を実行します。")
G("squash-commits", "細かいコミットを1つにまとめる", 3, 150,
  "`/workspace/repo` の最新の3つのコミット（`wip1` `wip2` `wip3`）を、**1つのコミット** `Add search` にまとめてください。`first` はそのまま残します。",
  repo("echo a > a; ci first; for i in 1 2 3; do echo $i > s$i; ci wip$i; done\n"),
  V + '[ "$(g log --format=%s | tr "\\n" "|")" = "Add search|first|" ] || ng "履歴が違います: $(g log --format=%s | tr "\\n" "|")"\n[ -f $R/s1 ] && [ -f $R/s2 ] && [ -f $R/s3 ] && [ -z "$(g status --porcelain)" ] && ok "reset --soft でまとめ直す方法と、rebase -i で squash を選ぶ方法があります。"\nng "変更の一部が失われています。"',
  "cd repo && git reset --soft HEAD~3 && git commit -m 'Add search'", "cd repo && git reset -q --hard HEAD~3 && git commit -q --allow-empty -m 'Add search'", "git reset --soft HEAD~3 で3つ分を戻し、まとめてコミットし直します。")
G("reflog-recover", "消してしまったコミットを取り戻す", 3, 150,
  "`/workspace/repo` で `git reset --hard` をしてしまい、コミット `Important work` が見えなくなりました。`main` を **そのコミットに戻して** ください。",
  repo("echo a > a; ci first; echo w > work.txt; ci 'Important work'; git reset -q --hard HEAD~1\n"),
  V + '[ "$(g branch --show-current)" = main ] || ng "main に戻してください。"\n[ -f $R/work.txt ] && [ "$(g log -1 --format=%s)" = "Important work" ] && ok "reflog は手元の操作の記録です。コミットしてあれば、たいてい取り戻せます。"\nng "まだ戻っていません。"',
  "cd repo && git reflog && git reset -q --hard 'HEAD@{1}'", "cd repo && git commit -q --allow-empty -m 'Important work'", "`git reflog` で、消える前の番号を探します。")
G("bisect-bad-commit", "不具合が入ったコミットを二分探索で見つける", 3, 180,
  "`/workspace/repo` の `./check.sh` は、`v1` の時点では成功しますが、いまは失敗します。**最初に失敗するようになったコミットのメッセージ** を `/workspace/answer.txt` に書いてください（`git bisect` を使うと早く見つかります）。",
  repo("printf '#!/bin/sh\\ngrep -q \"timeout=30\" app.conf\\n' > check.sh; chmod +x check.sh; echo timeout=30 > app.conf; ci init; git tag v1; for i in $(seq 1 12); do if [ $i = 8 ]; then echo timeout=3 > app.conf; else echo $i > n; fi; ci \"change $i\"; done\n"),
  answer_is("echo change 8", "16 個なら4回、1000 個でも10回ほどの確認で見つかります。"),
  "cd repo && git bisect start HEAD v1 && git bisect run ./check.sh && git show -s --format=%s refs/bisect/bad > ../answer.txt && git bisect reset", "cd repo && git log -1 --format=%s > ../answer.txt", "git bisect start HEAD v1 の後に git bisect run ./check.sh を実行します。")
G("recover-deleted-branch", "削除したブランチを復活させる", 3, 150,
  "`/workspace/repo` で、まだ取り込んでいないブランチ `feature/report` を `-D` で消してしまいました。最後のコミットのメッセージは `Report done` です。**同じ名前で** 復活させてください。",
  repo("echo a > a; ci first; git switch -q -c feature/report; echo r > r; ci 'Report draft'; echo rr > r; ci 'Report done'; git switch -q main; git branch -q -D feature/report\n"),
  V + '[ "$(g log -1 --format=%s feature/report 2>/dev/null)" = "Report done" ] && ok "消えたのは名前だけです。コミットの番号が分かれば付け直せます。"\nng "feature/report が Report done を指していません。"',
  "cd repo && git branch feature/report \"$(git reflog --format='%h %gs' | awk '/Report done/{print $1; exit}')\"", "cd repo && git branch feature/report", "git reflog で番号を探し、git branch 名前 番号 で付け直します。")
G("log-search-string", "その文字列を入れたコミットを探す", 3, 120,
  "`/workspace/repo` の `app.py` にある `RETRY_LIMIT` という文字列を **最初に追加したコミットのメッセージ** を `/workspace/answer.txt` に書いてください。",
  repo("echo 'x=1' > app.py; ci init; echo 'y=2' >> app.py; ci 'Add y'; echo 'RETRY_LIMIT=5' >> app.py; ci 'Handle flaky API'; sed -i 's/x=1/x=3/' app.py; ci 'Tune x'; echo z >> app.py; ci 'Add z'\n"),
  answer_is("echo Handle flaky API", "-S は、その文字列の数が変わったコミットだけを出します。"),
  "cd repo && git log -S RETRY_LIMIT --reverse --format=%s | head -n 1 > ../answer.txt", "cd repo && git log --format=%s | head -n 1 > ../answer.txt", "git log に -S 文字列 を付けます。")
