---
title: Lexis benchmarks
summary: Lexis against Chroma, a language at a time.
---

[Lexis](./lexis.md) beside [Chroma](https://github.com/alecthomas/chroma): how fast each splits source text into tokens, and how far they agree on what the tokens are.
`just lexis bench` measures it and writes this page.

- **Lexis** and **Chroma** are megabytes a second.
- **Agree** is how much of the text that either gives a kind to gets the same kind from both, Chroma's token types being mapped to Lexis's kinds first.
- The text is the corpus in `libs/lexis/_corpus`: one file for each language, of about a hundred lines, written to use what the language has.
- A dash is a language Chroma does not have.

Measured with go1.27.5-X:nodwarf5 on 13th Gen Intel(R) Core(TM) i5-13600K, one core.

## Written by hand

These have a lexer of their own in Go.
One differs from Chroma wherever it was meant to, and wherever it is wrong.

| Language | Lexis | Chroma | Agree |
|-|-|-|-|
| [just](./languages.md#just) | 16.5 | – | – |
| [markdown](./languages.md#markdown) | 19.4 | 0.483 | 76% |
| [templ](./languages.md#templ) | 36.4 | 1.41 | 72% |
| [go](./languages.md#go) | 57.9 | 0.765 | 98% |
| [fish](./languages.md#fish) | 149 | 1.04 | 36% |
| [c](./languages.md#c) | 152 | 0.424 | 95% |
| [python](./languages.md#python) | 153 | 0.811 | 81% |
| [html](./languages.md#html) | 154 | 0.82 | 91% |
| [javascript](./languages.md#javascript) | 155 | 0.632 | 79% |
| [tsx](./languages.md#tsx) | 161 | 0.979 | 74% |
| [cpp](./languages.md#cpp) | 170 | 0.425 | 82% |
| [typescript](./languages.md#typescript) | 173 | 0.92 | 74% |
| [slang](./languages.md#slang) | 173 | – | – |
| [jsx](./languages.md#jsx) | 177 | 0.917 | 85% |
| [css](./languages.md#css) | 182 | 0.525 | 67% |
| [objc](./languages.md#objc) | 190 | 1.07 | 74% |
| [objcpp](./languages.md#objcpp) | 205 | – | – |
| [scss](./languages.md#scss) | 212 | 0.635 | 63% |
| [json](./languages.md#json) | 265 | 1.33 | 100% |
| [xml](./languages.md#xml) | 299 | 5.25 | 85% |

## From Chroma's rules

These run Chroma's rules on Lexis's engine, slowest first: the order to write them by hand in.
One should agree with Chroma, and where it does not, a rule Lexis rewrote is the first place to look.

| Language | Lexis | Chroma | Agree |
|-|-|-|-|
| [java](./languages.md#java) | 8.9 | 1.31 | 98% |
| [makefile](./languages.md#makefile) | 9.62 | 2.11 | 100% |
| [nix](./languages.md#nix) | 10.6 | 1.21 | 100% |
| [bash](./languages.md#bash) | 10.6 | 1.6 | 100% |
| [zig](./languages.md#zig) | 11.9 | 1.25 | 100% |
| [rust](./languages.md#rust) | 13.1 | 1.02 | 100% |
| [kotlin](./languages.md#kotlin) | 13.2 | 1.6 | 100% |
| [docker](./languages.md#docker) | 14.9 | 1.97 | 100% |
| [yaml](./languages.md#yaml) | 17.4 | 3.68 | 98% |
| [csharp](./languages.md#csharp) | 18.4 | 1.77 | 100% |
| [sql](./languages.md#sql) | 18.5 | 0.717 | 100% |
| [lua](./languages.md#lua) | 19.9 | 1.62 | 100% |
| [toml](./languages.md#toml) | 24.9 | 2.44 | 100% |
| [ini](./languages.md#ini) | 37.6 | 4.13 | 100% |
| [diff](./languages.md#diff) | 101 | 15.9 | 100% |

`just lexis diff go` lists the text the two disagree on in a language, the commonest first.
