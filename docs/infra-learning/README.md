# Docker and Kubernetes: learn by building

You write every Dockerfile, Compose file and Kubernetes manifest in this repo yourself. These guides give you the concepts, the tasks and a "done when" check for each step. They do not give you the finished files. When you are stuck, ask Claude for a hint about one step, or for a review of your file.

Learn each tool when the KV store needs it:

| Guide | Start when | What the KV store gets |
|---|---|---|
| [1. Docker](01-docker.md) | Course module 1 is done (a single node works) | A small, secure container image of `kvnode` |
| [2. Docker Compose](02-compose.md) | Course module 2 (nodes talk to each other) | A 3-node cluster on your laptop, and fault injection |
| [3. Kubernetes](03-kubernetes.md) | Course module 3 (replication) | A cluster with stable node identity, probes and real failures |

All three tools are installed: Docker 29, kind 0.33, kubectl 1.34.

## Where your files go

```
deploy/
├── docker/Dockerfile        # guide 1
├── compose/compose.yaml     # guide 2
├── kind/cluster.yaml        # guide 3
└── k8s/                     # guide 3
```

When a guide is done, add the matching tasks to `Taskfile.yml` (for example `docker:build`, `compose:up`, `kind:up`) and an image build job to `.github/workflows/ci.yml`.

## Mental model in one paragraph

An **image** is a read-only file system plus a start command. A **container** is a running process that sees that file system and has its own network and process view. **Compose** starts several containers from one YAML file and gives them a shared network where each service name is a DNS name. **Kubernetes** does the same across many machines, but you declare the *desired state* ("3 replicas of kvnode") and controllers keep changing the real state until it matches. When a pod dies, a controller creates a new one. That loop of "desired state vs. real state" is the key idea in Kubernetes.
