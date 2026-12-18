// SPDX-FileCopyrightText: Contributors to the Gardener project
//
// SPDX-License-Identifier: Apache-2.0

package recoverfromquorumloss

import (
	"context"
	"fmt"
	"testing"
	"time"

	druidapicommon "github.com/gardener/etcd-druid/api/common"
	druidv1alpha1 "github.com/gardener/etcd-druid/api/core/v1alpha1"
	"github.com/gardener/etcd-druid/internal/client/kubernetes"
	"github.com/gardener/etcd-druid/internal/common"
	taskhandler "github.com/gardener/etcd-druid/internal/controller/etcdopstask/handler"
	druiderr "github.com/gardener/etcd-druid/internal/errors"
	"github.com/gardener/etcd-druid/test/utils"

	appsv1 "k8s.io/api/apps/v1"
	coordinationv1 "k8s.io/api/coordination/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/yaml"

	. "github.com/onsi/gomega"
)

// ---- Test helper functions ----

// buildEtcdOpsTask creates an EtcdOpsTask for the RecoverFromQuorumLoss handler with optional config.
// The confirmation annotation `druid.gardener.cloud/confirm-recovery: "true"` is seeded by default so that
// the gate at the start of Execute() does not block the test. Tests that exercise the gate
// directly should remove or mutate this annotation explicitly.
func buildEtcdOpsTask(etcdName, namespace string, cfg *druidv1alpha1.RecoverFromQuorumLossConfig) *druidv1alpha1.EtcdOpsTask {
	task := utils.EtcdOpsTaskBuilderWithDefaults("test-recover-task", namespace).
		WithEtcdName(etcdName).
		WithRecoverFromQuorumLossConfig(cfg).
		Build()
	if task.Annotations == nil {
		task.Annotations = map[string]string{}
	}
	task.Annotations[confirmAnnotation] = confirmAnnotationValue
	return task
}

// createEtcd creates an Etcd resource for testing with configurable replicas, readiness, TLS, and backup store.
// When ready=false, the Ready condition is seeded as False with reason QuorumLost so that the
// RecoverFromQuorumLoss admit check (which requires this exact signal) accepts the cluster as
// applicable. Tests that need a different Ready state (e.g. Unknown, missing, or False with a
// non-QuorumLost reason) should mutate etcd.Status.Conditions after calling this helper.
func createEtcd(name, namespace string, replicas int32, ready bool, withPeerTLS bool, withClientTLS bool) *druidv1alpha1.Etcd {
	eb := utils.EtcdBuilderWithoutDefaults(name, namespace).WithReplicas(replicas)
	if withPeerTLS {
		eb = eb.WithPeerTLS()
	}
	if withClientTLS {
		eb = eb.WithClientTLS()
	}
	etcd := eb.Build()
	if ready {
		etcd.Status.Ready = ptr.To(true)
		etcd.Status.Conditions = []druidv1alpha1.Condition{
			{
				Type:    druidv1alpha1.ConditionTypeReady,
				Status:  druidv1alpha1.ConditionTrue,
				Reason:  "Quorate",
				Message: "etcd is ready for testing purposes",
			},
		}
	} else {
		etcd.Status.Ready = ptr.To(false)
		etcd.Status.Conditions = []druidv1alpha1.Condition{
			{
				Type:    druidv1alpha1.ConditionTypeReady,
				Status:  druidv1alpha1.ConditionFalse,
				Reason:  "QuorumLost",
				Message: "etcd has lost quorum for testing purposes",
			},
		}
	}
	return etcd
}

// buildMemberStatuses returns a slice of Ready EtcdMemberStatus entries of length count,
// mirroring the status the etcd controller would report once all members have re-registered
// after a scale-out. The recovery flow's stepWaitEtcdReady gate requires the member count to
// match the desired replica count, so the success-path tests must populate Status.Members.
func buildMemberStatuses(etcd *druidv1alpha1.Etcd, count int32) []druidv1alpha1.EtcdMemberStatus {
	members := make([]druidv1alpha1.EtcdMemberStatus, 0, count)
	for i := range int(count) {
		members = append(members, druidv1alpha1.EtcdMemberStatus{
			Name:   druidv1alpha1.GetOrdinalPodName(etcd.ObjectMeta, i),
			Status: druidv1alpha1.EtcdMemberStatusReady,
			Reason: "test",
		})
	}
	return members
}

// createEtcdWithBackup creates an Etcd resource with a local backup store configured.
// The BackupReady condition is set to True by default; tests that need a different status
// (False, Unknown, missing) should mutate etcd.Status.Conditions after calling this helper.
// The Ready condition follows the same pattern as createEtcd: False+QuorumLost when ready=false,
// True+Quorate when ready=true.
func createEtcdWithBackup(name, namespace string, replicas int32, ready bool) *druidv1alpha1.Etcd {
	eb := utils.EtcdBuilderWithoutDefaults(name, namespace).WithReplicas(replicas).WithProviderLocal("test-prefix")
	etcd := eb.Build()
	backupReadyCondition := druidv1alpha1.Condition{
		Type:    druidv1alpha1.ConditionTypeBackupReady,
		Status:  druidv1alpha1.ConditionTrue,
		Message: "backup is ready for testing purposes",
	}
	if ready {
		etcd.Status.Ready = ptr.To(true)
		etcd.Status.Conditions = []druidv1alpha1.Condition{
			{
				Type:    druidv1alpha1.ConditionTypeReady,
				Status:  druidv1alpha1.ConditionTrue,
				Reason:  "Quorate",
				Message: "etcd is ready for testing purposes",
			},
			backupReadyCondition,
		}
	} else {
		etcd.Status.Ready = ptr.To(false)
		etcd.Status.Conditions = []druidv1alpha1.Condition{
			{
				Type:    druidv1alpha1.ConditionTypeReady,
				Status:  druidv1alpha1.ConditionFalse,
				Reason:  "QuorumLost",
				Message: "etcd has lost quorum for testing purposes",
			},
			backupReadyCondition,
		}
	}
	return etcd
}

// buildConfigMapWithEtcdConfig creates a ConfigMap with the etcd config YAML for the given Etcd.
// It mirrors the structure generated by internal/component/configmap/etcdconfig.go.
func buildConfigMapWithEtcdConfig(etcd *druidv1alpha1.Etcd) (*corev1.ConfigMap, error) {
	peerSvcName := druidv1alpha1.GetPeerServiceName(etcd.ObjectMeta)
	peerScheme := "http"
	if etcd.Spec.Etcd.PeerUrlTLS != nil {
		peerScheme = "https"
	}
	clientScheme := "http"
	if etcd.Spec.Etcd.ClientUrlTLS != nil {
		clientScheme = "https"
	}
	peerPort := common.DefaultPortEtcdPeer
	if etcd.Spec.Etcd.ServerPort != nil {
		peerPort = *etcd.Spec.Etcd.ServerPort
	}
	clientPort := druidapicommon.DefaultPortEtcdClient
	if etcd.Spec.Etcd.ClientPort != nil {
		clientPort = *etcd.Spec.Etcd.ClientPort
	}
	initialCluster := ""
	for i := range int(etcd.Spec.Replicas) {
		podName := druidv1alpha1.GetOrdinalPodName(etcd.ObjectMeta, i)
		entry := fmt.Sprintf("%s=%s://%s.%s.%s.svc:%d",
			podName, peerScheme, podName, peerSvcName, etcd.Namespace, peerPort)
		if i > 0 {
			initialCluster += ","
		}
		initialCluster += entry
	}
	advertisePeerURLs := make(map[string][]string)
	advertiseClientURLs := make(map[string][]string)
	for i := range int(etcd.Spec.Replicas) {
		podName := druidv1alpha1.GetOrdinalPodName(etcd.ObjectMeta, i)
		advertisePeerURLs[podName] = []string{
			fmt.Sprintf("%s://%s.%s.%s.svc:%d", peerScheme, podName, peerSvcName, etcd.Namespace, peerPort),
		}
		advertiseClientURLs[podName] = []string{
			fmt.Sprintf("%s://%s.%s.%s.svc:%d", clientScheme, podName, peerSvcName, etcd.Namespace, clientPort),
		}
	}
	etcdCfg := map[string]interface{}{
		"name":                        "etcd-config",
		"initial-cluster":             initialCluster,
		"initial-cluster-state":       "new",
		"initial-advertise-peer-urls": advertisePeerURLs,
		"advertise-client-urls":       advertiseClientURLs,
		"listen-peer-urls":            fmt.Sprintf("%s://0.0.0.0:%d", peerScheme, peerPort),
		"listen-client-urls":          fmt.Sprintf("%s://0.0.0.0:%d", clientScheme, clientPort),
	}
	configBytes, err := yaml.Marshal(etcdCfg)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal etcd config: %w", err)
	}
	return &corev1.ConfigMap{
		ObjectMeta: metav1.ObjectMeta{
			Name:      druidv1alpha1.GetConfigMapName(etcd.ObjectMeta),
			Namespace: etcd.Namespace,
		},
		Data: map[string]string{
			common.EtcdConfigFileName: string(configBytes),
		},
	}, nil
}

// buildStatefulSet creates a StatefulSet for the given Etcd with the specified desired and running replicas.
func buildStatefulSet(etcd *druidv1alpha1.Etcd, desiredReplicas int32, runningReplicas int32) *appsv1.StatefulSet {
	return &appsv1.StatefulSet{
		ObjectMeta: metav1.ObjectMeta{
			Name:      druidv1alpha1.GetStatefulSetName(etcd.ObjectMeta),
			Namespace: etcd.Namespace,
		},
		Spec: appsv1.StatefulSetSpec{
			Replicas: ptr.To(desiredReplicas),
		},
		Status: appsv1.StatefulSetStatus{
			Replicas:      runningReplicas,
			ReadyReplicas: runningReplicas,
		},
	}
}

