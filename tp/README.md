# TP

Read stdin and write to stdout, files, commands

<img width="800" src="./demo.gif" />

```
Examples:
  Write to a file:
    echo hello | ./tp helloworld.txt

  Write to file AND stdout:
    echo hello | ./tp helloworld.txt -

  Write to file, stdout AND a program
    echo hello | ./tp helloworld.txt - ":tr l m"

Options:
  -V, -verbose                Print verbose output
  -a, -append                 Append to files
  -p, -command-prefix string  Prefix for arguments interpret as commands (default ":")
  -q, -quiet                  Prevent printing to stdout
  -v, -version                Display version
```
