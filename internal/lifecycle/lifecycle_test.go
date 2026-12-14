package lifecycle

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	cnpgv1 "github.com/cloudnative-pg/api/pkg/api/v1"
	cnpglifecycle "github.com/cloudnative-pg/cnpg-i/pkg/lifecycle"
	"github.com/odit-services/cnpg-plugin-pgdump/internal/config"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestInjectSidecar(t *testing.T) {
	spec := corev1.PodSpec{Containers: []corev1.Container{{Name: "postgres"}}}
	appConfig := config.Config{SidecarImage: "plugin:test"}

	for range 2 { // idempotent
		if err := InjectSidecar(context.Background(), &spec, cnpgv1.Cluster{}, appConfig); err != nil {
			t.Fatal(err)
		}
	}

	if len(spec.InitContainers) != 1 {
		t.Fatalf("init containers %v", spec.InitContainers)
	}
	sidecar := spec.InitContainers[0]
	if sidecar.Name != SidecarName || sidecar.Image != "plugin:test" || sidecar.Args[0] != "instance" {
		t.Fatalf("sidecar %#v", sidecar)
	}
	if sidecar.RestartPolicy == nil || *sidecar.RestartPolicy != corev1.ContainerRestartPolicyAlways {
		t.Fatal("sidecar is not a native sidecar")
	}
	if len(spec.Volumes) != 3 || spec.Volumes[0].Name != pluginsVolumeName ||
		spec.Volumes[1].Name != workVolumeName || spec.Volumes[2].Name != kubeAPIVolumeName {
		t.Fatalf("volumes %v", spec.Volumes)
	}
	var tokenMount *corev1.VolumeMount
	for i := range sidecar.VolumeMounts {
		if sidecar.VolumeMounts[i].Name == kubeAPIVolumeName {
			tokenMount = &sidecar.VolumeMounts[i]
		}
	}
	if tokenMount == nil || tokenMount.MountPath != kubeAPIMountPath || !tokenMount.ReadOnly {
		t.Fatalf("sidecar mounts %v, want read-only %s at %s", sidecar.VolumeMounts, kubeAPIVolumeName, kubeAPIMountPath)
	}
	if mounts := spec.Containers[0].VolumeMounts; len(mounts) != 1 || mounts[0].MountPath != pluginsMountPath {
		t.Fatalf("postgres mounts %v", mounts)
	}
}

func TestInjectSidecarRequiresPostgresContainer(t *testing.T) {
	spec := corev1.PodSpec{Containers: []corev1.Container{{Name: "other"}}}
	appConfig := config.Config{SidecarImage: "plugin:test"}
	if err := InjectSidecar(context.Background(), &spec, cnpgv1.Cluster{}, appConfig); err == nil {
		t.Fatal("expected error")
	}
}

func TestInjectSidecarResources(t *testing.T) {
	spec := corev1.PodSpec{Containers: []corev1.Container{{Name: "postgres"}}}
	cluster := cnpgv1.Cluster{Spec: cnpgv1.ClusterSpec{Plugins: []cnpgv1.PluginConfiguration{{
		Name:       config.PluginName,
		Parameters: map[string]string{"sidecar_memory_limit": "512Mi", "sidecar_cpu_limit": "1"},
	}}}}
	appConfig := config.Config{
		SidecarImage:     "plugin:test",
		SidecarResources: map[string]string{"sidecar_cpu_request": "50m", "sidecar_memory_limit": "256Mi"},
	}

	if err := InjectSidecar(context.Background(), &spec, cluster, appConfig); err != nil {
		t.Fatal(err)
	}
	resources := spec.InitContainers[0].Resources
	if got := resources.Requests.Cpu().String(); got != "50m" {
		t.Fatalf("cpu request %s", got)
	}
	if got := resources.Limits.Memory().String(); got != "512Mi" { // Cluster parameter overrides the default
		t.Fatalf("memory limit %s", got)
	}
	if got := resources.Limits.Cpu().String(); got != "1" {
		t.Fatalf("cpu limit %s", got)
	}

	// an existing sidecar is replaced with the current configuration
	appConfig.SidecarImage = "plugin:new"
	if err := InjectSidecar(context.Background(), &spec, cluster, appConfig); err != nil {
		t.Fatal(err)
	}
	if len(spec.InitContainers) != 1 || spec.InitContainers[0].Image != "plugin:new" {
		t.Fatalf("init containers %v", spec.InitContainers)
	}
}

func TestSidecarResourcesRejectsInvalidQuantity(t *testing.T) {
	_, err := SidecarResources(nil, map[string]string{"sidecar_cpu_limit": "one"})
	var parameterError *ParameterError
	if !errors.As(err, &parameterError) || parameterError.Parameter != "sidecar_cpu_limit" {
		t.Fatalf("error %v", err)
	}
}

func TestSidecarResourcesRejectsNegativeQuantity(t *testing.T) {
	_, err := SidecarResources(nil, map[string]string{"sidecar_memory_request": "-1Mi"})
	var parameterError *ParameterError
	if !errors.As(err, &parameterError) || parameterError.Parameter != "sidecar_memory_request" {
		t.Fatalf("error %v, want negative quantity rejected", err)
	}
}

