// SPDX-FileCopyrightText: Contributors to the Gardener project
//
// SPDX-License-Identifier: Apache-2.0

package kubernetes

import (
	"context"
	"errors"
	"fmt"
	"strings"

	druidv1alpha1 "github.com/gardener/etcd-druid/api/core/v1alpha1"
	"github.com/gardener/etcd-druid/internal/common"
	"github.com/gardener/etcd-druid/internal/utils"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/sets"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// IsStatefulSetReady reports whether the StatefulSet is ready and all desired
// replicas are at the updateRevision. The final returned error is non-nil only
// when readiness could not be determined (e.g. a pod listing fails)
func IsStatefulSetReady(ctx context.Context, cl client.Client, etcdReplicas int32, statefulSet *appsv1.StatefulSet) (bool, string, error) {
	if statefulSet.Status.ObservedGeneration < statefulSet.Generation {
		return false, fmt.Sprintf("observed generation %d is outdated in comparison to generation %d", statefulSet.Status.ObservedGeneration, statefulSet.Generation), nil
	}
	if statefulSet.Status.ReadyReplicas < etcdReplicas {
		return false, fmt.Sprintf("not enough ready replicas (%d/%d)", statefulSet.Status.ReadyReplicas, etcdReplicas), nil
	}
	if statefulSet.Spec.UpdateStrategy.Type != appsv1.OnDeleteStatefulSetStrategyType {
		if statefulSet.Status.CurrentRevision != statefulSet.Status.UpdateRevision {
			return false, fmt.Sprintf("Current StatefulSet revision %s is older than the updated StatefulSet revision %s", statefulSet.Status.CurrentRevision, statefulSet.Status.UpdateRevision), nil
		}
		if statefulSet.Status.CurrentReplicas != statefulSet.Status.UpdatedReplicas {
			return false, fmt.Sprintf("StatefulSet status.CurrentReplicas (%d) != status.UpdatedReplicas (%d)", statefulSet.Status.CurrentReplicas, statefulSet.Status.UpdatedReplicas), nil
		}
		return true, "", nil
	}
	// CurrentRevision is not reliably updated for OnDelete, so check the pods directly for it.
	allUpdated, err := AreStatefulSetReplicasUpdated(ctx, cl, statefulSet)
	if err != nil {
		return false, "", fmt.Errorf("unable to determine whether all StatefulSet replicas are updated: %w", err)
	}
	if !allUpdated {
		return false, fmt.Sprintf("not all replicas are at the target StatefulSet revision %s", statefulSet.Status.UpdateRevision), nil
	}
	return true, "", nil
}

// ListStatefulSetPods lists the pods selected by sts.Spec.Selector in the
// StatefulSet's namespace and owned (via controller OwnerReference) by sts.
func ListStatefulSetPods(ctx context.Context, cl client.Client, sts *appsv1.StatefulSet) ([]corev1.Pod, error) {
	if sts.Spec.Selector == nil {
		return nil, fmt.Errorf("statefulSet %s/%s has nil spec.selector", sts.Namespace, sts.Name)
	}
	selector, err := metav1.LabelSelectorAsSelector(sts.Spec.Selector)
	if err != nil {
		return nil, fmt.Errorf("failed to parse statefulSet %s/%s spec.selector: %w", sts.Namespace, sts.Name, err)
	}
	if selector.Empty() {
		return nil, fmt.Errorf("statefulSet %s/%s spec.selector matched everything; refusing to list", sts.Namespace, sts.Name)
	}
	list := &corev1.PodList{}
	if err := cl.List(ctx, list, &client.ListOptions{Namespace: sts.Namespace, LabelSelector: selector}); err != nil {
		return nil, fmt.Errorf("failed to list pods for statefulSet %s/%s: %w", sts.Namespace, sts.Name, err)
	}
	owned := make([]corev1.Pod, 0, len(list.Items))
	for i := range list.Items {
		if metav1.IsControlledBy(&list.Items[i], sts) {
			owned = append(owned, list.Items[i])
		}
	}
	return owned, nil
}

// IsStatefulSetPodOutdated reports whether the pod's controller-revision-hash differs from sts.Status.UpdateRevision
func IsStatefulSetPodOutdated(pod *corev1.Pod, sts *appsv1.StatefulSet) bool {
	return pod.Labels[appsv1.StatefulSetRevisionLabel] != sts.Status.UpdateRevision
}

// AreStatefulSetReplicasUpdated reports whether all pods requested by the
// StatefulSet exist and are at the StatefulSet's updateRevision.
// The desired replica count is taken from sts.Spec.Replicas.
func AreStatefulSetReplicasUpdated(ctx context.Context, cl client.Client, sts *appsv1.StatefulSet) (bool, error) {
	if sts.Status.UpdateRevision == "" {
		return false, nil
	}
	desired := ptr.Deref(sts.Spec.Replicas, 0)
	if sts.Spec.UpdateStrategy.Type != appsv1.OnDeleteStatefulSetStrategyType {
		return sts.Status.UpdatedReplicas == desired &&
			sts.Status.UpdateRevision == sts.Status.CurrentRevision, nil
	}
	pods, err := ListStatefulSetPods(ctx, cl, sts)
	if err != nil {
		return false, err
	}
	updated := int32(0)
	for i := range pods {
		if pods[i].DeletionTimestamp != nil {
			continue
		}
		if IsStatefulSetPodOutdated(&pods[i], sts) {
			return false, nil
		}
		updated++
	}
	// Every desired replica must exist and be at the update revision.
	// A missing replica means the rollout is not complete.
	return updated == desired, nil
}

// GetCurrentReplicas returns sts.Status.CurrentReplicas. Under OnDelete, Kubernetes before v1.37 never
// promotes the current revision (kubernetes/kubernetes#136833), so once every replica is at the update
// revision the updated replicas are returned instead.
func GetCurrentReplicas(ctx context.Context, cl client.Client, sts *appsv1.StatefulSet) (int32, error) {
	if sts.Spec.UpdateStrategy.Type != appsv1.OnDeleteStatefulSetStrategyType {
		return sts.Status.CurrentReplicas, nil
	}
	allUpdated, err := AreStatefulSetReplicasUpdated(ctx, cl, sts)
	if err != nil {
		return 0, err
	}
	if allUpdated {
		return sts.Status.UpdatedReplicas, nil
	}
	return sts.Status.CurrentReplicas, nil
}

// GetStatefulSet fetches StatefulSet created for the etcd. Nil will be returned if one of these conditions are met:
// - StatefulSet is not found
// - StatefulSet is not controlled by the etcd
func GetStatefulSet(ctx context.Context, cl client.Client, etcd *druidv1alpha1.Etcd) (*appsv1.StatefulSet, error) {
	sts := &appsv1.StatefulSet{}
	if err := cl.Get(ctx, client.ObjectKey{Name: druidv1alpha1.GetStatefulSetName(etcd.ObjectMeta), Namespace: etcd.Namespace}, sts); err != nil {
		if apierrors.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	if metav1.IsControlledBy(sts, etcd) {
		return sts, nil
	}
	return nil, nil
}

// FetchPVCWarningMessagesForStatefulSet fetches warning messages for PVCs for a statefulset, if found concatenates the first 2 warning messages and returns
// them as string warning message. In case it fails to fetch events, it collects the errors and returns the combined error.
func FetchPVCWarningMessagesForStatefulSet(ctx context.Context, cl client.Client, sts *appsv1.StatefulSet) (string, error) {
	pvcs := &corev1.PersistentVolumeClaimList{}
	if err := cl.List(ctx, pvcs, client.InNamespace(sts.GetNamespace())); err != nil {
		return "", fmt.Errorf("unable to list PVCs for sts %s: %w", sts.Name, err)
	}

	var (
		events []string
		pvcErr error
	)

	for _, volumeClaim := range sts.Spec.VolumeClaimTemplates {
		pvcPrefix := fmt.Sprintf("%s-%s", volumeClaim.Name, sts.Name)
		for _, pvc := range pvcs.Items {
			if !strings.HasPrefix(pvc.GetName(), pvcPrefix) || pvc.Status.Phase == corev1.ClaimBound {
				continue
			}
			// TODO (shreyas-s-rao): switch to kutil.FetchEventMessages() once g/g is upgraded to v1.90.0+
			messages, err := fetchEventMessages(ctx, cl.Scheme(), cl, &pvc, corev1.EventTypeWarning, 2)
			if err != nil {
				pvcErr = errors.Join(pvcErr, fmt.Errorf("unable to fetch warning events for PVC %s/%s: %w", pvc.Namespace, pvc.Name, err))
			}
			if messages != "" {
				events = append(events, fmt.Sprintf("Warning for PVC %s/%s: %s", pvc.Namespace, pvc.Name, messages))
			}
		}
	}
	return strings.TrimSpace(strings.Join(events, "; ")), pvcErr
}

var (
	etcdTLSVolumeMountNames = sets.New(common.VolumeNameEtcdCA,
		common.VolumeNameEtcdServerTLS,
		common.VolumeNameEtcdClientTLS,
		common.VolumeNameEtcdPeerCA,
		common.VolumeNameEtcdPeerServerTLS,
		common.VolumeNameBackupRestoreCA)
	possiblePeerTLSVolumeMountNames = sets.New(common.VolumeNameEtcdPeerCA,
		common.OldVolumeNameEtcdPeerCA,
		common.VolumeNameEtcdPeerServerTLS,
		common.OldVolumeNameEtcdPeerServerTLS)
	etcdbrTLSVolumeMountNames = sets.New(common.VolumeNameBackupRestoreServerTLS,
		common.VolumeNameEtcdCA,
		common.VolumeNameEtcdClientTLS)
)

// GetEtcdContainerPeerTLSVolumeMounts returns the volume mounts for the etcd container that are related to peer TLS.
// It will look at both older names (present in version <= v0.22) and new names (present in version >= v0.23) to create the slice.
func GetEtcdContainerPeerTLSVolumeMounts(sts *appsv1.StatefulSet) []corev1.VolumeMount {
	volumeMounts := make([]corev1.VolumeMount, 0, 2)
	if sts == nil {
		return volumeMounts
	}
	for _, container := range sts.Spec.Template.Spec.Containers {
		if container.Name == common.ContainerNameEtcd {
			for _, volMount := range container.VolumeMounts {
				if possiblePeerTLSVolumeMountNames.Has(volMount.Name) {
					volumeMounts = append(volumeMounts, volMount)
				}
			}
			break
		}
	}
	return volumeMounts
}

// GetStatefulSetContainerTLSVolumeMounts returns a map of container name to TLS volume mounts for the given StatefulSet.
func GetStatefulSetContainerTLSVolumeMounts(sts *appsv1.StatefulSet) map[string][]corev1.VolumeMount {
	containerVolMounts := make(map[string][]corev1.VolumeMount, 2) // each pod is a 2 container pod. Init containers are not counted as containers.
	if sts == nil {
		return containerVolMounts
	}
	for _, container := range sts.Spec.Template.Spec.Containers {
		if _, ok := containerVolMounts[container.Name]; !ok {
			// Assuming 6 volume mounts per container. If there are more in future then this map's capacity will be increased by the golang runtime.
			// A size is assumed to minimize the possibility of a resize, which is usually not cheap.
			containerVolMounts[container.Name] = make([]corev1.VolumeMount, 0, 6)
		}
		containerVolMounts[container.Name] = append(containerVolMounts[container.Name], filterTLSVolumeMounts(container.Name, container.VolumeMounts)...)
	}
	return containerVolMounts
}

func filterTLSVolumeMounts(containerName string, allVolumeMounts []corev1.VolumeMount) []corev1.VolumeMount {
	filteredVolMounts := make([]corev1.VolumeMount, 0, len(allVolumeMounts))
	knownTLSVolMountNames := utils.IfConditionOr(containerName == common.ContainerNameEtcd, etcdTLSVolumeMountNames, etcdbrTLSVolumeMountNames)
	for _, volMount := range allVolumeMounts {
		if knownTLSVolMountNames.Has(volMount.Name) {
			filteredVolMounts = append(filteredVolMounts, volMount)
		}
	}
	return filteredVolMounts
}

// GetSecretNameFromVolume looks up a Secret-typed volume by name in the StatefulSet's pod template.
// It returns the volume's SecretName and true if a volume with the given name exists and has a
// Secret volume source; otherwise it returns "" and false (when sts is nil, no volume matches the
// name, or the matching volume's source is not a Secret).
func GetSecretNameFromVolume(sts *appsv1.StatefulSet, volumeName string) (string, bool) {
	if sts == nil {
		return "", false
	}
	for _, vol := range sts.Spec.Template.Spec.Volumes {
		if vol.Name == volumeName && vol.Secret != nil {
			return vol.Secret.SecretName, true
		}
	}
	return "", false
}