// buildReadyPod creates a Pod in Running state with the Ready condition set to True.
func buildReadyPod(etcd *druidv1alpha1.Etcd) *corev1.Pod {
	return &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:      druidv1alpha1.GetOrdinalPodName(etcd.ObjectMeta, 0),
			Namespace: etcd.Namespace,
		},
		Status: corev1.PodStatus{
			Phase: corev1.PodRunning,
			Conditions: []corev1.PodCondition{
				{
					Type:   corev1.PodReady,
					Status: corev1.ConditionTrue,
				},
			},
		},
	}
}

// TestNewHandlerTimeoutConfig tests that New() correctly reads timeout values from the task config.
func TestNewHandlerTimeoutConfig(t *testing.T) {
	g := NewGomegaWithT(t)
	cl := utils.NewTestClientBuilder().WithScheme(kubernetes.Scheme).Build()

	tests := []struct {
		name                     string
		cfg                      *druidv1alpha1.RecoverFromQuorumLossConfig
		expectedScaleDownTimeout float64
		expectedPodReadyTimeout  float64
		expectedEtcdReadyTimeout float64
	}{
		{
			name:                     "Should use default timeouts when config is nil",
			cfg:                      nil,
			expectedScaleDownTimeout: defaultScaleDownTimeout.Seconds(),
			expectedPodReadyTimeout:  defaultPodReadyTimeout.Seconds(),
			expectedEtcdReadyTimeout: defaultEtcdReadyTimeout.Seconds(),
		},
		{
			name: "Should use custom timeouts from config",
			cfg: &druidv1alpha1.RecoverFromQuorumLossConfig{
				ScaleDownTimeout: &metav1.Duration{Duration: 60 * time.Second},
				PodReadyTimeout:  &metav1.Duration{Duration: 120 * time.Second},
				EtcdReadyTimeout: &metav1.Duration{Duration: 240 * time.Second},
			},
			expectedScaleDownTimeout: 60,
			expectedPodReadyTimeout:  120,
			expectedEtcdReadyTimeout: 240,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			task := buildEtcdOpsTask("e", "ns", tc.cfg)
			taskHandler, err := New(cl, task, nil)
			g.Expect(err).To(BeNil())
			h := taskHandler.(*handler)
			g.Expect(h.scaleDownTimeout().Seconds()).To(Equal(tc.expectedScaleDownTimeout))
			g.Expect(h.podReadyTimeout().Seconds()).To(Equal(tc.expectedPodReadyTimeout))
			g.Expect(h.etcdReadyTimeout().Seconds()).To(Equal(tc.expectedEtcdReadyTimeout))
		})
	}
}

