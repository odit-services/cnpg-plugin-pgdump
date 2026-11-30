package operator

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"

	cnpgv1 "github.com/cloudnative-pg/api/pkg/api/v1"
	cnpgoperator "github.com/cloudnative-pg/cnpg-i/pkg/operator"
	"github.com/cloudnative-pg/machinery/pkg/log"
	pgbackup "github.com/odit-services/cnpg-plugin-pgdump/internal/backup"
	"github.com/odit-services/cnpg-plugin-pgdump/internal/config"
	"github.com/odit-services/cnpg-plugin-pgdump/internal/lifecycle"
	"github.com/odit-services/cnpg-plugin-pgdump/internal/rbac"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/kubernetes"
)

var backupsResource = schema.GroupVersionResource{Group: "postgresql.cnpg.io", Version: "v1", Resource: "backups"}

// backupListLimit bounds a single Backup List call; listing follows Continue
// tokens so clusters with more backups still report the latest one.
const backupListLimit = 200

// maxBackupListPages bounds pagination so a misbehaving API server that
// repeats Continue tokens cannot hang status updates forever.
const maxBackupListPages = 100

type Server struct {
	cnpgoperator.UnimplementedOperatorServer
	kube          kubernetes.Interface
	dynamicClient dynamic.Interface
	mu            sync.Mutex
	published     map[string]string
}

func New(kube kubernetes.Interface, dynamicClient dynamic.Interface) *Server {
	return &Server{kube: kube, dynamicClient: dynamicClient, published: map[string]string{}}
}

func (s *Server) GetCapabilities(
	context.Context,
	*cnpgoperator.OperatorCapabilitiesRequest,
) (*cnpgoperator.OperatorCapabilitiesResult, error) {
	return &cnpgoperator.OperatorCapabilitiesResult{
		Capabilities: []*cnpgoperator.OperatorCapability{
			rpcCapability(cnpgoperator.OperatorCapability_RPC_TYPE_VALIDATE_CLUSTER_CREATE),
			rpcCapability(cnpgoperator.OperatorCapability_RPC_TYPE_VALIDATE_CLUSTER_CHANGE),
			rpcCapability(cnpgoperator.OperatorCapability_RPC_TYPE_MUTATE_CLUSTER),
			rpcCapability(cnpgoperator.OperatorCapability_RPC_TYPE_SET_STATUS_IN_CLUSTER),
			rpcCapability(cnpgoperator.OperatorCapability_RPC_TYPE_DEREGISTER),
		},
	}, nil
}

func (s *Server) ValidateClusterCreate(
	_ context.Context,
	request *cnpgoperator.OperatorValidateClusterCreateRequest,
) (*cnpgoperator.OperatorValidateClusterCreateResult, error) {
	validationErrors, err := validateCluster(request.GetDefinition())
	return &cnpgoperator.OperatorValidateClusterCreateResult{ValidationErrors: validationErrors}, err
}

func (s *Server) ValidateClusterChange(
	_ context.Context,
	request *cnpgoperator.OperatorValidateClusterChangeRequest,
) (*cnpgoperator.OperatorValidateClusterChangeResult, error) {
	validationErrors, err := validateCluster(request.GetNewCluster())
	return &cnpgoperator.OperatorValidateClusterChangeResult{ValidationErrors: validationErrors}, err
}

// validateCluster checks the sidecar resource parameters of the plugin in the Cluster spec.
func validateCluster(definition []byte) ([]*cnpgoperator.ValidationError, error) {
	var cluster cnpgv1.Cluster
	if err := json.Unmarshal(definition, &cluster); err != nil {
		return nil, err
	}
	_, err := lifecycle.SidecarResources(nil, lifecycle.PluginParameters(cluster))
	if err == nil {
		return nil, nil
	}
	var errs []error
	if joined, ok := err.(interface{ Unwrap() []error }); ok {
		errs = joined.Unwrap()
	} else {
		errs = []error{err}
	}
	var validationErrors []*cnpgoperator.ValidationError
	for _, item := range errs {
		var parameterError *lifecycle.ParameterError
		if !errors.As(item, &parameterError) {
			return nil, err
		}
		validationErrors = append(validationErrors, &cnpgoperator.ValidationError{
			PathComponents: []string{"spec", "plugins", config.PluginName, "parameters", parameterError.Parameter},
			Value:          parameterError.Value,
			Message:        parameterError.Error(),
		})
	}
	return validationErrors, nil
}

