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

facts-ui stops on SIGINT or SIGTERM, after the requests in flight finish
or after 30 seconds, whichever comes first.

## systemd

[systemd/facts-ui.service](systemd/facts-ui.service) runs facts-ui as a
user systemd makes for the run. Put it in `/etc/systemd/system/`, set the
flags in its `ExecStart` and start it:

```bash
$ sudo install -m 644 facts-ui.service /etc/systemd/system/
$ sudo systemctl daemon-reload
$ sudo systemctl enable --now facts-ui
```

## Pages

The first page is a search, for the question that comes most often: which
hosts have a vulnerable package, a kernel, a BIOS version, a disk model, a
serial. It looks for hosts by their name and by every string value they
sent, equal to what is typed or starting with it (`linux-image-` finds
every kernel package).

The result is a table per producer and kind, and one of the hosts whose
name matched; all read alike. Each row is an object the hosts sent,
whole, such as one package at one version, with how many hosts sent the
identical one, or a host found by its name. The cell that matched is
marked and comes first. The count leads to the hosts: a count of 1 to
the page of that host, a larger one to a CSV of them, `host,machine_id`
whatever was searched for. There is no page of a row's hosts: a row may
have every host there is.

Nothing is counted by what a kind's data means. Servers of one model
differ in their serial, so the search for a model finds them a row each,
500 at most, and does not count them: that is for a tool that knows the
kind.

Hosts found by their name are a row each, 500 at most, with their
`machine_id`: two hosts of one name, as a reinstalled host leaves, are
two rows. Every host of a name is what the inventory's `/api/hosts` gives
a tool.

- `/?q=VALUE[&match=prefix]`: the search.
- `/found?row=URL`: where the count of a search row leads, as the search
  links to it: the page of the one host, or the CSV of several.
- `/stale`: the hosts with a record generated over a week ago: those
  that send no more, the longest silent first, and those that still send
  but have a producer whose record is old, the oldest first; 500 hosts
  of each at most. Times are coloured over a week and over 30 days. A
  week, as hosts that send daily miss a run or two without anything
  being wrong; it is not where to learn of a failure the same day.
- `/hosts/MACHINE_ID`: the latest records of a host. The records as the
  host sent them are what the inventory's `/api/records` gives a tool.

A table shows 50 columns at most, and says so when its objects have
more keys.

The inventory answers `503` to a request it is too busy to serve. The
search and the stale page then say so, and asking again shortly is all
there is to do; the count of a row answers `503` itself. What the
inventory refuses is answered `400` with what it said, what it has no
more `404`, and `502` when it cannot be read.

## License

This project is licensed under the [MIT License](./LICENSE).