// TestRecoverFromQuorumLossAdmit tests the Admit method of the RecoverFromQuorumLoss handler.
func TestRecoverFromQuorumLossAdmit(t *testing.T) {
	g := NewGomegaWithT(t)
	tests := []struct {
		name           string
		etcdObject     *druidv1alpha1.Etcd
		taskConfig     *druidv1alpha1.RecoverFromQuorumLossConfig
		expectedResult taskhandler.Result
		expectErr      bool
	}{
		{
			name:       "Should return error without requeue when Etcd object is not found",
			etcdObject: nil,
			expectedResult: taskhandler.Result{
				Description: "Etcd object not found",
				Error: &druiderr.DruidError{
					Code:      taskhandler.ErrGetEtcd,
					Operation: string(druidv1alpha1.LastOperationTypeAdmit),
					Message:   "etcd object not found",
				},
				Requeue: false,
			},
			expectErr: true,
		},
		{
			name:       "Should return error without requeue when cluster is single-member (replicas=1)",
			etcdObject: createEtcd("test-etcd", "test-ns", 1, false, false, false),
			expectedResult: taskhandler.Result{
				Description: "Task is not applicable for a single-member etcd cluster. " +
					"The backup-restore sidecar handles automatic recovery for single-member clusters.",
				Error: &druiderr.DruidError{
					Code:      ErrAdmitRecoverFromQuorumLoss,
					Operation: string(druidv1alpha1.LastOperationTypeAdmit),
					Message:   "single-member cluster does not require quorum loss recovery",
				},
				Requeue: false,
			},
			expectErr: true,
		},
		{
			name:       "Should return error without requeue when backup store is not configured",
			etcdObject: createEtcd("test-etcd", "test-ns", 3, false, false, false),
			expectedResult: taskhandler.Result{
				Description: "Task requires a configured backup store. " +
					"Recovery restores etcd data from the latest snapshot; without a backup store there is nothing to restore from.",
				Error: &druiderr.DruidError{
					Code:      ErrAdmitRecoverFromQuorumLoss,
					Operation: string(druidv1alpha1.LastOperationTypeAdmit),
					Message:   "backup store is required for quorum loss recovery",
				},
				Requeue: false,
			},
			expectErr: true,
		},
		{
			name:       "Should return error without requeue when Etcd is ready (no quorum loss detected)",
			etcdObject: createEtcdWithBackup("test-etcd", "test-ns", 3, true),
			expectedResult: taskhandler.Result{
				Description: "The etcd cluster has not lost quorum (Ready=True, reason=Quorate). " +
					"RecoverFromQuorumLoss is only applicable when quorum has been lost (Ready=False with reason QuorumLost). " +
					"The cluster may have other unhealthiness (members not ready, rolling update in progress, etc.); " +
					"those do not require quorum-loss recovery and the cluster will recover on its own or require a different remediation.",
				Error: &druiderr.DruidError{
					Code:      ErrAdmitRecoverFromQuorumLoss,
					Operation: string(druidv1alpha1.LastOperationTypeAdmit),
					Message:   "etcd cluster has not lost quorum",
				},
				Requeue: false,
			},
			expectErr: true,
		},
		{
			name:       "Should pass admit check when cluster is multi-member, has backup, and has quorum loss",
			etcdObject: createEtcdWithBackup("test-etcd", "test-ns", 3, false),
			expectedResult: taskhandler.Result{
				Description: "Admit check passed",
				Requeue:     false,
			},
			expectErr: false,
		},
		{
			name:       "Should pass admit check when backup store is not configured but AllowDataLoss is true",
			etcdObject: createEtcd("test-etcd", "test-ns", 3, false, false, false),
			taskConfig: &druidv1alpha1.RecoverFromQuorumLossConfig{
				AllowDataLoss: ptr.To(true),
			},
			expectedResult: taskhandler.Result{
				Description: "Admit check passed",
				Requeue:     false,
			},
			expectErr: false,
		},
		{
			name:       "Should pass admit check when backup store is configured and AllowDataLoss is true",
			etcdObject: createEtcdWithBackup("test-etcd", "test-ns", 3, false),
			taskConfig: &druidv1alpha1.RecoverFromQuorumLossConfig{
				AllowDataLoss: ptr.To(true),
			},
			expectedResult: taskhandler.Result{
				Description: "Admit check passed",
				Requeue:     false,
			},
			expectErr: false,
		},
		{
			name: "Should reject when BackupReady condition is False",
			etcdObject: func() *druidv1alpha1.Etcd {
				etcd := createEtcdWithBackup("test-etcd", "test-ns", 3, false)
				etcd.Status.Conditions = []druidv1alpha1.Condition{
					{Type: druidv1alpha1.ConditionTypeReady, Status: druidv1alpha1.ConditionFalse, Reason: "QuorumLost", Message: "etcd has lost quorum for testing purposes"},
					{Type: druidv1alpha1.ConditionTypeBackupReady, Status: druidv1alpha1.ConditionFalse, Message: "stale snapshot"},
				}
				return etcd
			}(),
			expectedResult: taskhandler.Result{
				Description: "Task requires the etcd backup to be in a Ready state. " +
					"Recovery restores etcd data from the latest snapshot; if the backup is not Ready, recovery may restore stale data or fail to restore at all. " +
					"Set config.recoverFromQuorumLoss.allowDataLoss=true to acknowledge potential data loss and proceed.",
				Error: &druiderr.DruidError{
					Code:      ErrAdmitRecoverFromQuorumLoss,
					Operation: string(druidv1alpha1.LastOperationTypeAdmit),
					Message:   "etcd backup is not Ready",
				},
				Requeue: false,
			},
			expectErr: true,
		},
		{
			name: "Should reject when BackupReady condition is Unknown",
			etcdObject: func() *druidv1alpha1.Etcd {
				etcd := createEtcdWithBackup("test-etcd", "test-ns", 3, false)
				etcd.Status.Conditions = []druidv1alpha1.Condition{
					{Type: druidv1alpha1.ConditionTypeReady, Status: druidv1alpha1.ConditionFalse, Reason: "QuorumLost", Message: "etcd has lost quorum for testing purposes"},
					{Type: druidv1alpha1.ConditionTypeBackupReady, Status: druidv1alpha1.ConditionUnknown, Message: "snapshot leases not yet renewed"},
				}
				return etcd
			}(),
			expectedResult: taskhandler.Result{
				Description: "Task requires the etcd backup to be in a Ready state. " +
					"Recovery restores etcd data from the latest snapshot; if the backup is not Ready, recovery may restore stale data or fail to restore at all. " +
					"Set config.recoverFromQuorumLoss.allowDataLoss=true to acknowledge potential data loss and proceed.",
				Error: &druiderr.DruidError{
					Code:      ErrAdmitRecoverFromQuorumLoss,
					Operation: string(druidv1alpha1.LastOperationTypeAdmit),
					Message:   "etcd backup is not Ready",
				},
				Requeue: false,
			},
			expectErr: true,
		},
		{
			name: "Should reject when BackupReady condition is missing",
			etcdObject: func() *druidv1alpha1.Etcd {
				etcd := createEtcdWithBackup("test-etcd", "test-ns", 3, false)
				etcd.Status.Conditions = []druidv1alpha1.Condition{
					{Type: druidv1alpha1.ConditionTypeReady, Status: druidv1alpha1.ConditionFalse, Reason: "QuorumLost", Message: "etcd has lost quorum for testing purposes"},
				}
				return etcd
			}(),
			expectedResult: taskhandler.Result{
				Description: "Task requires the etcd backup to be in a Ready state. " +
					"Recovery restores etcd data from the latest snapshot; if the backup is not Ready, recovery may restore stale data or fail to restore at all. " +
					"Set config.recoverFromQuorumLoss.allowDataLoss=true to acknowledge potential data loss and proceed.",
				Error: &druiderr.DruidError{
					Code:      ErrAdmitRecoverFromQuorumLoss,
					Operation: string(druidv1alpha1.LastOperationTypeAdmit),
					Message:   "etcd backup is not Ready",
				},
				Requeue: false,
			},
			expectErr: true,
		},
		{
			name: "Should pass admit check when BackupReady is False but AllowDataLoss is true",
			etcdObject: func() *druidv1alpha1.Etcd {
				etcd := createEtcdWithBackup("test-etcd", "test-ns", 3, false)
				etcd.Status.Conditions = []druidv1alpha1.Condition{
					{Type: druidv1alpha1.ConditionTypeReady, Status: druidv1alpha1.ConditionFalse, Reason: "QuorumLost", Message: "etcd has lost quorum for testing purposes"},
					{Type: druidv1alpha1.ConditionTypeBackupReady, Status: druidv1alpha1.ConditionFalse, Message: "stale snapshot"},
				}
				return etcd
			}(),
			taskConfig: &druidv1alpha1.RecoverFromQuorumLossConfig{
				AllowDataLoss: ptr.To(true),
			},
			expectedResult: taskhandler.Result{
				Description: "Admit check passed",
				Requeue:     false,
			},
			expectErr: false,
		},
		{
			name: "Should reject when Ready=False with a non-QuorumLost reason",
			etcdObject: func() *druidv1alpha1.Etcd {
				etcd := createEtcdWithBackup("test-etcd", "test-ns", 3, false)
				etcd.Status.Conditions = []druidv1alpha1.Condition{
					{Type: druidv1alpha1.ConditionTypeReady, Status: druidv1alpha1.ConditionFalse, Reason: "BackupReady", Message: "transient unhealthiness"},
					{Type: druidv1alpha1.ConditionTypeBackupReady, Status: druidv1alpha1.ConditionTrue, Message: "ok"},
				}
				return etcd
			}(),
			expectedResult: taskhandler.Result{
				Description: "The etcd cluster has not lost quorum (Ready=False, reason=BackupReady; the canonical QuorumLost signal has not been observed). " +
					"RecoverFromQuorumLoss is only applicable when the Ready condition reports False with reason QuorumLost; " +
					"the cluster may recover on its own, or a different remediation may be required.",
				Error: &druiderr.DruidError{
					Code:      ErrAdmitRecoverFromQuorumLoss,
					Operation: string(druidv1alpha1.LastOperationTypeAdmit),
					Message:   "etcd cluster has not lost quorum",
				},
				Requeue: false,
			},
			expectErr: true,
		},
		{
			name: "Should reject when Ready condition is Unknown",
			etcdObject: func() *druidv1alpha1.Etcd {
				etcd := createEtcdWithBackup("test-etcd", "test-ns", 3, false)
				etcd.Status.Conditions = []druidv1alpha1.Condition{
					{Type: druidv1alpha1.ConditionTypeReady, Status: druidv1alpha1.ConditionUnknown, Reason: "NoMembersInStatus", Message: "no members yet"},
					{Type: druidv1alpha1.ConditionTypeBackupReady, Status: druidv1alpha1.ConditionTrue, Message: "ok"},
				}
				return etcd
			}(),
			expectedResult: taskhandler.Result{
				Description: "Cannot determine whether the etcd cluster has lost quorum: Ready condition is Unknown (reason=\"NoMembersInStatus\"). " +
					"Wait until the cluster's health is reconciled before running RecoverFromQuorumLoss.",
				Error: &druiderr.DruidError{
					Code:      ErrAdmitRecoverFromQuorumLoss,
					Operation: string(druidv1alpha1.LastOperationTypeAdmit),
					Message:   "cannot determine quorum-loss status",
				},
				Requeue: false,
			},
			expectErr: true,
		},
		{
			name: "Should reject when Ready condition is missing",
			etcdObject: func() *druidv1alpha1.Etcd {
				etcd := createEtcdWithBackup("test-etcd", "test-ns", 3, false)
				etcd.Status.Conditions = []druidv1alpha1.Condition{
					{Type: druidv1alpha1.ConditionTypeBackupReady, Status: druidv1alpha1.ConditionTrue, Message: "ok"},
				}
				return etcd
			}(),
			expectedResult: taskhandler.Result{
				Description: "Cannot determine whether the etcd cluster has lost quorum: no Ready condition is published. " +
					"Wait until the cluster's health is reconciled before running RecoverFromQuorumLoss.",
				Error: &druiderr.DruidError{
					Code:      ErrAdmitRecoverFromQuorumLoss,
					Operation: string(druidv1alpha1.LastOperationTypeAdmit),
					Message:   "cannot determine quorum-loss status",
				},
				Requeue: false,
			},
			expectErr: true,
		},
		{
			name:       "Should still reject when Ready=True even with AllowDataLoss=true",
			etcdObject: createEtcdWithBackup("test-etcd", "test-ns", 3, true),
			taskConfig: &druidv1alpha1.RecoverFromQuorumLossConfig{
				AllowDataLoss: ptr.To(true),
			},
			expectedResult: taskhandler.Result{
				Description: "The etcd cluster has not lost quorum (Ready=True, reason=Quorate). " +
					"RecoverFromQuorumLoss is only applicable when quorum has been lost (Ready=False with reason QuorumLost). " +
					"The cluster may have other unhealthiness (members not ready, rolling update in progress, etc.); " +
					"those do not require quorum-loss recovery and the cluster will recover on its own or require a different remediation.",
				Error: &druiderr.DruidError{
					Code:      ErrAdmitRecoverFromQuorumLoss,
					Operation: string(druidv1alpha1.LastOperationTypeAdmit),
					Message:   "etcd cluster has not lost quorum",
				},
				Requeue: false,
			},
			expectErr: true,
		},
		{
			name: "Should still reject Ready=False non-QuorumLost reason even with AllowDataLoss=true",
			etcdObject: func() *druidv1alpha1.Etcd {
				etcd := createEtcdWithBackup("test-etcd", "test-ns", 3, false)
				etcd.Status.Conditions = []druidv1alpha1.Condition{
					{Type: druidv1alpha1.ConditionTypeReady, Status: druidv1alpha1.ConditionFalse, Reason: "BackupReady", Message: "transient unhealthiness"},
					{Type: druidv1alpha1.ConditionTypeBackupReady, Status: druidv1alpha1.ConditionTrue, Message: "ok"},
				}
				return etcd
			}(),
			taskConfig: &druidv1alpha1.RecoverFromQuorumLossConfig{
				AllowDataLoss: ptr.To(true),
			},
			expectedResult: taskhandler.Result{
				Description: "The etcd cluster has not lost quorum (Ready=False, reason=BackupReady; the canonical QuorumLost signal has not been observed). " +
					"RecoverFromQuorumLoss is only applicable when the Ready condition reports False with reason QuorumLost; " +
					"the cluster may recover on its own, or a different remediation may be required.",
				Error: &druiderr.DruidError{
					Code:      ErrAdmitRecoverFromQuorumLoss,
					Operation: string(druidv1alpha1.LastOperationTypeAdmit),
					Message:   "etcd cluster has not lost quorum",
				},
				Requeue: false,
			},
			expectErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var objs []client.Object
			if tc.etcdObject != nil {
				objs = append(objs, tc.etcdObject)
			}
			cl := utils.NewTestClientBuilder().WithScheme(kubernetes.Scheme).WithObjects(objs...).Build()
			task := buildEtcdOpsTask("test-etcd", "test-ns", tc.taskConfig)
			taskHandler, err := New(cl, task, nil)
			g.Expect(err).To(BeNil())

			admitResult := taskHandler.Admit(context.Background())
			g.Expect(admitResult.Requeue).To(Equal(tc.expectedResult.Requeue))
			g.Expect(admitResult.Description).To(Equal(tc.expectedResult.Description))

			if tc.expectErr {
				g.Expect(admitResult.Error).ToNot(BeNil())
				if expectedDruidErr, ok := tc.expectedResult.Error.(*druiderr.DruidError); ok {
					g.Expect(admitResult.Error).To(BeAssignableToTypeOf(&druiderr.DruidError{}))
					druidErr := admitResult.Error.(*druiderr.DruidError)
					g.Expect(druidErr.Code).To(Equal(expectedDruidErr.Code))
					g.Expect(druidErr.Operation).To(Equal(expectedDruidErr.Operation))
					g.Expect(druidErr.Message).To(Equal(expectedDruidErr.Message))
				}
			} else {
				g.Expect(admitResult.Error).To(BeNil())
			}
		})
	}
}

// runUntilDone drives Execute in a loop, simulating the reconciler's requeue behaviour.
// It stops when Requeue is false (success or terminal error) and returns the final result.
// maxIter guards against infinite loops in tests.
func runUntilDone(ctx context.Context, h taskhandler.Handler, maxIter int) taskhandler.Result {
	var result taskhandler.Result
	for range maxIter {
		result = h.Execute(ctx)
		if !result.Requeue {
			return result
		}
	}
	return result
}

