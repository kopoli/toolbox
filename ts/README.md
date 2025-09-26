# TS

Timestamp stdin or command

<img width="800" src="./demo.gif" />

```
Examples:
  Timestamp stdin:
    echo hello | ./ts

  Timestamp a command:
    ./ts echo hello

  Timestamp stdin AND a command
    echo hello | ./ts -force-stdin echo world

  Timestamp stdin interactively AND a command
    ./ts -force-stdin echo world

Options:
  -V, -verbose      Print verbose output
  -w, -force-stdin  Read from stdin when a command is provided
  -t, -no-stamp     No timestamp
  -stamp string     Timestamp formats: datetime, datetimemilli, "custom:" (default "datetimemilli")
  -v, -version      Display version
```
