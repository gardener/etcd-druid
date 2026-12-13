// SPDX-FileCopyrightText: 2026 SAP SE or an SAP affiliate company and Gardener contributors
//
// SPDX-License-Identifier: Apache-2.0

package ondelete

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/gardener/etcd-druid/api/core/v1alpha1/crds"
	"github.com/gardener/etcd-druid/test/it/assets"
	"github.com/gardener/etcd-druid/test/it/setup"
	testutils "github.com/gardener/etcd-druid/test/utils"

	appsv1 "k8s.io/api/apps/v1"
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	. "github.com/onsi/gomega"
)

const testNamespacePrefix = "ondelete-reconciler-test"

var sharedITTestEnv setup.DruidTestEnvironment

func TestMain(m *testing.M) {
	k8sVersion, err := assets.GetK8sVersionFromEnv()
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "Failed to get the kubernetes version: %v\n", err)
		os.Exit(1)
	}
	if _, err := crds.IsK8sVersionEqualToOrAbove129(k8sVersion); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "failed to compare k8s version: %v\n", err)
		os.Exit(1)
	}
	etcdCrd, err := assets.GetEtcdCrd(k8sVersion)
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "failed to get Etcd CRD: %v\n", err)
		os.Exit(1)
	}
	var closer setup.DruidTestEnvCloser
	sharedITTestEnv, closer, err = setup.NewDruidTestEnvironment("ondelete-reconciler", []*apiextensionsv1.CustomResourceDefinition{etcdCrd})
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "failed to create integration test environment: %v\n", err)
		os.Exit(1)
	}
	exitCode := m.Run()
	closer()
	os.Exit(exitCode)
}

func TestOnDeleteReconciler(t *testing.T) {
	env := initializeOnDeleteReconcilerTestEnv(t, sharedITTestEnv)

	tests := []struct {
		name string
		fn   func(t *testing.T, ns string, env reconcilerTestEnv)
	}{
		{"controller-boots-without-error-when-no-statefulset-exists", testControllerBootsWithoutError},
		{"rollingupdate-statefulset-is-ignored-by-the-controller", testRollingUpdateStsIgnored},
		{"happy-path-rollout-deletes-outdated-pods-one-at-a-time", testHappyPathRollout},
		{"two-member-rollout-deletes-outdated-pods-one-at-a-time", testTwoMemberRollout},
		{"holds-participating-outdated-pods-while-an-updated-pod-is-not-ready", testHoldsWhileUpdatedPodNotReady},
		{"deletes-ready-outdated-pod-only-after-updated-pods-are-ready", testDeletesOutdatedPodAfterUpdatedPodsReady},
		{"scale-up-holds-top-gate-until-pod-count-matches-desired", testScaleUpHoldsTopGate},
		{"quorum-veto-holds-when-a-delete-would-break-quorum", testQuorumVetoHolds},
		{"selects-a-follower-for-deletion-before-observed-leader", testSelectsFollowerBeforeObservedLeader},
		{"scale-up-with-template-change-replaces-existing-pod-after-new-pods-are-ready", testScaleUpWithTemplateChange},
	}

	g := NewWithT(t)
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ns := testutils.GenerateTestNamespaceName(t, testNamespacePrefix, 8)
			g.Expect(env.itTestEnv.CreateTestNamespace(ns)).To(Succeed())
			t.Logf("running test %q in namespace %q", t.Name(), ns)
			tc.fn(t, ns, env)
		})
	}
}

// testControllerBootsWithoutError is a basic sanity check after the controller is registered & started.
func testControllerBootsWithoutError(t *testing.T, ns string, env reconcilerTestEnv) {
	g := NewWithT(t)
	cl := env.itTestEnv.GetClient()
	sts := &appsv1.StatefulSet{}
	err := cl.Get(env.itTestEnv.GetContext(), client.ObjectKey{Name: "nonexistent", Namespace: ns}, sts)
	g.Expect(client.IgnoreNotFound(err)).To(Succeed())
}

