# IAF – Internal Automation Framework (Go + Cobra)

See repo for commands.


### Kubernetes — complete set
```bash
# Cluster info & namespaces
go run . k8s cluster-info
go run . k8s namespaces

# Pod ops
go run . k8s exec mypod -- ls -la /
go run . k8s logs mypod --namespace default --follow
go run . k8s restart --namespace default --selector app=myapp --grace 5
go run . k8s port-forward mypod 8080:80

# Health & metrics
go run . k8s events --namespace default
go run . k8s top-nodes
go run . k8s top-pods --namespace default

# Workloads & services
go run . k8s deployments --namespace default
go run . k8s services --namespace default

# Maintenance
go run . k8s cordon mynode
go run . k8s drain mynode --grace 10 --force --timeout 2m
go run . k8s uncordon mynode
go run . k8s scale my-deploy 5 --namespace default

# Backup/Restore
go run . k8s backup ./backup --namespace default
go run . k8s restore ./backup --namespace default
```
