# 🐹 Gopher Adventure

Learn Go by playing. Guide a gopher through seven lands, one for each chapter of
the Go basics, from Hello, World to maps. Each land has three quick puzzles
(predict the output, put lines in order, spot the bug, fill the gaps) and then a
boss you beat by writing **real Go** until **real tests** pass, on your own
machine with the real compiler. It follows the order and the
write-a-failing-test-then-make-it-pass loop of
[Learn Go with Tests](https://quii.gitbook.io/learn-go-with-tests).

![The world map](docs/screenshot.png)

## Requirements

- [Go](https://go.dev/doc/install) 1.24 or newer
- git
- a modern web browser

That's all: no Node, no Docker, no account.

## Play

```sh
git clone https://github.com/ncongduy/learn-golang.git
cd learn-golang
go run .
```

The game opens in your browser. If it doesn't, open the link it prints (it
starts with `http://127.0.0.1`). Press Ctrl+C in the terminal to stop; your
progress is saved.

## How it works

- **Lands** unlock one after another. Each has three puzzle levels and a boss.
- **Puzzles** give up to 3 stars: 3 for getting it right first time, 2 on the
  second try, 1 after that. Stuck? After three wrong tries you can reveal the
  answer for 1 star. Replaying never lowers your best score.
- **Bosses** are real Go tests. The game runs `go test` on your file and the
  boss loses HP for every test that passes. If your code doesn't compile, the
  boss is shielded and you see the compiler's errors. In the later lands your
  file starts empty and the compiler tells you what to build. Hints are there if
  you need them, and the last one shows a full solution.

## Your code and your progress

- Your boss code lives in `bosses/`, one folder per land (for example
  `bosses/04-arrays/sum.go`). Edit it in the game (it saves as you type) or in
  your own editor (VS Code, GoLand, vim…): **Run tests** always tests what's on
  disk.
- Your progress is in `.progress.json`.

Both are ignored by git, so `git pull` brings new content without touching
your work.

**Start over:** stop the game, delete `bosses/` and `.progress.json`, then run
`go run .` again.

## Add a chapter

A chapter is content only: no Go or JavaScript changes. Make a folder under
`content/`, named by its order and topic:

```
content/08-something/
  chapter.json                 story, three levels and the boss
  testdata/<name>_test.go      the boss's tests (locked for players)
  testdata/starter/<name>.go   what the player starts with
  testdata/solution/<name>.go  a reference solution
```

Copy an existing `chapter.json` to see the format. Then run:

```sh
go test ./content/
```

This checks every puzzle and boss against the real Go toolchain: each "predict"
answer really is what the program prints, swapping any two neighbouring lines of
an "order" puzzle breaks it, each starter fails its tests and each solution
passes them.

## Development

```sh
go vet ./...
go test ./...         # everything, including the content checks
go test -short ./...  # skips the slower content checks
go run . -no-open     # start without opening a browser
```

The game is a single Go program using only the standard library. The web UI
(`web/static/`) is plain HTML, CSS and JavaScript with no build step, and is
built into the program with `go:embed`.

## Credits

- [Learn Go with Tests](https://quii.gitbook.io/learn-go-with-tests) by
  Christopher James (MIT): the chapter order, and the boss tests are adapted
  from it.
- [CodeMirror 5](https://codemirror.net/5/) (MIT): the code editor and
  highlighting.
- Inspired by KubeRusted, a browser game for learning Kubernetes. No code, art
  or text is taken from it, and this project is not affiliated with it.

See [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md) for the full notices.

## License

[MIT](LICENSE)