// TestRecoverFromQuorumLossExecute tests the Execute method through the full requeue loop.
func TestRecoverFromQuorumLossExecute(t *testing.T) {
	g := NewGomegaWithT(t)
	const (
		etcdName  = "test-etcd"
		namespace = "test-ns"
	)

	tests := []struct {
		name           string
		etcdObject     *druidv1alpha1.Etcd
		extraObjects   func(etcd *druidv1alpha1.Etcd) []client.Object
		expectedResult taskhandler.Result
		expectErr      bool
	}{
		{
			name:       "Should return error when Etcd object is not found",
			etcdObject: nil,
			expectedResult: taskhandler.Result{
				Description: "Etcd object not found",
				Error: &druiderr.DruidError{
					Code:      taskhandler.ErrGetEtcd,
					Operation: string(druidv1alpha1.LastOperationTypeExecution),
					Message:   "etcd object not found",
				},
				Requeue: false,
			},
			expectErr: true,
		},
		{
			name:       "Should requeue while StatefulSet is still scaling down",
			etcdObject: createEtcd(etcdName, namespace, 3, false, false, false),
			extraObjects: func(etcd *druidv1alpha1.Etcd) []client.Object {
				return []client.Object{buildStatefulSet(etcd, 3, 3)}
			},
			expectedResult: taskhandler.Result{
				Description: "Waiting for StatefulSet to scale down to 0 replicas",
				Requeue:     true,
			},
			expectErr: false,
		},
		{
			name:       "Should fail when ConfigMap is absent after scale-down",
			etcdObject: createEtcd(etcdName, namespace, 3, false, false, false),
			extraObjects: func(etcd *druidv1alpha1.Etcd) []client.Object {
				return []client.Object{buildStatefulSet(etcd, 0, 0)}
			},
			expectedResult: taskhandler.Result{
				Description: "Failed during step PatchConfigMap",
				Error: &druiderr.DruidError{
					Code:      ErrExecuteRecoverFromQuorumLoss,
					Operation: string(druidv1alpha1.LastOperationTypeExecution),
					Message:   "failed to execute step PatchConfigMap",
				},
				Requeue: false,
			},
			expectErr: true,
		},
		{
			name:       "Should requeue while pod is not yet ready",
			etcdObject: createEtcd(etcdName, namespace, 3, false, false, false),
			extraObjects: func(etcd *druidv1alpha1.Etcd) []client.Object {
				cm, _ := buildConfigMapWithEtcdConfig(etcd)
				return []client.Object{buildStatefulSet(etcd, 0, 0), cm}
			},
			expectedResult: taskhandler.Result{
				Description: "Waiting for single-member etcd pod to become ready",
				Requeue:     true,
			},
			expectErr: false,
		},
		{
			name:       "Should complete recovery successfully",
			etcdObject: createEtcd(etcdName, namespace, 3, false, false, false),
			extraObjects: func(etcd *druidv1alpha1.Etcd) []client.Object {
				cm, _ := buildConfigMapWithEtcdConfig(etcd)
				// Simulate the etcd controller setting the AllMembersReady condition and
				// re-registering all members once the cluster is healthy after reconciliation
				// is re-enabled by the recovery flow. stepWaitEtcdReady requires both.
				etcd.Status.Conditions = []druidv1alpha1.Condition{
					{Type: druidv1alpha1.ConditionTypeAllMembersReady, Status: druidv1alpha1.ConditionTrue, Message: "test"},
				}
				etcd.Status.Members = buildMemberStatuses(etcd, etcd.Spec.Replicas)
				return []client.Object{buildStatefulSet(etcd, 0, 0), cm, buildReadyPod(etcd)}
			},
			expectedResult: taskhandler.Result{
				Description: "Recovery from quorum loss completed successfully. All etcd cluster members are ready.",
				Requeue:     false,
			},
			expectErr: false,
		},
		{
			// Guards against declaring recovery complete on a stale AllMembersReady=True
			// condition left over from before quorum loss: the condition is True but druid
			// has not yet scaled back out, so len(Members) < Spec.Replicas. The step must
			// keep waiting rather than report success.
			name:       "Should keep waiting when AllMembersReady is True but members have not re-registered",
			etcdObject: createEtcd(etcdName, namespace, 3, false, false, false),
			extraObjects: func(etcd *druidv1alpha1.Etcd) []client.Object {
				cm, _ := buildConfigMapWithEtcdConfig(etcd)
				etcd.Status.Conditions = []druidv1alpha1.Condition{
					{Type: druidv1alpha1.ConditionTypeAllMembersReady, Status: druidv1alpha1.ConditionTrue, Message: "test"},
				}
				// Only the single recovered member has re-registered so far.
				etcd.Status.Members = buildMemberStatuses(etcd, 1)
				return []client.Object{buildStatefulSet(etcd, 0, 0), cm, buildReadyPod(etcd)}
			},
			expectedResult: taskhandler.Result{
				Description: "Waiting for all etcd cluster members to become ready",
				Requeue:     true,
			},
			expectErr: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var objs []client.Object
			if tc.etcdObject != nil {
				objs = append(objs, tc.etcdObject)
			}
			if tc.extraObjects != nil && tc.etcdObject != nil {
				objs = append(objs, tc.extraObjects(tc.etcdObject)...)
			}
			task := buildEtcdOpsTask(etcdName, namespace, nil)
			objs = append(objs, task)
			cl := utils.NewTestClientBuilder().WithScheme(kubernetes.Scheme).WithObjects(objs...).Build()
			taskHandler, err := New(cl, task, nil)
			g.Expect(err).To(BeNil())

			result := runUntilDone(context.Background(), taskHandler, 30)
			g.Expect(result.Requeue).To(Equal(tc.expectedResult.Requeue))
			g.Expect(result.Description).To(Equal(tc.expectedResult.Description))

			if tc.expectErr {
				g.Expect(result.Error).ToNot(BeNil())
				if expectedDruidErr, ok := tc.expectedResult.Error.(*druiderr.DruidError); ok {
					g.Expect(result.Error).To(BeAssignableToTypeOf(&druiderr.DruidError{}))
					druidErr := result.Error.(*druiderr.DruidError)
					g.Expect(druidErr.Code).To(Equal(expectedDruidErr.Code))
					g.Expect(druidErr.Operation).To(Equal(expectedDruidErr.Operation))
					g.Expect(druidErr.Message).To(Equal(expectedDruidErr.Message))
				}
			} else {
				g.Expect(result.Error).To(BeNil())
			}
		})
	}
}

// TestRecoverFromQuorumLossExecuteStepByStep verifies that each reconcile call advances
// exactly one step, records the step annotation on the Etcd CR, and that resuming Execute
// from an annotated state skips already-completed steps.
func TestRecoverFromQuorumLossExecuteStepByStep(t *testing.T) {
	g := NewGomegaWithT(t)
	const (
		etcdName  = "test-etcd"
		namespace = "test-ns"
	)

	etcd := createEtcdWithBackup(etcdName, namespace, 3, false)
	cm, err := buildConfigMapWithEtcdConfig(etcd)
	g.Expect(err).To(BeNil())
	sts := buildStatefulSet(etcd, 3, 3)
	pod := buildReadyPod(etcd)
	task := buildEtcdOpsTask(etcdName, namespace, nil)

	cl := utils.NewTestClientBuilder().WithScheme(kubernetes.Scheme).
		WithStatusSubresource(&druidv1alpha1.Etcd{}).
		WithObjects(etcd, cm, sts, pod, task).Build()
	taskHandler, handlerErr := New(cl, task, nil)
	g.Expect(handlerErr).To(BeNil())

	ctx := context.Background()

	type stepExpect struct {
		step        recoveryStep
		description string
		// sideEffect is called after Execute() returns for this step, before the next Execute().
		// Use it to simulate external state changes that the fake client won't do automatically.
		sideEffect func()
	}
	// Each entry represents one reconcile invocation that should succeed and requeue.
	// sideEffect functions simulate controller-managed status changes the fake client won't do.
	expectations := []stepExpect{
		{step: stepWaitConfirmation, description: "User confirmation received"},
		{step: stepSuspendReconciliation, description: "Suspended etcd-druid reconciliation"},
		{step: stepDisableComponentProtect, description: "Disabled etcd component protection"},
		{step: stepScaleDown, description: "Scaled StatefulSet down to 0 replicas", sideEffect: func() {
			// Simulate the StatefulSet controller driving replicas to 0 in status.
			sts := &appsv1.StatefulSet{}
			g.Expect(cl.Get(ctx, types.NamespacedName{Name: etcdName, Namespace: namespace}, sts)).To(Succeed())
			sts.Status.Replicas = 0
			sts.Status.ReadyReplicas = 0
			g.Expect(cl.Status().Update(ctx, sts)).To(Succeed())
		}},
		{step: stepWaitScaleDown, description: "StatefulSet scaled down to 0 replicas"},
		{step: stepDeletePVCs, description: "Deleted all PVCs"},
		{step: stepDeleteMemberLeases, description: "Deleted all member leases"},
		{step: stepPatchConfigMap, description: "Patched ConfigMap to single-member configuration"},
		{step: stepScaleUp, description: "Scaled StatefulSet up to 1 replica"},
		{step: stepWaitPodReady, description: "Single-member etcd pod is ready"},
		{step: stepReenableReconciliation, description: "Re-enabled etcd-druid reconciliation", sideEffect: func() {
			// Simulate the etcd controller setting the AllMembersReady condition and
			// re-registering all members once the cluster is healthy after reconciliation
			// has been re-enabled. stepWaitEtcdReady requires both.
			updatedEtcd := &druidv1alpha1.Etcd{}
			g.Expect(cl.Get(ctx, types.NamespacedName{Name: etcdName, Namespace: namespace}, updatedEtcd)).To(Succeed())
			updatedEtcd.Status.Conditions = []druidv1alpha1.Condition{
				{Type: druidv1alpha1.ConditionTypeAllMembersReady, Status: druidv1alpha1.ConditionTrue, Message: "test"},
			}
			updatedEtcd.Status.Members = buildMemberStatuses(updatedEtcd, updatedEtcd.Spec.Replicas)
			g.Expect(cl.Status().Update(ctx, updatedEtcd)).To(Succeed())
		}},
		{step: stepWaitEtcdReady, description: "All etcd cluster members are ready"},
	}

	for _, exp := range expectations {
		result := taskHandler.Execute(ctx)
		g.Expect(result.Error).To(BeNil(), "unexpected error at step %s", exp.step)
		g.Expect(result.Requeue).To(BeTrue(), "expected requeue after step %s", exp.step)
		g.Expect(result.Description).To(Equal(exp.description), "wrong description at step %s", exp.step)

		updatedTask := &druidv1alpha1.EtcdOpsTask{}
		g.Expect(cl.Get(ctx, types.NamespacedName{Name: task.Name, Namespace: namespace}, updatedTask)).To(Succeed())
		g.Expect(updatedTask.Annotations).To(HaveKeyWithValue(recoveryStepAnnotation, string(exp.step)),
			"step annotation not recorded after step %s", exp.step)

		if exp.sideEffect != nil {
			exp.sideEffect()
		}
	}

	// Final step returns success with no requeue.
	result := taskHandler.Execute(ctx)
	g.Expect(result.Error).To(BeNil())
	g.Expect(result.Requeue).To(BeFalse())
	g.Expect(result.Description).To(Equal("Recovery from quorum loss completed successfully. All etcd cluster members are ready."))
}

