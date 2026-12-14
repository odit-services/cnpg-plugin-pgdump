// Package lifecycle injects the backup sidecar in the PostgreSQL pods of the Clusters using the plugin.
package lifecycle

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	cnpgv1 "github.com/cloudnative-pg/api/pkg/api/v1"
	"github.com/cloudnative-pg/cnpg-i-machinery/pkg/pluginhelper/decoder"
	"github.com/cloudnative-pg/cnpg-i-machinery/pkg/pluginhelper/object"
	cnpglifecycle "github.com/cloudnative-pg/cnpg-i/pkg/lifecycle"
	"github.com/cloudnative-pg/machinery/pkg/log"
	"github.com/odit-services/cnpg-plugin-pgdump/internal/config"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	"k8s.io/utils/ptr"
)

const (
	// SidecarName is the name of the injected container.
	SidecarName = "plugin-pgdump"

	pluginsVolumeName = "plugins"
	pluginsMountPath  = "/plugins"
	workVolumeName    = "pgdump-work"
	workMountPath     = "/work"

	// kubeAPIVolumeName carries a projected service account token for the
	// sidecar. The backup runner reads Secrets through the Kubernetes API,
	// so the sidecar needs the token even when the pod disables automatic
	// token mounting (CNPG 1.31+ secure defaults only mount it into the
	// instance manager and postgres containers).
	kubeAPIVolumeName = "pgdump-kube-api-access"
	kubeAPIMountPath  = "/var/run/secrets/kubernetes.io/serviceaccount"
)

type Server struct {
	cnpglifecycle.UnimplementedOperatorLifecycleServer
	appConfig config.Config
}

func New(appConfig config.Config) *Server {
	return &Server{appConfig: appConfig}
}

func (s *Server) GetCapabilities(
	context.Context,
	*cnpglifecycle.OperatorLifecycleCapabilitiesRequest,
) (*cnpglifecycle.OperatorLifecycleCapabilitiesResponse, error) {
	return &cnpglifecycle.OperatorLifecycleCapabilitiesResponse{
		LifecycleCapabilities: []*cnpglifecycle.OperatorLifecycleCapabilities{{
			Group: "",
			Kind:  "Pod",
			OperationTypes: []*cnpglifecycle.OperatorOperationType{
				{Type: cnpglifecycle.OperatorOperationType_TYPE_CREATE},
				{Type: cnpglifecycle.OperatorOperationType_TYPE_EVALUATE},
			},
		}},
	}, nil
}

func (s *Server) LifecycleHook(
	ctx context.Context, request *cnpglifecycle.OperatorLifecycleRequest,
) (*cnpglifecycle.OperatorLifecycleResponse, error) {
	logger := log.FromContext(ctx)

	kind, err := object.GetKind(request.GetObjectDefinition())
	if err != nil {
		return nil, err
	}
	if kind != "Pod" {
		return &cnpglifecycle.OperatorLifecycleResponse{}, nil
	}

	var cluster cnpgv1.Cluster
	if err := json.Unmarshal(request.GetClusterDefinition(), &cluster); err != nil {
		return nil, err
	}
	pod, err := decoder.DecodePodJSON(request.GetObjectDefinition())
	if err != nil {
		return nil, err
	}

	// Only Clusters using the plugin get the sidecar: unrelated Clusters are left alone,
	// so a misconfigured plugin image can never block their Pod creation.
	if !pluginEnabled(cluster) {
		return &cnpglifecycle.OperatorLifecycleResponse{}, nil
	}

	if s.appConfig.SidecarImage == "" {
		err := errors.New("SIDECAR_IMAGE is not set")
		logger.Error(err, "Cannot inject the backup sidecar, failing closed", "pod", pod.Name)
		return nil, fmt.Errorf("cannot inject backup sidecar for pod %s: %w", pod.Name, err)
	}

	// The operator may feed back an already patched pod (reordered init
	// containers) between hook calls: if the desired sidecar is present,
	// there is nothing to do. An index-based patch computed against the
	// stale order would fail to apply, so it must not be generated.
	if desiredSidecarPresent(&pod.Spec, s.appConfig) {
		return &cnpglifecycle.OperatorLifecycleResponse{}, nil
	}

	mutated := pod.DeepCopy()
	if err := InjectSidecar(ctx, &mutated.Spec, cluster, s.appConfig); err != nil {
		if errors.Is(err, object.ErrNoPostgresContainerFound) {
			return &cnpglifecycle.OperatorLifecycleResponse{}, nil
		}
		return nil, err
	}

	patch, err := object.CreatePatch(mutated, pod)
	if err != nil {
		return nil, err
	}
	return &cnpglifecycle.OperatorLifecycleResponse{JsonPatch: patch}, nil
}