// testHappyPathRollout simulates a full rollout of a 3-member cluster.
func testHappyPathRollout(t *testing.T, ns string, env reconcilerTestEnv) {
	expectOneAtATimeRollout(t, ns, env, 3)
}

// testTwoMemberRollout verifies that a 2-member cluster, which cannot keep quorum
// while any member is down, still rolls out one pod at a time instead of holding.
func testTwoMemberRollout(t *testing.T, ns string, env reconcilerTestEnv) {
	expectOneAtATimeRollout(t, ns, env, 2)
}

// expectOneAtATimeRollout drives a full rollout and asserts that each replaced pod
// becomes Ready before the next one is deleted. Envtest runs no StatefulSet
// controller, so the test recreates each deleted pod at the new revision and
// decides when it becomes Ready.
func expectOneAtATimeRollout(t *testing.T, ns string, env reconcilerTestEnv, replicas int32) {
	ctx := env.itTestEnv.GetContext()
	cl := env.itTestEnv.GetClient()
	g := NewWithT(t)

	_, sts := createEtcdAndStatefulSet(ctx, t, cl, ns, replicas)
	unavailablePods := func() []string { return unavailablePodNames(ctx, cl, sts) }
	createStsPods(ctx, t, cl, sts, int(replicas), "rev-a", true)
	setStsUpdateRevision(ctx, t, cl, sts, "rev-a")
	g.Eventually(unavailablePods, 10*time.Second, 200*time.Millisecond).Should(BeEmpty())
	g.Consistently(unavailablePods, 3*time.Second, 500*time.Millisecond).Should(BeEmpty())

	setStsUpdateRevision(ctx, t, cl, sts, "rev-b")
	var replacedOrdinals []int
	for range replicas {
		var deleted []int
		g.Eventually(func() []int {
			deleted = deletedPodOrdinals(ctx, cl, sts)
			return deleted
		}, 30*time.Second, 200*time.Millisecond).Should(HaveLen(1))
		replacedOrdinals = append(replacedOrdinals, deleted[0])

		recreated := createStsPod(ctx, t, cl, sts, deleted[0], "rev-b", false)
		// While the recreated pod is not Ready, no other pod may be deleted.
		g.Consistently(unavailablePods, 3*time.Second, 200*time.Millisecond).Should(ConsistOf(recreated.Name))
		setPodReady(ctx, t, cl, recreated, true)
	}

	expectedOrdinals := make([]int, 0, replicas)
	for i := range int(replicas) {
		expectedOrdinals = append(expectedOrdinals, i)
	}
	g.Expect(replacedOrdinals).To(ConsistOf(expectedOrdinals))
	g.Eventually(unavailablePods, 10*time.Second, 200*time.Millisecond).Should(BeEmpty())
	g.Consistently(unavailablePods, 3*time.Second, 500*time.Millisecond).Should(BeEmpty())
}

// testHoldsWhileUpdatedPodNotReady verifies that while a pod at the target
// revision is not Ready (it has not rejoined quorum), no participating
// outdated pod is deleted, and that the rollout continues once it is Ready.
func testHoldsWhileUpdatedPodNotReady(t *testing.T, ns string, env reconcilerTestEnv) {
	ctx := env.itTestEnv.GetContext()
	cl := env.itTestEnv.GetClient()

	_, sts := createEtcdAndStatefulSet(ctx, t, cl, ns, 3)
	// p0 was recreated by a prior delete and is still coming up; deleting p1 or p2 now would drop quorum.
	pods := createStsPodsWithRevisionAndReady(ctx, t, cl, sts, []podSpec{
		{revision: "rev-new", ready: false},
		{revision: "rev-old", ready: true},
		{revision: "rev-old", ready: true},
	})
	setStsUpdateRevision(ctx, t, cl, sts, "rev-new")

	consistentlyPodNotDeleted(ctx, t, cl, stsPodKey(sts, 1), 5*time.Second, 500*time.Millisecond)
	consistentlyPodNotDeleted(ctx, t, cl, stsPodKey(sts, 2), 5*time.Second, 500*time.Millisecond)

	setPodReady(ctx, t, cl, pods[0], true)
	g := NewWithT(t)
	g.Eventually(func() []int { return deletedPodOrdinals(ctx, cl, sts) }, 30*time.Second, 500*time.Millisecond).Should(HaveLen(1))
}

