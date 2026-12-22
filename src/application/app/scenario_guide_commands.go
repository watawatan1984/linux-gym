package app

import (
	"path"
	"slices"
	"strings"

	"github.com/watawatan1984/linux-gym/src/domain/content"
)

const unknownScenarioCommand = "この操作の意味は自動で解説できません。端末の出力を確認してください。"

// scenarioCommandFields recognizes arguments and common operators without evaluating
// expansions. Keep the original spelling of each word, including quotes.
func scenarioCommandFields(line string) (words []string, simple, ok bool) {
	simple = true
	start := 0
	var quote byte
	flush := func(end int) {
		if start < end {
			words = append(words, line[start:end])
		}
	}
	for i := 0; i < len(line); i++ {
		ch := line[i]
		if ch == '\\' && quote != '\'' {
			if i+1 >= len(line) || line[i+1] == '\n' {
				return nil, false, false
			}
			i++
			continue
		}
		if quote != 0 {
			if ch == quote {
				quote = 0
			} else if quote == '"' && (ch == '$' || ch == 96) {
				return nil, false, false
			}
			continue
		}
		switch ch {
		case '\'', '"':
			quote = ch
		case ' ', '\t':
			flush(i)
			start = i + 1
		case '|', '&', ';', '<', '>':
			simple = false
			op := i
			if ch == '>' && i == start+1 && (line[start] == '1' || line[start] == '2') {
				op = start
			}
			flush(op)
			if i+1 < len(line) && ch == line[i+1] {
				i++
			} else if i+1 < len(line) && strings.ContainsRune("<>|&", rune(ch)) && strings.ContainsRune("<>|&", rune(line[i+1])) {
				// Here documents and combined or duplicated streams need a full parser.
				return nil, false, false
			}
			words = append(words, line[op:i+1])
			start = i + 1
		case '#':
			if start == i {
				return words, false, true
			}
		case '\r', '\n', '$', 96, '(', ')':
			return nil, false, false
		case '{', '}', '*', '?', '[', '!', '~':
			simple = false
		}
	}
	if quote != 0 {
		return nil, false, false
	}
	flush(len(line))
	return words, simple, true
}

func matchesScenarioCommand(expected, observed string) bool {
	expected, observed = strings.TrimSpace(expected), strings.TrimSpace(observed)
	if expected == observed {
		return true
	}
	want, wantSimple, wantOK := scenarioCommandFields(expected)
	got, gotSimple, gotOK := scenarioCommandFields(observed)
	if !wantOK || !gotOK || !wantSimple || !gotSimple {
		return false
	}
	if slices.Equal(want, got) {
		return true
	}
	if unit := scenarioStatusUnit(want); unit != "" {
		return unit == scenarioStatusUnit(got)
	}
	if opt, target := scenarioDFArgs(want); opt != "" {
		gotOpt, gotTarget := scenarioDFArgs(got)
		return opt == gotOpt && target == gotTarget
	}
	return false
}

// systemctl status uses the service unit suffix by default. The pager only
// changes how this read-only command displays its output.
func scenarioStatusUnit(words []string) string {
	if len(words) < 3 || len(words) > 4 || words[0] != "systemctl" {
		return ""
	}
	args := slices.DeleteFunc(slices.Clone(words[1:]), func(word string) bool { return word == "--no-pager" })
	if len(args) != 2 || args[0] != "status" {
		return ""
	}
	unit := strings.TrimSuffix(args[1], ".service")
	if strings.HasPrefix(unit, "-") {
		return ""
	}
	for _, ch := range unit {
		if !(ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z' || ch >= '0' && ch <= '9' || ch == '-' || ch == '_') {
			return ""
		}
	}
	return unit
}

func scenarioDFArgs(words []string) (option, target string) {
	if len(words) != 3 || words[0] != "df" {
		return "", ""
	}
	option, target = words[1], words[2]
	if !strings.HasPrefix(option, "-") {
		option, target = target, option
	}
	if target == "" || strings.HasPrefix(target, "-") {
		return "", ""
	}
	switch option {
	case "-h", "--human-readable":
		return "-h", target
	case "-i", "--inodes":
		return "-i", target
	default:
		return "", ""
	}
}

