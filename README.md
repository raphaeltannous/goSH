# goSH

goSH is a command line shell written in go using only the standard library. I built goSH following [codecrafters' "Build Your Own Shell"](https://app.codecrafters.io/courses/shell/overview) challenge.

My codecrafters profile: [app.codecrafters.io/users/raphaeltannous](https://app.codecrafters.io/users/raphaeltannous).

No AI is used during the process.

## Video Showcase

[![Showcase Video](https://cdn.riyt.dev/readme/goSH/showcase-thumbnail.jpg)](https://cdn.riyt.dev/readme/goSH/showcase.mp4)

# Features

- Builtin Commands:
  - `cd`
  - `complete`
  - `declare`
  - `exit`
  - `echo`
  - `pwd`
  - `type`
  - `jobs`
  - `history`
- Single/Double quoting and escaping using `\`.
- Command autocompletion from $PATH.
- File autocompletion.
- Custom autocompletion using `complete`.
- Stdout/Stderr redirect to file.
- Background jobs.
- Pipelines.
- Persistant history if `HISTFILE` is provided.
- Custom variables using `declare`.

# Installing

You can install `goSH` using go:

```sh
go install codeberg.org/raphaeltannous/goSH/cmd/goSH@latest

# Run goSH
goSH
```

## Using Docker/Podman

You can try the shell using docker/podman:

```sh
git clone --depth 1 "https://codeberg.org/raphaeltannous/goSH"
cd goSH

docker build -t gosh .

docker run -it --rm gosh
```

# LICENSE

MIT.