func (s *Server) MutateCluster(
	context.Context,
	*cnpgoperator.OperatorMutateClusterRequest,
) (*cnpgoperator.OperatorMutateClusterResult, error) {
	return &cnpgoperator.OperatorMutateClusterResult{}, nil
}

func (s *Server) SetStatusInCluster(
	ctx context.Context,
	request *cnpgoperator.SetStatusInClusterRequest,
) (*cnpgoperator.SetStatusInClusterResponse, error) {
	var cluster cnpgv1.Cluster
	if err := json.Unmarshal(request.GetCluster(), &cluster); err != nil {
		return nil, err
	}

	last, completed, err := s.latestBackups(ctx, cluster)
	if err != nil {
		log.FromContext(ctx).Error(err, "Cannot list Backups for status, skipping update",
			"namespace", cluster.Namespace, "cluster", cluster.Name)
		return &cnpgoperator.SetStatusInClusterResponse{}, nil
	}
	if last == nil {
		return &cnpgoperator.SetStatusInClusterResponse{}, nil
	}
	finished := pgbackup.ResultFromBackup(*last)
	// backup_id tracks the latest attempt (even failed) while sizes and
	// last_successful_backup track the latest completed backup, so a
	// failure never hides the last good backup. Failed attempts often
	// carry no backupId (CNPG sets it on success), so report their error
	// even then; skip only when there is nothing to report at all.
	if finished.BackupID == "" && finished.ErrorMessage == "" && completed == nil {
		return &cnpgoperator.SetStatusInClusterResponse{}, nil
	}

	status := map[string]any{}
	if finished.BackupID != "" {
		status["backup_id"] = finished.BackupID
	}
	if completed != nil {
		successful := pgbackup.ResultFromBackup(*completed)
		status["last_successful_backup"] = successful.StoppedAt.Format("2006-01-02T15:04:05Z07:00")
		status["last_backup_size"] = successful.LastBackupSize
		status["databases_backed_up"] = successful.DatabasesBackedUp
		status["objects"] = successful.Objects
	}
	if finished.ErrorMessage != "" {
		status["error_message"] = finished.ErrorMessage
	}

	jsonStatus, err := json.Marshal(status)
	if err != nil {
		return nil, err
	}
	clusterKey := cluster.Namespace + "/" + cluster.Name
	cacheKey := "finished:" + last.Name + "/completed:"
	if completed != nil {
		cacheKey += completed.Name
	} else {
		cacheKey += "-"
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.published[clusterKey] == cacheKey {
		return &cnpgoperator.SetStatusInClusterResponse{}, nil
	}
	s.published[clusterKey] = cacheKey
	return &cnpgoperator.SetStatusInClusterResponse{JsonStatus: jsonStatus}, nil
}

func (s *Server) Deregister(
	ctx context.Context,
	request *cnpgoperator.DeregisterRequest,
) (*cnpgoperator.DeregisterResponse, error) {
	var cluster cnpgv1.Cluster
	if err := json.Unmarshal(request.GetDefinition(), &cluster); err != nil {
		return &cnpgoperator.DeregisterResponse{}, nil
	}
	clusterKey := cluster.Namespace + "/" + cluster.Name
	s.mu.Lock()
	delete(s.published, clusterKey)
	s.mu.Unlock()

	// The per-Cluster Role/RoleBinding is only needed while the plugin is registered:
	// remove it so the Pod service account keeps no stale secret access.
	// Pre recreates both idempotently on the next Backup.
	if s.kube != nil && cluster.Namespace != "" && cluster.Name != "" {
		if err := deleteSecretAccess(ctx, s.kube, cluster); err != nil {
			return nil, err
		}
	}
	return &cnpgoperator.DeregisterResponse{}, nil
}

// deleteSecretAccess removes the Role and RoleBinding granting the Cluster pods
// access to the backup secrets. Missing objects are not an error.
func deleteSecretAccess(ctx context.Context, kube kubernetes.Interface, cluster cnpgv1.Cluster) error {
	roles := kube.RbacV1().Roles(cluster.Namespace)
	if err := roles.Delete(ctx, rbac.Name(cluster.Name), metav1.DeleteOptions{}); err != nil &&
		!apierrors.IsNotFound(err) {
		return err
	}
	if err := kube.RbacV1().RoleBindings(cluster.Namespace).Delete(
		ctx, rbac.Name(cluster.Name), metav1.DeleteOptions{},
	); err != nil && !apierrors.IsNotFound(err) {
		return err
	}
	return nil
}

// latestBackups returns the latest finished plugin Backup of the Cluster and
// the latest completed one. Backup CRs carry no guaranteed cluster label, so
// filtering stays client-side and listing follows Continue tokens instead of
// trusting a single bounded page.
func (s *Server) latestBackups(
	ctx context.Context, cluster cnpgv1.Cluster,
) (finished, completed *cnpgv1.Backup, err error) {
	if s.dynamicClient == nil {
		return nil, nil, nil
	}
	continueToken := ""
	for pages := 0; ; pages++ {
		if pages >= maxBackupListPages {
			return nil, nil, fmt.Errorf("listing backups exceeded %d pages", maxBackupListPages)
		}
		list, err := s.dynamicClient.Resource(backupsResource).Namespace(cluster.Namespace).
			List(ctx, metav1.ListOptions{Limit: backupListLimit, Continue: continueToken})
		if err != nil {
			return nil, nil, err
		}

		for i := range list.Items {
			var backup cnpgv1.Backup
			if err := runtime.DefaultUnstructuredConverter.FromUnstructured(list.Items[i].Object, &backup); err != nil {
				continue
			}
			if backup.Spec.Cluster.Name != cluster.Name || backup.Spec.Method != cnpgv1.BackupMethodPlugin ||
				backup.Spec.PluginConfiguration == nil || backup.Spec.PluginConfiguration.Name != config.PluginName ||
				(backup.Status.Phase != cnpgv1.BackupPhaseCompleted && backup.Status.Phase != cnpgv1.BackupPhaseFailed) {
				continue
			}
			if finished == nil || isNewer(backup, *finished) {
				finished = &backup
			}
			if backup.Status.Phase == cnpgv1.BackupPhaseCompleted &&
				(completed == nil || isNewer(backup, *completed)) {
				completed = &backup
			}
		}
		if list.GetContinue() == "" {
			break
		}
		continueToken = list.GetContinue()
	}
	return finished, completed, nil
}

// isNewer reports whether a finished after b, breaking timestamp ties by name
// so the choice is deterministic.
func isNewer(a, b cnpgv1.Backup) bool {
	if stoppedAt(a).Time.Equal(stoppedAt(b).Time) {
		return a.Name > b.Name
	}
	return stoppedAt(a).After(stoppedAt(b).Time)
}

func stoppedAt(backup cnpgv1.Backup) metav1.Time {
	if backup.Status.StoppedAt != nil {
		return *backup.Status.StoppedAt
	}
	return backup.CreationTimestamp
}

func rpcCapability(kind cnpgoperator.OperatorCapability_RPC_Type) *cnpgoperator.OperatorCapability {
	return &cnpgoperator.OperatorCapability{
		Type: &cnpgoperator.OperatorCapability_Rpc{
			Rpc: &cnpgoperator.OperatorCapability_RPC{Type: kind},
		},
	}
}
