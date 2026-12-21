export interface PracticeStep {
  title: string;
  instruction: string;
  command: string;
  result: string;
  output?: string;
}

export interface PracticeLesson {
  id: string;
  title: string;
  goal?: string;
  commands: string[];
  steps: PracticeStep[];
}

// Lesson IDs and starting files match the server's practice fixtures.
export const practiceLessons: PracticeLesson[] = [
  {
    id: "navigation",
    title: "現在地と移動",
    commands: ["pwd", "ls", "cd"],
    steps: [
      {
        title: "今いる場所を調べる",
        instruction: "pwd で、今いるフォルダのパスを表示します。",
        command: "pwd",
        result: "練習の開始地点が表示されます。",
        output: "/workspace",
      },
      {
        title: "中にあるものを一覧で見る",
        instruction: "ls で、今いるフォルダの中身を表示します。",
        command: "ls",
        result: "練習用のフォルダが1つ表示されます。",
        output: "notes",
      },
      {
        title: "notes フォルダに入る",
        instruction: "cd の後に、移動先のフォルダ名を入力します。",
        command: "cd notes",
        result: "次の入力行が表示されます。移動先は次の手順で確かめます。",
      },
      {
        title: "移動先を確かめる",
        instruction: "もう一度 pwd を実行して、今いる場所を確認します。",
        command: "pwd",
        result: "パスの末尾に notes が加わります。",
        output: "/workspace/notes",
      },
    ],
  },
  {
    id: "create",
    title: "フォルダとファイルを作る",
    commands: ["mkdir", "touch"],
    steps: [
      {
        title: "projects フォルダを作る",
        instruction: "mkdir でフォルダを作ります。-p を付けると、同じフォルダがすでにあってもエラーになりません。",
        command: "mkdir -p projects",
        result: "projects が作られると、次の入力行が表示されます。",
      },
      {
        title: "空のファイルを作る",
        instruction: "touch に projects/notes.txt を渡し、projects の中にファイルを作ります。",
        command: "touch projects/notes.txt",
        result: "次の手順で、projects に notes.txt ができたことを確かめます。",
      },
      {
        title: "作ったファイルを確かめる",
        instruction: "ls にフォルダ名を渡すと、そのフォルダの中身を表示できます。",
        command: "ls projects",
        result: "作ったファイルの名前が表示されます。",
        output: "notes.txt",
      },
    ],
  },
  {
    id: "read",
    title: "ファイルの中身を読む",
    commands: ["cat", "head", "tail"],
    steps: [
      {
        title: "ファイルを最初から最後まで読む",
        instruction: "cat で notes.txt の中身をまとめて表示します。",
        command: "cat notes.txt",
        result: "ファイルに入っている3行が表示されます。",
        output: "morning\nnoon\nevening",
      },
      {
        title: "最初の1行を読む",
        instruction: "head でファイルの先頭を表示します。-n 1 は表示する行数の指定です。",
        command: "head -n 1 notes.txt",
        result: "1行目が表示されます。",
        output: "morning",
      },
      {
        title: "最後の1行を読む",
        instruction: "tail でファイルの末尾を表示します。ここでも -n 1 で1行だけ表示します。",
        command: "tail -n 1 notes.txt",
        result: "3行目が表示されます。",
        output: "evening",
      },
    ],
  },
  {
    id: "copy-move",
    title: "コピーと名前の変更",
    commands: ["cp", "mv"],
    steps: [
      {
        title: "ファイルをコピーする",
        instruction: "cp の後に、コピー元とコピー先の名前を順に入力します。",
        command: "cp original.txt copy.txt",
        result: "original.txt の中身を持つ copy.txt が作られます。次の手順で両方を確かめます。",
      },
      {
        title: "元のファイルとコピーを確かめる",
        instruction: "ls でファイルの名前を一覧にします。",
        command: "ls",
        result: "copy.txt と original.txt が表示されます。",
      },
      {
        title: "コピーの名前を変更する",
        instruction: "mv の後に、今の名前と新しい名前を順に入力します。",
        command: "mv copy.txt renamed.txt",
        result: "copy.txt が renamed.txt になります。",
      },
      {
        title: "名前が変わったことを確かめる",
        instruction: "もう一度 ls を実行して、一覧を見ます。",
        command: "ls",
        result: "original.txt と renamed.txt が表示されます。",
      },
    ],
  },
  {
    id: "write-search",
    title: "文字を書いて探す",
    commands: ["printf", "grep"],
    steps: [
      {
        title: "文字をファイルに書く",
        instruction: "printf が出力する文字を > で fruits.txt に書き込みます。\\n は改行です。もう一度実行すると、fruits.txt の中身を上書きします。",
        command: "printf 'apple\\nbanana\\napple pie\\n' > fruits.txt",
        result: "fruits.txt に3行が書き込まれます。次の手順で apple を含む行を探します。",
      },
      {
        title: "apple を含む行を探す",
        instruction: "grep の後に、探す文字と調べるファイル名を順に入力します。",
        command: "grep apple fruits.txt",
        result: "apple を含む2行が表示されます。",
        output: "apple\napple pie",
      },
    ],
  },
];
