# 3. Kubernetes

Goal: run the KV cluster on a local Kubernetes cluster (kind), with stable node identity, probes, persistent storage and failures that Kubernetes causes on purpose.

## Concepts to learn first

Do the [Kubernetes Basics tutorial](https://kubernetes.io/docs/tutorials/kubernetes-basics/), then read these concept pages:

- Cluster, node, control plane, kubelet. The control loop: desired state vs. real state.
- Pod, Deployment, ReplicaSet.
- Service: ClusterIP, NodePort, and **headless** (`clusterIP: None`).
- **StatefulSet**: stable pod names (`kvnode-0`, `kvnode-1`), ordered start, one volume per pod.
- Liveness, readiness and startup probes.
- ConfigMap, environment variables, resource requests and limits.
- Namespace and labels and selectors.
- Kustomize: a base plus overlays, without templates. Built into `kubectl`.

Why a StatefulSet and not a Deployment: Deployment pods are interchangeable and get random names. Nodes of a replicated store are not interchangeable. Each has its own data and a name that peers know. This is the core question of course module 3, seen from the infrastructure side.

## Steps

kind runs a Kubernetes cluster inside Docker containers. Each "machine" of the cluster is a container.

1. **Cluster.** Write `deploy/kind/cluster.yaml` with 1 control-plane node and 3 worker nodes. Create it with `kind create cluster --config ...`.
   - Done when `kubectl get nodes` shows 4 nodes `Ready`.
   - Run `docker ps`. Each Kubernetes node is a container.
2. **Get your image into the cluster.** kind cannot see images on your laptop. Use `kind load docker-image distsys-lab/kvnode:dev --name <cluster>`. Find out why you must also set `imagePullPolicy`.
3. **One Pod.** Write a Pod manifest by hand. `kubectl apply -f`, `kubectl get pods -o wide`, `kubectl logs`, `kubectl describe pod`. Then delete it and watch: nothing brings it back.
4. **Deployment.** Replace the Pod with a Deployment with 3 replicas. Delete a pod and watch it come back with a new name: `kubectl get pods -w`.
5. **Service.** Add a ClusterIP Service. Reach it with `kubectl port-forward svc/kvnode 8080:8080`. Call `/healthz` several times. Which node answers?
6. **StatefulSet and headless Service.** Replace the Deployment with a StatefulSet and a headless Service.
   - Done when the pods are `kvnode-0`, `kvnode-1` and `kvnode-2`, and from inside the cluster `kvnode-1.kvnode.<namespace>.svc.cluster.local` resolves to exactly one pod.
   - Delete `kvnode-1`. Does it come back with the same name? With the same IP?
   - Question: why does the headless Service need `publishNotReadyAddresses: true` for a cluster that elects a leader?
7. **Probes.** Add liveness and readiness probes on `/healthz` and `/readyz`. Make `/readyz` fail while a follower catches up (course module 3) and watch the pod leave the Service endpoints: `kubectl get endpointslices`.
8. **Storage.** Add `volumeClaimTemplates` for the WAL. Delete a pod. Its data must stay.
9. **Kustomize.** Move the manifests to `deploy/k8s/base` and create `deploy/k8s/overlays/kind` for local settings. Apply with `kubectl apply -k`.
10. **Break things.**
    - `kubectl delete pod kvnode-0` while you write to the cluster. If it is the leader, how long until a new leader exists?
    - `kubectl rollout restart statefulset/kvnode`. Does the cluster stay available during the rolling restart?
    - `docker stop distsys-lab-worker2` stops a whole Kubernetes node.
    - Later: [Chaos Mesh](https://chaos-mesh.org/) for network partitions and latency inside Kubernetes.

## Commands to explore

```bash
kubectl get all -n <ns>
kubectl describe pod <pod>         # the "Events" section explains most problems
kubectl logs -f <pod> --prefix
kubectl exec -it <pod> -- ...      # fails on distroless: use "kubectl debug" instead
kubectl get events --sort-by=.lastTimestamp
kubectl explain statefulset.spec   # built-in API docs
```

## Check your understanding

1. What does Kubernetes do when a liveness probe fails? And when a readiness probe fails?
2. What is the difference between `requests` and `limits`? What happens when a container uses more memory than its limit?
3. Kubernetes can kill any pod at any time. Which guarantees must your KV store give so that this is safe?
4. Kubernetes stores its own state in etcd, which uses Raft. Find where Raft appears in `kubectl get pods -n kube-system`.