// InjectSidecar adds the backup sidecar (native sidecar init container) and its volumes to an instance pod spec.
// An existing sidecar is replaced, so that image and resources changes reach the pods.
func InjectSidecar(ctx context.Context, spec *corev1.PodSpec, cluster cnpgv1.Cluster, appConfig config.Config) error {
	if appConfig.SidecarImage == "" {
		return fmt.Errorf("SIDECAR_IMAGE is not set: refusing to inject backup sidecar for cluster %s", cluster.Name)
	}
	// an invalid value must not prevent CNPG from creating the PostgreSQL pods: it is logged and ignored
	resources, err := SidecarResources(appConfig.SidecarResources, PluginParameters(cluster))
	if err != nil {
		log.FromContext(ctx).Error(err, "Ignoring invalid sidecar resources", "cluster", cluster.Name)
	}

	sidecar := corev1.Container{
		Name:            SidecarName,
		Image:           appConfig.SidecarImage,
		ImagePullPolicy: cluster.Spec.ImagePullPolicy,
		Args:            []string{"instance"},
		Env: []corev1.EnvVar{
			{Name: "PGDUMP_WORKDIR", Value: workMountPath},
			{Name: "PGDUMP_TIMEOUT", Value: appConfig.DumpTimeout.String()},
		},
		VolumeMounts: []corev1.VolumeMount{
			{Name: pluginsVolumeName, MountPath: pluginsMountPath},
			{Name: workVolumeName, MountPath: workMountPath},
			{Name: kubeAPIVolumeName, MountPath: kubeAPIMountPath, ReadOnly: true},
		},
		Resources: resources,
		SecurityContext: &corev1.SecurityContext{
			AllowPrivilegeEscalation: ptr.To(false),
			Privileged:               ptr.To(false),
			RunAsNonRoot:             ptr.To(true),
			ReadOnlyRootFilesystem:   ptr.To(true),
			Capabilities:             &corev1.Capabilities{Drop: []corev1.Capability{"ALL"}},
			SeccompProfile:           &corev1.SeccompProfile{Type: corev1.SeccompProfileTypeRuntimeDefault},
		},
	}

	spec.InitContainers = slices.DeleteFunc(spec.InitContainers, func(c corev1.Container) bool {
		return c.Name == SidecarName
	})
	if err := object.InjectPluginInitContainerSidecarSpec(spec, &sidecar, false); err != nil {
		return err
	}

	for _, volume := range []corev1.Volume{
		{
			// dumps are written to the node local disk, then uploaded and deleted
			Name:         workVolumeName,
			VolumeSource: corev1.VolumeSource{EmptyDir: &corev1.EmptyDirVolumeSource{}},
		},
		{
			Name: kubeAPIVolumeName,
			VolumeSource: corev1.VolumeSource{Projected: &corev1.ProjectedVolumeSource{Sources: []corev1.VolumeProjection{
				{ServiceAccountToken: &corev1.ServiceAccountTokenProjection{Path: "token"}},
				{ConfigMap: &corev1.ConfigMapProjection{
					LocalObjectReference: corev1.LocalObjectReference{Name: "kube-root-ca.crt"},
					Items:                []corev1.KeyToPath{{Key: "ca.crt", Path: "ca.crt"}},
				}},
				{DownwardAPI: &corev1.DownwardAPIProjection{Items: []corev1.DownwardAPIVolumeFile{{
					Path:     "namespace",
					FieldRef: &corev1.ObjectFieldSelector{APIVersion: "v1", FieldPath: "metadata.namespace"},
				}}}},
			}}},
		},
	} {
		ensureVolume(spec, volume)
	}
	return nil
}

// ensureVolume appends a volume to the pod spec unless one with the same name exists.
func ensureVolume(spec *corev1.PodSpec, volume corev1.Volume) {
	for _, existing := range spec.Volumes {
		if existing.Name == volume.Name {
			return
		}
	}
	spec.Volumes = append(spec.Volumes, volume)
}