func TestSidecarResourcesRejectsNegativeDefault(t *testing.T) {
	resources, err := SidecarResources(map[string]string{"sidecar_memory_limit": "-1Mi"}, nil)
	var parameterError *ParameterError
	if !errors.As(err, &parameterError) || parameterError.Parameter != "sidecar_memory_limit" {
		t.Fatalf("error %v, want negative default rejected", err)
	}
	if _, ok := resources.Limits[corev1.ResourceMemory]; ok {
		t.Fatalf("negative limit must be left out, got %v", resources.Limits)
	}
}

func TestInjectSidecarIgnoresNegativeResources(t *testing.T) {
	spec := corev1.PodSpec{Containers: []corev1.Container{{Name: "postgres"}}}
	cluster := cnpgv1.Cluster{Spec: cnpgv1.ClusterSpec{Plugins: []cnpgv1.PluginConfiguration{{
		Name:       config.PluginName,
		Parameters: map[string]string{"sidecar_memory_request": "-1Mi", "sidecar_cpu_limit": "1"},
	}}}}

	if err := InjectSidecar(context.Background(), &spec, cluster, config.Config{SidecarImage: "plugin:test"}); err != nil {
		t.Fatal(err)
	}
	if _, ok := spec.InitContainers[0].Resources.Requests[corev1.ResourceMemory]; ok {
		t.Fatalf("negative request must be left out, got %v", spec.InitContainers[0].Resources.Requests)
	}
	if got := spec.InitContainers[0].Resources.Limits.Cpu().String(); got != "1" {
		t.Fatalf("cpu limit %s, want 1", got)
	}
}

func TestInjectSidecarIgnoresInvalidResources(t *testing.T) {
	spec := corev1.PodSpec{Containers: []corev1.Container{{Name: "postgres"}}}
	cluster := cnpgv1.Cluster{Spec: cnpgv1.ClusterSpec{Plugins: []cnpgv1.PluginConfiguration{{
		Name:       config.PluginName,
		Parameters: map[string]string{"sidecar_memory_limit": "lots", "sidecar_cpu_limit": "1"},
	}}}}

	if err := InjectSidecar(context.Background(), &spec, cluster, config.Config{SidecarImage: "plugin:test"}); err != nil {
		t.Fatal(err)
	}
	limits := spec.InitContainers[0].Resources.Limits
	if _, ok := limits[corev1.ResourceMemory]; ok || limits.Cpu().String() != "1" {
		t.Fatalf("limits %v", limits)
	}
}

func TestInjectSidecarRequiresImage(t *testing.T) {
	spec := corev1.PodSpec{Containers: []corev1.Container{{Name: "postgres"}}}
	if err := InjectSidecar(context.Background(), &spec, cnpgv1.Cluster{}, config.Config{}); err == nil {
		t.Fatal("expected error for empty SidecarImage")
	}
}

func lifecycleRequestForPod(
	t *testing.T, cluster cnpgv1.Cluster, pod corev1.Pod,
) *cnpglifecycle.OperatorLifecycleRequest {
	t.Helper()
	clusterJSON, err := json.Marshal(cluster)
	if err != nil {
		t.Fatal(err)
	}
	podJSON, err := json.Marshal(pod)
	if err != nil {
		t.Fatal(err)
	}
	return &cnpglifecycle.OperatorLifecycleRequest{
		ClusterDefinition: clusterJSON,
		ObjectDefinition:  podJSON,
	}
}

func pluginCluster() cnpgv1.Cluster {
	return cnpgv1.Cluster{Spec: cnpgv1.ClusterSpec{Plugins: []cnpgv1.PluginConfiguration{{
		Name: config.PluginName,
	}}}}
}

// TestLifecycleHookSkipsCompleteSidecar covers the reordered feedback case:
// the operator may feed back an already patched pod with our sidecar at any
// index, and the hook must answer with an empty patch instead of an
// index-fragile rewrite that fails to apply.
func TestLifecycleHookSkipsCompleteSidecar(t *testing.T) {
	server := New(config.Config{SidecarImage: "plugin:test"})
	pod := corev1.Pod{
		TypeMeta:   metav1.TypeMeta{Kind: "Pod", APIVersion: "v1"},
		ObjectMeta: metav1.ObjectMeta{Name: "db-1", Namespace: "app"},
		Spec: corev1.PodSpec{
			Containers: []corev1.Container{{Name: "postgres"}},
			InitContainers: []corev1.Container{
				{Name: "bootstrap-controller"},
				{Name: SidecarName, Image: "plugin:test", VolumeMounts: []corev1.VolumeMount{
					{Name: pluginsVolumeName, MountPath: pluginsMountPath},
					{Name: workVolumeName, MountPath: workMountPath},
					{Name: kubeAPIVolumeName, MountPath: kubeAPIMountPath, ReadOnly: true},
				}},
				{Name: "bootstrap-instance"},
			},
			Volumes: []corev1.Volume{
				{Name: pluginsVolumeName},
				{Name: workVolumeName},
				{Name: kubeAPIVolumeName},
			},
		},
	}
	response, err := server.LifecycleHook(context.Background(), lifecycleRequestForPod(t, pluginCluster(), pod))
	if err != nil {
		t.Fatalf("expected no error for a complete sidecar, got %v", err)
	}
	if len(response.GetJsonPatch()) != 0 {
		t.Fatalf("expected empty patch for a complete sidecar, got %s", response.GetJsonPatch())
	}
}

