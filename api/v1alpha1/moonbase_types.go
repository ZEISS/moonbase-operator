package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// MoonbaseConfig represents the configuration of a cluster.
type MoonbaseConfig struct {
	// Version is the version of Moonbase.
	// +optional
	Version string `json:"version,omitempty"`
	// ConfigRef is the name of the secret that contains the database connection details.
	// +optional
	ConfigRef string `json:"configRef,omitempty"`
	// DisableSuperUser is a flag that indicates if the superuser should be disabled.
	// +optional
	DisableSuperUser bool `json:"disableSuperUser,omitempty"`
}

// MoonbaseSpec defines the desired state of a Moonbase cluster.
type MoonbaseSpec struct {
	// Version is the version of Moonbase.
	// +optional
	Version string `json:"version,omitempty"`
	// SecretRef is the name of the secret that contains the database connection details.
	// +optional
	SecretRef *SecretKeyRef `json:"secretRef,omitempty"`
	// DisableSuperUser is a flag that indicates if the superuser should be disabled.
	// +optional
	DisableSuperUser bool `json:"disableSuperUser,omitempty"`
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
// +kubebuilder:resource:scope=Namespaced,shortName=moonbase
// +kubebuilder:printcolumn:name="Phase",type=string,JSONPath=`.status.phase`
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`

// Moonbase is the Schema for the Moonbase API.
type Moonbase struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   MoonbaseSpec   `json:"spec,omitempty"`
	Status MoonbaseStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// MoonbaseList contains a list of Moonbase resources.
type MoonbaseList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Moonbase `json:"items"`
}