// TestWaitStepTimeout tests that Execute returns a terminal error when the scaleDown,
// podReady, or etcdReady timeout is exceeded while waiting.
func TestWaitStepTimeout(t *testing.T) {
	g := NewGomegaWithT(t)
	const (
		etcdName  = "test-etcd"
		namespace = "test-ns"
	)

	t.Run("Should fail with timeout error when scale-down does not complete in time", func(t *testing.T) {
		t.Parallel()
		etcd := createEtcdWithBackup(etcdName, namespace, 3, false)
		cm, err := buildConfigMapWithEtcdConfig(etcd)
		g.Expect(err).To(BeNil())
		// STS still has running replicas — scale-down not complete.
		sts := buildStatefulSet(etcd, 0, 3)
		task := buildEtcdOpsTask(etcdName, namespace, &druidv1alpha1.RecoverFromQuorumLossConfig{
			ScaleDownTimeout: &metav1.Duration{Duration: time.Minute},
		})
		// Pre-set the step annotation to WaitScaleDown so Execute enters that step directly,
		// and set an expired wait-start so the timeout is already exceeded.
		task.Annotations = map[string]string{
			recoveryStepAnnotation:      string(stepScaleDown),
			recoveryWaitStartAnnotation: time.Now().Add(-2 * time.Minute).UTC().Format(time.RFC3339),
		}
		cl := utils.NewTestClientBuilder().WithScheme(kubernetes.Scheme).WithObjects(etcd, cm, sts, task).Build()
		taskHandler, handlerErr := New(cl, task, nil)
		g.Expect(handlerErr).To(BeNil())

		result := taskHandler.Execute(context.Background())
		g.Expect(result.Error).ToNot(BeNil())
		g.Expect(result.Requeue).To(BeFalse())
		g.Expect(result.Description).To(ContainSubstring("Timed out waiting for StatefulSet to scale down"))
	})

	t.Run("Should fail with timeout error when pod does not become ready in time", func(t *testing.T) {
		t.Parallel()
		etcd := createEtcdWithBackup(etcdName, namespace, 3, false)
		cm, err := buildConfigMapWithEtcdConfig(etcd)
		g.Expect(err).To(BeNil())
		// Pod exists but is not ready.
		pod := &corev1.Pod{
			ObjectMeta: metav1.ObjectMeta{
				Name:      druidv1alpha1.GetOrdinalPodName(etcd.ObjectMeta, 0),
				Namespace: namespace,
			},
			Status: corev1.PodStatus{
				Conditions: []corev1.PodCondition{
					{Type: corev1.PodReady, Status: corev1.ConditionFalse},
				},
			},
		}
		task := buildEtcdOpsTask(etcdName, namespace, &druidv1alpha1.RecoverFromQuorumLossConfig{
			PodReadyTimeout: &metav1.Duration{Duration: 3 * time.Minute},
		})
		// Pre-set the step annotation to WaitPodReady so Execute enters that step directly,
		// and set an expired wait-start so the timeout is already exceeded.
		task.Annotations = map[string]string{
			recoveryStepAnnotation:      string(stepScaleUp),
			recoveryWaitStartAnnotation: time.Now().Add(-5 * time.Minute).UTC().Format(time.RFC3339),
		}
		cl := utils.NewTestClientBuilder().WithScheme(kubernetes.Scheme).WithObjects(etcd, cm, pod, task).Build()
		taskHandler, handlerErr := New(cl, task, nil)
		g.Expect(handlerErr).To(BeNil())

		result := taskHandler.Execute(context.Background())
		g.Expect(result.Error).ToNot(BeNil())
		g.Expect(result.Requeue).To(BeFalse())
		g.Expect(result.Description).To(ContainSubstring("Timed out waiting for single-member etcd pod to become ready"))
	})

	t.Run("Should fail with timeout error when etcd cluster does not become Ready in time", func(t *testing.T) {
		t.Parallel()
		// Etcd has no AllMembersReady=True condition — areAllMembersReady() returns false.
		etcd := createEtcdWithBackup(etcdName, namespace, 3, false)
		cm, err := buildConfigMapWithEtcdConfig(etcd)
		g.Expect(err).To(BeNil())
		task := buildEtcdOpsTask(etcdName, namespace, &druidv1alpha1.RecoverFromQuorumLossConfig{
			EtcdReadyTimeout: &metav1.Duration{Duration: time.Minute},
		})
		// Pre-set the step annotation to ReenableReconciliation so Execute enters
		// stepWaitEtcdReady directly, and set an expired wait-start so the timeout has fired.
		task.Annotations = map[string]string{
			recoveryStepAnnotation:      string(stepReenableReconciliation),
			recoveryWaitStartAnnotation: time.Now().Add(-2 * time.Minute).UTC().Format(time.RFC3339),
		}
		cl := utils.NewTestClientBuilder().WithScheme(kubernetes.Scheme).WithObjects(etcd, cm, task).Build()
		taskHandler, handlerErr := New(cl, task, nil)
		g.Expect(handlerErr).To(BeNil())

		result := taskHandler.Execute(context.Background())
		g.Expect(result.Error).ToNot(BeNil())
		g.Expect(result.Requeue).To(BeFalse())
		g.Expect(result.Description).To(ContainSubstring("Timed out waiting for all etcd cluster members to become ready"))
	})
}

// TestRecoverFromQuorumLossWaitConfirmation tests the confirmation gate at the start of Execute.
// The gate must block until the annotation `druid.gardener.cloud/confirm-recovery` is set to the literal
// string "true"; any other value (or absence) keeps the gate closed.
func TestRecoverFromQuorumLossWaitConfirmation(t *testing.T) {
	g := NewGomegaWithT(t)
	const (
		etcdName  = "test-etcd"
		namespace = "test-ns"
	)

	tests := []struct {
		name              string
		confirmAnnotation *string
		expectAdvance     bool
		expectDescription string
	}{
		{
			name:              "Should requeue when confirm annotation is absent",
			confirmAnnotation: nil,
			expectAdvance:     false,
			expectDescription: "Awaiting user confirmation. Add the 'druid.gardener.cloud/confirm-recovery: true' annotation to the EtcdOpsTask to proceed with the destructive recovery.",
		},
		{
			name:              "Should advance when confirm annotation is exactly \"true\"",
			confirmAnnotation: ptr.To("true"),
			expectAdvance:     true,
			expectDescription: "User confirmation received",
		},
		{
			name:              "Should requeue when confirm annotation is \"True\" (case mismatch)",
			confirmAnnotation: ptr.To("True"),
			expectAdvance:     false,
			expectDescription: "Awaiting user confirmation. Add the 'druid.gardener.cloud/confirm-recovery: true' annotation to the EtcdOpsTask to proceed with the destructive recovery.",
		},
		{
			name:              "Should requeue when confirm annotation is \"yes\"",
			confirmAnnotation: ptr.To("yes"),
			expectAdvance:     false,
			expectDescription: "Awaiting user confirmation. Add the 'druid.gardener.cloud/confirm-recovery: true' annotation to the EtcdOpsTask to proceed with the destructive recovery.",
		},
		{
			name:              "Should requeue when confirm annotation is \"false\"",
			confirmAnnotation: ptr.To("false"),
			expectAdvance:     false,
			expectDescription: "Awaiting user confirmation. Add the 'druid.gardener.cloud/confirm-recovery: true' annotation to the EtcdOpsTask to proceed with the destructive recovery.",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			etcd := createEtcdWithBackup(etcdName, namespace, 3, false)
			task := buildEtcdOpsTask(etcdName, namespace, nil)
			// buildEtcdOpsTask seeds confirm=true by default; override to test the gate.
			delete(task.Annotations, confirmAnnotation)
			if tc.confirmAnnotation != nil {
				task.Annotations[confirmAnnotation] = *tc.confirmAnnotation
			}
			cl := utils.NewTestClientBuilder().WithScheme(kubernetes.Scheme).WithObjects(etcd, task).Build()
			taskHandler, handlerErr := New(cl, task, nil)
			g.Expect(handlerErr).To(BeNil())

			result := taskHandler.Execute(context.Background())
			g.Expect(result.Error).To(BeNil())
			g.Expect(result.Description).To(Equal(tc.expectDescription))
			g.Expect(result.Requeue).To(BeTrue())

			updatedTask := &druidv1alpha1.EtcdOpsTask{}
			g.Expect(cl.Get(context.Background(), types.NamespacedName{Name: task.Name, Namespace: namespace}, updatedTask)).To(Succeed())
			if tc.expectAdvance {
				g.Expect(updatedTask.Annotations).To(HaveKeyWithValue(recoveryStepAnnotation, string(stepWaitConfirmation)),
					"step annotation should be recorded after the gate advances")
			} else {
				g.Expect(updatedTask.Annotations).ToNot(HaveKey(recoveryStepAnnotation),
					"step annotation should not be recorded while the gate is closed")
			}
		})
	}
}

