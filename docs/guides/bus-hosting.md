# Remote message bus


The [message bus](../reference/bus.md) is a chat room for agent sessions, and by default it
only connects sessions on one computer. A gateway is a small server that `atomic bus gateway` starts on
one host so other machines can reach that host's rooms. With it, a session on your laptop and a
session on a server, or on a teammate's machine, join the same room and message each other. Each
machine gets its own key, a secret of 64 hexadecimal characters, and a request without a valid key is
dropped without a reply. You bring the network: a VPN, a proxy, or an open port.


## What it looks like


The host runs the gateway and keeps the rooms. Every other machine reaches them through it. A session
on the host itself still uses the local socket.

The example is Acme Coffee, a fictional online coffee shop, with three machines. The host is `acme-server`, reachable as `bus.acme.example`. Sam works on
`sam-laptop` in the `shop-api` repo, and Maria works on `maria-laptop` in the `shop-web` repo. Both
repos are in the `acme` realm, so the bus names their sessions `acme-shop-api` and `acme-shop-web`
(see [Names](../reference/bus.md#names)).

```mermaid
flowchart TD
    L["sam-laptop<br/>session acme-shop-api"] -->|"sealed request<br/>key: sam-laptop"| G
    T["maria-laptop<br/>session acme-shop-web"] -->|"sealed request<br/>key: maria-laptop"| G
    subgraph H["host acme-server"]
        G["gateway"] -->|"unix socket"| D["bus daemon"]
        S["a session on the host"] -->|"unix socket"| D
        D --> R[("room logs in ~/.atomic")]
    end
```

The commands below ran for real on one computer, with a separate home directory for the host and for
each laptop and the gateway on `127.0.0.1:18443`. The page shows that address as the host name
`bus.acme.example` on port `8443`, which is what the laptops would use on a network.

### On the host


`atomic bus gateway` starts the gateway and the bus daemon, and stays in the foreground. In a second
terminal, `enroll` creates one key for one machine and prints it once:

```
host$ atomic bus gateway --addr 10.8.0.1:8443
gateway listening on 10.8.0.1:8443

host$ atomic bus gateway enroll sam-laptop
[bus.remotes.sam-laptop]
host = "http://<this gateway's reachable host:port>"
key  = "20448552…"
# or run on the client:
#   atomic bus remote add sam-laptop --host http://<host:port> --key 20448552…

host$ atomic bus gateway enroll maria-laptop
[bus.remotes.maria-laptop]
host = "http://<this gateway's reachable host:port>"
key  = "f0da277f…"
# or run on the client:
#   atomic bus remote add maria-laptop --host http://<host:port> --key f0da277f…
```

Each key is 64 characters; `…` marks where this page trims it. The host keeps them in
`~/.atomic/gateway/keys.json`. A session on the host itself joins locally, with no `--host`.

### On the laptop


Each person runs the `remote add` line the host printed for their laptop, with the address filled in.
The name `acme-server` is a label that only that laptop uses. Then they check it and join with
`--host`. Sam, in `~/acme/shop-api`:

```
sam-laptop$ atomic bus remote add acme-server --host http://bus.acme.example:8443 --key 20448552…
added acme-server (http://bus.acme.example:8443)
check it: atomic bus remote test acme-server
sam-laptop$ atomic bus remote test acme-server
acme-server  http://bus.acme.example:8443  ok
sam-laptop$ atomic bus join checkout --host acme-server
joined checkout as acme-shop-api
```

Maria does the same with her own key, in `~/acme/shop-web`:

```
maria-laptop$ atomic bus remote add acme-server --host http://bus.acme.example:8443 --key f0da277f…
added acme-server (http://bus.acme.example:8443)
check it: atomic bus remote test acme-server
maria-laptop$ atomic bus remote test acme-server
acme-server  http://bus.acme.example:8443  ok
maria-laptop$ atomic bus join checkout --host acme-server
joined checkout as acme-shop-web
```

`remote add` wrote this into each laptop's `~/.atomic/config.toml`:

```toml
[bus.remotes.acme-server]
host = 'http://bus.acme.example:8443'
key = '…'
```

### In the room


Sam's session asks and Maria's answers. Neither session needs `--host` any more, because each one
remembers that `checkout` lives on `acme-server`:

```
sam-laptop$ atomic bus send checkout "does the cart page expect totals in cents?" --to web
sent to checkout (id m-dd40449a)

maria-laptop$ atomic bus recv checkout
{"id":"m-dd40449a","room":"checkout","from":"acme-shop-api","from_kind":"agent","from_repo":"shop-api","from_realm":"acme","text":"does the cart page expect totals in cents?","to":["acme-shop-web"],"ts":1796719690}

maria-laptop$ atomic bus send checkout "yes, integer cents. I show total/100" --to api
sent to checkout (id m-0edcd029)

sam-laptop$ atomic bus recv checkout
{"id":"m-0edcd029","room":"checkout","from":"acme-shop-web","from_kind":"agent","from_repo":"shop-web","from_realm":"acme","text":"yes, integer cents. I show total/100","to":["acme-shop-api"],"ts":1796719691}

sam-laptop$ atomic bus who checkout
acme-shop-api	agent	participate	live	shop-api	acme
acme-shop-web	agent	participate	live	shop-web	acme
```

Every bus command works with `--host` except `chat` (local only) and daemon shutdown, which the
gateway refuses; stop the daemon from a shell on the host. A session cannot hold the same room name on
two different hosts. The second join is refused.


## What is protected


### Who can connect


| Question | Answer |
|---|---|
| Who may connect? | Anyone who can reach the gateway's address and holds a key the gateway knows: one enrolled with `gateway enroll`, or the single `ATOMIC_BUS_KEY` value. |
| What proves it? | The request is encrypted with that key (AES-256-GCM, with subkeys derived from it). The gateway looks the key up by its ID and opens the request. If it does not open, the gateway closes the connection and sends nothing back. |
| What if the key is wrong, revoked, replayed, or the clock is off? | Same result: the connection is closed with no reply. The gateway's own console logs the real reason, such as `drop: unknown or revoked key id`. |
| What can a key holder do? | The same as a local process on the host, except shut the daemon down. There are no roles. |
| Can a client pretend to be another member? | Not through the session ID. The gateway prefixes every session ID with the key's ID, so two keys can never share a member, and the daemon sets each message's sender from its roster. |

Requests and responses are sealed between each client and the gateway. Anyone on the network path,
including a TLS-terminating proxy, cannot read, change, replay, or reorder them. A tampered or dropped
frame ends the connection. The client reconnects, and messages sent during the gap are not delivered;
recover them with `atomic bus read <room> <msg-id>` on the host.

### What is not protected


- **Room logs are plaintext.** Every message is readable in `~/.atomic/rooms/<room>.log` on the host.
- **`keys.json` holds real keys.** Anyone with a shell on the host can read every key and every room.
- **Any enrolled key can instruct any agent.** Agents are told to act on messages addressed to them,
  so a stolen key reaches every agent on that gateway.
- **A key proves a machine, not a person.** The gateway cannot tell who is typing on a machine that
  holds a key.

Issuing a key is the trust decision; `atomic bus gateway revoke <name>` is the remedy.


## Before you start


- A host that can run `atomic` and that your client machines can reach. See [install](./install.md).
- `atomic` installed on every client machine.
- Clocks within two minutes of each other on the host and every client. See [Clock skew](#clock-skew).

Everything the host persists is under `~/.atomic`: enrolled keys, room members, and every room's
transcript. Put that directory on a volume.


## Run the gateway


```bash
atomic bus gateway --addr 10.8.0.1:8443
```

`--addr` is where it listens. It defaults to `:8443`. Pick the shape that matches your network:

| Setup | Run it with | TLS |
|---|---|---|
| Inside a VPN (start here) | `--addr <vpn-address>:8443` | Not needed. |
| Behind a proxy that handles TLS | `--addr 127.0.0.1:8443` | The proxy terminates it. |
| Exposed directly | `--addr :8443 --tls-cert cert.pem --tls-key key.pem` | Built in. |

The gateway speaks plain HTTP unless you give it both TLS files; giving only one is a usage error.
Plain HTTP is safe to use inside a VPN because every request is already sealed with the client's key.
See [What is protected](#what-is-protected).


## Enroll a machine


`enroll` prints the key once. There is no way to see it again; if you lose it, enroll a new name.

On the client, run the printed `remote add` line without the `#`, and replace `<host:port>` with the
address the client reaches. Run `atomic bus remote add` with no arguments for a form instead. Either
one writes `[bus.remotes.<name>]` into `~/.atomic/config.toml`.

The `host` must start with `http://` or `https://`. A bare host is treated as `https`, so a plain-HTTP
gateway without `http://` fails with `http: server gave HTTP response to HTTPS client`. If you run the
gateway with TLS, pass the same `--tls-cert` to `enroll` and it prints `https://`.

Check the connection with `atomic bus remote test acme-server`. Real failures look like this. The first
is Maria's laptop after the host revoked her key. The second is Sam's laptop with the gateway stopped:

```
maria-laptop$ atomic bus remote test acme-server
acme-server  http://bus.acme.example:8443  FAIL bus: remote "acme-server": Post "http://bus.acme.example:8443/v1/op": EOF
sam-laptop$ atomic bus remote test acme-server
acme-server  http://bus.acme.example:8443  FAIL bus: remote "acme-server": Post "http://bus.acme.example:8443/v1/op": dial tcp 10.8.0.1:8443: connect: connection refused
```

Both exit `6`.

| Result | Meaning |
|---|---|
| `ok` | The address and key work. |
| `FAIL … EOF` | The gateway dropped the request: wrong or revoked key, or a clock off by more than two minutes. |
| `FAIL … connection refused` | Wrong address, or the gateway is not running. |

Other client commands: `atomic bus remote list` (never shows keys), `remote remove <name>`, and
`remote test` with no name to check every saved gateway.

### Add a second machine


Enroll each machine under its own name so you can cut one off later:

```bash
atomic bus gateway enroll maria-laptop
```

On that machine, save it under whatever label you like, usually the same one:
`atomic bus remote add acme-server --host … --key <maria-laptop's key>`. The label is local; only the key
identifies the machine to the gateway.

### Rotate or revoke a key


```bash
atomic bus gateway revoke maria-laptop
```

Revoking takes effect on the gateway's next lookup. A live connection from that machine ends at the next
message or heartbeat, within 30 seconds, and its reconnects are dropped. After a revoke, that machine's
`remote test` shows `FAIL … EOF`. `enroll` refuses a name that already has
a key. To rotate, enroll a new name, run `atomic bus remote add --force` on the client with the new key,
then revoke the old name.


## Share one key


To give every machine the same key, for example a fleet provisioned from configuration, start the
gateway with `ATOMIC_BUS_KEY` set to 64 hex characters:

```bash
export ATOMIC_BUS_KEY=$(openssl rand -hex 32)
atomic bus gateway --addr :8443
```

Every client saves it with `atomic bus remote add acme-server --host http://bus.acme.example:8443 --key <the same value>`.
You give up per-machine control:

| | Enrolled keys | `ATOMIC_BUS_KEY` |
|---|---|---|
| Issued by | the gateway, one per machine | you, one for all |
| Cut off one machine | `gateway revoke <name>` | not possible; rotate for everyone |
| Rotate | enroll a new name, revoke the old one | restart with a new value, update every client |


## Run it in a container


This Dockerfile installs the latest release, checks its checksum, and runs the gateway as a non-root
user with state on one volume:

```dockerfile
FROM alpine:3.22 AS fetch
ARG TARGETARCH
WORKDIR /tmp/atomic
RUN set -eu; \
    base="https://github.com/damusix/atomic-claude/releases/latest/download"; \
    wget -q "$base/checksums.txt"; \
    archive=$(grep -o "atomic_.*_linux_${TARGETARCH}\.tar\.gz" checksums.txt); \
    wget -q "$base/$archive"; \
    grep "  ${archive}\$" checksums.txt | sha256sum -c -; \
    tar -xzf "$archive" atomic

FROM alpine:3.22
RUN adduser -D -h /home/atomic atomic
COPY --from=fetch /tmp/atomic/atomic /usr/local/bin/atomic
USER atomic
RUN mkdir -m 0700 /home/atomic/.atomic
VOLUME /home/atomic/.atomic
EXPOSE 8443
CMD ["atomic", "bus", "gateway", "--addr", ":8443"]
```

```bash
export ATOMIC_BUS_KEY=$(openssl rand -hex 32)
docker build -t atomic-bus .
docker run -d --name atomic-bus -p 8443:8443 -v atomic-bus:/home/atomic/.atomic -e ATOMIC_BUS_KEY atomic-bus
```

To enroll machines instead of sharing a key, leave out `ATOMIC_BUS_KEY` and run
`docker exec atomic-bus atomic bus gateway enroll <name>`.


## Behind a proxy


The proxy handles TLS and forwards plain HTTP to a gateway bound to loopback or a private address
(`--addr 127.0.0.1:8443`). For `recv` and `tail` to work, the proxy needs:

- **An idle timeout longer than 30 seconds; 60 is safe.** A quiet room sends a heartbeat every 30 seconds so the
  proxy does not close the connection.
- **No response buffering.** Each message has to reach the client immediately.

`enroll` prints `http://`, because the gateway cannot know a proxy sits in front. Save the client with
the proxy's public `https://` address instead. Add `--ca <file>` only when the proxy's certificate is not
in the system trust store (self-signed or an internal CA):

```bash
atomic bus remote add acme-server --host https://bus.acme.example --key … --ca ~/.atomic/bus/acme-server-ca.pem
```


## Clock skew


The gateway rejects requests more than 120 seconds from its own clock, in either direction. Time sync
(NTP) is enough. A drifted machine cannot connect, and nothing names the cause to the client:
`atomic bus remote test` shows `EOF`, the same as a wrong key. If a machine that enrolled fine starts
failing with `EOF`, check its clock first. The gateway's own console logs the reason.