var scenarioCommandSummaries = map[string]string{
	"awk":        "テキストを行や列に分け、条件に合う内容を取り出したり集計したりします。",
	"bash":       "別の Bash シェルを開くかスクリプトを実行します。シェルを開いた場合は exit で元に戻ります。",
	"cat":        "ファイルの内容を順番に表示します。",
	"cd":         "作業ディレクトリを移動します。",
	"chgrp":      "ファイルやディレクトリの所有グループを変更します。",
	"chmod":      "読み取り・書き込み・実行の権限を変更します。",
	"chown":      "ファイルやディレクトリの所有者や所有グループを変更します。",
	"clear":      "ターミナルの表示を消します。",
	"cp":         "ファイルやディレクトリをコピーします。",
	"curl":       "URL に接続して、サーバーの応答を取得します。",
	"cut":        "各行から指定した列や文字を取り出します。",
	"df":         "ファイルシステムに残っている空きを表示します。",
	"diff":       "ファイルやディレクトリの内容を比較します。",
	"dig":        "DNS サーバーに名前解決を問い合わせます。",
	"du":         "ファイルやディレクトリが使っている容量を調べます。",
	"echo":       "指定したテキストを表示します。",
	"file":       "ファイルの中身から種類を判定します。",
	"find":       "指定した場所をたどり、条件に合うファイルやディレクトリを探します。",
	"free":       "メモリの使用量と空きを表示します。",
	"getent":     "システムが使っているユーザー・グループ・ホストなどの情報を引きます。",
	"grep":       "指定した文字列や正規表現に合う行を探します。",
	"head":       "ファイルや入力の先頭から指定した行を表示します。",
	"hostname":   "システムのホスト名を表示します。",
	"id":         "ユーザーのIDと所属グループを表示します。",
	"ip":         "ネットワークインターフェース、IP アドレス、経路などを確認・設定します。",
	"journalctl": "systemd が集めたサービスやシステムのログを読みます。",
	"less":       "長いテキストを画面単位で読みます。q を押すと端末に戻ります。",
	"ls":         "ファイルやディレクトリの一覧を表示します。",
	"lsof":       "プロセスが開いているファイルを調べます。",
	"man":        "コマンドのマニュアルを開きます。q を押すと端末に戻ります。",
	"mkdir":      "ディレクトリを作ります。",
	"mv":         "ファイルやディレクトリを移動したり名前を変えたりします。",
	"namei":      "パスを一階層ずつたどって表示します。",
	"nano":       "ターミナル上でテキストを編集します。Ctrl+X で終了できます。",
	"ping":       "相手に応答を求め、到達できるか確かめます。続く場合は Ctrl+C で終了できます。",
	"printf":     "指定した書式に合わせてテキストを出力します。",
	"ps":         "動作しているプロセスを一覧にします。",
	"pwd":        "いまいるディレクトリのパスを表示します。",
	"rm":         "指定したファイルやディレクトリを削除します。",
	"rsync":      "コピー元との差分を確認し、必要なファイルを同期します。",
	"sed":        "テキストの行を選び、抽出や置換を行います。",
	"sleep":      "指定した時間だけ待ちます。待ち時間を切り上げるには Ctrl+C を押します。",
	"smbclient":  "Samba の共有に接続して、ファイルの一覧や送受信を試します。",
	"sort":       "入力の行を指定した順番に並べ替えます。",
	"ss":         "ネットワークの接続や待ち受けソケットを表示します。",
	"stat":       "ファイルの権限、所有者、サイズなどの情報を詳しく表示します。",
	"systemctl":  "systemd のサービスやタイマーを調べたり操作したりします。",
	"tail":       "ファイルや入力の末尾から指定した行を表示します。",
	"tee":        "入力を画面に表示しながらファイルへ書き込みます。",
	"testparm":   "Samba 設定ファイルが読み込めるか検証し、反映される設定を表示します。",
	"top":        "CPU・メモリの使用状況とプロセスを更新しながら表示します。q を押すと端末に戻ります。",
	"touch":      "既存ファイルの時刻を更新します。ファイルがなければ空のファイルを作ります。",
	"truncate":   "ファイルを指定した長さに変更します。",
	"ufw":        "ファイアウォールの現在のルールを確認したり、接続を許可・拒否したりします。",
	"uniq":       "隣り合う同じ行をまとめます。",
	"vi":         "ターミナル上でテキストを編集します。",
	"vim":        "ターミナル上でテキストを編集します。",
	"wc":         "入力の行数、単語数、バイト数などを数えます。",
	"whoami":     "現在のユーザー名を表示します。",
}

