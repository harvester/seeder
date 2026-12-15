package controllers

import (
	"net/http"
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"

	seederv1alpha1 "github.com/harvester/seeder/pkg/api/v1alpha1"
)

func TestRemoteRecorderCacheReusesBroadcaster(t *testing.T) {
	c, _ := newNodeAPIServer(t, http.StatusOK)
	cluster := &seederv1alpha1.Cluster{ObjectMeta: metav1.ObjectMeta{Name: "c1", Namespace: "fleet", UID: "uid-1"}}
	cluster.Status.ClusterAddress = "10.0.0.1"

	var rc remoteRecorderCache
	first := rc.get(cluster, c, runtime.NewScheme())
	if second := rc.get(cluster, c, runtime.NewScheme()); second != first {
		t.Fatal("expected the same recorder for the same cluster on a later reconcile")
	}
	if len(rc.entries) != 1 {
		t.Fatalf("expected one broadcaster, got %d", len(rc.entries))
	}

	recreated := cluster.DeepCopy()
	recreated.UID = "uid-2"
	third := rc.get(recreated, c, runtime.NewScheme())
	if third == first {
		t.Fatal("expected a new recorder when the cluster was recreated under the same name")
	}

	reported := recreated.DeepCopy()
	reported.Labels = map[string]string{seederv1alpha1.OverrideAPIPortLabel: "6443"}
	if fourth := rc.get(reported, c, runtime.NewScheme()); fourth == third {
		t.Fatal("expected a new recorder when the effective API port changed")
	}

	rc.forget(types.NamespacedName{Namespace: "fleet", Name: "c1"})
	if len(rc.entries) != 0 {
		t.Fatalf("expected forget to drop the broadcaster, got %d entries", len(rc.entries))
	}
}
