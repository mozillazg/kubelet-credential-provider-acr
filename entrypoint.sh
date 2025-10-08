#!/usr/bin/env bash

set -xe

cp /app/kubelet-credential-provider-acr /host/usr/local/bin/kubelet-credential-provider-acr
chmod +x /host/usr/local/bin/kubelet-credential-provider-acr

cat <<EOF | tee /host/etc/kubernetes/kubelet-credential-provider-config.yaml
apiVersion: kubelet.config.k8s.io/v1
kind: CredentialProviderConfig
providers:
  - name: kubelet-credential-provider-acr
    matchImages:
      - "*.*.cr.aliyuncs.com"
    defaultCacheDuration: "30m"
    apiVersion: credentialprovider.kubelet.k8s.io/v1
EOF
if [ "${AUTH_TYPE}" == "ServiceAccount" ]; then
cat <<EOF | tee -a /host/etc/kubernetes/kubelet-credential-provider-config.yaml
    args:
      # optional, you can also set it via service account annotation
      - --oidc-provider-arn=${OIDC_PROVIDER_ARN}
      # optional, you can also set it via service account annotation
      - --role-arn=${ROLE_ARN}
    tokenAttributes:
      serviceAccountTokenAudience: "sts.aliyuncs.com"
      cacheType: "ServiceAccount"
      requireServiceAccount: true
      optionalServiceAccountAnnotationKeys:
        - "pod-identity.alibabacloud.com/role-arn"
        - "pod-identity.alibabacloud.com/oidc-provider-arn"
EOF
fi

chmod 600 /host/etc/kubernetes/kubelet-credential-provider-config.yaml

cat <<EOF | tee /host/etc/kubernetes/kubelet-customized-args.conf
KUBELET_CUSTOMIZED_ARGS="--image-credential-provider-config=/etc/kubernetes/kubelet-credential-provider-config.yaml --image-credential-provider-bin-dir=/usr/local/bin"
EOF

if [ "${AUTH_TYPE}" == "ServiceAccount" ]; then
  CONFIG_PATH="/host/var/lib/kubelet/ack-managed-config.yaml"
  if ! grep 'KubeletServiceAccountTokenForCredentialProviders' ${CONFIG_PATH}; then
    sed -i '/featureGates:/a\    KubeletServiceAccountTokenForCredentialProviders: true' ${CONFIG_PATH}
  fi
fi

nsenter -t 1 -a bash -c 'systemctl daemon-reload'
nsenter -t 1 -a bash -c 'systemctl restart kubelet'
nsenter -t 1 -a bash -c 'systemctl status kubelet'

sleep infinity
