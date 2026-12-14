// SPDX-FileCopyrightText: Contributors to the IronCore project
// SPDX-License-Identifier: Apache-2.0

package config

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/ironcore-dev/ironcore/utils/client/config"
	. "github.com/onsi/gomega"
)

func TestUsesInClusterConfig(t *testing.T) {
	tests := []struct {
		name string
		opts config.GetConfigOptions
		want bool
	}{
		{name: "no kubeconfig source set", opts: config.GetConfigOptions{}, want: true},
		{name: "only non-source options set", opts: config.GetConfigOptions{QPS: 10, Burst: 20, Context: "ctx"}, want: true},
		{name: "kubeconfig set", opts: config.GetConfigOptions{Kubeconfig: "/path"}, want: false},
		{name: "kubeconfig secret set", opts: config.GetConfigOptions{KubeconfigSecretName: "secret"}, want: false},
		{name: "bootstrap kubeconfig set", opts: config.GetConfigOptions{BootstrapKubeconfig: "/path"}, want: false},
		{name: "rotate certificates set", opts: config.GetConfigOptions{RotateCertificates: true}, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := NewWithT(t)
			g.Expect(UsesInClusterConfig(&tt.opts)).To(Equal(tt.want))
		})
	}
}

// TestGetConfigFallsBackToDefaultConfig pins the upstream contract the in-cluster mode relies on:
// with no kubeconfig source configured, GetConfig loads the default config (in-cluster service
// account, or $KUBECONFIG out of cluster) and returns no rotation controller.
func TestGetConfigFallsBackToDefaultConfig(t *testing.T) {
	g := NewWithT(t)

	kubeconfig := filepath.Join(t.TempDir(), "kubeconfig")
	g.Expect(os.WriteFile(kubeconfig, []byte(`apiVersion: v1
kind: Config
clusters:
- name: c
  cluster:
    server: https://ironcore.example:6443
users:
- name: u
  user:
    token: sa-token
contexts:
- name: c
  context:
    cluster: c
    user: u
current-context: c
`), 0o600)).To(Succeed())
	t.Setenv("KUBECONFIG", kubeconfig)

	cfg, ctrl, err := GetConfig(context.Background(), &config.GetConfigOptions{})
	g.Expect(err).NotTo(HaveOccurred())
	g.Expect(ctrl).To(BeNil())
	g.Expect(cfg.Host).To(Equal("https://ironcore.example:6443"))
	g.Expect(cfg.BearerToken).To(Equal("sa-token"))
}
