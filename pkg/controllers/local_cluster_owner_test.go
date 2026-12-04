package controllers

import (
	"context"
	"testing"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	seederv1alpha1 "github.com/harvester/seeder/pkg/api/v1alpha1"
)

func newOwnerTestReconciler(t *testing.T, objs ...runtime.Object) (*LocalClusterReconciler, *seederv1alpha1.Inventory) {
	t.Helper()
	scheme := runtime.NewScheme()
	if err := seederv1alpha1.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}
	if err := corev1.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}

	inv := &seederv1alpha1.Inventory{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "local-one",
			Namespace: seederv1alpha1.DefaultLocalClusterNamespace,
			Annotations: map[string]string{
				seederv1alpha1.LocalInventoryAnnotation: "true",
				seederv1alpha1.LocalInventoryNodeName:   "local-one",
			},
		},
	}
	all := append([]runtime.Object{inv}, objs...)
	c := fake.NewClientBuilder().WithScheme(scheme).WithRuntimeObjects(all...).Build()
	return &LocalClusterReconciler{Client: c, Scheme: scheme}, inv
}

func TestEnsureNodeOwnerBindsCurrentNode(t *testing.T) {
	node := &corev1.Node{ObjectMeta: metav1.ObjectMeta{Name: "local-one", UID: "node-uid-new"}}
	r, inv := newOwnerTestReconciler(t, node)

	if err := r.ensureNodeOwner(context.TODO(), inv); err != nil {
		t.Fatal(err)
	}

	got := &seederv1alpha1.Inventory{}
	if err := r.Get(context.TODO(), types.NamespacedName{Name: inv.Name, Namespace: inv.Namespace}, got); err != nil {
		t.Fatal(err)
	}
	if len(got.OwnerReferences) != 1 || got.OwnerReferences[0].UID != node.UID || got.OwnerReferences[0].Kind != "Node" {
		t.Fatalf("expected one owner reference to node with UID %s, got %+v", node.UID, got.OwnerReferences)
	}
}

func TestEnsureNodeOwnerDoesNotRebindToReplacementNode(t *testing.T) {
	node := &corev1.Node{ObjectMeta: metav1.ObjectMeta{Name: "local-one", UID: "node-uid-new"}}
	r, inv := newOwnerTestReconciler(t, node)
	inv.OwnerReferences = []metav1.OwnerReference{{APIVersion: "v1", Kind: "Node", Name: "local-one", UID: "node-uid-old"}}

	if err := r.Update(context.TODO(), inv); err != nil {
		t.Fatal(err)
	}
	if err := r.ensureNodeOwner(context.TODO(), inv); err != nil {
		t.Fatal(err)
	}

	got := &seederv1alpha1.Inventory{}
	if err := r.Get(context.TODO(), types.NamespacedName{Name: inv.Name, Namespace: inv.Namespace}, got); err != nil {
		t.Fatal(err)
	}
	if len(got.OwnerReferences) != 1 || got.OwnerReferences[0].UID != "node-uid-old" {
		t.Fatalf("expected owner reference to stay on old UID node-uid-old, got %+v", got.OwnerReferences)
	}
}
