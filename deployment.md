# Deployment

Trying out using azure free student credits.

## Required steps

Figure out:

1. how to make k8s file for current server.
2. How to deploy using azure cli
3. How to access the deployment.

## Steps in Azure

1. I used to UI to create a kubernetes service. Choose the service to be public and not private. This will allow the
   cluster to be accessed via CLI. Private clusters need additional setup to be accessed.
2. You'll have to choose a VM and security features. Choose the cheapest VM and use dev/test options wherever possible
3. So, click on connect to get local access to k8s cluster. This will download the kubectl config.
4. Now you should have access to k8s cluster from your terminal.

### Adding LB
1. There are a few pods added by default. 
   ```bash
   jinit@Jinit-Laptop:~$ kubectl get pods -A
   NAMESPACE         NAME                                      READY   STATUS    RESTARTS        AGE
   calico-system     calico-kube-controllers-b8c89df4b-kwpc4   1/1     Running   1 (4m29s ago)   5m15s
   calico-system     calico-node-h8rv8                         1/1     Running   0               5m15s
   calico-system     calico-typha-59989dccc4-2b6rd             1/1     Running   0               5m15s
   kube-system       cloud-node-manager-xljr6                  1/1     Running   0               6m29s
   kube-system       coredns-6749dfb98f-75pgq                  1/1     Running   0               7m17s
   kube-system       coredns-6749dfb98f-kfdzb                  1/1     Running   0               4m33s
   kube-system       coredns-autoscaler-6f8964bbf7-jlv6x       1/1     Running   0               7m17s
   kube-system       csi-azuredisk-node-ddjtk                  3/3     Running   0               6m29s
   kube-system       csi-azurefile-node-6b5k8                  3/3     Running   0               6m29s
   kube-system       konnectivity-agent-649cfc9d7f-f2lwc       1/1     Running   0               7m17s
   kube-system       konnectivity-agent-649cfc9d7f-t7mkw       1/1     Running   0               7m17s
   kube-system       kube-proxy-ht5bb                          1/1     Running   0               6m29s
   kube-system       metrics-server-7c47dbfd57-dkn9g           2/2     Running   0               4m27s
   kube-system       metrics-server-7c47dbfd57-fsncp           2/2     Running   0               4m27s
   tigera-operator   tigera-operator-7fc999cf55-jtjtf          1/1     Running   0               7m16s
   ```
2. Afaik the pods don't have an external IP. You want to access the pod from outside, so I've added the LB. [Useful link](https://go.microsoft.com/fwlink/?linkid=873116) on networking.
3. You'll have to choose ports. For the external and internal ingress. 
4. Now, we can start adding the pods and services we need.

## Enable Azure Container registry
1. Create an ACR and attach to cluster using:
   ```bash
   az aks update -n executeCodeCluster -g executeCodeResourceGroup --attach-acr executecodecontainerregistry
   ```
2. 

### Random Observations
1. I was hoping to automate the above process.
2. Fairly straightforward with all the options through th UI.
3. The az cli keeps running into an issue, and I'm unable to resolve it:
   ```bash
   Values of identifierUris property must use a verified domain of the organization or its subdomain:
   ```
