# Kubernetes Overlays

Kustomize overlays per environment (stage, prod).

```bash
kustomize build overlays/stage | kubectl apply -f -
kustomize build overlays/prod | kubectl apply -f -
```
