package main

import (
	"context"
	"flag"
	"github.com/mozillazg/kubelet-credential-provider-acr/internal"
	"github.com/sirupsen/logrus"
	"os"
	"os/signal"
	"syscall"
)

type Options struct {
	RoleArn     string
	OidcArn     string
	Region      string
	StsEndpoint string
}

var opts Options

func setupFlags() {
	flag.StringVar(&opts.RoleArn, "role-arn", "", "The ARN of the RAM role to assume.")
	flag.StringVar(&opts.OidcArn, "oidc-provider-arn", "", "The ARN of the OIDC provider.")
	flag.StringVar(&opts.Region, "region", "", "The region to use.")
	flag.StringVar(&opts.StsEndpoint, "sts-endpoint", "", "The STS endpoint to use.")
	flag.Parse()
}

func main() {
	setupFlags()
	logger := logrus.StandardLogger()
	logger.SetFormatter(&logrus.TextFormatter{
		FullTimestamp: true,
	})
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	plugin := internal.NewExecPlugin().
		WithRoleArn(opts.RoleArn).
		WithOIDCProviderArn(opts.OidcArn).
		WithRegion(opts.Region).
		WithSTSEndpoint(opts.StsEndpoint).
		WithLogger(logger)

	if err := plugin.Initialize(ctx); err != nil {
		logger.Fatalf("error: %v", err)
	}

	go func() {
		defer stop()
		if err := plugin.Provide(ctx, os.Stdin, os.Stdout); err != nil {
			logger.Fatalf("error: %v", err)
		}
	}()
	<-ctx.Done()
}