// TestRecoverFromQuorumLossExecuteWithPVCsAndLeases tests Execute when PVCs and leases exist.
// This exercises the deletion iteration paths in deleteAllPVCs and deleteAllMemberLeases.
func TestRecoverFromQuorumLossExecuteWithPVCsAndLeases(t *testing.T) {
	g := NewGomegaWithT(t)
	const (
		etcdName  = "test-etcd"
		namespace = "test-ns"
	)

	etcd := createEtcdWithBackup(etcdName, namespace, 3, false)
	// Simulate the etcd controller setting the AllMembersReady condition and re-registering
	// all members once the cluster is healthy. stepWaitEtcdReady requires both.
	etcd.Status.Conditions = []druidv1alpha1.Condition{
		{Type: druidv1alpha1.ConditionTypeAllMembersReady, Status: druidv1alpha1.ConditionTrue, Message: "test"},
	}
	etcd.Status.Members = buildMemberStatuses(etcd, etcd.Spec.Replicas)
	cm, err := buildConfigMapWithEtcdConfig(etcd)
	g.Expect(err).To(BeNil())

	// Pre-create STS at 0, a matching PVC, a matching lease, ConfigMap, and a ready pod.
	pvc := &corev1.PersistentVolumeClaim{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "etcd-data-test-etcd-0",
			Namespace: namespace,
			Labels: map[string]string{
				"app.kubernetes.io/managed-by": "etcd-druid",
				"app.kubernetes.io/part-of":    etcdName,
			},
		},
	}
	lease := &coordinationv1.Lease{
		ObjectMeta: metav1.ObjectMeta{
			Name:      etcdName + "-0",
			Namespace: namespace,
			Labels: map[string]string{
				druidv1alpha1.LabelComponentKey: common.ComponentNameMemberLease,
				"app.kubernetes.io/part-of":     etcdName,
			},
		},
	}

	task := buildEtcdOpsTask(etcdName, namespace, &druidv1alpha1.RecoverFromQuorumLossConfig{
		ScaleDownTimeout: &metav1.Duration{Duration: time.Second},
		PodReadyTimeout:  &metav1.Duration{Duration: time.Second},
	})
	objs := []client.Object{etcd, cm, buildStatefulSet(etcd, 0, 0), buildReadyPod(etcd), pvc, lease, task}
	cl := utils.NewTestClientBuilder().WithScheme(kubernetes.Scheme).WithObjects(objs...).Build()

	taskHandler, err := New(cl, task, nil)
	g.Expect(err).To(BeNil())

	t.Run("Should complete recovery and delete PVCs and leases", func(_ *testing.T) {
		result := runUntilDone(context.Background(), taskHandler, 30)
		g.Expect(result.Error).To(BeNil())
		g.Expect(result.Requeue).To(BeFalse())
		g.Expect(result.Description).To(Equal("Recovery from quorum loss completed successfully. All etcd cluster members are ready."))

		// Verify PVC and lease were deleted.
		pvcList := &corev1.PersistentVolumeClaimList{}
		g.Expect(cl.List(context.Background(), pvcList, client.InNamespace(namespace))).To(Succeed())
		g.Expect(pvcList.Items).To(BeEmpty())

		leaseList := &coordinationv1.LeaseList{}
		g.Expect(cl.List(context.Background(), leaseList, client.InNamespace(namespace))).To(Succeed())
		g.Expect(leaseList.Items).To(BeEmpty())
	})
}

// TestRecoverFromQuorumLossCleanup tests the Cleanup method of the RecoverFromQuorumLoss handler.
func TestRecoverFromQuorumLossCleanup(t *testing.T) {
	g := NewGomegaWithT(t)
	const (
		etcdName  = "test-etcd"
		namespace = "test-ns"
	)
	tests := []struct {
		name                string
		etcdObject          *druidv1alpha1.Etcd
		expectedDescription string
	}{
		{
			name:                "Should skip cleanup when Etcd is not found",
			etcdObject:          nil,
			expectedDescription: "Etcd object not found during cleanup; skipping annotation removal",
		},
		{
			name:                "Should be a no-op when recovery annotations are absent",
			etcdObject:          createEtcd(etcdName, namespace, 3, false, false, false),
			expectedDescription: "No cleanup required for RecoverFromQuorumLoss task",
		},
		{
			name: "Should remove cluster-scope recovery annotations from the Etcd CR",
			etcdObject: func() *druidv1alpha1.Etcd {
				etcd := createEtcd(etcdName, namespace, 3, false, false, false)
				etcd.Annotations = map[string]string{
					druidv1alpha1.SuspendEtcdSpecReconcileAnnotation:       "true",
					druidv1alpha1.DisableEtcdComponentProtectionAnnotation: "true",
				}
				return etcd
			}(),
			expectedDescription: "Cleanup completed: recovery annotations removed from Etcd resource",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var objs []client.Object
			if tc.etcdObject != nil {
				objs = append(objs, tc.etcdObject)
			}
			cl := utils.NewTestClientBuilder().WithScheme(kubernetes.Scheme).WithObjects(objs...).Build()
			task := buildEtcdOpsTask(etcdName, namespace, nil)
			taskHandler, err := New(cl, task, nil)
			g.Expect(err).To(BeNil())

			cleanupResult := taskHandler.Cleanup(context.Background())
			g.Expect(cleanupResult.Requeue).To(BeFalse())
			g.Expect(cleanupResult.Description).To(Equal(tc.expectedDescription))
			g.Expect(cleanupResult.Error).To(BeNil())

			if tc.etcdObject != nil && tc.expectedDescription == "Cleanup completed: recovery annotations removed from Etcd resource" {
				updated := &druidv1alpha1.Etcd{}
				g.Expect(cl.Get(context.Background(), types.NamespacedName{Name: etcdName, Namespace: namespace}, updated)).To(Succeed())
				g.Expect(updated.Annotations).ToNot(HaveKey(druidv1alpha1.SuspendEtcdSpecReconcileAnnotation))
				g.Expect(updated.Annotations).ToNot(HaveKey(druidv1alpha1.DisableEtcdComponentProtectionAnnotation))
			}
		})
	}
}

// TestRecoverFromQuorumLossCleanupTransientGetError verifies that a transient (non-NotFound)
// error while fetching the Etcd during Cleanup is propagated as a requeue, rather than being
// misreported as "Etcd not found" and skipping annotation removal. Skipping on a transient
// error would leave the recovery annotations in place and permanently lock the operator out
// of the Etcd.
func TestRecoverFromQuorumLossCleanupTransientGetError(t *testing.T) {
	g := NewGomegaWithT(t)
	const (
		etcdName  = "test-etcd"
		namespace = "test-ns"
	)
	etcd := createEtcd(etcdName, namespace, 3, false, false, false)
	etcd.Annotations = map[string]string{
		druidv1alpha1.SuspendEtcdSpecReconcileAnnotation:       "true",
		druidv1alpha1.DisableEtcdComponentProtectionAnnotation: "true",
	}
	cl := utils.NewTestClientBuilder().
		WithScheme(kubernetes.Scheme).
		WithObjects(etcd).
		RecordErrorForObjects(utils.ClientMethodGet, apierrors.NewInternalError(fmt.Errorf("apiserver unavailable")),
			client.ObjectKeyFromObject(etcd)).
		Build()
	task := buildEtcdOpsTask(etcdName, namespace, nil)
	taskHandler, err := New(cl, task, nil)
	g.Expect(err).To(BeNil())

	cleanupResult := taskHandler.Cleanup(context.Background())
	g.Expect(cleanupResult.Requeue).To(BeTrue(), "transient Get error must requeue, not skip cleanup")
	g.Expect(cleanupResult.Error).ToNot(BeNil())
	g.Expect(cleanupResult.Description).ToNot(Equal("Etcd object not found during cleanup; skipping annotation removal"))
}

// TestSuspendReconciliation tests the suspendReconciliation method.
func TestSuspendReconciliation(t *testing.T) {
	g := NewGomegaWithT(t)
	const (
		etcdName  = "test-etcd"
		namespace = "test-ns"
	)

	tests := []struct {
		name        string
		annotations map[string]string
	}{
		{
			name: "Should add suspend annotation when missing",
		},
		{
			name: "Should be a no-op when suspend annotation is already present",
			annotations: map[string]string{
				druidv1alpha1.SuspendEtcdSpecReconcileAnnotation: "true",
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			etcd := createEtcd(etcdName, namespace, 3, false, false, false)
			if tc.annotations != nil {
				etcd.Annotations = tc.annotations
			}
			cl := utils.NewTestClientBuilder().WithScheme(kubernetes.Scheme).WithObjects(etcd).Build()
			task := buildEtcdOpsTask(etcdName, namespace, nil)
			taskHandler, err := New(cl, task, nil)
			g.Expect(err).To(BeNil())
			g.Expect(taskHandler.(*handler).suspendReconciliation(context.Background(), etcd)).To(Succeed())
			updated := &druidv1alpha1.Etcd{}
			g.Expect(cl.Get(context.Background(), types.NamespacedName{Name: etcdName, Namespace: namespace}, updated)).To(Succeed())
			g.Expect(updated.Annotations).To(HaveKey(druidv1alpha1.SuspendEtcdSpecReconcileAnnotation))
		})
	}
}

