package controllers

import (
	"sync"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	typedCore "k8s.io/client-go/kubernetes/typed/core/v1"
	"k8s.io/client-go/tools/record"

	seederv1alpha1 "github.com/harvester/seeder/pkg/api/v1alpha1"
)

// remoteRecorderCache keeps one event broadcaster per downstream cluster, so reconciles reuse it
// instead of starting new broadcaster workers. Broadcasters are shut down when the cluster goes away.
type remoteRecorderCache struct {
	mu      sync.Mutex
	entries map[types.NamespacedName]*remoteRecorder
}

type remoteRecorder struct {
	uid         types.UID
	endpoint    string
	port        string
	broadcaster record.EventBroadcaster
	recorder    record.EventRecorder
}

func (rc *remoteRecorderCache) get(c *seederv1alpha1.Cluster, typedClient *typedCore.CoreV1Client, scheme *runtime.Scheme) record.EventRecorder {
	rc.mu.Lock()
	defer rc.mu.Unlock()

	if rc.entries == nil {
		rc.entries = make(map[types.NamespacedName]*remoteRecorder)
	}
	key := types.NamespacedName{Namespace: c.Namespace, Name: c.Name}
	port := effectiveAPIPort(c)
	if e, ok := rc.entries[key]; ok {
		if e.uid == c.UID && e.endpoint == c.Status.ClusterAddress && e.port == port {
			return e.recorder
		}
		e.broadcaster.Shutdown()
		delete(rc.entries, key)
	}

	b := record.NewBroadcaster()
	b.StartStructuredLogging(0)
	b.StartRecordingToSink(&typedCore.EventSinkImpl{Interface: typedClient.Events("")})
	e := &remoteRecorder{
		uid:         c.UID,
		endpoint:    c.Status.ClusterAddress,
		port:        port,
		broadcaster: b,
		recorder:    b.NewRecorder(scheme, corev1.EventSource{Component: "boots"}),
	}
	rc.entries[key] = e
	return e.recorder
}

func (rc *remoteRecorderCache) forget(key types.NamespacedName) {
	rc.mu.Lock()
	defer rc.mu.Unlock()

	if e, ok := rc.entries[key]; ok {
		e.broadcaster.Shutdown()
		delete(rc.entries, key)
	}
}
