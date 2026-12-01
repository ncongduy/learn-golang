# Third-party notices

Gopher Adventure includes or adapts work from the projects below.

## Learn Go with Tests

<https://github.com/quii/learn-go-with-tests> by Christopher James.

The boss tests (`content/*/testdata/*_test.go`) are adapted from the book's
Go Fundamentals chapters, and the reference solutions
(`content/*/testdata/solution/`) follow the book's code. The puzzles, story and
explanations are original to Gopher Adventure.

```
MIT License

Copyright (c) [2025] [Christopher James]

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```

## CodeMirror 5

<https://codemirror.net/5/> by Marijn Haverbeke and others, version 5.65.21.

The editor and the Go syntax highlighting are CodeMirror 5, vendored unchanged
in `web/static/vendor/codemirror/` (`codemirror.js`, `codemirror.css`, `go.js`,
`runmode.js`). It is MIT-licensed; the full license is in
[`web/static/vendor/codemirror/LICENSE`](web/static/vendor/codemirror/LICENSE).