type scenarioCommandNote struct {
	arguments []string
	meaning   string
}

func commandNote(argumentList, meaning string) scenarioCommandNote {
	return scenarioCommandNote{strings.Split(argumentList, " "), meaning}
}

var scenarioCommandNotes = map[string][]scenarioCommandNote{
	"curl": {
		commandNote("-i", "-i は HTTP の本文に加えてステータス行とヘッダーを表示します。"),
		commandNote("-f -fsS --fail", "-f は HTTP エラーを終了コードに反映します。"),
		commandNote("-sS -fsS", "-sS は進捗表示を省き、エラーメッセージを残します。"),
		commandNote("-v -sv", "-v は接続手順や送受信したヘッダーを詳しく表示します。"),
		commandNote("--max-time", "--max-time は処理の最大時間を秒で指定します。"),
		commandNote("--noproxy", "--noproxy は指定した接続先でプロキシを経由しません。"),
		commandNote("-w", "-w は処理後に HTTP ステータスなどを指定した書式で表示します。"),
	},
	"df": {
		commandNote("-h --human-readable", "-h は容量を KiB・MiB・GiB などの読みやすい単位で表示します。"),
		commandNote("-i --inodes", "-i はバイト容量の代わりに、ファイルの管理情報に使う inode の数と空きを表示します。"),
	},
	"diff": {
		commandNote("-r -rq", "-r は配下のファイルも比較します。"),
		commandNote("-q -rq", "-q は違いのあるファイル名だけを報告します。"),
	},
	"dig": {
		commandNote("+short", "+short は回答を短く表示します。"),
	},
	"du": {
		commandNote("-a -ah", "-a はディレクトリに加えてファイルごとの使用量も表示します。"),
		commandNote("-h -ah", "-h は容量を読みやすい単位で表示します。"),
	},
	"find": {
		commandNote("-maxdepth", "-maxdepth は探索する階層の深さを制限します。"),
		commandNote("-type", "-type f は通常ファイル、-type d はディレクトリに対象を絞ります。"),
		commandNote("-name", "-name はファイル名のパターンを指定します。"),
		commandNote("-mmin", "-mmin は最終更新からの経過時間を分単位で条件にします。"),
		commandNote("-exec", "-exec は見つかった項目に続くコマンドを実行します。"),
		commandNote("-perm", "-perm はアクセス権限を条件にします。"),
		commandNote("-print", "-print は見つかったパスを表示します。"),
		commandNote("-delete", "-delete は条件に合った項目を削除します。"),
	},
	"grep": {
		commandNote("-E -Eq --extended-regexp", "-E は拡張正規表現を使います。"),
		commandNote("-q -Eq --quiet", "-q は一致した行を表示せず、見つかったかどうかを終了コードで知らせます。"),
		commandNote("-i --ignore-case", "-i は英字の大文字と小文字を区別しません。"),
		commandNote("-n --line-number", "-n は行番号を付けて表示します。"),
		commandNote("-v --invert-match", "-v は条件に合わない行を表示します。"),
	},
	"journalctl": {
		commandNote("-u --unit", "-u はユニットを絞ります。"),
		commandNote("-b --boot", "-b は起動単位でログを絞ります。"),
		commandNote("-n --lines", "-n は末尾から読み出す件数を指定します。"),
		commandNote("--no-pager", "--no-pager はページ送りを使わず直接表示します。"),
	},
	"ls": {
		commandNote("-l -ld -la -al -lah -lh", "-l は権限、所有者、サイズなども表示します。"),
		commandNote("-d -ld", "-d はディレクトリ自体を一覧の対象にします。"),
		commandNote("-a -la -al -lah", "-a はドットで始まる項目も表示します。"),
	},
	"lsof": {
		commandNote("+D", "+D は指定したディレクトリの配下を調べます。"),
		commandNote("+L1", "+L1 は削除済みでも開かれているファイルを調べます。"),
	},
	"namei": {
		commandNote("-l", "-l は各階層の権限と所有者も表示します。"),
	},
	"rsync": {
		commandNote("-n -ani --dry-run", "-n は書き込まずに変更予定を確認します。"),
		commandNote("-i -ani --itemize-changes", "-i は変更予定を項目ごとに表示します。"),
		commandNote("--delete", "--delete はコピー元にない項目をコピー先から取り除く指定です。"),
	},
	"sed": {
		commandNote("-i --in-place", "-i は処理結果で元のファイルを直接書き換えます。"),
		commandNote("--follow-symlinks", "--follow-symlinks はリンク先のファイルに変更を反映します。"),
	},
	"smbclient": {
		commandNote("-c", "-c は接続先で実行する Samba の操作を指定します。"),
	},
	"ss": {
		commandNote("-l -ltnp", "-l は接続を待ち受けているソケットに絞ります。"),
		commandNote("-t -ltnp", "-t は TCP が対象です。"),
		commandNote("-n -ltnp", "-n はポート番号などを数値のまま表示します。"),
		commandNote("-p -ltnp", "-p はソケットを使うプロセスも表示します。"),
	},
	"stat": {
		commandNote("-c --format", "-c は権限や所有者などを表示する書式を指定します。"),
	},
	"tail": {
		commandNote("-n --lines", "-n は末尾から読む行数を指定します。"),
		commandNote("-f --follow", "-f は追加された行を追い続けます。Ctrl+C で終了できます。"),
	},
	"testparm": {
		commandNote("--section-name", "--section-name は共有名で表示範囲を絞ります。"),
		commandNote("--parameter-name", "--parameter-name は確認する設定項目を選びます。"),
	},
	"truncate": {
		commandNote("-c --no-create", "-c は対象がないときにファイルを作りません。"),
		commandNote("-s --size", "-s は変更後のファイルの長さを指定します。"),
	},
	"wc": {
		commandNote("-l --lines", "wc -l は行数を数えます。"),
	},
}

