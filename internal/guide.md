# up: guide for scripts and AI agents

`up` probes HTTP, TCP and DNS against public servers (or your targets) and
tells if responses were heard.

## Rules

- Always set a count (`-c N`), by default `up` runs forever.
- Use `-nstd` when not piping targets, otherwise `up` waits for the standard
  input.
- Bound slow calls with `-t` (timeout per request, default 5s).
- Read the default text output, it is compact. Use `-j` to extract fields
  (e.g. with `jq`), or check only the exit status.

## Recipes

```sh
# Is the Internet up? One line per protocol.
up -nstd -c 3 -sum

# Only the exit status.
up -nstd -c 3 -sum >/dev/null; echo $?

# A specific target, it requires a single protocol (-p).
up -nstd -c 3 -sum -p http https://example.com
up -nstd -c 3 -sum -p tcp example.com:443
up -nstd -c 3 -sum -p dns example.com

# Several targets, as arguments or one per line in the standard input.
up -nstd -c 3 -sum -p tcp example.com:443 example.org:443
printf 'example.com:443\nexample.org:443\n' | up -c 3 -sum -p tcp

# Every request, to see each error.
up -nstd -c 3 -p dns

# Custom DNS resolver, shorter timeout, stop on the first success.
up -nstd -c 5 -p dns -dr 1.1.1.1 -t 2s -s example.com
```

Run `up -h` for all the flags.

## Output

Text, one line per request: `✔`/`✘`, protocol, time, target and the extra
info or the error between parentheses. Columns are padded with spaces:

```text
✔ dns             13.5206ms      example.com (2606:4700:10::ac42:93f3)
✘ tcp             3.214567ms     127.0.0.1:1 (dial tcp 127.0.0.1:1: ...)
```

Summary (`-sum`), one line per protocol:

```text
✔ tcp             3/3 ok         avg 20.711ms
```

JSON lines (`-j`), one object per request:

```json
{"protocol":"tcp","target":"127.0.0.1:1","ok":false,"time_ms":3.21,"error":"..."}
```

Summary with JSON (`-sum -j`), a single object:

```json
{"up":true,"protocols":[{"protocol":"tcp","up":true,"ok":3,"failed":0,"avg_ms":17.1}]}
```

`error`, `extra`, `avg_ms` and `last_error` only appear when they have a
value.

## Exit status

- `0`: at least one response was heard.
- `2`: no responses were received.
- `1`: any other error (bad flags, for example).

## Diagnose

- All protocols fail: no connectivity (or a sandbox without Internet access).
- DNS and HTTP fail but TCP works: name resolution problem (HTTP targets are
  hostnames, TCP ones are IPs). Retry DNS with another resolver
  (`-dr 1.1.1.1`): if it works, the problem is the local resolver.
- DNS and TCP work but HTTP fails: proxy, captive portal or firewall
  filtering HTTP.
- Only your target fails: the problem is the target, not the connection.
- Slow or mixed `ok`/`failed`: unstable connection, repeat with a higher
  count.

Report the verdict, the failing protocols and their last error.
