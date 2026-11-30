// Package rbac lets the backup sidecar, running with the service account of the Cluster pods, read the
// secrets referenced by the backups.
package rbac

import (
	"context"
	"fmt"
	"slices"
	"strings"

	cnpgv1 "github.com/cloudnative-pg/api/pkg/api/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/validation"
	"k8s.io/client-go/kubernetes"
)

// Name returns the name of the Role and RoleBinding of a Cluster.
func Name(clusterName string) string {
	return clusterName + "-pgdump-backup"
}

// EnsureSecretAccess grants the service account of the Cluster pods read access to the given secrets.
// Secrets already granted are kept, so that several backups of the same Cluster can use different secrets.
func EnsureSecretAccess(
	ctx context.Context, kube kubernetes.Interface, cluster cnpgv1.Cluster, secretNames []string,
) error {
	if err := ensureRole(ctx, kube, cluster, secretNames); err != nil {
		return err
	}
	return ensureRoleBinding(ctx, kube, cluster)
}

// maxWriteRetries bounds create/update conflict retries.
const maxWriteRetries = 3

func ensureRole(ctx context.Context, kube kubernetes.Interface, cluster cnpgv1.Cluster, secretNames []string) error {
	names, err := normalizeSecretNames(secretNames)
	if err != nil {
		return fmt.Errorf("cluster %s/%s: %w", cluster.Namespace, cluster.Name, err)
	}
	roles := kube.RbacV1().Roles(cluster.Namespace)
	for attempt := 0; attempt < maxWriteRetries; attempt++ {
		role, err := roles.Get(ctx, Name(cluster.Name), metav1.GetOptions{})
		if apierrors.IsNotFound(err) {
			_, err = roles.Create(ctx, &rbacv1.Role{
				ObjectMeta: objectMeta(cluster),
				Rules:      secretRules(names),
			}, metav1.CreateOptions{})
			if err == nil || !apierrors.IsAlreadyExists(err) {
				return err
			}
			continue // lost a create race: re-read and merge below
		}
		if err != nil {
			return err
		}

		// Secrets already granted are kept, so several backups of the same
		// Cluster can use different secrets. Only the managed secrets-get
		// rule contributes: foreign rules stay untouched and are not
		// absorbed into the grant.
		var granted []string
		for _, rule := range role.Rules {
			if isSecretsGetRule(rule) {
				granted = append(granted, rule.ResourceNames...)
			}
		}
		current, err := normalizeSecretNames(append(slices.Clone(granted), secretNames...))
		if err != nil {
			return fmt.Errorf("cluster %s/%s: %w", cluster.Namespace, cluster.Name, err)
		}
		merged, changed := withSecretsRule(role.Rules, current)
		if !changed {
			return nil
		}
		role.Rules = merged
		if _, err = roles.Update(ctx, role, metav1.UpdateOptions{}); err == nil || !apierrors.IsConflict(err) {
			return err
		}
	}
	return fmt.Errorf("role %s/%s: too many conflicts", cluster.Namespace, Name(cluster.Name))
}