// TestDisableComponentProtection tests the disableComponentProtection method.
func TestDisableComponentProtection(t *testing.T) {
	g := NewGomegaWithT(t)
	const (
		etcdName  = "test-etcd"
		namespace = "test-ns"
	)

	tests := []struct {
		name        string
		annotations map[string]string
	}{
		{
			name: "Should add disable-protection annotation when missing",
		},
		{
			name: "Should be a no-op when disable-protection annotation is already present",
			annotations: map[string]string{
				druidv1alpha1.DisableEtcdComponentProtectionAnnotation: "true",
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			etcd := createEtcd(etcdName, namespace, 3, false, false, false)
			if tc.annotations != nil {
				etcd.Annotations = tc.annotations
			}
			cl := utils.NewTestClientBuilder().WithScheme(kubernetes.Scheme).WithObjects(etcd).Build()
			task := buildEtcdOpsTask(etcdName, namespace, nil)
			taskHandler, err := New(cl, task, nil)
			g.Expect(err).To(BeNil())
			g.Expect(taskHandler.(*handler).disableComponentProtection(context.Background(), etcd)).To(Succeed())
			updated := &druidv1alpha1.Etcd{}
			g.Expect(cl.Get(context.Background(), types.NamespacedName{Name: etcdName, Namespace: namespace}, updated)).To(Succeed())
			g.Expect(updated.Annotations).To(HaveKey(druidv1alpha1.DisableEtcdComponentProtectionAnnotation))
		})
	}
}

// TestScaleStatefulSetTo tests the scaleStatefulSetTo helper covering the idempotent case.
func TestScaleStatefulSetTo(t *testing.T) {
	g := NewGomegaWithT(t)
	const (
		etcdName  = "test-etcd"
		namespace = "test-ns"
	)
	etcd := createEtcd(etcdName, namespace, 3, false, false, false)

	tests := []struct {
		name            string
		statefulSet     *appsv1.StatefulSet
		desiredReplicas int32
	}{
		{
			name:            "STS not found: should be a no-op",
			statefulSet:     nil,
			desiredReplicas: 0,
		},
		{
			name:            "STS already at desired replicas: should be a no-op",
			statefulSet:     buildStatefulSet(etcd, 0, 0),
			desiredReplicas: 0,
		},
		{
			name:            "STS needs scaling: should update replicas",
			statefulSet:     buildStatefulSet(etcd, 3, 3),
			desiredReplicas: 0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var objs []client.Object
			if tc.statefulSet != nil {
				objs = append(objs, tc.statefulSet)
			}
			cl := utils.NewTestClientBuilder().WithScheme(kubernetes.Scheme).WithObjects(objs...).Build()
			task := buildEtcdOpsTask(etcdName, namespace, nil)
			taskHandler, err := New(cl, task, nil)
			g.Expect(err).To(BeNil())
			scaleErr := taskHandler.(*handler).scaleStatefulSetTo(context.Background(), etcd, tc.desiredReplicas)
			g.Expect(scaleErr).To(BeNil())
		})
	}
}

// TestIsStsScaledDown tests the isStsScaledDown helper.
func TestIsStsScaledDown(t *testing.T) {
	g := NewGomegaWithT(t)
	const (
		etcdName  = "etcd-main"
		namespace = "test-ns"
	)
	etcd := utils.EtcdBuilderWithoutDefaults(etcdName, namespace).WithReplicas(3).Build()

	tests := []struct {
		name               string
		statefulSet        *appsv1.StatefulSet
		expectedScaledDown bool
	}{
		{
			name:               "StatefulSet not found: should be considered scaled down",
			statefulSet:        nil,
			expectedScaledDown: true,
		},
		{
			name:               "StatefulSet has 3 running replicas: should not be scaled down",
			statefulSet:        buildStatefulSet(etcd, 3, 3),
			expectedScaledDown: false,
		},
		{
			name:               "StatefulSet has 0 running replicas: should be considered scaled down",
			statefulSet:        buildStatefulSet(etcd, 0, 0),
			expectedScaledDown: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var objs []client.Object
			if tc.statefulSet != nil {
				objs = append(objs, tc.statefulSet)
			}
			cl := utils.NewTestClientBuilder().WithScheme(kubernetes.Scheme).WithObjects(objs...).Build()
			task := buildEtcdOpsTask(etcdName, namespace, nil)
			taskHandler, err := New(cl, task, nil)
			g.Expect(err).To(BeNil())

			stsKey := types.NamespacedName{
				Name:      druidv1alpha1.GetStatefulSetName(etcd.ObjectMeta),
				Namespace: namespace,
			}
			scaledDown, checkErr := taskHandler.(*handler).isStsScaledDown(context.Background(), stsKey)
			g.Expect(checkErr).To(BeNil())
			g.Expect(scaledDown).To(Equal(tc.expectedScaledDown))
		})
	}
}

// TestDeleteAllPVCs tests the deleteAllPVCs method including the delete-iteration path.
func TestDeleteAllPVCs(t *testing.T) {
	g := NewGomegaWithT(t)
	const (
		etcdName  = "test-etcd"
		namespace = "test-ns"
	)
	etcd := createEtcd(etcdName, namespace, 3, false, false, false)

	tests := []struct {
		name string
		pvcs []*corev1.PersistentVolumeClaim
	}{
		{
			name: "Should succeed when no PVCs exist",
		},
		{
			name: "Should delete all matching PVCs",
			pvcs: []*corev1.PersistentVolumeClaim{
				{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "etcd-data-test-etcd-0",
						Namespace: namespace,
						Labels: map[string]string{
							"app.kubernetes.io/managed-by": "etcd-druid",
							"app.kubernetes.io/part-of":    etcdName,
						},
					},
				},
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var objs []client.Object
			objs = append(objs, etcd)
			for _, pvc := range tc.pvcs {
				objs = append(objs, pvc)
			}
			cl := utils.NewTestClientBuilder().WithScheme(kubernetes.Scheme).WithObjects(objs...).Build()
			task := buildEtcdOpsTask(etcdName, namespace, nil)
			taskHandler, err := New(cl, task, nil)
			g.Expect(err).To(BeNil())
			delErr := taskHandler.(*handler).deleteAllPVCs(context.Background(), etcd)
			g.Expect(delErr).To(BeNil())
		})
	}
}

// TestDeleteAllMemberLeases tests the deleteAllMemberLeases method including the delete-iteration path.
func TestDeleteAllMemberLeases(t *testing.T) {
	g := NewGomegaWithT(t)
	const (
		etcdName  = "test-etcd"
		namespace = "test-ns"
	)
	etcd := createEtcd(etcdName, namespace, 3, false, false, false)

	tests := []struct {
		name   string
		leases []*coordinationv1.Lease
	}{
		{
			name: "Should succeed when no member leases exist",
		},
		{
			name: "Should delete all matching member leases",
			leases: []*coordinationv1.Lease{
				{
					ObjectMeta: metav1.ObjectMeta{
						Name:      etcdName + "-0",
						Namespace: namespace,
						Labels: map[string]string{
							druidv1alpha1.LabelComponentKey: common.ComponentNameMemberLease,
							"app.kubernetes.io/part-of":     etcdName,
						},
					},
				},
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var objs []client.Object
			objs = append(objs, etcd)
			for _, lease := range tc.leases {
				objs = append(objs, lease)
			}
			cl := utils.NewTestClientBuilder().WithScheme(kubernetes.Scheme).WithObjects(objs...).Build()
			task := buildEtcdOpsTask(etcdName, namespace, nil)
			taskHandler, err := New(cl, task, nil)
			g.Expect(err).To(BeNil())
			delErr := taskHandler.(*handler).deleteAllMemberLeases(context.Background(), etcd)
			g.Expect(delErr).To(BeNil())
		})
	}
}

