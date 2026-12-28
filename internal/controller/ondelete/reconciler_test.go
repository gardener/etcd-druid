// SPDX-FileCopyrightText: 2026 SAP SE or an SAP affiliate company and Gardener contributors
//
// SPDX-License-Identifier: Apache-2.0

package ondelete

import (
	"context"
	"testing"

	druidconfigv1alpha1 "github.com/gardener/etcd-druid/api/config/v1alpha1"
	druidv1alpha1 "github.com/gardener/etcd-druid/api/core/v1alpha1"
	etcdclientfake "github.com/gardener/etcd-druid/internal/client/etcd/fake"
	"github.com/gardener/etcd-druid/internal/client/kubernetes"
	mockmanager "github.com/gardener/etcd-druid/internal/mock/controller-runtime/manager"
	testutils "github.com/gardener/etcd-druid/test/utils"

	"github.com/go-logr/logr"
	"go.uber.org/mock/gomock"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	. "github.com/onsi/gomega"
)

func TestNewReconciler(t *testing.T) {
	tests := []struct {
		name          string
		input         druidconfigv1alpha1.OnDeleteControllerConfiguration
		expectedSyncs int
	}{
		{
			name:          "explicit ConcurrentSyncs is preserved",
			input:         druidconfigv1alpha1.OnDeleteControllerConfiguration{ConcurrentSyncs: ptr.To(7)},
			expectedSyncs: 7,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g := NewWithT(t)
			mockCtrl := gomock.NewController(t)
			mgr := mockmanager.NewMockManager(mockCtrl)
			mgr.EXPECT().GetClient().AnyTimes().Return(testutils.NewTestClientBuilder().Build())

			r := NewReconciler(mgr, tc.input, &etcdclientfake.Factory{})
			g.Expect(r).ToNot(BeNil())
			g.Expect(r.config.ConcurrentSyncs).ToNot(BeNil())
			g.Expect(*r.config.ConcurrentSyncs).To(Equal(tc.expectedSyncs))
		})
	}
}

func TestReconcile_BailsOut(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name         string
		buildObjects func() []client.Object
	}{
		{
			name: "StatefulSet not found -> no-op",
			buildObjects: func() []client.Object {
				return nil
			},
		},
		{
			name: "StatefulSet on RollingUpdate -> no-op",
			buildObjects: func() []client.Object {
				sts := stsFixtureWithOwner(testStsName, testStsNamespace, testRevNew, 3)
				sts.Spec.UpdateStrategy.Type = appsv1.RollingUpdateStatefulSetStrategyType
				return []client.Object{sts, etcdFixture()}
			},
		},
		{
			name: "StatefulSet with empty updateRevision -> no-op",
			buildObjects: func() []client.Object {
				sts := stsFixtureWithOwner(testStsName, testStsNamespace, "", 3)
				return []client.Object{sts, etcdFixture()}
			},
		},
		{
			name: "StatefulSet with no owning Etcd -> no-op",
			buildObjects: func() []client.Object {
				sts := stsFixtureWithOwner(testStsName, testStsNamespace, testRevNew, 3)
				sts.OwnerReferences = nil
				return []client.Object{sts}
			},
		},
		{
			name: "StatefulSet whose owning Etcd is being deleted -> no-op",
			buildObjects: func() []client.Object {
				sts := stsFixtureWithOwner(testStsName, testStsNamespace, testRevNew, 3)
				etcd := etcdFixture()
				now := metav1.Now()
				etcd.DeletionTimestamp = &now
				etcd.Finalizers = []string{"kubernetes"}
				return []client.Object{sts, etcd}
			},
		},
	}

	t.Parallel()
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			g := NewWithT(t)
			// An outdated, not-ready pod in a healthy cluster would be deleted if the reconcile did not bail out.
			pod := makeStsPod(testStsName+"-0", testStsNamespace, testRevOld, false)
			objs := append(tc.buildObjects(), pod,
				makeStsPod(testStsName+"-1", testStsNamespace, testRevNew, true),
				makeStsPod(testStsName+"-2", testStsNamespace, testRevNew, true))
			cl := testutils.NewTestClientBuilder().WithScheme(kubernetes.Scheme).WithObjects(objs...).Build()
			r := &Reconciler{client: cl, logger: logr.Discard(), clientFactory: healthyFactory(3)}
			result, err := r.Reconcile(ctx, ctrl.Request{NamespacedName: types.NamespacedName{Name: testStsName, Namespace: testStsNamespace}})
			g.Expect(err).ToNot(HaveOccurred())
			g.Expect(result.RequeueAfter).To(BeZero())
			g.Expect(cl.Get(ctx, client.ObjectKeyFromObject(pod), &corev1.Pod{})).To(Succeed())
		})
	}
}

