package admission

import (
	corev1 "k8s.io/api/core/v1"
	"k8s.io/klog/v2"
)

// ValidatePod checks if the pod is allowed.
// It denies pods with the label "env: restricted".
func ValidatePod(pod *corev1.Pod) (bool, string) {
	klog.Infof("Validating pod: %s/%s", pod.Namespace, pod.Name)

	if pod.Labels["env"] == "restricted" {
		return false, "Pods with label 'env: restricted' are not allowed"
	}

	return true, ""
}

// PatchOperation represents a JSON patch operation.
type PatchOperation struct {
	Op    string      `json:"op"`
	Path  string      `json:"path"`
	Value interface{} `json:"value,omitempty"`
}

// MutatePod returns a list of JSON patch operations to mutate the pod.
// It adds an annotation "checked-by: my-webhook".
func MutatePod(pod *corev1.Pod) ([]PatchOperation, error) {
	klog.Infof("Mutating pod: %s/%s", pod.Namespace, pod.Name)

	var patches []PatchOperation

	// Ensure annotations map exists
	if pod.Annotations == nil {
		patches = append(patches, PatchOperation{
			Op:    "add",
			Path:  "/metadata/annotations",
			Value: map[string]string{},
		})
		patches = append(patches, PatchOperation{
			Op:    "add",
			Path:  "/metadata/annotations/checked-by",
			Value: "my-webhook",
		})
	} else {
		patches = append(patches, PatchOperation{
			Op:    "add",
			Path:  "/metadata/annotations/checked-by",
			Value: "my-webhook",
		})
	}

	return patches, nil
}
