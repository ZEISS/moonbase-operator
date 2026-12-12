package controllers

import (
	"context"
	"fmt"
	"math"
	"time"

	moonbasev1alpha1 "github.com/zeiss/moonbase-operator/api/v1alpha1"
	"github.com/zeiss/moonbase-operator/pkg/provisioners"
	"github.com/zeiss/moonbase-operator/pkg/status"

	"github.com/zeiss/pkg/conv"
	"github.com/zeiss/pkg/slices"
	"github.com/zeiss/pkg/utilx"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/tools/record"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/log"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/predicate"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
)

const (
	EventRecorderLabel = "moonbase-controller"
)

type EventReason string

const (
	EventReasonClusterCreateFailed EventReason = "CreateFailed"
	EventReasonClusterUpdateFailed EventReason = "UpdateFailed"
	EventReasonClusterDeleteFailed EventReason = "DeleteFailed"
	EventReasonClusterSynchronized EventReason = "Synchronized"
	EventReasonClusterFailed       EventReason = "Failed"
)

// MoonbaseOperatorReconciler is the reconciler for the Moonbase CRD.
type MoonbaseOperatorReconciler struct {
	client.Client
	provisioner *provisioners.HelmProvisioner
	Recorder    record.EventRecorder
	Scheme      *runtime.Scheme
}

// NewMoonbaseOperatorReconciler ...
func NewMoonbaseOperatorReconciler(mgr ctrl.Manager) *MoonbaseOperatorReconciler {
	return &MoonbaseOperatorReconciler{
		Client:      mgr.GetClient(),
		Scheme:      mgr.GetScheme(),
		provisioner: provisioners.NewHelmProvisioner(provisioners.WithRestConfig(mgr.GetConfig())),
		Recorder:    mgr.GetEventRecorderFor(EventRecorderLabel),
	}
}

// +kubebuilder:rbac:groups=moonbase.zeiss.com,namespace=system,resources=moonbases,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=moonbase.zeiss.com,namespace=system,resources=moonbases/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=moonbase.zeiss.com,namespace=system,resources=moonbases/finalizers,verbs=update
// +kubebuilder:rbac:groups="",namespace=system,resources=resourcequotas;limitranges,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups="",namespace=system,resources=secrets;configmaps;serviceaccounts;services;endpoints;persistentvolumeclaims;pods,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups="",namespace=system,resources=events,verbs=create;patch
// +kubebuilder:rbac:groups=apps,namespace=system,resources=statefulsets;deployments;replicasets,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=rbac.authorization.k8s.io,namespace=system,resources=roles;rolebindings,verbs=get;list;watch;create;update;patch;delete;bind;escalate
// +kubebuilder:rbac:groups=networking.k8s.io,namespace=system,resources=ingresses;networkpolicies,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=gateway.networking.k8s.io,namespace=system,resources=tlsroutes;referencegrants,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=gateway.networking.k8s.io,namespace=system,resources=gateways,verbs=get;list;watch;update;patch
// +kubebuilder:rbac:groups=cert-manager.io,namespace=system,resources=certificates,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=policy,namespace=system,resources=poddisruptionbudgets,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=coordination.k8s.io,namespace=system,resources=leases,verbs=get;list;watch;create;update;patch;delete

