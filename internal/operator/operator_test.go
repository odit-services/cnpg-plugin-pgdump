package operator

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"testing"
	"time"

	cnpgv1 "github.com/cloudnative-pg/api/pkg/api/v1"
	cnpgoperator "github.com/cloudnative-pg/cnpg-i/pkg/operator"
	"github.com/odit-services/cnpg-plugin-pgdump/internal/config"
	"github.com/odit-services/cnpg-plugin-pgdump/internal/rbac"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/dynamic"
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

func TestSetStatusInClusterFindsNewestBeyondFirstPage(t *testing.T) {
	// 210 older backups plus one newest: a single List page (Limit 200)
	// must not hide the newest backup.
	var objs []runtime.Object
	for i := 0; i < 210; i++ {
		objs = append(objs, backup(
			fmt.Sprintf("old-%03d", i), "db", config.PluginName,
			"completed", "2026-11-01T02:00:00Z", "1"))
	}
	objs = append(objs, backup("zzz-newest", "db", config.PluginName, "completed", "2026-11-02T02:00:00Z", "99"))
	client := dynamicfake.NewSimpleDynamicClientWithCustomListKinds(runtime.NewScheme(),
		map[schema.GroupVersionResource]string{backupsResource: "BackupList"},
		objs...,
	)
	// The fake dynamic client ignores Limit and returns everything at once,
	// so enforce API-server-style pagination explicitly.
	server := New(nil, pagedDynamic{Interface: client})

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
	if status["backup_id"] != "zzz-newest-id" || status["last_backup_size"] != float64(99) {
		t.Fatalf("status %v, want zzz-newest-id with size 99", status)
	}
}

// pagedDynamic wraps a dynamic client and enforces Limit/Continue pagination
// like the API server does.
type pagedDynamic struct {
	dynamic.Interface
}

func (p pagedDynamic) Resource(resource schema.GroupVersionResource) dynamic.NamespaceableResourceInterface {
	return pagedNamespaceable{NamespaceableResourceInterface: p.Interface.Resource(resource)}
}

type pagedNamespaceable struct {
	dynamic.NamespaceableResourceInterface
}

func (p pagedNamespaceable) Namespace(ns string) dynamic.ResourceInterface {
	return pagedResource{ResourceInterface: p.NamespaceableResourceInterface.Namespace(ns)}
}

type pagedResource struct {
	dynamic.ResourceInterface
}

