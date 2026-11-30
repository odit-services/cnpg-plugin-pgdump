package rbac

import (
	"context"
	"slices"
	"testing"

	cnpgv1 "github.com/cloudnative-pg/api/pkg/api/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	kubefake "k8s.io/client-go/kubernetes/fake"
)

func testCluster() cnpgv1.Cluster {
	return cnpgv1.Cluster{ObjectMeta: metav1.ObjectMeta{Name: "db", Namespace: "app", UID: "uid-1"}}
}

func TestEnsureSecretAccessCreatesRoleAndBinding(t *testing.T) {
	ctx := context.Background()
	kube := kubefake.NewSimpleClientset()
	cluster := testCluster()

	if err := EnsureSecretAccess(ctx, kube, cluster, []string{"s3", "s3"}); err != nil {
		t.Fatal(err)
	}

	role, err := kube.RbacV1().Roles("app").Get(ctx, "db-pgdump-backup", metav1.GetOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(role.Rules) != 1 || !slices.Equal(role.Rules[0].ResourceNames, []string{"s3"}) {
		t.Fatalf("role rules %v", role.Rules)
	}
	binding, err := kube.RbacV1().RoleBindings("app").Get(ctx, "db-pgdump-backup", metav1.GetOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(binding.Subjects) != 1 || binding.Subjects[0].Name != "db" {
		t.Fatalf("binding subjects %v", binding.Subjects)
	}
}

func TestEnsureSecretAccessRejectsEmptyNames(t *testing.T) {
	// Without ResourceNames the rule would match all Secrets.
	ctx := context.Background()
	kube := kubefake.NewSimpleClientset()
	if err := EnsureSecretAccess(ctx, kube, testCluster(), nil); err == nil {
		t.Fatal("want error for empty secret names")
	}
	if _, err := kube.RbacV1().Roles("app").Get(ctx, "db-pgdump-backup", metav1.GetOptions{}); err == nil {
		t.Fatal("no Role must be created for empty secret names")
	}
}

func TestEnsureSecretAccessRejectsInvalidNames(t *testing.T) {
	ctx := context.Background()
	kube := kubefake.NewSimpleClientset()
	if err := EnsureSecretAccess(ctx, kube, testCluster(), []string{"INVALID!"}); err == nil {
		t.Fatal("want error for invalid secret name")
	}
}

func TestEnsureSecretAccessPreservesForeignRules(t *testing.T) {
	ctx := context.Background()
	cluster := testCluster()
	existing := &rbacv1.Role{
		ObjectMeta: metav1.ObjectMeta{Name: Name(cluster.Name), Namespace: cluster.Namespace},
		Rules: []rbacv1.PolicyRule{
			{APIGroups: []string{""}, Resources: []string{"configmaps"}, Verbs: []string{"get"}},
			{APIGroups: []string{""}, Resources: []string{"secrets"}, Verbs: []string{"get"}, ResourceNames: []string{"old"}},
		},
	}
	kube := kubefake.NewSimpleClientset(existing)

	if err := EnsureSecretAccess(ctx, kube, cluster, []string{"s3"}); err != nil {
		t.Fatal(err)
	}
	role, err := kube.RbacV1().Roles("app").Get(ctx, "db-pgdump-backup", metav1.GetOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(role.Rules) != 2 {
		t.Fatalf("role rules %v, want foreign rule plus managed rule", role.Rules)
	}
	if !slices.Equal(role.Rules[0].Resources, []string{"configmaps"}) {
		t.Fatalf("foreign rule changed: %v", role.Rules[0])
	}
	if !slices.Equal(role.Rules[1].ResourceNames, []string{"old", "s3"}) {
		t.Fatalf("managed rule %v, want merged [old s3]", role.Rules[1])
	}
}

func TestEnsureSecretAccessRepairsDriftedBinding(t *testing.T) {
	ctx := context.Background()
	cluster := testCluster()
	drifted := &rbacv1.RoleBinding{
		ObjectMeta: objectMeta(cluster),
		RoleRef:    rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: "Role", Name: Name(cluster.Name)},
		Subjects:   []rbacv1.Subject{{Kind: "ServiceAccount", Name: "wrong", Namespace: "app"}},
	}
	kube := kubefake.NewSimpleClientset(drifted)

	if err := EnsureSecretAccess(ctx, kube, cluster, []string{"s3"}); err != nil {
		t.Fatal(err)
	}
	binding, err := kube.RbacV1().RoleBindings("app").Get(ctx, "db-pgdump-backup", metav1.GetOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(binding.Subjects) != 1 || binding.Subjects[0].Name != "db" {
		t.Fatalf("binding subjects %v, want the Cluster service account", binding.Subjects)
	}
}

func TestEnsureSecretAccessRecreatesBindingOnRoleRefDrift(t *testing.T) {
	// roleRef is immutable: a drifted reference must be fixed by
	// delete/recreate, since Update would be rejected by the API server.
	ctx := context.Background()
	cluster := testCluster()
	drifted := &rbacv1.RoleBinding{
		ObjectMeta: objectMeta(cluster),
		RoleRef:    rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: "Role", Name: "other"},
		Subjects:   []rbacv1.Subject{{Kind: "ServiceAccount", Name: "db", Namespace: "app"}},
	}
	kube := kubefake.NewSimpleClientset(drifted)

	if err := EnsureSecretAccess(ctx, kube, cluster, []string{"s3"}); err != nil {
		t.Fatal(err)
	}
	binding, err := kube.RbacV1().RoleBindings("app").Get(ctx, "db-pgdump-backup", metav1.GetOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if binding.RoleRef.Name != "db-pgdump-backup" {
		t.Fatalf("binding roleRef %v, want the managed Role", binding.RoleRef)
	}
	if len(binding.Subjects) != 1 || binding.Subjects[0].Name != "db" {
		t.Fatalf("binding subjects %v, want the Cluster service account", binding.Subjects)
	}
}

func TestEnsureSecretAccessMergesAndIsIdempotent(t *testing.T) {
	ctx := context.Background()
	kube := kubefake.NewSimpleClientset()
	cluster := testCluster()

	if err := EnsureSecretAccess(ctx, kube, cluster, []string{"s3"}); err != nil {
		t.Fatal(err)
	}
	if err := EnsureSecretAccess(ctx, kube, cluster, []string{"other", "s3"}); err != nil {
		t.Fatal(err)
	}
	role, err := kube.RbacV1().Roles("app").Get(ctx, "db-pgdump-backup", metav1.GetOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(role.Rules[0].ResourceNames, []string{"other", "s3"}) {
		t.Fatalf("merged names %v", role.Rules[0].ResourceNames)
	}
	before := role.ResourceVersion
	if err := EnsureSecretAccess(ctx, kube, cluster, []string{"s3", "other"}); err != nil {
		t.Fatal(err)
	}
	after, err := kube.RbacV1().Roles("app").Get(ctx, "db-pgdump-backup", metav1.GetOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if after.ResourceVersion != before {
		t.Fatal("idempotent call should not update the Role")
	}
}
