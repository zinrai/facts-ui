# facts-ui

facts-ui shows the hosts of a
[facts-inventory](https://github.com/zinrai/facts-inventory) on a few pages:
a search for the hosts that have a value, the records of one host, and the
hosts whose records are stale. It reads everything through the inventory's
HTTP API and keeps nothing itself.

It shows records the same way whatever their kind, from the shape of their
JSON. What a kind's data means, and what to do about it, is left to whoever
reads them.

## Requirements

- Linux on amd64
- A facts-inventory it can reach over HTTP

## Installation

Download a package or the binary from
[Releases](https://github.com/zinrai/facts-ui/releases).

## Usage

```bash
$ facts-ui -listen 127.0.0.1:8081 -inventory http://127.0.0.1:8080
```

Print the version:
```bash
$ facts-ui -version
```

- `-listen ADDR` (required): the address to listen on.
- `-inventory URL` (required): the facts-inventory to read from.

facts-ui speaks plain HTTP, with no TLS, authentication or authorization.
Listen on a loopback or private address and put a proxy in front for those,
such as nginx or a Kubernetes Ingress.

facts-ui stops on SIGINT or SIGTERM after the requests in flight finish.

## Pages

The first page is a search, for the question that comes most often: which
hosts have a vulnerable package, a kernel, a BIOS version, a disk model, a
serial. It looks for hosts by their name and by every string value they
sent, equal to what is typed, starting with it (`linux-image-` finds every
kernel package) or containing it (`ssl` finds `openssl` and `libssl3`).

The result is a table per producer and kind. Each row is an object the
hosts sent, such as one package at one version, with how many hosts have
it. The cell that matched is marked and comes first. A row has the names
of its hosts as text, for `ansible --limit @FILE`. When each host has
values of its own on the row, as a server's serial, it has them as CSV
too. There is no page of a row's hosts: a row may have every host there
is.

- `/?q=VALUE[&match=prefix|contains]`: the search.
- `/found?row=URL&format=txt|csv`: the hosts of a search row for other
  tools, as the search links to it: their names a line each, or as CSV
  their name, `machine_id` and own values.
- `/stale`: the hosts with a record generated over a week ago, the oldest
  first: those that send no more, and those that still send but have a
  producer whose record is old. Times are coloured over a week and over
  30 days. A week, as hosts that send daily miss a run or two without
  anything being wrong; it is not where to learn of a failure the same
  day.
- `/hosts/MACHINE_ID`: the latest records of a host; `?format=jsonl` for
  the records as the host sent them.

A page answers 502 when the inventory cannot be read.

## License

This project is licensed under the [MIT License](./LICENSE).