func (p pagedResource) List(ctx context.Context, opts metav1.ListOptions) (*unstructured.UnstructuredList, error) {
	full, err := p.ResourceInterface.List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	offset := 0
	if opts.Continue != "" {
		if parsed, err := strconv.Atoi(opts.Continue); err == nil && parsed >= 0 {
			offset = parsed
		}
	}
	if offset > len(full.Items) {
		offset = len(full.Items)
	}
	end := len(full.Items)
	if opts.Limit > 0 && offset+int(opts.Limit) < end {
		end = offset + int(opts.Limit)
	}
	paged := &unstructured.UnstructuredList{Items: full.Items[offset:end]}
	if end < len(full.Items) {
		paged.SetContinue(strconv.Itoa(end))
	}
	return paged, nil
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

func TestSetStatusInClusterFailedKeepsLastSuccessfulBackup(t *testing.T) {
	good := backup("good", "db", config.PluginName, "completed", "2026-11-01T02:00:00Z", "42")
	bad := backup("bad", "db", config.PluginName, "failed", "2026-11-02T02:00:00Z", "0")
	if err := unstructured.SetNestedField(bad.Object, "pg_dump failed", "status", "error"); err != nil {
		t.Fatal(err)
	}
	client := dynamicfake.NewSimpleDynamicClientWithCustomListKinds(runtime.NewScheme(),
		map[schema.GroupVersionResource]string{backupsResource: "BackupList"},
		good, bad,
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
	// The failed attempt is reported, but sizes still come from the last success.
	if status["backup_id"] != "bad-id" {
		t.Fatalf("backup_id %v, want bad-id", status["backup_id"])
	}
	if status["error_message"] != "pg_dump failed" {
		t.Fatalf("error_message %v", status["error_message"])
	}
	if status["last_backup_size"] != float64(42) {
		t.Fatalf("last_backup_size %v, want 42 from the completed backup", status["last_backup_size"])
	}
	gotTs, err := time.Parse(time.RFC3339, status["last_successful_backup"].(string))
	if err != nil {
		t.Fatalf("last_successful_backup %v: %v", status["last_successful_backup"], err)
	}
	if wantTs := time.Date(2026, 11, 1, 2, 0, 0, 0, time.UTC); !gotTs.Equal(wantTs) {
		t.Fatalf("last_successful_backup %v, want the completed backup timestamp %v", gotTs, wantTs)
	}
}

func TestSetStatusInClusterFailedWithoutCompletedOmitsSizes(t *testing.T) {
	bad := backup("bad", "db", config.PluginName, "failed", "2026-11-02T02:00:00Z", "0")
	if err := unstructured.SetNestedField(bad.Object, "pg_dump failed", "status", "error"); err != nil {
		t.Fatal(err)
	}
	client := dynamicfake.NewSimpleDynamicClientWithCustomListKinds(runtime.NewScheme(),
		map[schema.GroupVersionResource]string{backupsResource: "BackupList"},
		bad,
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
	if status["backup_id"] != "bad-id" {
		t.Fatalf("backup_id %v, want bad-id", status["backup_id"])
	}
	if status["error_message"] != "pg_dump failed" {
		t.Fatalf("error_message %v", status["error_message"])
	}
	for _, key := range []string{"last_backup_size", "last_successful_backup", "databases_backed_up", "objects"} {
		if _, ok := status[key]; ok {
			t.Fatalf("status[%q] = %v, want absent without a completed backup", key, status[key])
		}
	}
}

func TestSetStatusInClusterFailedWithoutBackupIDReportsError(t *testing.T) {
	// Real sidecar failures carry no backupId (CNPG sets it on success):
	// the error must still reach the Cluster status.
	bad := backup("bad", "db", config.PluginName, "failed", "2026-11-02T02:00:00Z", "0")
	unstructured.RemoveNestedField(bad.Object, "status", "backupId")
	if err := unstructured.SetNestedField(bad.Object, "pg_dump failed", "status", "error"); err != nil {
		t.Fatal(err)
	}
	client := dynamicfake.NewSimpleDynamicClientWithCustomListKinds(runtime.NewScheme(),
		map[schema.GroupVersionResource]string{backupsResource: "BackupList"},
		bad,
	)
	server := New(nil, client)

	response, err := server.SetStatusInCluster(context.Background(), &cnpgoperator.SetStatusInClusterRequest{
		Cluster: []byte(`{"metadata":{"name":"db","namespace":"app"}}`),
	})
	if err != nil {
		t.Fatal(err)
	}
	if response.GetJsonStatus() == nil {
		t.Fatal("want status update with the error, got none")
	}
	var status map[string]any
	if err := json.Unmarshal(response.GetJsonStatus(), &status); err != nil {
		t.Fatal(err)
	}
	if status["error_message"] != "pg_dump failed" {
		t.Fatalf("error_message %v", status["error_message"])
	}
	if _, ok := status["backup_id"]; ok {
		t.Fatalf("backup_id %v, want absent without backupId", status["backup_id"])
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

func TestLatestBackupsTerminatesOnRepeatedContinue(t *testing.T) {
	// A misbehaving API server repeating the same Continue token must not
	// hang status updates: pagination is bounded.
	server := New(nil, stuckDynamic{Interface: dynamicfake.NewSimpleDynamicClient(runtime.NewScheme())})
	_, _, err := server.latestBackups(context.Background(),
		cnpgv1.Cluster{ObjectMeta: metav1.ObjectMeta{Name: "db", Namespace: "app"}})
	if err == nil {
		t.Fatal("want error when pagination exceeds the page bound")
	}
}

// stuckDynamic always returns a non-empty Continue token, simulating a
// misbehaving API server.
type stuckDynamic struct {
	dynamic.Interface
}

func (s stuckDynamic) Resource(resource schema.GroupVersionResource) dynamic.NamespaceableResourceInterface {
	return stuckNamespaceable{NamespaceableResourceInterface: s.Interface.Resource(resource)}
}

type stuckNamespaceable struct {
	dynamic.NamespaceableResourceInterface
}

func (s stuckNamespaceable) Namespace(ns string) dynamic.ResourceInterface {
	return stuckResource{ResourceInterface: s.NamespaceableResourceInterface.Namespace(ns)}
}

type stuckResource struct {
	dynamic.ResourceInterface
}

func (s stuckResource) List(ctx context.Context, opts metav1.ListOptions) (*unstructured.UnstructuredList, error) {
	list := &unstructured.UnstructuredList{}
	list.SetContinue("stuck")
	return list, nil
}
