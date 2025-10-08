# kubelet-credential-provider-acr

A [kubelet image credential provider](https://kubernetes.io/docs/tasks/administer-cluster/kubelet-credential-provider/) 
for Alibaba Cloud Container Registry(ACR).

**Status: Experimental. For testing only; it may break your cluster.**

## Installation

1. Download the latest release from the [Releases](https://github.com/mozillazg/kubelet-credential-provider-acr/releases) page.
2. Unpack the downloaded archive, and copy the `kubelet-credential-provider-acr` binary to a directory on the cluster nodes, such as `/usr/local/bin`.

## Usage

In order to use this provider, the kubelet expects two flags to be set:

* `--image-credential-provider-config` - the path to the credential provider plugin config file, 
  such as `/etc/kubernetes/kubelet-credential-provider-config.yaml`.
* `--image-credential-provider-bin-dir` - the path to the directory where credential provider plugin binaries are located,
  such as `/usr/local/bin`.

There are multiple ways to configure the provider retrieve credentials for ACR.

### Using ECS Instance RAM Role

You can configure the provider to use the RAM Role associated with the ECS instance where the kubelet is running.

1. Ensure the RAM Role has the required permissions (see below).
2. Create a config file like `/etc/kubernetes/kubelet-credential-provider-config.yaml` with the following content:

```yaml
apiVersion: kubelet.config.k8s.io/v1
kind: CredentialProviderConfig
providers:
  - name: kubelet-credential-provider-acr
    matchImages:
      - "*.*.cr.aliyuncs.com"
    defaultCacheDuration: "30m"
    apiVersion: credentialprovider.kubelet.k8s.io/v1
```

3. Restart the kubelet to pick up the new configuration.


### Using Service Account Token

You can also configure the provider to use 
[RAM Roles for Service Accounts (RRSA) OIDC Token](https://www.alibabacloud.com/help/en/container-service-for-kubernetes/latest/use-rrsa-to-enforce-access-control).

1. Enable RRSA for your cluster and create a RAM Role with the required permissions (see below).
2. Ensure the trust policy of RAM Role allows the OIDC provider of your cluster to assume this role. Here is an example trust policy:

```json
{
  "Version": "1",
  "Statement": [
    {
      "Effect": "Allow",
      "Principal": {
        "Federated": "<oidc_provider_arn>"  // replace with your OIDC provider ARN
      },
      "Action": "sts:AssumeRole",
      "Condition": {
        "StringEquals": {
          "oidc:iss": [
            "<oidc_issuer_url>"   // replace with your OIDC issuer URL
          ],
          "oidc:aud": [
            "sts.aliyuncs.com"
          ]
        },
        "StringLike": {
          "oidc:sub": [
            "system:serviceaccount:*:*" // you can restrict it to a specific namespace and service account name
          ]
        }
      }
    }
  ]
}
```

3. Create a config file like `/etc/kubernetes/kubelet-credential-provider-config.yaml` with the following content:

```yaml
apiVersion: kubelet.config.k8s.io/v1
kind: CredentialProviderConfig
providers:
  - name: kubelet-credential-provider-acr
    matchImages:
      - "*.*.cr.aliyuncs.com"
    defaultCacheDuration: "30m"
    apiVersion: credentialprovider.kubelet.k8s.io/v1
    args:
      # optional, you can also set it via service account annotation
      - --oidc-provider-arn=acs:ram::1***:oidc-provider/ack-rrsa-c***
      # optional, you can also set it via service account annotation
      - --role-arn=acs:ram::1***:role/r-***  
    tokenAttributes:
      serviceAccountTokenAudience: "sts.aliyuncs.com"
      cacheType: "ServiceAccount"
      requireServiceAccount: true
      optionalServiceAccountAnnotationKeys:
        - "pod-identity.alibabacloud.com/role-arn"
        - "pod-identity.alibabacloud.com/oidc-provider-arn"
```
4. Ensure the `KubeletServiceAccountTokenForCredentialProviders` feature gate is enabled on the kubelet.
5. Restart the kubelet to pick up the new configuration.
6. Apply the RBAC permissions from rbac.yaml to allow the kubelet to request service account tokens with restrict token audiences.

```
kubectl apply -f rbac.yaml
```


## RAM Permissions

The RAM role used to access ACR must have the following permissions:

```
"cr:GetAuthorizationToken",
"cr:PullRepository",
"cr:ListInstance"
```

