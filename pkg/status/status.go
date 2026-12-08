package status

import (
	moonbasev1alpha1 "github.com/zeiss/moonbase-operator/api/v1alpha1"

	"github.com/zeiss/pkg/slices"
	"github.com/zeiss/pkg/utilx"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// NewCondition is a helper function to create a new condition.
func NewCondition(conditionType string, conditionStatus metav1.ConditionStatus, now metav1.Time, reason, message string) metav1.Condition {
	return metav1.Condition{
		Type:               conditionType,
		Status:             conditionStatus,
		LastTransitionTime: now,
		Reason:             reason,
		Message:            message,
	}
}

// SetCondition ...
func SetCondition(condition metav1.Condition, conditions ...metav1.Condition) []metav1.Condition {
	return utilx.IfElse(
		slices.Any(func(cond metav1.Condition) bool {
			return cond.Type == condition.Type
		}, conditions...),
		conditions,
		append(conditions, condition),
	)
}

// SetMoonbaseCondition is a helper function to set the moonbase condition in the zones cluster status.
func SetMoonbaseCondition(obj *moonbasev1alpha1.Moonbase, condition metav1.Condition) {
	obj.Status.Conditions = SetCondition(condition, obj.Status.Conditions...)
}

// NewMoonbaseFailed creates the provisioning started condition in cluster conditions.
func NewMoonbaseFailed(obj *moonbasev1alpha1.Moonbase, err error) metav1.Condition {
	return metav1.Condition{
		Type:               moonbasev1alpha1.ConditionTypeFailed,
		ObservedGeneration: obj.Generation,
		Status:             metav1.ConditionTrue,
		LastTransitionTime: metav1.Now(),
		Message:            err.Error(),
		Reason:             moonbasev1alpha1.ConditionReasonFailed,
	}
}

// NewMoonbaseDeleting creates the deleting condition in cluster conditions.
func NewMoonbaseDeleting(obj *moonbasev1alpha1.Moonbase) metav1.Condition {
	return metav1.Condition{
		Type:               moonbasev1alpha1.ConditionTypeDeleting,
		ObservedGeneration: obj.Generation,
		Status:             metav1.ConditionTrue,
		LastTransitionTime: metav1.Now(),
		Message:            "cluster deleting",
		Reason:             moonbasev1alpha1.ConditionReasonDeleting,
	}
}

// NewMoonbasePending creates the provisioning started condition in cluster conditions.
func NewMoonbasePending(obj *moonbasev1alpha1.Moonbase) metav1.Condition {
	return metav1.Condition{
		Type:               moonbasev1alpha1.ConditionTypePending,
		ObservedGeneration: obj.Generation,
		Status:             metav1.ConditionTrue,
		LastTransitionTime: metav1.Now(),
		Message:            "cluster pending",
		Reason:             moonbasev1alpha1.ConditionReasonCreated,
	}
}

// NewMoonbaseSynchronizedCondition ...
func NewMoonbaseSynchronizedCondition(obj *moonbasev1alpha1.Moonbase) metav1.Condition {
	return metav1.Condition{
		Type:               moonbasev1alpha1.ConditionTypeSynchronized,
		ObservedGeneration: obj.Generation,
		Status:             metav1.ConditionTrue,
		LastTransitionTime: metav1.Now(),
		Message:            "cluster synchronized",
		Reason:             moonbasev1alpha1.ConditionReasonSynchronized,
	}
}
