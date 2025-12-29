# MyMessenger Helm Chart

This Helm chart deploys the MyMessenger application on a Kubernetes cluster.

## Prerequisites

- Kubernetes 1.19+
- Helm 3.0+
- PersistentVolume provisioner support in the underlying infrastructure

## Installing the Chart

To install the chart with the release name `mymessenger`:

```bash
helm install mymessenger ./helm/mymessenger
```

## Uninstalling the Chart

To uninstall/delete the `mymessenger` deployment:

```bash
helm uninstall mymessenger
```

## Configuration

The following table lists the configurable parameters and their default values:

| Parameter | Description | Default |
|-----------|-------------|---------|
| `replicaCount` | Number of app replicas | `2` |
| `image.repository` | Image repository | `mymessenger` |
| `image.tag` | Image tag | `latest` |
| `service.type` | Service type | `LoadBalancer` |
| `ingress.enabled` | Enable ingress | `false` |
| `postgresql.enabled` | Deploy PostgreSQL | `true` |
| `resources.limits.cpu` | CPU limit | `200m` |
| `resources.limits.memory` | Memory limit | `256Mi` |

See `values.yaml` for all available options.

## Values

Specify each parameter using the `--set key=value[,key=value]` argument to `helm install`.

Example:

```bash
helm install mymessenger ./helm/mymessenger \
  --set replicaCount=3 \
  --set postgresql.auth.password=mysecurepassword
```

