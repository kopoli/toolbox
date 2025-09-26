# TCC

Colorize lines from stdin with regular expressions

<img width="800" src="./demo.gif" />

```
The color names come from github.com/mgutz/ansi

Color syntax: <color>+[bBuish]:<color>+[h]
Possible colors: black, blue, cyan, default, green, magenta, red, white, yellow, 1-256

If color name is empty, palette color for that position will be used.

Examples:
  Colorize lines:
    echo hello | ./tcc white+b:red+h/hello

Options:
  -V, -verbose                 Print verbose output
  -c, -color-separator string  Separator for color name and regexp (default "/")
  -l, -list-palettes           List palettes
  -p, -palette string          Select palette for pre-defined colors (default "default")
  -v, -version                 Display version
```
