# Eyeball

Eyeball is a review surface for work done by agents. An agent asks for
review, a person reads and comments from a phone or a laptop, and the verdict
releases the agent to continue. One instance serves every project on the
machine.

The problem is the ratio. Several agents can work at once. The person who
judges their work is one, and the judgment arrives in fragments, often away
from a desk. Eyeball turns that judgment into a queue. Each item names its
paths, freezes the content under review, and holds the agent until the verdict
and every comment arrive together.

Freezing the content is the central mechanism. A round captures the files as
they were when review was asked for. Later edits do not move the text under a
comment, and the next round can show exactly what changed since the last look.

## The loop

```sh
eyeball request <paths...> -m "what to look at"
eyeball wait <id>
```

`request` opens a review and prints its id. `wait` blocks until a verdict
exists, then prints the verdict and every comment at once. Approval releases
the work. A request for changes opens the next round after the agent revises
the files and asks again:

```sh
eyeball request --review <id> -m "what changed"
eyeball wait <id>
```

The agent learns nothing until the verdict. That delay is deliberate. A stream
of partial comments would pull the agent back into work that is still being
judged.

## How it runs

Eyeball is one Go binary. A daemon owns the review store and the captured
file content. Agents talk to the daemon over a unix socket through the CLI.
The review surface is served over a tailnet, where a phone can install it as
an app and answer from wherever the reviewer happens to be.

The split keeps the agent side off the network. File permissions on the socket
are the access control for opening reviews. The tailnet carries the surface
and nothing else.

## Build

```sh
git clone https://github.com/noonat/eyeball.git
cd eyeball
go build -o eyeball ./cmd/eyeball
```

The build embeds the web app and its assets. Node is needed for development
checks, not for building the binary.

## Status

Eyeball is a personal project under active development. The product and
architecture documents describe the target design, and the code is moving
toward it. Interfaces and storage formats can change without notice.

Eyeball is licensed under the GNU Affero General Public License, version 3 or
later. See [LICENSE](LICENSE).

## Documentation

- [Product](docs/product.md) describes what Eyeball does and why.
- [Architecture](docs/architecture.md) describes how it is built.
- [Conventions](docs/conventions.md) describes how the code is written.
- [Voice](docs/voice.md) describes how the prose reads.

## Repository

The GitHub repository is a public mirror of `master`. Development happens in
a private repository, and merged changes appear on GitHub after they
land there.
