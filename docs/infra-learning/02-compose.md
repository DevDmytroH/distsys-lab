# 2. Docker Compose

Goal: run a 3-node KV cluster on your laptop with one command, let the nodes find each other by name, and inject network faults.

## Concepts to learn first

Read [Compose overview](https://docs.docker.com/compose/) and [Networking in Compose](https://docs.docker.com/compose/how-tos/networking/):

- Service, project, network, volume.
- Compose creates one network per project. Inside it, each service name is a DNS name (`kvnode-2` resolves to that container).
- `ports` publishes a port to your host. Containers talk to each other on the internal port without `ports`.
- `depends_on` with and without `condition: service_healthy`, and `healthcheck`.
- Named volumes vs. bind mounts.

## Steps

Write `deploy/compose/compose.yaml`. Start with `docker compose -f deploy/compose/compose.yaml up --build`.

1. **One node.** One service that builds your Dockerfile from guide 1 and publishes port 8080.
2. **Three nodes.** Three services: `kvnode-1`, `kvnode-2`, `kvnode-3`. Each has its own `NODE_ID` and a different host port (8081, 8082, 8083). Give all nodes the list of peers in a `PEERS` variable.
   - Done when `curl localhost:8082/healthz` returns `node_id` `kvnode-2`.
   - Remove the copy-paste: look up YAML anchors and Compose `x-` extension fields.
3. **Service discovery.** Run `docker compose exec kvnode-1 ...` and resolve the other names. (Distroless has no shell. Temporarily add a `busybox` service to the network to run `nslookup kvnode-2` and `wget`.)
4. **Persistent data.** When your node writes a WAL (course module 1), mount a named volume for each node at its data folder. Stop and start the cluster. The data must stay.
   - Question: what happens with `docker compose down -v`?
5. **Health.** Add a `healthcheck`. Distroless has no `curl`, so add a `kvctl health` call or a `-healthcheck` flag to the binary. See the state with `docker compose ps`.
6. **Break things.** This is why you need Compose in this course:
   - `docker compose stop kvnode-2`, then write to the leader. What happens?
   - `docker compose pause kvnode-3` freezes a node without stopping it. For other nodes it looks like a very slow node. How is that different from a crash?
   - `docker network disconnect` makes a network partition.
   - Add [Toxiproxy](https://github.com/Shopify/toxiproxy) between the nodes to add latency, bandwidth limits and dropped connections.

## Check your understanding

1. Why can `kvnode-1` reach `kvnode-2:8080`, while your host uses `localhost:8082`?
2. Does `depends_on` wait until the other node is *ready*? What does that mean for a node that connects to its peers at startup?
3. Why is a paused node more dangerous for a replication protocol than a stopped node?