// TestUpdateConfigMapForSingleMember tests the updateConfigMapForSingleMember method.
func TestUpdateConfigMapForSingleMember(t *testing.T) {
	g := NewGomegaWithT(t)
	const (
		etcdName  = "etcd-main"
		namespace = "test-ns"
	)

	tests := []struct {
		name           string
		replicas       int32
		withPeerTLS    bool
		withClientTLS  bool
		skipConfigMap  bool
		missingDataKey bool
		expectErr      bool
	}{
		{
			name:      "Should update ConfigMap to single member for 3-member cluster without TLS",
			replicas:  3,
			expectErr: false,
		},
		{
			name:          "Should update ConfigMap using https scheme for 3-member cluster with peer+client TLS",
			replicas:      3,
			withPeerTLS:   true,
			withClientTLS: true,
			expectErr:     false,
		},
		{
			name:          "Should return error when ConfigMap does not exist",
			replicas:      3,
			skipConfigMap: true,
			expectErr:     true,
		},
		{
			name:           "Should return error when ConfigMap is missing the etcd config key",
			replicas:       3,
			missingDataKey: true,
			expectErr:      true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			eb := utils.EtcdBuilderWithoutDefaults(etcdName, namespace).WithReplicas(tc.replicas)
			if tc.withPeerTLS {
				eb = eb.WithPeerTLS()
			}
			if tc.withClientTLS {
				eb = eb.WithClientTLS()
			}
			etcd := eb.Build()

			objs := []client.Object{etcd}
			if !tc.skipConfigMap {
				var cm *corev1.ConfigMap
				if tc.missingDataKey {
					// ConfigMap exists but is missing the etcd config key
					cm = &corev1.ConfigMap{
						ObjectMeta: metav1.ObjectMeta{
							Name:      druidv1alpha1.GetConfigMapName(etcd.ObjectMeta),
							Namespace: namespace,
						},
						Data: map[string]string{"other-key": "other-value"},
					}
				} else {
					var err error
					cm, err = buildConfigMapWithEtcdConfig(etcd)
					g.Expect(err).To(BeNil())
				}
				objs = append(objs, cm)
			}

			cl := utils.NewTestClientBuilder().WithScheme(kubernetes.Scheme).WithObjects(objs...).Build()
			task := buildEtcdOpsTask(etcdName, namespace, nil)
			taskHandler, err := New(cl, task, nil)
			g.Expect(err).To(BeNil())

			updateErr := taskHandler.(*handler).updateConfigMapForSingleMember(context.Background(), etcd)
			if tc.expectErr {
				g.Expect(updateErr).ToNot(BeNil())
				return
			}
			g.Expect(updateErr).To(BeNil())

			updatedCM := &corev1.ConfigMap{}
			g.Expect(cl.Get(context.Background(), types.NamespacedName{
				Name:      druidv1alpha1.GetConfigMapName(etcd.ObjectMeta),
				Namespace: namespace,
			}, updatedCM)).To(Succeed())

			configData := updatedCM.Data[common.EtcdConfigFileName]
			g.Expect(configData).ToNot(BeEmpty())

			var etcdConfig map[string]interface{}
			g.Expect(yaml.Unmarshal([]byte(configData), &etcdConfig)).To(Succeed())

			peerScheme := "http"
			if tc.withPeerTLS {
				peerScheme = "https"
			}
			clientScheme := "http"
			if tc.withClientTLS {
				clientScheme = "https"
			}
			peerSvcName   := druidv1alpha1.GetPeerServiceName(etcd.ObjectMeta)
			clientSvcName := druidv1alpha1.GetClientServiceName(etcd.ObjectMeta)
			member0 := druidv1alpha1.GetOrdinalPodName(etcd.ObjectMeta, 0)
			expectedPeerURL := fmt.Sprintf("%s://%s.%s.%s.svc:%d",
				peerScheme, member0, peerSvcName, namespace, common.DefaultPortEtcdPeer)
			expectedClientURL := fmt.Sprintf("%s://%s.%s.%s.svc:%d",
				clientScheme, member0, clientSvcName, namespace, druidapicommon.DefaultPortEtcdClient)

			g.Expect(etcdConfig["initial-cluster"]).To(Equal(fmt.Sprintf("%s=%s", member0, expectedPeerURL)))
			g.Expect(etcdConfig["initial-cluster-state"]).To(Equal("new"))

			advertisePeerRaw, ok := etcdConfig["initial-advertise-peer-urls"]
			g.Expect(ok).To(BeTrue(), "initial-advertise-peer-urls should be present")
			advertisePeerMap, ok := advertisePeerRaw.(map[string]interface{})
			g.Expect(ok).To(BeTrue())
			g.Expect(advertisePeerMap).To(HaveLen(1))
			g.Expect(advertisePeerMap).To(HaveKey(member0))
			peerURLs, _ := advertisePeerMap[member0].([]interface{})
			g.Expect(peerURLs).To(HaveLen(1))
			g.Expect(peerURLs[0]).To(Equal(expectedPeerURL))

			advertiseClientRaw, ok := etcdConfig["advertise-client-urls"]
			g.Expect(ok).To(BeTrue(), "advertise-client-urls should be present")
			advertiseClientMap, ok := advertiseClientRaw.(map[string]interface{})
			g.Expect(ok).To(BeTrue())
			g.Expect(advertiseClientMap).To(HaveLen(1))
			g.Expect(advertiseClientMap).To(HaveKey(member0))
			clientURLs, _ := advertiseClientMap[member0].([]interface{})
			g.Expect(clientURLs).To(HaveLen(1))
			g.Expect(clientURLs[0]).To(Equal(expectedClientURL))
		})
	}
}

// TestIsPodReady tests the isPodReady method covering all pod states.
func TestIsPodReady(t *testing.T) {
	g := NewGomegaWithT(t)
	const (
		etcdName  = "test-etcd"
		namespace = "test-ns"
	)
	etcd := createEtcd(etcdName, namespace, 3, false, false, false)
	podKey := types.NamespacedName{
		Name:      druidv1alpha1.GetOrdinalPodName(etcd.ObjectMeta, 0),
		Namespace: namespace,
	}

	tests := []struct {
		name          string
		pod           *corev1.Pod
		expectedReady bool
	}{
		{
			name:          "Pod not found: should return not ready",
			pod:           nil,
			expectedReady: false,
		},
		{
			name: "Pod with no Ready condition: should return not ready",
			pod: &corev1.Pod{
				ObjectMeta: metav1.ObjectMeta{Name: podKey.Name, Namespace: namespace},
				Status:     corev1.PodStatus{Phase: corev1.PodPending},
			},
			expectedReady: false,
		},
		{
			name: "Pod Running but no Ready condition: should return not ready",
			pod: &corev1.Pod{
				ObjectMeta: metav1.ObjectMeta{Name: podKey.Name, Namespace: namespace},
				Status:     corev1.PodStatus{Phase: corev1.PodRunning, Conditions: []corev1.PodCondition{}},
			},
			expectedReady: false,
		},
		{
			name: "Pod Running with Ready=False: should return not ready",
			pod: &corev1.Pod{
				ObjectMeta: metav1.ObjectMeta{Name: podKey.Name, Namespace: namespace},
				Status: corev1.PodStatus{
					Phase: corev1.PodRunning,
					Conditions: []corev1.PodCondition{
						{Type: corev1.PodReady, Status: corev1.ConditionFalse},
					},
				},
			},
			expectedReady: false,
		},
		{
			name:          "Pod Running with Ready=True: should return ready",
			pod:           buildReadyPod(etcd),
			expectedReady: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var objs []client.Object
			if tc.pod != nil {
				objs = append(objs, tc.pod)
			}
			cl := utils.NewTestClientBuilder().WithScheme(kubernetes.Scheme).WithObjects(objs...).Build()
			task := buildEtcdOpsTask(etcdName, namespace, nil)
			taskHandler, err := New(cl, task, nil)
			g.Expect(err).To(BeNil())
			ready, checkErr := taskHandler.(*handler).isPodReady(context.Background(), podKey)
			g.Expect(checkErr).To(BeNil())
			g.Expect(ready).To(Equal(tc.expectedReady))
		})
	}
}

// TestEnableReconciliation tests the enableReconciliation method.
func TestEnableReconciliation(t *testing.T) {
	g := NewGomegaWithT(t)
	const (
		etcdName  = "test-etcd"
		namespace = "test-ns"
	)

	tests := []struct {
		name        string
		annotations map[string]string
	}{
		{
			name: "Should add reconcile annotation when etcd has no annotations",
		},
		{
			name: "Should remove suspend annotation and add reconcile annotation",
			annotations: map[string]string{
				druidv1alpha1.SuspendEtcdSpecReconcileAnnotation: "true",
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			etcd := createEtcd(etcdName, namespace, 3, false, false, false)
			if tc.annotations != nil {
				etcd.Annotations = tc.annotations
			}
			cl := utils.NewTestClientBuilder().WithScheme(kubernetes.Scheme).WithObjects(etcd).Build()
			task := buildEtcdOpsTask(etcdName, namespace, nil)
			taskHandler, err := New(cl, task, nil)
			g.Expect(err).To(BeNil())
			recErr := taskHandler.(*handler).enableReconciliation(context.Background(), etcd)
			g.Expect(recErr).To(BeNil())
			updated := &druidv1alpha1.Etcd{}
			g.Expect(cl.Get(context.Background(), types.NamespacedName{Name: etcdName, Namespace: namespace}, updated)).To(Succeed())
			g.Expect(updated.Annotations).ToNot(HaveKey(druidv1alpha1.SuspendEtcdSpecReconcileAnnotation))
			g.Expect(updated.Annotations).To(HaveKeyWithValue(druidv1alpha1.DruidOperationAnnotation, druidv1alpha1.DruidOperationReconcile))
		})
	}
}

// TestEnableComponentProtection tests the enableComponentProtection method.
func TestEnableComponentProtection(t *testing.T) {
	g := NewGomegaWithT(t)
	const (
		etcdName  = "test-etcd"
		namespace = "test-ns"
	)

	tests := []struct {
		name                   string
		annotations            map[string]string
		expectAnnotationAbsent bool
	}{
		{
			name:                   "Should be a no-op when disable-protection annotation is not present",
			annotations:            nil,
			expectAnnotationAbsent: true,
		},
		{
			name: "Should remove the annotation when it is present",
			annotations: map[string]string{
				druidv1alpha1.DisableEtcdComponentProtectionAnnotation: "true",
			},
			expectAnnotationAbsent: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			etcd := createEtcd(etcdName, namespace, 3, false, false, false)
			if tc.annotations != nil {
				etcd.Annotations = tc.annotations
			}
			cl := utils.NewTestClientBuilder().WithScheme(kubernetes.Scheme).WithObjects(etcd).Build()
			task := buildEtcdOpsTask(etcdName, namespace, nil)
			taskHandler, err := New(cl, task, nil)
			g.Expect(err).To(BeNil())
			protErr := taskHandler.(*handler).enableComponentProtection(context.Background(), etcd)
			g.Expect(protErr).To(BeNil())
			updated := &druidv1alpha1.Etcd{}
			g.Expect(cl.Get(context.Background(), types.NamespacedName{Name: etcdName, Namespace: namespace}, updated)).To(Succeed())
			g.Expect(updated.Annotations).ToNot(HaveKey(druidv1alpha1.DisableEtcdComponentProtectionAnnotation))
		})
	}
}

// TestServerAndClientPortDefaults tests the serverPortOrDefault and clientPortOrDefault helpers.
func TestServerAndClientPortDefaults(t *testing.T) {
	g := NewGomegaWithT(t)

	tests := []struct {
		name           string
		setServerPort  *int32
		setClientPort  *int32
		expectedServer int32
		expectedClient int32
	}{
		{
			name:           "Should return default peer port when ServerPort is nil",
			expectedServer: common.DefaultPortEtcdPeer,
			expectedClient: druidapicommon.DefaultPortEtcdClient,
		},
		{
			name:           "Should return configured ports when both are set",
			setServerPort:  ptr.To(int32(3380)),
			setClientPort:  ptr.To(int32(3379)),
			expectedServer: 3380,
			expectedClient: 3379,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			etcd := utils.EtcdBuilderWithoutDefaults("e", "ns").Build()
			etcd.Spec.Etcd.ServerPort = tc.setServerPort
			etcd.Spec.Etcd.ClientPort = tc.setClientPort
			g.Expect(serverPortOrDefault(etcd)).To(Equal(tc.expectedServer))
			g.Expect(clientPortOrDefault(etcd)).To(Equal(tc.expectedClient))
		})
	}
}
