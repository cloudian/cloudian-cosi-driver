package test

import (
	"bytes"
	"errors"
	"io"
	"os/exec"
	"testing"

	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

func TestHelmReleaseNamespace(t *testing.T) {
	helm, err := exec.LookPath("helm")
	if err != nil {
		t.Skip("Helm is required")
	}

	for _, namespace := range []string{"default", "cosi-system"} {
		t.Run(namespace, func(t *testing.T) {
			output, err := exec.Command(helm, "template", "cloudian", "../helm/cosi-driver", "--namespace", namespace).CombinedOutput()
			require.NoError(t, err, "%s", output)

			decoder := yaml.NewDecoder(bytes.NewReader(output))
			seen := map[string]bool{}
			for {
				var resource struct {
					Kind     string `yaml:"kind"`
					Metadata struct {
						Namespace string `yaml:"namespace"`
					} `yaml:"metadata"`
					Subjects []struct {
						Name      string `yaml:"name"`
						Namespace string `yaml:"namespace"`
					} `yaml:"subjects"`
					Spec struct {
						Template struct {
							Spec struct {
								ServiceAccountName string `yaml:"serviceAccountName"`
								Containers         []struct {
									Name string   `yaml:"name"`
									Args []string `yaml:"args"`
								} `yaml:"containers"`
							} `yaml:"spec"`
						} `yaml:"template"`
					} `yaml:"spec"`
				}
				err := decoder.Decode(&resource)
				if errors.Is(err, io.EOF) {
					break
				}
				require.NoError(t, err)
				seen[resource.Kind] = true
				switch resource.Kind {
				case "ServiceAccount", "Secret", "Deployment", "Role", "RoleBinding":
					require.Equal(t, namespace, resource.Metadata.Namespace)
				}
				switch resource.Kind {
				case "ClusterRoleBinding", "RoleBinding":
					require.Len(t, resource.Subjects, 1)
					require.Equal(t, "objectstorage-provisioner-sa", resource.Subjects[0].Name)
					require.Equal(t, namespace, resource.Subjects[0].Namespace)
				case "Deployment":
					pod := resource.Spec.Template.Spec
					require.Equal(t, "objectstorage-provisioner-sa", pod.ServiceAccountName)
					require.Len(t, pod.Containers, 2)
					require.Equal(t, "objectstorage-driver-sidecar", pod.Containers[1].Name)
					require.Contains(t, pod.Containers[1].Args, "--debug=false")
				}
			}
			for _, kind := range []string{"ServiceAccount", "Secret", "Deployment", "ClusterRole", "ClusterRoleBinding", "Role", "RoleBinding"} {
				require.True(t, seen[kind], "%s was not rendered", kind)
			}
		})
	}
}