func ensureRoleBinding(ctx context.Context, kube kubernetes.Interface, cluster cnpgv1.Cluster) error {
	desired := &rbacv1.RoleBinding{
		ObjectMeta: objectMeta(cluster),
		RoleRef:    rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: "Role", Name: Name(cluster.Name)},
		Subjects: []rbacv1.Subject{{
			Kind:      rbacv1.ServiceAccountKind,
			Name:      serviceAccountName(cluster),
			Namespace: cluster.Namespace,
		}},
	}

	bindings := kube.RbacV1().RoleBindings(cluster.Namespace)
	for attempt := 0; attempt < maxWriteRetries; attempt++ {
		binding, err := bindings.Get(ctx, desired.Name, metav1.GetOptions{})
		if apierrors.IsNotFound(err) {
			_, err = bindings.Create(ctx, desired, metav1.CreateOptions{})
			if err == nil || !apierrors.IsAlreadyExists(err) {
				return err
			}
			continue // lost a create race: re-read and update below
		}
		if err != nil {
			return err
		}
		if slices.Equal(binding.Subjects, desired.Subjects) && binding.RoleRef == desired.RoleRef {
			return nil
		}
		if binding.RoleRef != desired.RoleRef {
			// roleRef is immutable: recreate the binding instead of updating it.
			if err := bindings.Delete(ctx, desired.Name, metav1.DeleteOptions{}); err != nil &&
				!apierrors.IsNotFound(err) {
				return fmt.Errorf("replace rolebinding %s/%s: %w", cluster.Namespace, desired.Name, err)
			}
			if _, err := bindings.Create(ctx, desired, metav1.CreateOptions{}); err == nil ||
				!apierrors.IsAlreadyExists(err) {
				return err
			}
			continue // lost a create race: re-read and converge below
		}
		binding.Subjects = desired.Subjects
		if _, err = bindings.Update(ctx, binding, metav1.UpdateOptions{}); err == nil || !apierrors.IsConflict(err) {
			return err
		}
	}
	return fmt.Errorf("rolebinding %s/%s: too many conflicts", cluster.Namespace, desired.Name)
}

func objectMeta(cluster cnpgv1.Cluster) metav1.ObjectMeta {
	return metav1.ObjectMeta{
		Name:      Name(cluster.Name),
		Namespace: cluster.Namespace,
		Labels:    map[string]string{"app.kubernetes.io/managed-by": "cnpg-plugin-pgdump", "cnpg.io/cluster": cluster.Name},
		// deleted with the Cluster
		OwnerReferences: []metav1.OwnerReference{{
			APIVersion: cnpgv1.SchemeGroupVersion.String(),
			Kind:       cnpgv1.ClusterKind,
			Name:       cluster.Name,
			UID:        cluster.UID,
		}},
	}
}

func secretRules(names []string) []rbacv1.PolicyRule {
	return []rbacv1.PolicyRule{{
		APIGroups:     []string{""},
		Resources:     []string{"secrets"},
		Verbs:         []string{"get"},
		ResourceNames: names,
	}}
}

// normalizeSecretNames dedupes and validates secret names. An empty result is
// rejected: without ResourceNames the rule would match all Secrets.
func normalizeSecretNames(names []string) ([]string, error) {
	merged := merge(nil, names)
	if len(merged) == 0 {
		return nil, fmt.Errorf("no secrets to grant access to: refusing wildcard rule")
	}
	for _, name := range merged {
		if msgs := validation.IsDNS1123Subdomain(name); len(msgs) > 0 {
			return nil, fmt.Errorf("invalid secret name %q: %s", name, strings.Join(msgs, ", "))
		}
	}
	return merged, nil
}

// isSecretsGetRule reports whether rule is the managed secrets-get rule.
func isSecretsGetRule(rule rbacv1.PolicyRule) bool {
	return slices.Equal(rule.APIGroups, []string{""}) &&
		slices.Equal(rule.Resources, []string{"secrets"}) &&
		slices.Equal(rule.Verbs, []string{"get"})
}

// withSecretsRule returns the rules with the managed secrets-get rule set to
// names, keeping any foreign rules untouched. changed is false when the
// managed rule already matches and no stale managed rule was dropped.
func withSecretsRule(rules []rbacv1.PolicyRule, names []string) (out []rbacv1.PolicyRule, changed bool) {
	want := secretRules(names)[0]
	managed := 0
	matched := false
	for _, rule := range rules {
		if !isSecretsGetRule(rule) {
			out = append(out, rule)
			continue
		}
		managed++
		if slices.Equal(rule.ResourceNames, want.ResourceNames) {
			matched = true
		}
	}
	out = append(out, want)
	return out, !matched || managed != 1
}

func merge(existing, added []string) []string {
	names := append(slices.Clone(existing), added...)
	slices.Sort(names)
	return slices.Compact(names)
}

func serviceAccountName(cluster cnpgv1.Cluster) string {
	if cluster.Spec.ServiceAccountName != "" {
		return cluster.Spec.ServiceAccountName
	}
	return cluster.Name
}
