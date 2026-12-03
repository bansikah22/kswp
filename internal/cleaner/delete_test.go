package cleaner

import (
	"testing"

	"github.com/bansikah22/kswp/pkg/models"
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	k8sfake "k8s.io/client-go/kubernetes/fake"
)

func TestDeleteResourceRejectsPersistentVolumeClaim(t *testing.T) {
	client := k8sfake.NewSimpleClientset()
	resource := models.Resource{
		Kind:      "PersistentVolumeClaim",
		Namespace: "xs2a-dev",
		Name:      "database-data",
	}

	err := DeleteResource(client, resource)
	if err == nil {
		t.Fatal("expected PVC deletion to be rejected")
	}

	if actions := client.Actions(); len(actions) != 0 {
		t.Fatalf("PVC guard made Kubernetes API calls: %v", actions)
	}
}

func TestDeleteResourceDeletesPod(t *testing.T) {
	pod := &v1.Pod{ObjectMeta: metav1.ObjectMeta{
		Name:      "completed-job-pod",
		Namespace: "test",
	}}
	client := k8sfake.NewSimpleClientset(pod)
	resource := models.Resource{
		Kind:      "Pod",
		Namespace: "test",
		Name:      pod.Name,
	}

	if err := DeleteResource(client, resource); err != nil {
		t.Fatalf("unexpected Pod deletion error: %v", err)
	}

	if _, err := client.CoreV1().Pods("test").Get(t.Context(), pod.Name, metav1.GetOptions{}); err == nil {
		t.Fatal("expected Pod to be deleted")
	}
}

func TestDeleteResourceRejectsUnknownKind(t *testing.T) {
	client := k8sfake.NewSimpleClientset()
	resource := models.Resource{
		Kind:      "CustomResource",
		Namespace: "example",
		Name:      "protected",
	}

	if err := DeleteResource(client, resource); err == nil {
		t.Fatal("expected unknown resource kind to be rejected")
	}
}