func TestReconcile_DrivesProcedureWhenEligible(t *testing.T) {
	ctx := context.Background()
	g := NewWithT(t)

	sts := stsFixtureWithOwner(testStsName, testStsNamespace, testRevNew, 3)
	etcd := etcdFixture()

	// All three replicas present: p0 is outdated and non-participating (Step 2
	// target), p1 and p2 are current-revision and participating.
	p0 := makeStsPod(testStsName+"-0", testStsNamespace, testRevOld, false)
	p1 := makeStsPod(testStsName+"-1", testStsNamespace, testRevNew, true)
	p2 := makeStsPod(testStsName+"-2", testStsNamespace, testRevNew, true)
	cl := testutils.NewTestClientBuilder().WithScheme(kubernetes.Scheme).WithObjects(sts, etcd, p0, p1, p2).Build()
	r := &Reconciler{client: cl, logger: logr.Discard(), clientFactory: healthyFactory(3)}

	result, err := r.Reconcile(ctx, ctrl.Request{NamespacedName: types.NamespacedName{Name: sts.Name, Namespace: sts.Namespace}})
	g.Expect(err).ToNot(HaveOccurred())
	g.Expect(result.RequeueAfter).To(BeNumerically(">", 0))

	// p0 deleted from the fake client.
	err = cl.Get(ctx, client.ObjectKeyFromObject(p0), &corev1.Pod{})
	g.Expect(err).To(HaveOccurred())
}

func TestGetOwningEtcd(t *testing.T) {
	tests := []struct {
		name         string
		removeOwner  bool
		etcdPresent  bool
		etcdUID      types.UID
		expectedEtcd bool
	}{
		{name: "returns nil when no Etcd owner reference is set", removeOwner: true},
		{name: "returns nil when the owning Etcd does not exist"},
		{name: "returns nil when an Etcd with the owner's name was recreated with a different UID", etcdPresent: true, etcdUID: "recreated-uid"},
		{name: "returns the Etcd when the owner exists", etcdPresent: true, expectedEtcd: true},
	}

	ctx := context.Background()
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g := NewWithT(t)
			sts := stsFixtureWithOwner(testStsName, testStsNamespace, testRevNew, 3)
			if tc.removeOwner {
				sts.OwnerReferences = nil
			}
			objs := []client.Object{sts}
			if tc.etcdPresent {
				etcd := etcdFixture()
				if tc.etcdUID != "" {
					etcd.UID = tc.etcdUID
				}
				objs = append(objs, etcd)
			}
			cl := testutils.NewTestClientBuilder().WithScheme(kubernetes.Scheme).WithObjects(objs...).Build()
			r := &Reconciler{client: cl, logger: logr.Discard()}

			got, err := r.getOwningEtcd(ctx, sts)
			g.Expect(err).ToNot(HaveOccurred())
			if !tc.expectedEtcd {
				g.Expect(got).To(BeNil())
				return
			}
			g.Expect(got).ToNot(BeNil())
			g.Expect(got.Name).To(Equal(testStsName))
		})
	}
}

// stsFixtureWithOwner builds an OnDelete StatefulSet with the standard test
// selector and an OwnerReference pointing at etcdFixture().
func stsFixtureWithOwner(name, namespace, updateRevision string, replicas int32) *appsv1.StatefulSet {
	sts := stsFixture(name, namespace, updateRevision, replicas)
	sts.OwnerReferences = []metav1.OwnerReference{{
		APIVersion: druidv1alpha1.SchemeGroupVersion.String(),
		Kind:       "Etcd",
		Name:       name,
		UID:        "some-uid",
		Controller: ptr.To(true),
	}}
	return sts
}

// etcdFixture builds a minimal Etcd resource matching stsFixtureWithOwner.
func etcdFixture() *druidv1alpha1.Etcd {
	return &druidv1alpha1.Etcd{
		ObjectMeta: metav1.ObjectMeta{Name: testStsName, Namespace: testStsNamespace, UID: "some-uid"},
		Spec:       druidv1alpha1.EtcdSpec{Replicas: 3},
	}
}