// testDeletesOutdatedPodAfterUpdatedPodsReady verifies that a Ready outdated pod
// is retained while the updated pods are not Ready, and is deleted once they are.
func testDeletesOutdatedPodAfterUpdatedPodsReady(t *testing.T, ns string, env reconcilerTestEnv) {
	ctx := env.itTestEnv.GetContext()
	cl := env.itTestEnv.GetClient()

	_, sts := createEtcdAndStatefulSet(ctx, t, cl, ns, 3)
	pods := createStsPodsWithRevisionAndReady(ctx, t, cl, sts, []podSpec{
		{revision: "rev-old", ready: true},
		{revision: "rev-new", ready: false},
		{revision: "rev-new", ready: false},
	})
	setStsUpdateRevision(ctx, t, cl, sts, "rev-new")

	consistentlyPodNotDeleted(ctx, t, cl, stsPodKey(sts, 0), 5*time.Second, 500*time.Millisecond)

	setPodReady(ctx, t, cl, pods[1], true)
	setPodReady(ctx, t, cl, pods[2], true)
	g := NewWithT(t)
	g.Eventually(func() []int { return deletedPodOrdinals(ctx, cl, sts) }, 30*time.Second, 500*time.Millisecond).Should(Equal([]int{0}))
}

// testScaleUpHoldsTopGate covers the "1 -> 3 replicas + template change"
// scenario: only p0 exists on rev-old, sts.Spec.Replicas=3, updateRevision=rev-new.
// The top gate must hold on "pod count below desired" and p0 must NOT be
// deleted.
func testScaleUpHoldsTopGate(t *testing.T, ns string, env reconcilerTestEnv) {
	ctx := env.itTestEnv.GetContext()
	cl := env.itTestEnv.GetClient()

	_, sts := createEtcdAndStatefulSet(ctx, t, cl, ns, 3)
	// Only 1 of 3 pods exists, as if the STS controller has just been asked
	// to scale up but has not yet created p1 and p2.
	createStsPods(ctx, t, cl, sts, 1, "rev-old", true)
	setStsUpdateRevision(ctx, t, cl, sts, "rev-new")

	consistentlyPodNotDeleted(ctx, t, cl, stsPodKey(sts, 0), 5*time.Second, 500*time.Millisecond)
}

// testQuorumVetoHolds verifies that when the live cluster is one failure away
// from losing quorum, the controller refuses to delete an outdated pod whose
// restart would breach quorum, and continues once the cluster is healthy again.
func testQuorumVetoHolds(t *testing.T, ns string, env reconcilerTestEnv) {
	ctx := env.itTestEnv.GetContext()
	cl := env.itTestEnv.GetClient()

	// member-0 is updated but Unhealthy: restarting member-1 or member-2 would
	// leave 1 of 3 voters healthy, below the quorum of 2.
	env.etcdClient.SetMembers(liveMembers(3, healthyExcept(0)))
	t.Cleanup(func() { env.etcdClient.SetMembers(liveMembers(3, healthyExcept())) })

	_, sts := createEtcdAndStatefulSet(ctx, t, cl, ns, 3)
	// All pods look participating to Kubernetes; only the live etcd view shows
	// member-0 unhealthy, so the quorum check is what must stop the delete.
	createStsPodsWithRevisionAndReady(ctx, t, cl, sts, []podSpec{
		{revision: "rev-new", ready: true},
		{revision: "rev-old", ready: true},
		{revision: "rev-old", ready: true},
	})
	setStsUpdateRevision(ctx, t, cl, sts, "rev-new")

	for ordinal := range 3 {
		consistentlyPodNotDeleted(ctx, t, cl, stsPodKey(sts, ordinal), 5*time.Second, 500*time.Millisecond)
	}

	env.etcdClient.SetMembers(liveMembers(3, healthyExcept()))
	g := NewWithT(t)
	g.Eventually(func() []int { return deletedPodOrdinals(ctx, cl, sts) }, 30*time.Second, 500*time.Millisecond).Should(HaveLen(1))
}

