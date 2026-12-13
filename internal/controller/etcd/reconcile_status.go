// SPDX-FileCopyrightText: Contributors to the Gardener project
//
// SPDX-License-Identifier: Apache-2.0

package etcd

import (
	"slices"

	druidv1alpha1 "github.com/gardener/etcd-druid/api/core/v1alpha1"
	"github.com/gardener/etcd-druid/internal/component"
	ctrlutils "github.com/gardener/etcd-druid/internal/controller/utils"
	"github.com/gardener/etcd-druid/internal/health/status"
	"github.com/gardener/etcd-druid/internal/utils/kubernetes"

	"github.com/go-logr/logr"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// mutateEtcdStatusFn is a function which mutates the status of the passed etcd object
type mutateEtcdStatusFn func(ctx component.OperatorContext, etcd *druidv1alpha1.Etcd, logger logr.Logger) ctrlutils.ReconcileStepResult

func (r *Reconciler) reconcileStatus(ctx component.OperatorContext, etcd *druidv1alpha1.Etcd) ctrlutils.ReconcileStepResult {
	sLog := r.logger.WithValues("etcd", client.ObjectKeyFromObject(etcd), "operation", "reconcileStatus").WithValues("runID", ctx.RunID)
	originalEtcd := etcd.DeepCopy()

	var mutateETCDStatusStepFns = []mutateEtcdStatusFn{
		r.mutateETCDStatusWithMemberStatusAndConditions,
		r.inspectStatefulSetAndMutateETCDStatus,
		r.setSelector,
		r.mutateBootstrapWithExistingClusterStatus,
	}

	for _, fn := range mutateETCDStatusStepFns {
		if stepResult := fn(ctx, etcd, sLog); ctrlutils.ShortCircuitReconcileFlow(stepResult) {
			return stepResult
		}
	}
	if err := r.client.Status().Patch(ctx, etcd, client.MergeFrom(originalEtcd)); err != nil {
		sLog.Error(err, "failed to update etcd status")
		return ctrlutils.ReconcileWithError(err)
	}
	return ctrlutils.ContinueReconcile()
}

func (r *Reconciler) mutateETCDStatusWithMemberStatusAndConditions(ctx component.OperatorContext, etcd *druidv1alpha1.Etcd, logger logr.Logger) ctrlutils.ReconcileStepResult {
	statusCheck := status.NewChecker(r.client, r.config.EtcdMember.NotReadyThreshold.Duration, r.config.EtcdMember.UnknownThreshold.Duration)
	if err := statusCheck.Check(ctx, logger, etcd); err != nil {
		logger.Error(err, "Error executing status checks to update member status and conditions")
		return ctrlutils.ReconcileWithError(err)
	}
	return ctrlutils.ContinueReconcile()
}

func (r *Reconciler) inspectStatefulSetAndMutateETCDStatus(ctx component.OperatorContext, etcd *druidv1alpha1.Etcd, logger logr.Logger) ctrlutils.ReconcileStepResult {
	sts, err := kubernetes.GetStatefulSet(ctx, r.client, etcd)
	if err != nil {
		return ctrlutils.ReconcileWithError(err)
	}
	if sts != nil {
		etcd.Status.Etcd = &druidv1alpha1.CrossVersionObjectReference{
			APIVersion: sts.APIVersion,
			Kind:       sts.Kind,
			Name:       sts.Name,
		}
		expectedReplicas := etcd.Spec.Replicas
		// if the latest Etcd spec has not yet been reconciled by druid, then check sts readiness against sts.spec.replicas instead
		if etcd.Status.ObservedGeneration == nil || *etcd.Status.ObservedGeneration != etcd.Generation {
			expectedReplicas = *sts.Spec.Replicas
		}
		currentReplicas, err := kubernetes.GetCurrentReplicas(ctx, r.client, sts)
		if err != nil {
			return ctrlutils.ReconcileWithError(err)
		}
		etcd.Status.CurrentReplicas = currentReplicas
		etcd.Status.ReadyReplicas = sts.Status.ReadyReplicas
		etcd.Status.Replicas = currentReplicas
		if druidv1alpha1.ArePodsManagedByEtcdDruid(etcd) {
			ready, notReadyReason, err := kubernetes.IsStatefulSetReady(ctx, r.client, expectedReplicas, sts)
			if err != nil {
				return ctrlutils.ReconcileWithError(err)
			}
			if !ready {
				logger.Info("StatefulSet is not ready", "statefulSet", sts.Name, "reason", notReadyReason)
			}
			etcd.Status.Ready = &ready
		} else {
			allMembersReady := false
			for _, condition := range etcd.Status.Conditions {
				if condition.Type == druidv1alpha1.ConditionTypeAllMembersReady {
					allMembersReady = condition.Status == druidv1alpha1.ConditionTrue
					break
				}
			}
			etcd.Status.Ready = &allMembersReady
		}
	} else {
		etcd.Status.CurrentReplicas = 0
		etcd.Status.ReadyReplicas = 0
		etcd.Status.Ready = ptr.To(false)
	}
	return ctrlutils.ContinueReconcile()
}

func (r *Reconciler) setSelector(_ component.OperatorContext, etcd *druidv1alpha1.Etcd, _ logr.Logger) ctrlutils.ReconcileStepResult {
	labels := druidv1alpha1.GetDefaultLabels(etcd.ObjectMeta)
	selector, err := metav1.LabelSelectorAsSelector(&metav1.LabelSelector{MatchLabels: labels})
	if err != nil {
		return ctrlutils.ReconcileWithError(err)
	}
	etcd.Status.Selector = ptr.To(selector.String())
	return ctrlutils.ContinueReconcile()
}

// mutateBootstrapWithExistingClusterStatus records the source-cluster
// snapshot in etcd.Status.BootstrapWithExistingCluster the first time the
// BootstrappedWithExistingCluster condition is observed as True.
//
// It is a no-op when the field is not configured, when the condition has
// not yet reached True, or when the snapshot has already been recorded.
// The snapshot is write-once: it is never rewritten from spec on later
// reconciles.
func (r *Reconciler) mutateBootstrapWithExistingClusterStatus(_ component.OperatorContext, etcd *druidv1alpha1.Etcd, _ logr.Logger) ctrlutils.ReconcileStepResult {
	existingCluster := etcd.Spec.Etcd.BootstrapWithExistingCluster
	if existingCluster == nil || len(existingCluster.Members) == 0 {
		return ctrlutils.ContinueReconcile()
	}

	if !slices.ContainsFunc(etcd.Status.Conditions, func(c druidv1alpha1.Condition) bool {
		return c.Type == druidv1alpha1.ConditionTypeBootstrappedWithExistingCluster && c.Status == druidv1alpha1.ConditionTrue
	}) {
		return ctrlutils.ContinueReconcile()
	}

	if etcd.Status.BootstrapWithExistingCluster != nil {
		return ctrlutils.ContinueReconcile()
	}

	joined := make([]druidv1alpha1.BootstrapJoinedMember, 0, len(existingCluster.Members))
	for _, m := range existingCluster.Members {
		joined = append(joined, druidv1alpha1.BootstrapJoinedMember(m))
	}
	etcd.Status.BootstrapWithExistingCluster = &druidv1alpha1.BootstrapWithExistingClusterStatus{
		JoinedAt: metav1.Now(),
		Members:  joined,
	}
	return ctrlutils.ContinueReconcile()
}
