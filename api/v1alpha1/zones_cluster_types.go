package v1alpha1

import (
	"fmt"

	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// ClusterConfig represents the configuration of a cluster.
type ClusterConfig struct {
	// Version is the version of the cluster.
	// +optional
	Version string `json:"version,omitempty"`
	// KubernetesVersion is the Kubernetes version inside the virtual cluster.
	// +optional
	KubernetesVersion string `json:"kubernetesVersion,omitempty"`
	// ValuesOverrides are raw vCluster chart values overrides (escape hatch).
	// +kubebuilder:pruning:PreserveUnknownFields
	// +kubebuilder:validation:Type=object
	// +optional
	ValuesOverrides *apiextensionsv1.JSON `json:"valuesOverrides,omitempty"`
}

// MoonbaseSpec defines the desired state of a Moonbase cluster.
type MoonbaseSpec struct {
	// Name is the name of the cluster.
	Name string `json:"name"`
	// Namespace is the namespace of the cluster.
	Namespace string `json:"namespace"`
	// Config defines the configuration of the cluster.
	// +optional
	Config *ClusterConfig `json:"config,omitempty"`
	// PreventDeletion is a flag that indicates if the  should be locked to prevent deletion.
	// +kubebuilder:default=false
	PreventDeletion bool `json:"prevent_deletion,omitempty"`
	// Paused is a flag that indicates if the  is paused.
	// +kubebuilder:default=false
	Paused bool `json:"paused,omitempty"`
}

// MoonbaseStatus defines the observed state of a Moonbase instance.
type MoonbaseStatus struct {
	// Conditions is an array of conditions that the operator is currently in.
	Conditions []metav1.Condition `json:"conditions,omitempty" optional:"true"`
	// Phase is the current phase of the operator.
	//
	// +kubebuilder:validation:Enum={None,Pending,Creating,Synchronized,Failed,Deleting}
	Phase OperationPhase `json:"phase"`
	// ControlPaused is a flag that indicates if the operator is paused.
	ControlPaused bool `json:"controlPaused,omitempty" optional:"true"`
	// LastUpdate is the timestamp of the last update.
	LastUpdate metav1.Time `json:"lastUpdate,omitempty"`
	// KubeconfigSecretRef points at the Secret (in the target namespace) holding
	// the tenant kubeconfig.
	// +optional
	KubeconfigSecretRef *SecretKeyRef `json:"kubeconfigSecretRef,omitempty"`
}

// +genclient
// +genclient:nonNamespaced
// +genreconciler
// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Cluster,shortName=zone
// +kubebuilder:printcolumn:name="Phase",type=string,JSONPath=`.status.phase`
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`

// Moonbase is the Schema for the Moonbase API.
type Moonbase struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   MoonbaseSpec   `json:"spec,omitempty"`
	Status MoonbaseStatus `json:"status,omitempty"`
}

// KubeconfigSecretName returns the name of the Secret vCluster writes the
// virtual-cluster kubeconfig into (vc-<release>, release name = tenant name).
func (z *Moonbase) KubeconfigSecretName() string {
	return fmt.Sprintf("vc-%s", z.Name)
}

// +kubebuilder:object:root=true

// MoonbaseList contains a list of Moonbase resources.
type MoonbaseList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Moonbase `json:"items"`
}
