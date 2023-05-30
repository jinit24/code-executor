# Networking

Follow the azure-vote.yaml, a great example

1. Create a pod and add ClusterIP service. This service manages the IP management. Add the selector config in the pod's
   YAML file to be used as name. For azure-vote example, you can the pod from azure-back
   using `curl http://azure-vote-front.azure-vote:80`.
2. Actual DNS resolution internally is done by Core DNS System.
3. For external/public IP, use a load balancer.
4. Let's say the LB and clusterIP look like:
   ```bash
   jinit@Jinit-Laptop:~/projects/code-executor$ kubectl get svc -n azure-vote
    NAME               TYPE           CLUSTER-IP     EXTERNAL-IP      PORT(S)        AGE
    azure-vote-back    ClusterIP      10.0.183.33    <none>           6379/TCP       41m
    azure-vote-front   LoadBalancer   10.0.118.152   20.204.230.130   80:31182/TCP   41m
   ```
   To access `curl 20.204.230.130` or `curl 20.204.230.130:80`

## Resources

1. How to communicate with pods in different
   namespace: https://stackoverflow.com/questions/61209461/communication-between-pods-on-different-namespaces
2. Communicate with
   pods: https://www.tutorialworks.com/kubernetes-pod-communication/#:~:text=In%20Kubernetes%2C%20pods%20can%20communicate%20with%20each%20other,connect%20to%20another%20Pod%20through%20a%20Service.%20

## Preventing external network access

We don't want the code executed to communicate with internet: to download or upload any information. We want to restrict
this. Pod can communicate only with the server/front-end.

Changes at the k8s level:

1. To do this we'll have to set a network policy. Follow
   steps [here](https://kubernetes.io/docs/concepts/services-networking/network-policies/#default-deny-all-egress-traffic).
   To work, we'll need to do an additional step of labelling the namespaces though
   ```bash
   kubectl label namespace kube-system namespace=kube-system
   kubectl label namespace azure-vote namespace=azure-vote
   kubectl apply -f network-policy-allow-egress-from-azure-vote-only.yaml -n azure-vote
   ```