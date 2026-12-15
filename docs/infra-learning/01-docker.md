# 1. Docker

Goal: build a container image of `kvnode` that is small, runs as a non-root user and builds fast when only the code changes.

## Concepts to learn first

Read [Docker overview](https://docs.docker.com/get-started/docker-overview/) and [Dockerfile reference](https://docs.docker.com/reference/dockerfile/) for these terms:

- Image, container, layer, build context, registry.
- `FROM`, `WORKDIR`, `COPY`, `RUN`, `ENV`, `ARG`, `EXPOSE`, `USER`, `ENTRYPOINT` vs. `CMD`.
- Layer cache: Docker reuses a layer when the instruction and its input files did not change.
- Multi-stage build: one stage compiles, the final stage only gets the result.
- `.dockerignore`: like `.gitignore`, for the build context.

Why Go is special here: `go build` with `CGO_ENABLED=0` produces one static binary with no runtime dependencies. The final image does not need Go, a shell or even a Linux distribution. Compare this with a Node.js image that needs `node` and `node_modules`.

## Steps

Write `deploy/docker/Dockerfile`. Build from the repo root:

```bash
docker build -f deploy/docker/Dockerfile -t distsys-lab/kvnode:dev .
```

1. **First working image.** Use `golang:1.27` as the only stage. Copy the code, build `./cmd/kvnode`, run it.
   - Done when `docker run --rm -p 8080:8080 distsys-lab/kvnode:dev` starts, and `curl localhost:8080/healthz` answers from your host.
   - Run `docker images` and write down the image size.
2. **Stop the container correctly.** Press Ctrl+C or run `docker stop`. Look for the "shutting down" log line.
   - Question: what is the difference between the "exec form" `ENTRYPOINT ["/app"]` and the "shell form" `ENTRYPOINT /app`? Which one gets SIGTERM? Find out, then test both.
3. **Multi-stage.** Compile in a `golang` stage. Copy only the binary into a small final stage. Try `alpine`, then `gcr.io/distroless/static-debian12:nonroot`, then `scratch`.
   - Done when the image is under 20 MB. Compare the sizes of the three final stages.
   - Question: why does the binary from step 1 fail in `scratch` when CGO is on?
4. **Fast rebuilds.** Change one line in `main.go` and rebuild. If Docker downloads modules again, reorder the `COPY` instructions so that `go.mod` and `go.sum` come first. Then add BuildKit cache mounts (`RUN --mount=type=cache,...`) for the module cache and the build cache.
   - Done when a code-only change rebuilds in a few seconds.
5. **Security.** Run as a non-root user. Use `docker run --rm --entrypoint id ...` or `docker inspect` to check the user. Add `.dockerignore` so that `.git` and `docs` stay out of the build context.
6. **Configuration.** The node reads `NODE_ID`, `LISTEN_ADDR` and `LOG_LEVEL`. Run with `-e LOG_LEVEL=debug -e NODE_ID=a` and check the logs.
7. **Version in the binary.** Add `var version = "dev"` to `main.go` and log it at startup. Pass `--build-arg VERSION=$(git rev-parse --short HEAD)` and use `-ldflags "-X main.version=..."` in the build.

## Commands to explore

```bash
docker history distsys-lab/kvnode:dev   # layers and their sizes
docker run --rm -it --entrypoint sh distsys-lab/kvnode:dev   # works on alpine, fails on distroless: why?
docker inspect <container>              # network, env, mounts
docker logs -f <container>
docker stats
```

## Check your understanding

1. What happens to data written inside a container when the container is removed? What does that mean for the WAL of your KV store?
2. What is the difference between `-p 8080:8080` and `EXPOSE 8080`?
3. Why does the order of instructions change the build time?

When you are done, ask Claude to review your Dockerfile against [07-production-practices.md](../go-learning/07-production-practices.md), item 16.
