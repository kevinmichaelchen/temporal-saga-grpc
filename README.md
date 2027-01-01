# temporal-saga-grpc

[![Lines Of Code](https://aschey.tech/tokei/github/kevinmichaelchen/temporal-saga-grpc?category=code&style=for-the-badge)](https://github.com/kevinmichaelchen/temporal-saga-grpc)

<p align="center">

![./docs/public/diagrams/architecture.svg](./docs/public/diagrams/architecture.svg)

</p>

This project demonstrates using
<a target="_blank" href="https://temporal.io/">Temporal</a> to orchestrate a
<a target="_blank" href="https://microservices.io/patterns/data/saga.html">saga</a>
(effectively a distributed transaction) that interacts with multiple services
with durable function execution. **Temporal abstracts away failures**: every step
is retried, and the workflow survives crashes and restarts.

> [!IMPORTANT]
>
> There are no compensating transactions yet. If a step still fails after all of
> its retries, the workflow fails, and the resources created by earlier steps
> (e.g., the org and the profile) stay around.

## Getting started

### Step 1: Spin everything up

You can spin everything up with:

```shell
make
```

> [!NOTE]
>
> Under the hood, we use a bunch of tools (which you can read about [here][tech-stack]), but to run things seamlessly locally, the only tools you will need are [mise][mise] and [Docker][docker]. mise installs everything else, at the versions pinned in [`mise.toml`](./mise.toml).

[tech-stack]: https://kevinmichaelchen.github.io/temporal-saga-grpc/architecture/overview/
[mise]: https://mise.jdx.dev/
[docker]: https://docs.docker.com/get-started/get-docker/

> [!NOTE]
>
> Postgres data is stored in new volumes (`pg19_data_*`), since a data directory can't be reused across major versions. If you ran this project back when it was on Postgres 16, your old `pg_data_*` volumes are left untouched.

### Step 2: Observe the workflow

Let's get ready to observe this thing in action!

- View traces in bloodhound — [localhost:4319][bloodhound-ui].
- View the workflow in Temporal's UI — [localhost:8233][temporal-ui].

Every span of our services has the workflow's ID (`app.workflow.id`) and the org's
ID (`app.org.id`), so you can search for either one in bloodhound (e.g.,
`app.org.id=<id>`), no matter which service you're looking at. They travel between
services, and through Temporal, as [OpenTelemetry baggage][baggage].

[baggage]: https://opentelemetry.io/docs/concepts/signals/baggage/

[temporal-ui]: http://localhost:8233
[bloodhound-ui]: http://localhost:4319

### Step 3: Start a Temporal Workflow

```shell
curl -v http://localhost:8081/temporal.v1beta1.TemporalService/CreateOnboardingWorkflow \
  -H "Content-Type: application/json" \
  --data-binary @- <<EOF
  {
    "license": {
      "start": "2023-11-16T12:00:00Z",
      "end": "2024-01-16T12:00:00Z"
    },
    "org": {
      "name": "Org 1"
    },
    "profile": {
      "full_name": "Kevin Chen"
    }
  }
EOF
```