func TestLifecycleHookReinjectsStaleSidecar(t *testing.T) {
	server := New(config.Config{SidecarImage: "plugin:new"})
	pod := corev1.Pod{
		TypeMeta:   metav1.TypeMeta{Kind: "Pod", APIVersion: "v1"},
		ObjectMeta: metav1.ObjectMeta{Name: "db-1", Namespace: "app"},
		Spec: corev1.PodSpec{
			Containers: []corev1.Container{{Name: "postgres"}},
			InitContainers: []corev1.Container{
				{Name: "bootstrap-controller"},
				{Name: SidecarName, Image: "plugin:old", VolumeMounts: []corev1.VolumeMount{
					{Name: pluginsVolumeName, MountPath: pluginsMountPath},
					{Name: workVolumeName, MountPath: workMountPath},
				}},
				{Name: "bootstrap-instance"},
			},
			Volumes: []corev1.Volume{
				{Name: pluginsVolumeName},
				{Name: workVolumeName},
			},
		},
	}
	response, err := server.LifecycleHook(context.Background(), lifecycleRequestForPod(t, pluginCluster(), pod))
	if err != nil {
		t.Fatalf("expected no error for a stale sidecar, got %v", err)
	}
	if len(response.GetJsonPatch()) == 0 {
		t.Fatal("expected a patch replacing the stale sidecar image")
	}
}
func lifecycleRequest(t *testing.T, cluster cnpgv1.Cluster) *cnpglifecycle.OperatorLifecycleRequest {
	t.Helper()
	clusterJSON, err := json.Marshal(cluster)
	if err != nil {
		t.Fatal(err)
	}
	podJSON, err := json.Marshal(corev1.Pod{
		TypeMeta:   metav1.TypeMeta{Kind: "Pod", APIVersion: "v1"},
		ObjectMeta: metav1.ObjectMeta{Name: "db-1", Namespace: "app"},
		Spec:       corev1.PodSpec{Containers: []corev1.Container{{Name: "postgres"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	return &cnpglifecycle.OperatorLifecycleRequest{
		ClusterDefinition: clusterJSON,
		ObjectDefinition:  podJSON,
	}
}

func TestLifecycleHookSkipsClustersWithoutPlugin(t *testing.T) {
	server := New(config.Config{}) // no SidecarImage: must still not fail without the plugin
	response, err := server.LifecycleHook(context.Background(), lifecycleRequest(t, cnpgv1.Cluster{}))
	if err != nil {
		t.Fatalf("expected no error for Clusters not using the plugin, got %v", err)
	}
	if len(response.GetJsonPatch()) != 0 {
		t.Fatalf("expected no patch, got %s", response.GetJsonPatch())
	}
}

func TestLifecycleHookFailsClosedWithoutImage(t *testing.T) {
	cluster := cnpgv1.Cluster{Spec: cnpgv1.ClusterSpec{Plugins: []cnpgv1.PluginConfiguration{{
		Name: config.PluginName,
	}}}}
	server := New(config.Config{})
	if _, err := server.LifecycleHook(context.Background(), lifecycleRequest(t, cluster)); err == nil {
		t.Fatal("expected error when SIDECAR_IMAGE is not set")
	}
}

func TestSidecarResourcesRejectsRequestAboveLimit(t *testing.T) {
	resources, err := SidecarResources(nil, map[string]string{
		"sidecar_cpu_request": "2",
		"sidecar_cpu_limit":   "1",
	})
	var parameterError *ParameterError
	if !errors.As(err, &parameterError) || parameterError.Parameter != "sidecar_cpu_limit" {
		t.Fatalf("error %v, want ParameterError for sidecar_cpu_limit", err)
	}
	if got := resources.Requests.Cpu().String(); got != "2" {
		t.Fatalf("cpu request %s, want 2 (kept)", got)
	}
	if _, ok := resources.Limits[corev1.ResourceCPU]; ok {
		t.Fatalf("cpu limit %v, want dropped", resources.Limits)
	}
}

func TestSidecarResourcesEphemeral(t *testing.T) {
	resources, err := SidecarResources(
		map[string]string{"sidecar_ephemeral_request": "1Gi"},
		map[string]string{"sidecar_ephemeral_limit": "5Gi"},
	)
	if err != nil {
		t.Fatal(err)
	}
	if got := resources.Requests.StorageEphemeral().String(); got != "1Gi" {
		t.Fatalf("ephemeral request %s, want 1Gi", got)
	}
	if got := resources.Limits.StorageEphemeral().String(); got != "5Gi" {
		t.Fatalf("ephemeral limit %s, want 5Gi", got)
	}
}
