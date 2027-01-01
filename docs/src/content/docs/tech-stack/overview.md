---
title: Overview
description: An overview of the tech stack
---

## What's in the box?

This project uses a plethora of valuable open-source tools, libaries, and frameworks. Many of them are “free as in beer” as well as “free as in speech”.

### 🧰 Running things

- [**mise**][mise] installs and pins every tool this project needs.
- [**Taskfile**][taskfile] is a superior version of Makefile.

Combine both for an optimal local DevEx (seamless, portable, invisible).

### 👽 APIs

- [**GraphQL**][graphql] is a pretty widely recognized standard. Great for aggregating data and lots of frontend support.
- GraphQL is hard to build in the backend, and [**Protocol Buffers**][protobuf] are the undisputed champion of schema modeling.
- If you’re using Protobufs, choosing not to use [**Buf**][buf] isn’t really a choice.
- To actually build an API from your Protobufs, [**ConnectRPC**][connect] is the way to go.
- The problem is that ConnectRPC isn’t GraphQL. To bridge that gap, use [**Vanguard**][vanguard] (for transcoding) and [**Tailcall**][tailcall] (for API composition). Tailcall is no longer maintained, so we pin its last release, and don't start it by default. Run `task run:tailcall` to try it.

### 🗃️ Data

- [**Atlas**][atlas] for declarative database migrations — because no one likes having to look at hundreds of migration files or having to guess what the schema currently looks like.
- [**Postgres**][postgres] — need I say more?
- [**sqlc**][sqlc] to generate type-safe Go code from plain SQL queries. Run `task sqlc:gen` after changing a query or the schema.

### 🔭 Observability

- [**OpenTelemetry**][otel] (OTel) is the industry standard.
- [**bloodhound**][bloodhound] lets you search and visualize distributed traces, from the GraphQL request all the way through the Temporal workflow. Metrics are exported to the OpenTelemetry Collector, too.
- [**Baggage**][baggage] carries the workflow and org IDs across services and Temporal, so that every span can be found by them. Clients can't set these IDs over REST or GraphQL.
- [**HyperDX**][hyperdx] is another open-source platform I'm keen to try.

### 🎨 Frontend

- [**Bun**][bun] — an all-in-one JS runtime and toolkit
- [**NextJS**][nextjs] as the React framework
- [**`shadcn/ui`**][shadcn-ui] for beautiful [Radix][radix]/[Tailwind][tailwind] components.
- [**Astro**][astro] and [**Starlight**][starlight] for docs

### 🤷 Misc

- [**blood-pele**][blood-pele] draws our [Mermaid][mermaid] diagrams as SVGs
- [**Docker**][docker]
- [**`uber-go/fx`**][fx] for [dependency injection][di]
- [**Golang**][golang]

[astro]: https://astro.build/
[atlas]: https://atlasgo.io/
[buf]: https://buf.build/
[baggage]: https://opentelemetry.io/docs/concepts/signals/baggage/
[blood-pele]: https://github.com/kevinmichaelchen/blood-pele
[bloodhound]: https://github.com/kevinmichaelchen/bloodhound
[bun]: https://bun.com/
[connect]: https://connectrpc.com/
[di]: https://en.wikipedia.org/wiki/Dependency_injection
[docker]: https://www.docker.com/
[fx]: https://github.com/uber-go/fx
[golang]: https://go.dev/
[graphql]: https://graphql.org/
[hyperdx]: https://www.hyperdx.io/
[nextjs]: https://nextjs.org/
[otel]: https://opentelemetry.io/
[postgres]: https://www.postgresql.org/
[mermaid]: https://mermaid.js.org/
[mise]: https://mise.jdx.dev/
[protobuf]: https://protobuf.dev/
[radix]: https://www.radix-ui.com/
[shadcn-ui]: https://ui.shadcn.com/
[sqlc]: https://sqlc.dev/
[starlight]: https://starlight.astro.build/
[tailcall]: https://www.npmjs.com/package/@tailcallhq/tailcall
[tailwind]: https://tailwindcss.com/
[taskfile]: https://taskfile.dev/
[temporal]: https://temporal.io/
[vanguard]: https://github.com/connectrpc/vanguard-go