// desiredSidecarPresent reports whether the pod already carries our sidecar
// with the configured image and all required mounts, and the pod carries our
// volumes. Order is irrelevant: only presence matters.
func desiredSidecarPresent(spec *corev1.PodSpec, appConfig config.Config) bool {
	if appConfig.SidecarImage == "" {
		return false
	}
	mounted := map[string]bool{}
	found := false
	for _, c := range spec.InitContainers {
		if c.Name != SidecarName {
			continue
		}
		if c.Image != appConfig.SidecarImage {
			return false
		}
		found = true
		for _, m := range c.VolumeMounts {
			mounted[m.Name] = true
		}
	}
	if !found {
		return false
	}
	volumes := map[string]bool{}
	for _, v := range spec.Volumes {
		volumes[v.Name] = true
	}
	for _, name := range []string{pluginsVolumeName, workVolumeName, kubeAPIVolumeName} {
		if !mounted[name] || !volumes[name] {
			return false
		}
	}
	return true
}

// PluginParameters returns the parameters of the plugin in the Cluster spec.
func PluginParameters(cluster cnpgv1.Cluster) map[string]string {
	for _, plugin := range cluster.Spec.Plugins {
		if plugin.Name == config.PluginName {
			return plugin.Parameters
		}
	}
	return nil
}

// pluginEnabled reports whether the Cluster enables the plugin (regardless of parameters).
func pluginEnabled(cluster cnpgv1.Cluster) bool {
	for _, plugin := range cluster.Spec.Plugins {
		if plugin.Name == config.PluginName {
			return true
		}
	}
	return false
}

// ParameterError reports an invalid sidecar resource parameter.
type ParameterError struct {
	Parameter string
	Value     string
	Err       error
}

// errRequestExceedsLimit reports a request above its limit, which the API server would reject.
var errRequestExceedsLimit = errors.New("request exceeds limit")

// errNegativeQuantity reports a negative resource quantity, which the API server would reject.
var errNegativeQuantity = errors.New("quantity must not be negative")

func (e *ParameterError) Error() string {
	return fmt.Sprintf("invalid %s %q: %v", e.Parameter, e.Value, e.Err)
}

// SidecarResources returns the requests and limits of the sidecar: the plugin defaults overridden by the Cluster
// plugin parameters (see config.SidecarResourceParameters). Invalid values are left out and reported in the error.
func SidecarResources(defaults, parameters map[string]string) (corev1.ResourceRequirements, error) {
	var resources corev1.ResourceRequirements
	var errs []error
	for _, item := range []struct {
		parameter string
		list      *corev1.ResourceList
		name      corev1.ResourceName
	}{
		{"sidecar_cpu_request", &resources.Requests, corev1.ResourceCPU},
		{"sidecar_memory_request", &resources.Requests, corev1.ResourceMemory},
		{"sidecar_ephemeral_request", &resources.Requests, corev1.ResourceEphemeralStorage},
		{"sidecar_cpu_limit", &resources.Limits, corev1.ResourceCPU},
		{"sidecar_memory_limit", &resources.Limits, corev1.ResourceMemory},
		{"sidecar_ephemeral_limit", &resources.Limits, corev1.ResourceEphemeralStorage},
	} {
		value := parameters[item.parameter]
		if value == "" {
			value = defaults[item.parameter]
		}
		if value == "" {
			continue
		}
		quantity, err := resource.ParseQuantity(value)
		if err != nil {
			errs = append(errs, &ParameterError{Parameter: item.parameter, Value: value, Err: err})
			continue
		}
		if quantity.Sign() < 0 {
			errs = append(errs, &ParameterError{Parameter: item.parameter, Value: value, Err: errNegativeQuantity})
			continue
		}
		if *item.list == nil {
			*item.list = corev1.ResourceList{}
		}
		(*item.list)[item.name] = quantity
	}

	// A request above its limit would make the API server reject the Pod:
	// report it and drop the limit so the Pod stays schedulable.
	for _, pair := range []struct {
		resource     corev1.ResourceName
		requestParam string
		limitParam   string
	}{
		{corev1.ResourceCPU, "sidecar_cpu_request", "sidecar_cpu_limit"},
		{corev1.ResourceMemory, "sidecar_memory_request", "sidecar_memory_limit"},
		{corev1.ResourceEphemeralStorage, "sidecar_ephemeral_request", "sidecar_ephemeral_limit"},
	} {
		request, hasRequest := resources.Requests[pair.resource]
		limit, hasLimit := resources.Limits[pair.resource]
		if !hasRequest || !hasLimit || request.Cmp(limit) <= 0 {
			continue
		}
		value := parameters[pair.limitParam]
		if value == "" {
			value = defaults[pair.limitParam]
		}
		errs = append(errs, &ParameterError{
			Parameter: pair.limitParam,
			Value:     value,
			Err:       errRequestExceedsLimit,
		})
		delete(resources.Limits, pair.resource)
	}
	if len(resources.Limits) == 0 {
		resources.Limits = nil
	}
	return resources, errors.Join(errs...)
}
