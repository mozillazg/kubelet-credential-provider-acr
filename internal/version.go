package internal

import (
	"fmt"
	"runtime"

	"github.com/AliyunContainerService/ack-ram-tool/pkg/credentials/provider"
	"github.com/mozillazg/docker-credential-acr-helper/pkg/acr"
)

var (
	version = "dev"  // set by build flag -X internal.version=...
	commit  = "none" // set by build flag -X internal.commit=...
)

func init() {
	acr.UserAgent = userAgent()
	provider.UserAgent = acr.UserAgent
}

func userAgent() string {
	return fmt.Sprintf("%s/%s (%s/%s) %s",
		"kubelet-credential-provider-acr", version,
		runtime.GOOS, runtime.GOARCH, commit)
}
