package rbac

import (
	"context"
	"slices"
	"testing"

	cnpgv1 "github.com/cloudnative-pg/api/pkg/api/v1"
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
