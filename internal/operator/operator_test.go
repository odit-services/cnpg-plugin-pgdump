package operator

import (
	"context"
	"encoding/json"
	"testing"

	cnpgv1 "github.com/cloudnative-pg/api/pkg/api/v1"
	cnpgoperator "github.com/cloudnative-pg/cnpg-i/pkg/operator"
	"github.com/odit-services/cnpg-plugin-pgdump/internal/config"
	"github.com/odit-services/cnpg-plugin-pgdump/internal/rbac"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	dynamicfake "k8s.io/client-go/dynamic/fake"
	kubefake "k8s.io/client-go/kubernetes/fake"
)

func TestSetStatusInClusterUsesLatestFinishedBackup(t *testing.T) {
	client := dynamicfake.NewSimpleDynamicClientWithCustomListKinds(runtime.NewScheme(),
		map[schema.GroupVersionResource]string{backupsResource: "BackupList"},
		backup("old", "db", config.PluginName, "failed", "2026-11-01T02:00:00Z", "1"),
		backup("new", "db", config.PluginName, "completed", "2026-11-02T02:00:00Z", "42"),
		backup("other-plugin", "db", "barman-cloud.cloudnative-pg.io", "completed", "2026-11-03T02:00:00Z", "7"),
		backup("other-cluster", "db2", config.PluginName, "completed", "2026-11-03T02:00:00Z", "7"),
	)
	server := New(nil, client)

	response, err := server.SetStatusInCluster(context.Background(), &cnpgoperator.SetStatusInClusterRequest{
		Cluster: []byte(`{"metadata":{"name":"db","namespace":"app"}}`),
	})
	if err != nil {
		t.Fatal(err)
	}
	var status map[string]any
	if err := json.Unmarshal(response.GetJsonStatus(), &status); err != nil {
		t.Fatal(err)
	}
	if status["backup_id"] != "new-id" || status["last_backup_size"] != float64(42) {
		t.Fatalf("status %v", status)
	}
}

func backup(name, cluster, plugin, phase, stoppedAt, size string) *unstructured.Unstructured {
	return &unstructured.Unstructured{Object: map[string]any{
		"apiVersion": "postgresql.cnpg.io/v1",
		"kind":       "Backup",
		"metadata":   map[string]any{"namespace": "app", "name": name},
		"spec": map[string]any{
			"cluster":             map[string]any{"name": cluster},
			"method":              "plugin",
			"pluginConfiguration": map[string]any{"name": plugin},
		},
		"status": map[string]any{
			"phase":          phase,
			"backupId":       name + "-id",
			"stoppedAt":      stoppedAt,
			"pluginMetadata": map[string]any{"size": size, "databases": "app"},
		},
	}}
}

func TestValidateClusterRejectsInvalidSidecarResources(t *testing.T) {
	server := New(nil, nil)
	definition := []byte(`{"spec":{"plugins":[{"name":"` + config.PluginName +
		`","parameters":{"sidecar_memory_limit":"lots"}}]}}`)
	result, err := server.ValidateClusterCreate(context.Background(),
		&cnpgoperator.OperatorValidateClusterCreateRequest{Definition: definition})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.GetValidationErrors()) != 1 || result.GetValidationErrors()[0].GetValue() != "lots" {
		t.Fatalf("validation errors %v", result.GetValidationErrors())
	}
}

func TestDeregisterDeletesSecretAccess(t *testing.T) {
	ctx := context.Background()
	kube := kubefake.NewSimpleClientset()
	cluster := cnpgv1.Cluster{ObjectMeta: metav1.ObjectMeta{Name: "db", Namespace: "app", UID: "uid-1"}}
	if err := rbac.EnsureSecretAccess(ctx, kube, cluster, []string{"s3"}); err != nil {
		t.Fatal(err)
	}
	definition, err := json.Marshal(cluster)
	if err != nil {
		t.Fatal(err)
	}

	server := New(kube, nil)
	for i := 0; i < 2; i++ { // second call: already deleted, still no error
		if _, err := server.Deregister(ctx, &cnpgoperator.DeregisterRequest{Definition: definition}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := kube.RbacV1().Roles("app").Get(ctx, "db-pgdump-backup", metav1.GetOptions{}); !apierrors.IsNotFound(err) {
		t.Fatalf("role should be deleted, got %v", err)
	}
	if _, err := kube.RbacV1().RoleBindings("app").Get(
		ctx, "db-pgdump-backup", metav1.GetOptions{},
	); !apierrors.IsNotFound(err) {
		t.Fatalf("binding should be deleted, got %v", err)
	}
}

func TestSetStatusInClusterBreaksTimestampTiesByName(t *testing.T) {
	client := dynamicfake.NewSimpleDynamicClientWithCustomListKinds(runtime.NewScheme(),
		map[schema.GroupVersionResource]string{backupsResource: "BackupList"},
		backup("aaa", "db", config.PluginName, "completed", "2026-11-02T02:00:00Z", "1"),
		backup("zzz", "db", config.PluginName, "completed", "2026-11-02T02:00:00Z", "2"),
	)
	server := New(nil, client)

	response, err := server.SetStatusInCluster(context.Background(), &cnpgoperator.SetStatusInClusterRequest{
		Cluster: []byte(`{"metadata":{"name":"db","namespace":"app"}}`),
	})
	if err != nil {
		t.Fatal(err)
	}
	var status map[string]any
	if err := json.Unmarshal(response.GetJsonStatus(), &status); err != nil {
		t.Fatal(err)
	}
	if status["backup_id"] != "zzz-id" {
		t.Fatalf("backup_id %v, want zzz-id (tiebreak by name)", status["backup_id"])
	}
}

func TestValidateClusterReportsAllInvalidResources(t *testing.T) {
	server := New(nil, nil)
	definition := []byte(`{"spec":{"plugins":[{"name":"` + config.PluginName +
		`","parameters":{"sidecar_memory_limit":"lots","sidecar_cpu_limit":"lots"}}]}}`)
	result, err := server.ValidateClusterCreate(context.Background(),
		&cnpgoperator.OperatorValidateClusterCreateRequest{Definition: definition})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.GetValidationErrors()) != 2 {
		t.Fatalf("validation errors %v, want 2", result.GetValidationErrors())
	}
}
