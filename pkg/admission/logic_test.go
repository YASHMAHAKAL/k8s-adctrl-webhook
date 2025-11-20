package admission

import (
	"testing"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestValidatePod(t *testing.T) {
	tests := []struct {
		name    string
		pod     *corev1.Pod
		allowed bool
	}{
		{
			name: "Allowed Pod",
			pod: &corev1.Pod{
				ObjectMeta: metav1.ObjectMeta{
					Labels: map[string]string{"env": "production"},
				},
			},
			allowed: true,
		},
		{
			name: "Restricted Pod",
			pod: &corev1.Pod{
				ObjectMeta: metav1.ObjectMeta{
					Labels: map[string]string{"env": "restricted"},
				},
			},
			allowed: false,
		},
		{
			name: "No Labels",
			pod: &corev1.Pod{
				ObjectMeta: metav1.ObjectMeta{},
			},
			allowed: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			allowed, _ := ValidatePod(tt.pod)
			if allowed != tt.allowed {
				t.Errorf("ValidatePod() allowed = %v, want %v", allowed, tt.allowed)
			}
		})
	}
}

func TestMutatePod(t *testing.T) {
	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name: "test-pod",
		},
	}

	patches, err := MutatePod(pod)
	if err != nil {
		t.Fatalf("MutatePod() error = %v", err)
	}

	found := false
	for _, p := range patches {
		if p.Path == "/metadata/annotations/checked-by" && p.Value == "my-webhook" {
			found = true
			break
		}
	}

	if !found {
		t.Errorf("MutatePod() did not add expected annotation")
	}
}
