---
title: Everything
date: 2026-01-02
tag: [one, two]
---

An opening paragraph with *emphasis*, **strong**, `code`, a [span]{.mark .annotation}, and a [link](./other.md#part).
An [outside link](https://example.com/x.md), one [from the root](/files/x.md) and <abbr title="raw">raw HTML</abbr>.

## A heading

### A heading with `code` in it

> [!NOTE]
> A note.

> [!WARNING]
>
> A warning, after a blank line.

> Just a quote.

- A list
- with an item

  ```box nested
  inside a list
  ```

1. Numbered
2. Again

| Key | Does |
|-|-|
| `a` | Annotate |

---

![A figure](pictures/figure.png "Its caption")

A picture ![inline](inline.png) in a sentence, and a clip:

![A clip](clip.webm)

```go
package main

func main() { println("hi", 1+2) }
```

```python
def f(x):
    return x * 2  # double
```

```css
.a { color: red; }
```

```
plain text
```

```mermaid
flowchart LR
  a --> b
```

````md
```box Shown, not run
x
```
````