var scenarioSystemctlActions = map[string]string{
	"cat":           "cat は設定ファイルの内容を表示します。",
	"daemon-reload": "daemon-reload は systemd に設定ファイルを読み込み直させます。",
	"disable":       "disable は起動時の自動開始の登録を外します。",
	"enable":        "enable は起動時の自動開始を設定します。",
	"is-active":     "is-active はいま稼働中かを確認します。",
	"is-enabled":    "is-enabled は自動起動が有効かを確認します。",
	"list-timers":   "list-timers はタイマーの次回実行時刻と、対応するサービスを表示します。",
	"reload":        "reload は稼働中のサービスに設定の読み直しを依頼します。",
	"reset-failed":  "reset-failed はユニットの失敗状態を解除します。",
	"restart":       "restart はサービスを再起動します。",
	"show":          "show はユニットの状態や設定を項目ごとに表示します。",
	"start":         "start はユニットをいま起動します。",
	"status":        "status はユニットの稼働状態と最近のログを表示します。",
	"stop":          "stop は稼働中のユニットを停止します。",
}

var scenarioSystemctlNotes = []scenarioCommandNote{
	commandNote("--no-pager", "--no-pager はページ送りを使わず直接表示します。"),
	commandNote("--full", "--full はユニット名などを省略せず表示します。"),
	commandNote("-p --property", "-p は確認する項目を絞ります。"),
	commandNote("--now", "--now は自動起動の設定に加えて、現在のユニットも起動または停止します。"),
}

var scenarioCommandOperators = map[string]string{
	"|":  "| は左のコマンドの出力を右のコマンドへ渡します。",
	"||": "|| は左のコマンドが成功しなかったときに右を実行します。",
	"&&": "&& は左のコマンドが成功したときに右を実行します。",
	";":  "; は左から順にコマンドを実行します。",
}

var scenarioRedirectionNotes = map[string]string{
	">":   "> はコマンドの出力をファイルに書きます。すでにあるファイルは上書きします。",
	">>":  ">> はコマンドの出力をファイルの末尾に追記します。",
	"1>":  "1> は通常の出力をファイルに書きます。すでにあるファイルは上書きします。",
	"1>>": "1>> は通常の出力をファイルの末尾に追記します。",
	"2>":  "2> はエラー出力をファイルに書きます。すでにあるファイルは上書きします。",
	"2>>": "2>> はエラー出力をファイルの末尾に追記します。",
	"<":   "< は指定したファイルをコマンドの入力にします。",
}