// testRollingUpdateStsIgnored verifies that a StatefulSet on the RollingUpdate
// strategy is never acted on, even when its pods are on an outdated revision.
// Pod events bypass the StatefulSet predicate, so this exercises the strategy
// guard in Reconcile.
func testRollingUpdateStsIgnored(t *testing.T, ns string, env reconcilerTestEnv) {
	ctx := env.itTestEnv.GetContext()
	cl := env.itTestEnv.GetClient()

	_, sts := createEtcdAndStatefulSet(ctx, t, cl, ns, 3)
	// Flip the strategy to RollingUpdate after creation so the ondelete
	// controller's predicate rejects every event on this STS.
	patchStsUpdateStrategy(ctx, t, cl, sts, appsv1.RollingUpdateStatefulSetStrategyType)
	createStsPods(ctx, t, cl, sts, 3, "rev-old", true)
	setStsUpdateRevision(ctx, t, cl, sts, "rev-new")

	for ordinal := range 3 {
		consistentlyPodNotDeleted(ctx, t, cl, stsPodKey(sts, ordinal), 3*time.Second, 500*time.Millisecond)
	}
}

// testSelectsFollowerBeforeObservedLeader verifies that when all outdated pods
// are participating, the controller deletes a follower before the leader
// reported by the live member list.
func testSelectsFollowerBeforeObservedLeader(t *testing.T, ns string, env reconcilerTestEnv) {
	ctx := env.itTestEnv.GetContext()
	cl := env.itTestEnv.GetClient()

	// The leader is at the highest ordinal, which an ordinal-only pick would choose first.
	const leaderOrdinal = 2
	env.etcdClient.SetMembers(liveMembersWithLeader(3, leaderOrdinal, healthyExcept()))
	t.Cleanup(func() { env.etcdClient.SetMembers(liveMembers(3, healthyExcept())) })

	_, sts := createEtcdAndStatefulSet(ctx, t, cl, ns, 3)
	createStsPods(ctx, t, cl, sts, 3, "rev-old", true)
	setStsUpdateRevision(ctx, t, cl, sts, "rev-new")

	g := NewWithT(t)
	g.Eventually(func() []int { return deletedPodOrdinals(ctx, cl, sts) }, 30*time.Second, 500*time.Millisecond).Should(HaveLen(1))
	consistentlyPodNotDeleted(ctx, t, cl, stsPodKey(sts, leaderOrdinal), 5*time.Second, 500*time.Millisecond)
}

// testScaleUpWithTemplateChange covers scaling from 1 -> 3 replicas with a template change in the same update.
// The existing member (p0, on the old revision) is retained while p1/p2 are missing and while they are not
// Ready, and is replaced only once both have joined.
func testScaleUpWithTemplateChange(t *testing.T, ns string, env reconcilerTestEnv) {
	ctx := env.itTestEnv.GetContext()
	cl := env.itTestEnv.GetClient()

	_, sts := createEtcdAndStatefulSet(ctx, t, cl, ns, 3)
	createStsPods(ctx, t, cl, sts, 1, "rev-old", true)
	setStsUpdateRevision(ctx, t, cl, sts, "rev-new")
	consistentlyPodNotDeleted(ctx, t, cl, stsPodKey(sts, 0), 5*time.Second, 500*time.Millisecond)

	p1 := createStsPod(ctx, t, cl, sts, 1, "rev-new", false)
	p2 := createStsPod(ctx, t, cl, sts, 2, "rev-new", false)
	consistentlyPodNotDeleted(ctx, t, cl, stsPodKey(sts, 0), 5*time.Second, 500*time.Millisecond)

	setPodReady(ctx, t, cl, p1, true)
	setPodReady(ctx, t, cl, p2, true)
	g := NewWithT(t)
	g.Eventually(func() []int { return deletedPodOrdinals(ctx, cl, sts) }, 30*time.Second, 500*time.Millisecond).Should(Equal([]int{0}))
}
