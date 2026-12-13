// SPDX-FileCopyrightText: 2026 SAP SE or an SAP affiliate company and Gardener contributors
//
// SPDX-License-Identifier: Apache-2.0

package ondelete

import (
	"context"
	"errors"
	"fmt"
	"time"

	druidv1alpha1 "github.com/gardener/etcd-druid/api/core/v1alpha1"
	ctrlutils "github.com/gardener/etcd-druid/internal/controller/utils"
	etcdmember "github.com/gardener/etcd-druid/internal/etcd"
	"github.com/gardener/etcd-druid/internal/utils/kubernetes"

	"github.com/go-logr/logr"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/util/wait"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

const (
	// requeueAfterInFlight is the requeue delay used whenever the reconciler is
	// waiting on a physical event (pod deletion, recreation, or readiness).
	requeueAfterInFlight = 10 * time.Second
	// podDeletionPollInterval is how often waitForPodDeletionObserved polls the
	// cache for a pod's terminating state to become visible.
	podDeletionPollInterval = 200 * time.Millisecond
	// podDeletionPollTimeout bounds the wait for the cache to observe a Delete.
	// A timeout is non-fatal: the settle gate on the next reconcile still holds.
	podDeletionPollTimeout = 10 * time.Second
	// minQuorumPreservingClusterSize is the smallest cluster that keeps quorum while one member is down.
	minQuorumPreservingClusterSize = 3
)

// podRolloutState is the shared structure to hold the information about the pod-update steps in a reconciliation.
type podRolloutState struct {
	sts                     *appsv1.StatefulSet
	etcd                    *druidv1alpha1.Etcd
	pods                    []corev1.Pod
	podsNotAtTargetRevision []corev1.Pod
	podsAtTargetRevision    []corev1.Pod
	members                 etcdmember.Members
	// quorumPreservable is false for clusters of one or two members, which lose quorum whenever
	// any member is down, so no deletion order can preserve it.
	quorumPreservable bool
}

// rolloutStepFn is one step of the pod-update procedure.
type rolloutStepFn func(ctx context.Context, logger logr.Logger, s *podRolloutState) ctrlutils.ReconcileStepResult

// reconcilePodRollout runs the pod update procedure
func (r *Reconciler) reconcilePodRollout(ctx context.Context, logger logr.Logger, etcd *druidv1alpha1.Etcd, sts *appsv1.StatefulSet) (ctrl.Result, error) {
	pods, err := kubernetes.ListStatefulSetPods(ctx, r.client, sts)
	if err != nil {
		return ctrl.Result{}, err
	}
	s := &podRolloutState{sts: sts, etcd: etcd, pods: pods, quorumPreservable: isQuorumPreservable(etcd, sts)}
	return runRolloutSteps(ctx, logger, s,
		r.classifyPods,
		r.completeIfAllUpToDate,
		r.requeueUntilStatefulSetSettled,
		r.listLiveMembers,
		r.deleteNextOutdatedPod,
	).ReconcileResult()
}

// isQuorumPreservable reports whether the etcd cluster can keep quorum while one member restarts.
// Bootstrap members that are joined or still being decommissioned are part of the same etcd cluster.
func isQuorumPreservable(etcd *druidv1alpha1.Etcd, sts *appsv1.StatefulSet) bool {
	clusterSize := int(ptr.Deref(sts.Spec.Replicas, 0)) +
		len(druidv1alpha1.GetBootstrapMemberNames(etcd)) +
		len(druidv1alpha1.GetBootstrapMemberNamesToDecommission(etcd))
	return clusterSize >= minQuorumPreservingClusterSize
}

// runRolloutSteps runs steps in order, short-circuiting on the first step that
// does not continue, otherwise returning ContinueReconcile.
func runRolloutSteps(ctx context.Context, logger logr.Logger, s *podRolloutState, steps ...rolloutStepFn) ctrlutils.ReconcileStepResult {
	for _, step := range steps {
		if result := step(ctx, logger, s); ctrlutils.ShortCircuitReconcileFlow(result) {
			return result
		}
	}
	return ctrlutils.ContinueReconcile()
}

// classifyPods partitions the pod set into outdated and current by revision.
func (r *Reconciler) classifyPods(_ context.Context, logger logr.Logger, s *podRolloutState) ctrlutils.ReconcileStepResult {
	s.podsNotAtTargetRevision, s.podsAtTargetRevision = nil, nil
	for i := range s.pods {
		if kubernetes.IsStatefulSetPodOutdated(&s.pods[i], s.sts) {
			s.podsNotAtTargetRevision = append(s.podsNotAtTargetRevision, s.pods[i])
		} else {
			s.podsAtTargetRevision = append(s.podsAtTargetRevision, s.pods[i])
		}
	}
	logger.V(1).Info("Classified pods", "outdated", len(s.podsNotAtTargetRevision), "current", len(s.podsAtTargetRevision), "updateRevision", s.sts.Status.UpdateRevision)
	return ctrlutils.ContinueReconcile()
}

// completeIfAllUpToDate ends the rollout when no pod is outdated (Step 1).
func (r *Reconciler) completeIfAllUpToDate(_ context.Context, logger logr.Logger, s *podRolloutState) ctrlutils.ReconcileStepResult {
	if len(s.podsNotAtTargetRevision) == 0 {
		logger.V(1).Info("Rollout complete, all pods are up to date")
		return ctrlutils.DoNotRequeue()
	}
	return ctrlutils.ContinueReconcile()
}

// requeueUntilStatefulSetSettled requeues while the StatefulSet status lags its spec, a prior Delete
// has not settled, or the StatefulSet controller has not yet created or removed pods to match
// spec.replicas. Subsequent steps reason about pod revisions, identity and count, so they must not run yet.
func (r *Reconciler) requeueUntilStatefulSetSettled(_ context.Context, logger logr.Logger, s *podRolloutState) ctrlutils.ReconcileStepResult {
	// The StatefulSet controller creates pods before it publishes their revision in its status.
	if s.sts.Status.ObservedGeneration < s.sts.Generation {
		return requeueRollout(logger, fmt.Sprintf("StatefulSet status has not observed generation %d", s.sts.Generation))
	}
	if podNames := terminatingPodNames(s.pods); len(podNames) > 0 {
		return requeueRollout(logger, fmt.Sprintf("pods terminating: %v", podNames))
	}
	if desired := int(ptr.Deref(s.sts.Spec.Replicas, 0)); len(s.pods) != desired {
		return requeueRollout(logger, fmt.Sprintf("pod count %d does not match desired %d", len(s.pods), desired))
	}
	return ctrlutils.ContinueReconcile()
}

func requeueRollout(logger logr.Logger, reason string) ctrlutils.ReconcileStepResult {
	logger.Info("Requeuing rollout", "reason", reason)
	return ctrlutils.ReconcileAfter(requeueAfterInFlight, reason)
}

// listLiveMembers dials the etcd cluster and records its live membership. Any failure holds,
// including a real quorum loss, since every delete needs a live quorum check. Clusters that
// cannot preserve quorum are not dialed.
func (r *Reconciler) listLiveMembers(ctx context.Context, logger logr.Logger, s *podRolloutState) ctrlutils.ReconcileStepResult {
	if !s.quorumPreservable {
		return ctrlutils.ContinueReconcile()
	}
	etcdClient, err := r.clientFactory.NewClient(ctx, r.client, s.etcd)
	if err != nil {
		logger.Info("Holding rollout, failed to create etcd client", "err", err.Error())
		return ctrlutils.ReconcileAfter(requeueAfterInFlight, "failed to create etcd client")
	}
	defer func() {
		if cerr := etcdClient.Close(); cerr != nil {
			logger.Error(cerr, "Failed to close etcd client")
		}
	}()

	members, err := etcdClient.MemberList(ctx)
	if err != nil {
		logger.Info("Holding rollout, failed to list etcd members", "err", err.Error())
		return ctrlutils.ReconcileAfter(requeueAfterInFlight, "failed to list etcd members")
	}
	s.members = members
	return ctrlutils.ContinueReconcile()
}

// deleteNextOutdatedPod selects one candidate, retaining the rejoin gate for
// ready or unknown-readiness candidates and the live quorum guard for every delete
// in clusters that can preserve quorum.
func (r *Reconciler) deleteNextOutdatedPod(ctx context.Context, logger logr.Logger, s *podRolloutState) ctrlutils.ReconcileStepResult {
	pod := selectNextPodForUpdate(s.etcd, s.podsNotAtTargetRevision, s.members)
	if pod == nil {
		return ctrlutils.ReconcileAfter(requeueAfterInFlight, "no pod update candidate selected")
	}
	if readinessOfEtcdContainer(pod) != etcdContainerNotReady {
		if result := r.holdForUpdatedToRejoin(ctx, logger, s); ctrlutils.ShortCircuitReconcileFlow(result) {
			return result
		}
	}
	if !s.quorumPreservable {
		logger.Info("Deleting outdated pod, the cluster is too small to preserve quorum during a restart", "pod", pod.Name)
		return r.deleteSelectedPodAndWait(ctx, logger, pod)
	}
	return r.deleteIfQuorumSafe(ctx, logger, s.etcd, s.members, pod)
}

// holdForUpdatedToRejoin holds until every already-updated pod is participating
// again (Step 3), so a second participating member is never removed while a
// previously-updated one is still recovering.
func (r *Reconciler) holdForUpdatedToRejoin(_ context.Context, logger logr.Logger, s *podRolloutState) ctrlutils.ReconcileStepResult {
	if unready := updatedNonParticipatingPodNames(s.podsAtTargetRevision); len(unready) > 0 {
		logger.Info("Holding rollout until updated pods rejoin quorum", "waitingOn", unready)
		return ctrlutils.ReconcileAfter(requeueAfterInFlight, fmt.Sprintf("waiting for updated pods to rejoin quorum: %v", unready))
	}
	return ctrlutils.ContinueReconcile()
}

// updatedNonParticipatingPodNames returns the names of current revision pods that are
// not participating in quorum.
func updatedNonParticipatingPodNames(current []corev1.Pod) []string {
	var names []string
	for i := range current {
		// A pod participates in quorum only when its etcd container is Ready.
		if readinessOfEtcdContainer(&current[i]) != etcdContainerReady {
			names = append(names, current[i].Name)
		}
	}
	return names
}

// terminatingPodNames returns the names of pods with DeletionTimestamp set.
func terminatingPodNames(pods []corev1.Pod) []string {
	var podNames []string
	for i := range pods {
		if pods[i].DeletionTimestamp != nil {
			podNames = append(podNames, pods[i].Name)
		}
	}
	return podNames
}

// deleteIfQuorumSafe deletes the selected pod only when restarting its etcd member
// keeps a healthy voting quorum. The pod is mapped to its member by the etcd
// member name (which carries spec.memberNamePrefix).
// A pod without a live member is deleted directly: a healthy member is always listed
// under its name, so such a pod cannot reduce the number of healthy voters.
func (r *Reconciler) deleteIfQuorumSafe(ctx context.Context, logger logr.Logger, etcd *druidv1alpha1.Etcd, members etcdmember.Members, pod *corev1.Pod) ctrlutils.ReconcileStepResult {
	memberName := druidv1alpha1.GetMemberName(etcd.Spec.MemberNamePrefix, pod.Name)
	var member *etcdmember.Member
	for i := range members {
		if members[i].Name == memberName {
			member = &members[i]
			break
		}
	}
	if member == nil {
		logger.Info("Deleting outdated pod that has no live etcd member", "pod", pod.Name, "member", memberName)
		return r.deleteSelectedPodAndWait(ctx, logger, pod)
	}
	canRestart, err := etcdmember.CanRestartMemberWithoutLosingQuorum(members, member.ID)
	if err != nil {
		logger.Info("Holding rollout, cannot evaluate quorum for the selected member", "pod", pod.Name, "member", memberName, "err", err.Error())
		return ctrlutils.ReconcileAfter(requeueAfterInFlight, fmt.Sprintf("cannot evaluate quorum for pod %s", pod.Name))
	}
	if !canRestart {
		logger.Info("Holding rollout, restarting the selected member would break quorum", "pod", pod.Name, "member", memberName)
		return ctrlutils.ReconcileAfter(requeueAfterInFlight, fmt.Sprintf("restarting pod %s would break quorum", pod.Name))
	}
	logger.Info("Deleting outdated pod", "pod", pod.Name)
	return r.deleteSelectedPodAndWait(ctx, logger, pod)
}

// deleteSelectedPodAndWait issues a Delete for the pod and waits until the local cache observes the
// resulting terminating state, to make sure successive reconciles do not see stale pre-delete state.
func (r *Reconciler) deleteSelectedPodAndWait(ctx context.Context, logger logr.Logger, pod *corev1.Pod) ctrlutils.ReconcileStepResult {
	deleted, err := r.deleteSelectedPod(ctx, logger, pod)
	if err != nil {
		return ctrlutils.ReconcileWithError(err)
	}
	if deleted {
		if err := r.waitForPodDeletionObserved(ctx, logger, pod); err != nil {
			return ctrlutils.ReconcileWithError(err)
		}
	}
	return ctrlutils.ReconcileAfter(requeueAfterInFlight, fmt.Sprintf("deleted pod %s; waiting for it to be recreated at the update revision", pod.Name))
}

// deleteSelectedPod deletes a single pod, guarding against a pod that is already
// terminating, already gone, or replaced by a pod with the same name.
// It reports whether this call was able to issue the Delete.
func (r *Reconciler) deleteSelectedPod(ctx context.Context, logger logr.Logger, pod *corev1.Pod) (bool, error) {
	if pod.DeletionTimestamp != nil {
		logger.V(1).Info("Selected pod is already terminating, skipping delete", "pod", pod.Name)
		return false, nil
	}
	// The UID precondition keeps a stale cache from deleting a recreated pod of the same name.
	if err := r.client.Delete(ctx, pod, client.Preconditions{UID: &pod.UID}); err != nil {
		if apierrors.IsNotFound(err) || apierrors.IsConflict(err) {
			logger.V(1).Info("Pod already deleted or replaced by another actor", "pod", pod.Name)
			return false, nil
		}
		return false, fmt.Errorf("failed to delete pod %s/%s: %w", pod.Namespace, pod.Name, err)
	}
	return true, nil
}

// waitForPodDeletionObserved blocks until the local cache reflects the pod's
// deletion or the poll timeout expires.
func (r *Reconciler) waitForPodDeletionObserved(ctx context.Context, logger logr.Logger, pod *corev1.Pod) error {
	err := wait.PollUntilContextTimeout(ctx, podDeletionPollInterval, podDeletionPollTimeout, true,
		func(ctx context.Context) (bool, error) {
			observed := &corev1.Pod{}
			errGetPod := r.client.Get(ctx, client.ObjectKeyFromObject(pod), observed)
			if apierrors.IsNotFound(errGetPod) {
				return true, nil
			}
			if errGetPod != nil {
				return false, errGetPod
			}
			return observed.DeletionTimestamp != nil, nil
		})
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			logger.V(1).Info("Timed out waiting for pod deletion to be observed, proceeding", "pod", pod.Name, "timeout", podDeletionPollTimeout)
			return nil
		}
		return fmt.Errorf("waiting for pod %s/%s deletion to be observed: %w", pod.Namespace, pod.Name, err)
	}
	return nil
}