func explainScenarioCommand(command string, dictionary []content.DictionaryEntry) string {
	words, _, ok := scenarioCommandFields(strings.TrimSpace(command))
	if !ok || len(words) == 0 {
		return unknownScenarioCommand
	}
	var parts []string
	var args, redirections []string
	for i := 0; i < len(words); i++ {
		if meaning, operator := scenarioCommandOperators[words[i]]; operator {
			parts = append(parts, explainScenarioSimpleCommand(args, dictionary))
			parts = append(parts, redirections...)
			parts = append(parts, meaning)
			args, redirections = nil, nil
			continue
		}
		if meaning, redirect := scenarioRedirectionNotes[words[i]]; redirect {
			redirections = append(redirections, meaning)
			i++ // The next word is the redirection target, not a command argument.
			continue
		}
		if words[i] == "&" || words[i] == ";;" || words[i] == "<<" {
			return unknownScenarioCommand
		}
		args = append(args, words[i])
	}
	if len(args) != 0 || len(parts) == 0 {
		parts = append(parts, explainScenarioSimpleCommand(args, dictionary))
	}
	parts = append(parts, redirections...)
	return strings.Join(parts, " ")
}

func explainScenarioSimpleCommand(words []string, dictionary []content.DictionaryEntry) string {
	var parts []string
	if len(words) > 0 && words[0] == "sudo" {
		parts = append(parts, "sudo は別のユーザーの権限で実行します。ユーザーの指定がなければ通常は管理者の root です。")
		words = words[1:]
		if len(words) > 1 && (words[0] == "-u" || words[0] == "--user") {
			words = words[2:]
		}
		if len(words) > 0 && words[0] == "--" {
			words = words[1:]
		}
	}
	if len(words) > 0 && words[0] == "command" {
		if len(words) > 1 && words[1] == "-v" {
			return strings.Join(append(parts, "command -v は、指定した名前が使えるか確認し、実行ファイルの場所などを表示します。"), " ")
		}
		words = words[1:]
	}
	if len(words) == 0 {
		return unknownScenarioCommand
	}
	name := path.Base(words[0])
	summary := scenarioCommandSummaries[name]
	args := words[1:]
	if name == "systemctl" {
		return strings.Join(append(parts, explainScenarioSystemctl(args)...), " ")
	}
	if summary == "" {
		return strings.Join(append(parts, explainScenarioDictionary(name, args, dictionary)...), " ")
	}
	parts = append(parts, name+" は"+summary)
	return strings.Join(appendScenarioCommandNotes(parts, args, scenarioCommandNotes[name]), " ")
}

func appendScenarioCommandNotes(parts, args []string, notes []scenarioCommandNote) []string {
	for _, note := range notes {
		if slices.ContainsFunc(note.arguments, func(arg string) bool { return hasScenarioArgument(args, arg) }) {
			parts = append(parts, note.meaning)
		}
	}
	return parts
}

func explainScenarioSystemctl(args []string) []string {
	parts := []string{"systemctl は" + scenarioCommandSummaries["systemctl"]}
	for _, arg := range args {
		if !strings.HasPrefix(arg, "-") {
			if meaning := scenarioSystemctlActions[arg]; meaning != "" {
				parts = append(parts, meaning)
			}
			if arg == "status" && !hasScenarioArgument(args, "--no-pager") {
				parts = append(parts, "ページ送りの画面が開いた場合は q を押すと端末に戻ります。")
			}
			break
		}
	}
	return appendScenarioCommandNotes(parts, args, scenarioSystemctlNotes)
}

func explainScenarioDictionary(name string, args []string, dictionary []content.DictionaryEntry) []string {
	for _, entry := range dictionary {
		names := strings.Split(entry.Command, " / ")
		if !slices.Contains(names, name) {
			continue
		}
		parts := []string{entry.Summary}
		for _, option := range entry.TopOptions {
			for _, flag := range strings.Split(option.Flag, " / ") {
				if flag != "" && hasScenarioArgument(args, flag) {
					parts = append(parts, option.Description)
					break
				}
			}
		}
		return parts
	}
	return []string{unknownScenarioCommand}
}

func hasScenarioArgument(args []string, flag string) bool {
	for _, arg := range args {
		if arg == "--" {
			return false
		}
		if arg == flag || strings.HasPrefix(flag, "--") && strings.HasPrefix(arg, flag+"=") {
			return true
		}
	}
	return false
}
