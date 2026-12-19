# ![Blip](docs/blip-wordmark.svg)

Blip lets your AI assistant search the web with DuckDuckGo and read web pages.

**You ask → Your assistant searches DuckDuckGo → It reads a relevant page → You get an answer**

> **Try asking:** “Find the current price of Bitcoin.”

These setup steps are for Linux, the platform Blip is tested on.

## Install and set up

### 1. Install Go

Blip needs Go 1.27.3 or newer to install. Open a terminal and run `go version`
to see what you have. If Go is missing or older, follow the
[official Go installation instructions](https://go.dev/doc/install).

### 2. Install Blip

In your terminal, run:

```sh
go install github.com/encador/blip@latest
```

Then run `blip --help`. If you see Blip's help, you're ready for the next step.
If you see `blip: command not found`, paste the line for your shell below.
It saves Go's install folder to `PATH` for future terminals. If you're not sure
which shell you normally use, run `echo $SHELL` and look at the name at the end,
such as `bash`, `zsh`, or `fish`.

**Bash**

```bash
printf '\nexport PATH=%q:$PATH\n' "$(go_bin=$(go env GOBIN); go_path=$(go env GOPATH); echo "${go_bin:-${go_path%%:*}/bin}")" >> ~/.bashrc
```

**Zsh**

```zsh
printf '\nexport PATH=%q:$PATH\n' "$(go_bin=$(go env GOBIN); go_path=$(go env GOPATH); echo "${go_bin:-${go_path%%:*}/bin}")" >> "${ZDOTDIR:-$HOME}/.zshrc"
```

**Fish**

```fish
fish_add_path --universal (go env GOBIN | string match -r '.+'; or go env GOPATH | string replace -r '^([^:]+).*' '$1/bin')
```

Open a new terminal and run `blip --help` again. If you start your assistant
from a terminal, use one where `blip --help` works so it can find Blip too.

### 3. Install the Blip skill

```sh
blip skill install
```

The skill tells your assistant when and how to use Blip. The command installs
it in the shared skills folder (`~/.agents/skills/`) and prints where it went.
If the `claude` command is available, it also installs a copy for Claude Code.
Start a new assistant session after installing the skill.

## Using Blip with your assistant

Once your assistant has loaded the skill, you don't need to mention Blip by
name. Just ask a question that needs a web search, or give your assistant a
link and ask it to read the page. You don't need to learn the commands; the
assistant's instructions are in `blip skill show`.

## Optional: use a SOCKS5 proxy

Blip connects directly unless you configure a proxy. If you already have a
SOCKS5 proxy that does not require a login, set its address before starting
your assistant. For example, if your proxy runs on this computer on port 1080:

```sh
export BLIP_PROXY=socks5://127.0.0.1:1080
```

If DuckDuckGo limits searches from one proxy or returns a challenge page, a
proxy list lets Blip automatically retry the same search through another proxy.
Put one SOCKS5 address per line in a text file, such as `blip-proxies.txt` in
your home folder. Before starting your assistant, run:

```sh
export BLIP_PROXIES="$HOME/blip-proxies.txt"
```

Use this instead of `BLIP_PROXY` when you have several proxies. Blip can try up
to three other proxies per search and won't switch to a direct connection.