// Reconcile is the main reconciliation loop for the Moonbase CRD.
func (m *MoonbaseOperatorReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	moonbase := &moonbasev1alpha1.Moonbase{}
	if err := m.Get(ctx, req.NamespacedName, moonbase); err != nil {
		// Request object not found, could have been deleted after reconcile request.
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	if !moonbase.ObjectMeta.DeletionTimestamp.IsZero() {
		return m.reconcileDelete(ctx, req.NamespacedName.Namespace, moonbase)
	}

	if moonbase.Spec.Paused {
		return m.reconcilePaused(ctx, moonbase)
	}

	// get latest version of the cluster
	if err := m.Get(ctx, req.NamespacedName, moonbase); err != nil {
		return reconcile.Result{}, err
	}

	status.SetMoonbaseCondition(moonbase, status.NewMoonbasePending(moonbase))
	moonbase.Status.Phase = moonbasev1alpha1.OperationCreating

	if err := m.Client.Status().Update(ctx, moonbase); err != nil {
		return m.ManageError(ctx, moonbase, err)
	}

	if err := m.reconcileResources(ctx, moonbase); err != nil {
		return m.ManageError(ctx, moonbase, err)
	}

	return m.ManageSuccess(ctx, moonbase)
}

func (m *MoonbaseOperatorReconciler) reconcilePaused(ctx context.Context, sk *moonbasev1alpha1.Moonbase) (ctrl.Result, error) {
	if sk.Status.ControlPaused {
		return ctrl.Result{}, nil
	}

	if sk.Spec.Paused {
		sk.Status.ControlPaused = true
		return ctrl.Result{}, m.Status().Update(ctx, sk)
	}

	return ctrl.Result{}, nil
}

func (m *MoonbaseOperatorReconciler) reconcileResources(ctx context.Context, moonbase *moonbasev1alpha1.Moonbase) error {
	if !controllerutil.ContainsFinalizer(moonbase, moonbasev1alpha1.FinalizerName) {
		controllerutil.AddFinalizer(moonbase, moonbasev1alpha1.FinalizerName)
		if err := m.Update(ctx, moonbase); err != nil {
			return fmt.Errorf("updating moonbase %q: %w", moonbase.Name, err)
		}
	}

	if err := m.reconcileMoonbase(ctx, moonbase); err != nil {
		return err
	}

	return nil
}

func (m *MoonbaseOperatorReconciler) reconcileMoonbase(ctx context.Context, moonbase *moonbasev1alpha1.Moonbase) error {
	req := provisioners.NewRequest()
	req.ReleaseName = moonbase.Name
	req.Namespace = moonbase.Namespace

	if utilx.NotEmpty(moonbase.Spec.Version) {
		req.ChartVersion = moonbase.Spec.Version
	}

	overrides := map[string]any{
		"config": map[string]any{
			"postgres": map[string]any{
				"secretRef": map[string]any{
					"name": moonbase.Spec.SecretRef.Name,
				},
			},
			"superUser": map[string]any{
				"secretRef": map[string]any{
					"name": moonbase.Spec.SecretRef.Name,
				},
			},
		},
	}
	req.ValuesOverrides = overrides

	if err := m.provisioner.Install(ctx, req); err != nil {
		return fmt.Errorf("installing moonbase: %w", err)
	}

	ready, _, err := m.moonbaseDeploymentReady(ctx, moonbase.Name, moonbase.Namespace)
	if err != nil {
		return fmt.Errorf("moonbase not ready: %w", err)
	}

	if !ready {
		return fmt.Errorf("moonbase not ready")
	}

	return nil
}

func (m *MoonbaseOperatorReconciler) moonbaseDeploymentReady(ctx context.Context, name, namespace string) (bool, string, error) {
	key := types.NamespacedName{Name: name, Namespace: namespace}

	deployment := &appsv1.Deployment{}
	err := m.Get(ctx, key, deployment)
	if err == nil {
		desired := int32(1)
		if deployment.Spec.Replicas != nil {
			desired = *deployment.Spec.Replicas
		}

		if desired > 0 && deployment.Status.ReadyReplicas >= desired {
			return true, "", nil
		}

		return false, fmt.Sprintf("waiting for deployment %s/%s: %d/%d replicas ready",
			namespace, name, deployment.Status.ReadyReplicas, desired), nil
	}

	if !errors.IsNotFound(err) {
		return false, "", err
	}

	return false, fmt.Sprintf("waiting for moonbase instance %s/%s to appear", namespace, name), nil
}

func (m *MoonbaseOperatorReconciler) reconcileDelete(ctx context.Context, namspace string, moonbase *moonbasev1alpha1.Moonbase) (ctrl.Result, error) {
	log := logf.FromContext(ctx)

	if !controllerutil.ContainsFinalizer(moonbase, moonbasev1alpha1.FinalizerName) {
		return ctrl.Result{}, nil
	}

	if !m.IsDeleting(moonbase) {
		status.SetMoonbaseCondition(moonbase, status.NewMoonbaseDeleting(moonbase))
		moonbase.Status.Phase = moonbasev1alpha1.OperationDeleting

		if err := m.Client.Status().Update(ctx, moonbase); err != nil {
			return ctrl.Result{}, err
		}
	}

	namespaceName := namspace
	req := provisioners.Request{
		ReleaseName: moonbase.Name,
		Namespace:   moonbase.Namespace,
	}

	if err := m.provisioner.Uninstall(ctx, req); err != nil {
		return ctrl.Result{}, fmt.Errorf("uninstalling moonbase release %q: %w", req.ReleaseName, err)
	}

	namespace := corev1.Namespace{Name: namespaceName}
	if err := m.Delete(ctx, &namespace); err != nil && !errors.IsNotFound(err) {
		return ctrl.Result{}, fmt.Errorf("deleting namespace %q: %w", namespaceName, err)
	}

	controllerutil.RemoveFinalizer(moonbase, moonbasev1alpha1.FinalizerName)
	if err := m.Update(ctx, moonbase); err != nil {
		return ctrl.Result{}, fmt.Errorf("updating moonbase %q: %w", moonbase.Name, err)
	}

	log.Info("zone deleted", "zone", moonbase.Name, "namespace", namespaceName)

	return ctrl.Result{}, nil
}

// IsAccepted returns true if the Moonbase is accepted, false otherwise.
func (m *MoonbaseOperatorReconciler) IsAccepted(obj *moonbasev1alpha1.Moonbase) bool {
	return obj.Status.Phase == moonbasev1alpha1.OperationAccepted
}

// IsCreating returns true if the Moonbase is creating, false otherwise.
func (m *MoonbaseOperatorReconciler) IsCreating(obj *moonbasev1alpha1.Moonbase) bool {
	return utilx.Or(obj.Status.Conditions == nil, slices.Len(0, obj.Status.Conditions...))
}

// IsDeleting returns true if the Moonbase is deleting, false otherwise.
func (m *MoonbaseOperatorReconciler) IsDeleting(obj *moonbasev1alpha1.Moonbase) bool {
	return obj.Status.Phase == moonbasev1alpha1.OperationDeleting
}

// IsSynchronized returns true if the Moonbases is synchronized, false otherwise.
func (m *MoonbaseOperatorReconciler) IsSynchronized(obj *moonbasev1alpha1.Moonbase) bool {
	return obj.Status.Phase == moonbasev1alpha1.OperationSynchronized
}

// IsPaused returns true if the Moonbase is paused, false otherwise.
func (m *MoonbaseOperatorReconciler) IsPaused(obj *moonbasev1alpha1.Moonbase) bool {
	return obj.Status.ControlPaused
}

// MarkPhase marks the phase of the Moonbase and updates the status.
func (m *MoonbaseOperatorReconciler) MarkPhase(ctx context.Context, obj *moonbasev1alpha1.Moonbase, condition metav1.Condition, phase moonbasev1alpha1.OperationPhase) error {
	status.SetMoonbaseCondition(obj, condition)
	obj.Status.Phase = phase

	if err := m.Client.Status().Update(ctx, obj); err != nil {
		return err
	}

	return nil
}

// ManageError handles errors during reconciliation and updates the status accordingly.
func (m *MoonbaseOperatorReconciler) ManageError(ctx context.Context, obj *moonbasev1alpha1.Moonbase, err error) (ctrl.Result, error) {
	logger := log.FromContext(ctx)
	logger.Error(err, "reconciling cluster", "operator", obj.Name)

	if errors.IsNotFound(err) {
		return ctrl.Result{Requeue: true}, nil
	}

	status.SetMoonbaseCondition(obj, status.NewMoonbaseFailed(obj, err))
	obj.Status.Phase = moonbasev1alpha1.OperationFailed

	if err := m.Client.Status().Update(ctx, obj); err != nil {
		return ctrl.Result{Requeue: true, RequeueAfter: time.Second}, err
	}

	m.Recorder.Event(obj, corev1.EventTypeWarning, conv.String(EventReasonClusterFailed), "cluster synchronization failed")

	var retryInterval time.Duration

	return reconcile.Result{
		RequeueAfter: time.Duration(math.Min(float64(retryInterval.Nanoseconds()*2), float64(time.Hour.Nanoseconds()*6))),
		Requeue:      true,
	}, nil
}

// ManageSuccess marks the cluster as synchronized and updates the status.
func (m *MoonbaseOperatorReconciler) ManageSuccess(ctx context.Context, cluster *moonbasev1alpha1.Moonbase) (ctrl.Result, error) {
	if m.IsSynchronized(cluster) {
		return ctrl.Result{}, nil
	}

	cluster.Status.Phase = moonbasev1alpha1.OperationSynchronized
	cluster.Status.LastUpdate = metav1.Now()
	status.SetMoonbaseCondition(cluster, status.NewMoonbaseSynchronizedCondition(cluster))

	err := m.Status().Update(ctx, cluster)
	if err != nil {
		return ctrl.Result{Requeue: true, RequeueAfter: time.Second}, err
	}

	m.Recorder.Event(cluster, corev1.EventTypeNormal, conv.String(EventReasonClusterSynchronized), "cluster synchronized")

	return ctrl.Result{}, nil
}

// SetupWithManager sets up the controller with the Managem.
func (m *MoonbaseOperatorReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&moonbasev1alpha1.Moonbase{}).
		Owns(&corev1.Secret{}).
		WithEventFilter(predicate.Or(predicate.GenerationChangedPredicate{}, predicate.LabelChangedPredicate{})).
		Complete(m)
}
