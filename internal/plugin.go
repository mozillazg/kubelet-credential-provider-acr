package internal

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/AliyunContainerService/ack-ram-tool/pkg/credentials/provider"
	"github.com/AliyunContainerService/ack-ram-tool/pkg/ecsmetadata"
	"github.com/aliyun/credentials-go/credentials"
	"github.com/mozillazg/docker-credential-acr-helper/pkg/acr"
	"github.com/sirupsen/logrus"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	v1 "k8s.io/kubelet/pkg/apis/credentialprovider/v1"
)

type ExecPlugin struct {
	logger      *logrus.Logger
	region      string
	stsEndpoint string
	roleArn     string
	oidcArn     string
}

const (
	annotationKeyRoleArn = "pod-identity.alibabacloud.com/role-arn"
	annotationKeyOidcArn = "pod-identity.alibabacloud.com/oidc-provider-arn"
)

func NewExecPlugin() *ExecPlugin {
	return &ExecPlugin{
		logger: logrus.StandardLogger(),
	}
}

func (e *ExecPlugin) Initialize(ctx context.Context) error {
	if e.region == "" {
		region, err := getRegion(ctx, time.Second*5)
		if err != nil {
			e.logger.Errorf("error getting region: %v", err)
		}
		e.region = region
	}
	if e.stsEndpoint == "" {
		e.stsEndpoint = provider.GetSTSEndpoint(e.region, true)
		e.logger.Infof("detected region: %s, sts endpoint: %s", e.region, e.stsEndpoint)
	}
	return nil
}

func (e *ExecPlugin) Provide(ctx context.Context, input io.Reader, output io.Writer) error {
	var req *v1.CredentialProviderRequest
	if err := json.NewDecoder(input).Decode(&req); err != nil {
		return err
	}

	if len(req.Image) == 0 {
		return errors.New("image is empty")
	}
	e.logger.Infof("get credentials for image %q", req.Image)
	resp, err := e.getCredentials(req)
	if err != nil {
		return err
	}

	writer := bufio.NewWriter(output)
	defer writer.Flush()
	if err := json.NewEncoder(writer).Encode(resp); err != nil {
		return err
	}
	return nil
}

func (e *ExecPlugin) getCredentials(req *v1.CredentialProviderRequest) (*v1.CredentialProviderResponse, error) {
	var ramCred credentials.Credential
	var err error
	switch {
	case len(req.ServiceAccountToken) > 0:
		// TODO: remove it
		// use token file instead of token string
		tmpFile, err := newTempFile(req.ServiceAccountToken)
		if err != nil {
			return nil, fmt.Errorf("create temp file for service account token failed: %w", err)
		}
		defer os.Remove(tmpFile.Name())
		ramCred, err = e.getRamCredWithServiceAccountToken(req.Image, tmpFile.Name(), req.ServiceAccountAnnotations)
	default:
		ramCred, err = e.getRamCredWithoutServiceAccountToken(req.Image)
	}
	if err != nil {
		return nil, fmt.Errorf("get ram credentials failed: %w", err)
	}
	client, err := acr.NewClient(ramCred)
	if err != nil {
		return nil, fmt.Errorf("create acr client failed: %w", err)
	}

	cred, err := client.GetCredentials(req.Image, e.logger)
	if err != nil {
		return nil, fmt.Errorf("get acr credentials failed: %w", err)
	}

	resp := buildCredentialProviderResponse(*cred)
	return &resp, nil
}

func (e *ExecPlugin) getRamCredWithServiceAccountToken(
	image, token string, annotations map[string]string) (credentials.Credential, error) {
	roleArn := e.roleArn
	oidcArn := e.oidcArn
	if roleArn == "" {
		roleArn = os.Getenv(credentials.ENVRoleArn)
	}
	if oidcArn == "" {
		oidcArn = os.Getenv(credentials.ENVOIDCProviderArn)
	}
	if len(annotations) == 0 && (roleArn == "" || oidcArn == "") {
		return nil, errors.New("no annotations found and no env set")
	}
	if val, ok := annotations[annotationKeyRoleArn]; ok {
		roleArn = val
	}
	if val, ok := annotations[annotationKeyOidcArn]; ok {
		oidcArn = val
	}
	if roleArn == "" || oidcArn == "" {
		return nil, fmt.Errorf("role arn or oidc provider arn is empty: roleArn=%q, oidcArn=%q", roleArn, oidcArn)
	}

	cred := provider.NewCredentialForV2SDK(provider.NewOIDCProvider(provider.OIDCProviderOptions{
		STSEndpoint:     e.stsEndpoint,
		SessionName:     "kubelet-credential-provider-acr",
		RoleArn:         roleArn,
		OIDCProviderArn: oidcArn,
		OIDCTokenFile:   token,
	}), provider.CredentialForV2SDKOptions{})
	return cred, nil
}

func (e *ExecPlugin) getRamCredWithoutServiceAccountToken(image string) (credentials.Credential, error) {
	return nil, nil
}

func (e *ExecPlugin) WithLogger(logger *logrus.Logger) *ExecPlugin {
	e.logger = logger
	return e
}

func (e *ExecPlugin) WithRoleArn(roleArn string) *ExecPlugin {
	e.roleArn = roleArn
	return e
}

func (e *ExecPlugin) WithOIDCProviderArn(oidcArn string) *ExecPlugin {
	e.oidcArn = oidcArn
	return e
}

func (e *ExecPlugin) WithSTSEndpoint(stsEndpoint string) *ExecPlugin {
	e.stsEndpoint = stsEndpoint
	return e
}

func (e *ExecPlugin) WithRegion(region string) *ExecPlugin {
	e.region = region
	return e
}

func buildCredentialProviderResponse(cred acr.Credentials) v1.CredentialProviderResponse {
	return v1.CredentialProviderResponse{
		TypeMeta: metav1.TypeMeta{
			Kind:       "CredentialProviderResponse",
			APIVersion: "credentialprovider.kubelet.k8s.io/v1",
		},
		CacheKeyType:  v1.RegistryPluginCacheKeyType,
		CacheDuration: getCacheDuration(cred.ExpireTime),
		Auth: map[string]v1.AuthConfig{
			cred.Domain: {
				Username: cred.UserName,
				Password: cred.Password,
			},
		},
	}
}

func getCacheDuration(expireTime time.Time) *metav1.Duration {
	var duration time.Duration
	if !expireTime.IsZero() {
		duration = time.Duration(float64(time.Until(expireTime)) * 0.7)
	}
	if duration > time.Minute {
		return &metav1.Duration{Duration: duration}
	}
	return nil
}

func getRegion(parentCtx context.Context, timeout time.Duration) (string, error) {
	ctx, cancel := context.WithTimeout(parentCtx, timeout)
	defer cancel()
	return ecsmetadata.DefaultClient.GetRegionId(ctx)
}

// TODO: remove this function when provider support token string
func newTempFile(content string) (*os.File, error) {
	tmpFile, err := os.CreateTemp("", "kubelet-credential-provider-acr-")
	if err != nil {
		return nil, err
	}
	if _, err := tmpFile.WriteString(content); err != nil {
		tmpFile.Close()
		os.Remove(tmpFile.Name())
		return nil, err
	}
	if err := tmpFile.Close(); err != nil {
		os.Remove(tmpFile.Name())
		return nil, err
	}
	return tmpFile, nil
}
