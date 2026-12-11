// SPDX-FileCopyrightText: Contributors to the Gardener project
//
// SPDX-License-Identifier: Apache-2.0

package v1alpha1

import (
	druidapicommon "github.com/gardener/etcd-druid/api/common"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

const (
	// GarbageCollectionPolicyExponential defines the exponential policy for garbage collecting old backups
	GarbageCollectionPolicyExponential = "Exponential"
	// GarbageCollectionPolicyLimitBased defines the limit based policy for garbage collecting old backups
	GarbageCollectionPolicyLimitBased = "LimitBased"

	// Basic is a constant for metrics level basic.
	Basic MetricsLevel = "basic"
	// Extensive is a constant for metrics level extensive.
	Extensive MetricsLevel = "extensive"

	// GzipCompression is constant for gzip compression policy.
	GzipCompression CompressionPolicy = "gzip"
	// LzwCompression is constant for lzw compression policy.
	LzwCompression CompressionPolicy = "lzw"
	// ZlibCompression is constant for zlib compression policy.
	ZlibCompression CompressionPolicy = "zlib"

	// DefaultCompression is constant for default compression policy(only if compression is enabled).
	DefaultCompression = GzipCompression
	// DefaultCompressionEnabled is constant to define whether to compress the snapshots or not.
	DefaultCompressionEnabled bool = true

	// Periodic is a constant to set auto-compaction-mode 'periodic' for duration based retention.
	Periodic CompactionMode = "periodic"
	// Revision is a constant to set auto-compaction-mode 'revision' for revision number based retention.
	Revision CompactionMode = "revision"

	// BboltFreelistArray is the array-based freelist type for bbolt backend.
	BboltFreelistArray BboltFreelistType = "array"
	// BboltFreelistMap is the hashmap-based freelist type for bbolt backend.
	BboltFreelistMap BboltFreelistType = "map"
)

// +genclient
// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object
// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:subresource:scale:specpath=.spec.replicas,statuspath=.status.replicas,selectorpath=.status.selector
// +kubebuilder:printcolumn:name="Ready",type=string,JSONPath=`.status.ready`
// +kubebuilder:printcolumn:name="Quorate",type=string,JSONPath=`.status.conditions[?(@.type=="Ready")].status`
// +kubebuilder:printcolumn:name="All Members Ready",type=string,JSONPath=`.status.conditions[?(@.type=="AllMembersReady")].status`
// +kubebuilder:printcolumn:name="Backup Ready",type=string,JSONPath=`.status.conditions[?(@.type=="BackupReady")].status`
// +kubebuilder:printcolumn:name="Cluster ID Mismatch",type=string,JSONPath=`.status.conditions[?(@.type=="ClusterIDMismatch")].status`
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`
// +kubebuilder:printcolumn:name="Cluster Size",type=integer,JSONPath=`.spec.replicas`,priority=1
// +kubebuilder:printcolumn:name="Current Replicas",type=integer,JSONPath=`.status.currentReplicas`,priority=1
// +kubebuilder:printcolumn:name="Ready Replicas",type=integer,JSONPath=`.status.readyReplicas`,priority=1
// +kubebuilder:validation:XValidation:rule="!has(self.spec.etcd.additionalAdvertisedURLs) || !has(self.spec.etcd.additionalAdvertisedURLs.peerURLs) || self.spec.etcd.additionalAdvertisedURLs.peerURLs.members.all(m, has(self.spec.memberNamePrefix) ? m.name.startsWith(self.spec.memberNamePrefix + '-' + self.metadata.name + '-') : m.name.startsWith(self.metadata.name + '-'))",message="additionalAdvertisedURLs.peerURLs member names must start with the Etcd resource name followed by a dash"
// +kubebuilder:validation:XValidation:rule="!has(self.spec.etcd.additionalAdvertisedURLs) || !has(self.spec.etcd.additionalAdvertisedURLs.peerURLs) || self.spec.etcd.additionalAdvertisedURLs.peerURLs.members.all(m, int(m.name.substring(m.name.lastIndexOf('-')+1)) < self.spec.replicas)",message="additionalAdvertisedURLs.peerURLs member name index must be less than replicas"
// +kubebuilder:validation:XValidation:rule="!has(self.spec.etcd.additionalAdvertisedURLs) || !has(self.spec.etcd.additionalAdvertisedURLs.clientURLs) || self.spec.etcd.additionalAdvertisedURLs.clientURLs.members.all(m, has(self.spec.memberNamePrefix) ? m.name.startsWith(self.spec.memberNamePrefix + '-' + self.metadata.name + '-') : m.name.startsWith(self.metadata.name + '-'))",message="additionalAdvertisedURLs.clientURLs member names must start with the Etcd resource name followed by a dash"
// +kubebuilder:validation:XValidation:rule="!has(self.spec.etcd.additionalAdvertisedURLs) || !has(self.spec.etcd.additionalAdvertisedURLs.clientURLs) || self.spec.etcd.additionalAdvertisedURLs.clientURLs.members.all(m, int(m.name.substring(m.name.lastIndexOf('-')+1)) < self.spec.replicas)",message="additionalAdvertisedURLs.clientURLs member name index must be less than replicas"
// +kubebuilder:validation:XValidation:rule="!has(self.spec.etcd.bootstrapWithExistingCluster) || !has(oldSelf.spec.etcd.bootstrapWithExistingCluster) || !has(self.status) || !has(self.status.conditions) || !self.status.conditions.exists(c, c.type == 'BootstrappedWithExistingCluster' && c.status == 'False') || self.spec.etcd.bootstrapWithExistingCluster.members == oldSelf.spec.etcd.bootstrapWithExistingCluster.members",message="etcd.spec.etcd.bootstrapWithExistingCluster.members cannot be modified while the bootstrap is in progress"
// +kubebuilder:validation:XValidation:rule="!has(self.spec.etcd.bootstrapWithExistingCluster) || !has(oldSelf.spec.etcd.bootstrapWithExistingCluster) || !has(self.status) || !has(self.status.conditions) || !self.status.conditions.exists(c, c.type == 'BootstrappedWithExistingCluster' && c.status == 'False') || self.spec.etcd.bootstrapWithExistingCluster.clientEndpoints == oldSelf.spec.etcd.bootstrapWithExistingCluster.clientEndpoints",message="etcd.spec.etcd.bootstrapWithExistingCluster.clientEndpoints cannot be modified while the bootstrap is in progress"
// +kubebuilder:validation:XValidation:rule="!has(self.spec.etcd.bootstrapWithExistingCluster) || self.spec.etcd.bootstrapWithExistingCluster.members.all(m1, self.spec.etcd.bootstrapWithExistingCluster.members.filter(m2, m1.name == m2.name).size() == 1)",message="bootstrapWithExistingCluster.members[*].name must be unique"
// +kubebuilder:validation:XValidation:rule="!has(self.spec.etcd.bootstrapWithExistingCluster) || self.spec.etcd.bootstrapWithExistingCluster.members.all(m, has(self.spec.memberNamePrefix) ? !m.name.startsWith(self.spec.memberNamePrefix + '-' + self.metadata.name + '-') : !m.name.startsWith(self.metadata.name + '-'))",message="bootstrapWithExistingCluster.members[*].name must not collide with a target member (must not start with the target Etcd's member-name prefix)"
// Scale coordination rules: reject conflicting opposite-direction membership changes while a scale operation is in flight. See docs/proposals/08-scale-in.md.
// +kubebuilder:validation:XValidation:message="Cannot scale out while a scale-in or bootstrap members removal is in progress.",rule="(self.spec.replicas > oldSelf.spec.replicas && self.spec.replicas > 0 && oldSelf.spec.replicas > 0) ? (!has(self.status) || !has(self.status.conditions) || !self.status.conditions.exists(c, c.type == 'ScaleOperationComplete' && c.status == 'False' && (c.reason == 'ScalingIn' || c.reason == 'BootstrapMembersRemoval'))) : true"
// +kubebuilder:validation:XValidation:message="Cannot scale in while a scale-out or bootstrap members removal operation is in progress.",rule="(self.spec.replicas < oldSelf.spec.replicas && self.spec.replicas > 0 && oldSelf.spec.replicas > 0) ? (!has(self.status) || !has(self.status.conditions) || !self.status.conditions.exists(c, c.type == 'ScaleOperationComplete' && c.status == 'False' && (c.reason == 'ScalingOut' || c.reason == 'BootstrapMembersRemoval'))) : true"
// +kubebuilder:validation:XValidation:message="Cannot scale to 0 replicas while a scale-in or bootstrap members removal is in progress.",rule="(self.spec.replicas == 0 && oldSelf.spec.replicas > 0) ? (!has(self.status) || !has(self.status.conditions) || !self.status.conditions.exists(c, c.type == 'ScaleOperationComplete' && c.status == 'False' && (c.reason == 'ScalingIn' || c.reason == 'BootstrapMembersRemoval'))) : true"
// +kubebuilder:validation:XValidation:message="Cannot remove bootstrap members while scale-in or scale-out is in progress.",rule="has(oldSelf.spec.etcd.bootstrapWithExistingCluster) && has(self.spec.etcd.bootstrapWithExistingCluster) && self.spec.etcd.bootstrapWithExistingCluster.members != oldSelf.spec.etcd.bootstrapWithExistingCluster.members ? (!has(self.status) || !has(self.status.conditions) || !self.status.conditions.exists(c, c.type == 'ScaleOperationComplete' && c.status == 'False' && (c.reason == 'ScalingIn' || c.reason == 'ScalingOut'))) : true"
// +kubebuilder:validation:XValidation:message="Cannot unset bootstrapWithExistingCluster while scale-in or scale-out is in progress.",rule="has(oldSelf.spec.etcd.bootstrapWithExistingCluster) && !has(self.spec.etcd.bootstrapWithExistingCluster) ? (!has(self.status) || !has(self.status.conditions) || !self.status.conditions.exists(c, c.type == 'ScaleOperationComplete' && c.status == 'False' && (c.reason == 'ScalingIn' || c.reason == 'ScalingOut'))) : true"

// Etcd is the Schema for the etcds API
type Etcd struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   EtcdSpec   `json:"spec,omitempty"`
	Status EtcdStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true
// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object

// EtcdList contains a list of Etcd
type EtcdList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Etcd `json:"items"`
}

// MetricsLevel defines the level 'basic' or 'extensive'.
// +kubebuilder:validation:Enum=basic;extensive
type MetricsLevel string

// GarbageCollectionPolicy defines the type of policy for snapshot garbage collection.
// +kubebuilder:validation:Enum=Exponential;LimitBased
type GarbageCollectionPolicy string

// CompressionPolicy defines the type of policy for compression of snapshots.
// +kubebuilder:validation:Enum=gzip;lzw;zlib
type CompressionPolicy string

// CompactionMode defines the auto-compaction-mode: 'periodic' or 'revision'.
// 'periodic' for duration based retention and 'revision' for revision number based retention.
// +kubebuilder:validation:Enum=periodic;revision
type CompactionMode string

// BboltFreelistType specifies the freelist type used by the bbolt backend storage engine of etcd.
// +kubebuilder:validation:Enum=array;map
type BboltFreelistType string

// TLSConfig hold the TLS configuration details.
type TLSConfig struct {
	// +required
	TLSCASecretRef SecretReference `json:"tlsCASecretRef"`
	// +required
	ServerTLSSecretRef corev1.SecretReference `json:"serverTLSSecretRef"`
	// +optional
	ClientTLSSecretRef corev1.SecretReference `json:"clientTLSSecretRef"`
}

// PeerTLSConfig holds TLS configuration for etcd peer (server-to-server)
// communication. It inline-embeds TLSConfig and adds peer-only knobs that
// map to fields on etcd's config.PeerTLSInfo (e.g. SkipClientSANVerification).
// The wire format under spec.etcd.peerUrlTls is identical to TLSConfig plus
// the optional SkipClientSANVerification field; existing manifests using only
// the base TLSConfig fields stay valid without changes.
type PeerTLSConfig struct {
	TLSConfig `json:",inline"`

	// SkipClientSANVerification, when true, skips verification of Subject
	// Alternative Names on the client certificate during peer mTLS
	// handshakes. The CA-based identity check still applies — any
	// certificate signed by the configured peer CA is accepted regardless
	// of its SAN. Only effective when peerUrlTls is configured (which is
	// structurally required: this field cannot be set without setting
	// peerUrlTls itself).
	//
	// Mirrors etcd's config.PeerTLSInfo.SkipClientSANVerification;
	// rendered under peer-transport-security in the etcd config ConfigMap.
	//
	// Behavior across etcd versions:
	//   - etcd v3.6+: the YAML key skip-client-san-verification under
	//     peer-transport-security is honored natively — see
	//     https://github.com/etcd-io/etcd/blob/release-3.6/server/embed/config.go#L485
	//     and https://github.com/etcd-io/etcd/blob/release-3.6/server/etcdmain/config.go#L122
	//     (the experimental CLI flag is deprecated in v3.6).
	//   - etcd v3.4 / v3.5: the YAML key is not honored natively; etcd-wrapper
	//     translates this field into the
	//     --experimental-peer-skip-client-san-verification CLI flag — see
	//     https://github.com/etcd-io/etcd/blob/release-3.5/server/etcdmain/config.go#L302
	//     and the bridge in https://github.com/gardener/etcd-wrapper/pull/92.
	//
	// +optional
	SkipClientSANVerification *bool `json:"skipClientSANVerification,omitempty"`
}

// SecretReference defines a reference to a secret.
type SecretReference struct {
	corev1.SecretReference `json:",inline"`
	// DataKey is the name of the key in the data map containing the credentials.
	// +optional
	DataKey *string `json:"dataKey,omitempty"`
}

// CompressionSpec defines parameters related to compression of Snapshots(full as well as delta).
type CompressionSpec struct {
	// +optional
	Enabled *bool `json:"enabled,omitempty"`
	// +optional
	Policy *CompressionPolicy `json:"policy,omitempty"`
}

// LeaderElectionSpec defines parameters related to the LeaderElection configuration.
type LeaderElectionSpec struct {
	// ReelectionPeriod defines the Period after which leadership status of corresponding etcd is checked.
	// +optional
	// +kubebuilder:validation:Type=string
	// +kubebuilder:validation:Pattern="^([0-9]+(\\.[0-9]+)?(ns|us|µs|ms|s|m|h))+$"
	ReelectionPeriod *metav1.Duration `json:"reelectionPeriod,omitempty"`
	// EtcdConnectionTimeout defines the timeout duration for etcd client connection during leader election.
	// +optional
	// +kubebuilder:validation:Type=string
	// +kubebuilder:validation:Pattern="^([0-9]+(\\.[0-9]+)?(ns|us|µs|ms|s|m|h))+$"
	EtcdConnectionTimeout *metav1.Duration `json:"etcdConnectionTimeout,omitempty"`
}

// BackupSpec defines parameters associated with the full and delta snapshots of etcd.
// +kubebuilder:validation:XValidation:message="etcd.spec.backup.garbageCollectionPeriod must be greater than etcd.spec.backup.deltaSnapshotPeriod",rule="!(has(self.deltaSnapshotPeriod) && has(self.garbageCollectionPeriod)) || duration(self.deltaSnapshotPeriod).getSeconds() < duration(self.garbageCollectionPeriod).getSeconds()"
type BackupSpec struct {
	// Port define the port on which etcd-backup-restore server will be exposed.
	// +optional
	Port *int32 `json:"port,omitempty"`
	// +optional
	TLS *TLSConfig `json:"tls,omitempty"`
	// Image defines the etcd container image and tag
	// +optional
	Image *string `json:"image,omitempty"`
	// Store defines the specification of object store provider for storing backups.
	// +optional
	Store *StoreSpec `json:"store,omitempty"`
	// Resources defines compute Resources required by backup-restore container.
	// More info: https://kubernetes.io/docs/concepts/configuration/manage-compute-resources-container/
	// +optional
	Resources *corev1.ResourceRequirements `json:"resources,omitempty"`
	// SnapshotCompaction defines the specification for compaction of backups.
	// +optional
	SnapshotCompaction *SnapshotCompactionSpec `json:"snapshotCompaction,omitempty"`
	// FullSnapshotSchedule defines the cron standard schedule for full snapshots.
	// +optional
	// +kubebuilder:validation:Pattern="^(\\*|[1-5]?[0-9]|[1-5]?[0-9]-[1-5]?[0-9]|(?:[1-9]|[1-4][0-9]|5[0-9])\\/(?:[1-9]|[1-4][0-9]|5[0-9]|60)|\\*\\/(?:[1-9]|[1-4][0-9]|5[0-9]|60))\\s+(\\*|[0-9]|1[0-9]|2[0-3]|[0-9]-(?:[0-9]|1[0-9]|2[0-3])|1[0-9]-(?:1[0-9]|2[0-3])|2[0-3]-2[0-3]|(?:[1-9]|1[0-9]|2[0-3])\\/(?:[1-9]|1[0-9]|2[0-4])|\\*\\/(?:[1-9]|1[0-9]|2[0-4]))\\s+(\\*|[1-9]|[12][0-9]|3[01]|[1-9]-(?:[1-9]|[12][0-9]|3[01])|[12][0-9]-(?:[12][0-9]|3[01])|3[01]-3[01]|(?:[1-9]|[12][0-9]|30)\\/(?:[1-9]|[12][0-9]|3[01])|\\*\\/(?:[1-9]|[12][0-9]|3[01]))\\s+(\\*|[1-9]|1[0-2]|[1-9]-(?:[1-9]|1[0-2])|1[0-2]-1[0-2]|(?:[1-9]|1[0-2])\\/(?:[1-9]|1[0-2])|\\*\\/(?:[1-9]|1[0-2]))\\s+(\\*|[1-7]|[1-6]-[1-7]|[1-6]\\/[1-7]|\\*\\/[1-7])$"
	FullSnapshotSchedule *string `json:"fullSnapshotSchedule,omitempty"`
	// GarbageCollectionPolicy defines the policy for garbage collecting old backups
	// +optional
	GarbageCollectionPolicy *GarbageCollectionPolicy `json:"garbageCollectionPolicy,omitempty"`
	// MaxBackupsLimitBasedGC defines the maximum number of Full snapshots to retain in Limit Based GarbageCollectionPolicy
	// All full snapshots beyond this limit will be garbage collected.
	// +optional
	MaxBackupsLimitBasedGC *int32 `json:"maxBackupsLimitBasedGC,omitempty"`
	// GarbageCollectionPeriod defines the period for garbage collecting old backups
	// +optional
	// +kubebuilder:validation:Type=string
	// +kubebuilder:validation:Pattern="^([0-9]+(\\.[0-9]+)?(ns|us|µs|ms|s|m|h))+$"
	GarbageCollectionPeriod *metav1.Duration `json:"garbageCollectionPeriod,omitempty"`
	// DeltaSnapshotPeriod defines the period after which delta snapshots will be taken
	// +optional
	// +kubebuilder:validation:Type=string
	// +kubebuilder:validation:Pattern="^([0-9]+(\\.[0-9]+)?(ns|us|µs|ms|s|m|h))+$"
	DeltaSnapshotPeriod *metav1.Duration `json:"deltaSnapshotPeriod,omitempty"`
	// DeltaSnapshotMemoryLimit defines the memory limit after which delta snapshots will be taken
	// +optional
	DeltaSnapshotMemoryLimit *resource.Quantity `json:"deltaSnapshotMemoryLimit,omitempty"`
	// DeltaSnapshotRetentionPeriod defines the duration for which delta snapshots will be retained, excluding the latest snapshot set.
	// The value should be a string formatted as a duration (e.g., '1s', '2m', '3h', '4d')
	// +kubebuilder:validation:Type=string
	// +kubebuilder:validation:Pattern="^([0-9]+(\\.[0-9]+)?(ns|us|µs|ms|s|m|h))+$"
	// +optional
	DeltaSnapshotRetentionPeriod *metav1.Duration `json:"deltaSnapshotRetentionPeriod,omitempty"`

	// SnapshotCompression defines the specification for compression of Snapshots.
	// +optional
	SnapshotCompression *CompressionSpec `json:"compression,omitempty"`
	// EnableProfiling defines if profiling should be enabled for the etcd-backup-restore-sidecar
	// +optional
	EnableProfiling *bool `json:"enableProfiling,omitempty"`
	// EtcdSnapshotTimeout defines the timeout duration for etcd FullSnapshot operation
	// +optional
	// +kubebuilder:validation:Type=string
	// +kubebuilder:validation:Pattern="^([0-9]+(\\.[0-9]+)?(ns|us|µs|ms|s|m|h))+$"
	EtcdSnapshotTimeout *metav1.Duration `json:"etcdSnapshotTimeout,omitempty"`
	// LeaderElection defines parameters related to the LeaderElection configuration.
	// +optional
	LeaderElection *LeaderElectionSpec `json:"leaderElection,omitempty"`
	// EnvVar specifies additional environment variables for the backup-restore container.
	// These are appended after controller-managed env vars; duplicate names are not allowed.
	// Example (used together with spec.volumes and spec.backup.volumeMounts):
	//   - name: ENDPOINTS
	//     value: /var/host/endpoints
	// +optional
	// +listType=map
	// +listMapKey=name
	// +kubebuilder:validation:MaxItems=5
	EnvVar []corev1.EnvVar `json:"env,omitempty"`
	// VolumeMounts specifies additional volume mounts for the backup-restore container.
	// Each mountPath must be unique and the referenced volume name must appear in spec.volumes.
	// Example (used together with spec.volumes and spec.backup.env):
	//   - name: host-volume
	//     mountPath: /var/host
	//     readOnly: true
	// +optional
	// +listType=map
	// +listMapKey=mountPath
	// +kubebuilder:validation:MaxItems=5
	VolumeMounts []corev1.VolumeMount `json:"volumeMounts,omitempty"`
}

// ExternallyManagedMembersConfig configures externally managed etcd members and their endpoint discovery.
// +kubebuilder:validation:XValidation:message="endpointsDiscovery may only be configured when addresses is non-empty",rule="!has(self.endpointsDiscovery) || !has(self.endpointsDiscovery.endpointsFilePath) || (has(self.addresses) && size(self.addresses) > 0)"
// +kubebuilder:validation:XValidation:message="endpointsDiscovery cannot be enabled or disabled dynamically",rule="(has(oldSelf.endpointsDiscovery) && has(oldSelf.endpointsDiscovery.endpointsFilePath)) == (has(self.endpointsDiscovery) && has(self.endpointsDiscovery.endpointsFilePath))"
// +kubebuilder:validation:XValidation:message="addresses field must only be set during creation",rule="has(oldSelf.addresses) == has(self.addresses)"
type ExternallyManagedMembersConfig struct {
	// Addresses defines the addresses of externally managed etcd members.
	// Specifying addresses disables management of member Pods, Services and PDBs.
	// Allowed values include IPv4/IPv6 addresses and hostnames, without a protocol or port.
	// +optional
	// +listType=set
	Addresses []string `json:"addresses,omitempty"`
	// EndpointsDiscovery configures endpoint discovery for etcd-backup-restore via an ENDPOINTS file.
	// +optional
	EndpointsDiscovery EndpointsDiscoveryConfig `json:"endpointsDiscovery,omitempty"`
}

// EndpointsDiscoveryConfig configures etcd endpoint discovery via an ENDPOINTS file.
// When configured, etcd-backup-restore reads client endpoints from the file instead of static ConfigMap entries.
// +kubebuilder:validation:XValidation:message="refreshInterval, if specified, must be greater than zero when refreshEnabled is true",rule="!has(self.refreshEnabled) || !self.refreshEnabled || !has(self.refreshInterval) || duration(self.refreshInterval).getSeconds() > 0"
// +kubebuilder:validation:XValidation:message="endpointsFilePath must be set when refreshEnabled is true",rule="!has(self.refreshEnabled) || !self.refreshEnabled || has(self.endpointsFilePath)"
type EndpointsDiscoveryConfig struct {
	// EndpointsFilePath is the path to the ENDPOINTS file on the host node.
	// Its parent directory is mounted into the backup-restore container.
	// +optional
	// +kubebuilder:validation:MinLength=1
	EndpointsFilePath string `json:"endpointsFilePath,omitempty"`
	// RefreshEnabled enables the periodic refresh of the ENDPOINTS file from the live etcd member list.
	// +optional
	RefreshEnabled bool `json:"refreshEnabled,omitempty"`
	// RefreshInterval is the interval at which the ENDPOINTS file is refreshed.
	// If omitted, etcd-backup-restore uses its default of 30s.
	// When specified, must be > 0 when RefreshEnabled is true.
	// +optional
	// +kubebuilder:validation:Type=string
	// +kubebuilder:validation:Pattern="^([0-9]+(\\.[0-9]+)?(ns|us|µs|ms|s|m|h))+$"
	RefreshInterval *metav1.Duration `json:"refreshInterval,omitempty"`
}

// SnapshotCompactionSpec defines parameters related to the compaction job configuration.
type SnapshotCompactionSpec struct {
	// Resources defines compute Resources required by compaction job.
	// More info: https://kubernetes.io/docs/concepts/configuration/manage-compute-resources-container/
	// +optional
	Resources *corev1.ResourceRequirements `json:"resources,omitempty"`
	// EventsThreshold defines the threshold for the number of etcd events before triggering a compaction job
	// +optional
	EventsThreshold *int64 `json:"eventsThreshold,omitempty"`
	// TriggerFullSnapshotThreshold defines the upper threshold for the number of etcd events before giving up on compaction job and triggering a full snapshot.
	// +optional
	TriggerFullSnapshotThreshold *int64 `json:"triggerFullSnapshotThreshold,omitempty"`
}

// EtcdConfig defines the configuration for the etcd cluster to be deployed.
// +kubebuilder:validation:XValidation:rule="!has(self.additionalAdvertisedURLs) || !has(self.additionalAdvertisedURLs.peerURLs) || !has(self.peerUrlTls) || self.additionalAdvertisedURLs.peerURLs.members.all(m, m.urls.all(u, u.startsWith('https://')))",message="when peerUrlTls is enabled, all additional advertise peer URLs must use https://"
// +kubebuilder:validation:XValidation:rule="!has(self.additionalAdvertisedURLs) || !has(self.additionalAdvertisedURLs.peerURLs) || has(self.peerUrlTls) || self.additionalAdvertisedURLs.peerURLs.members.all(m, m.urls.all(u, u.startsWith('http://')))",message="when peerUrlTls is not enabled, all additional advertise peer URLs must use http://"
// +kubebuilder:validation:XValidation:rule="!has(self.additionalAdvertisedURLs) || !has(self.additionalAdvertisedURLs.clientURLs) || !has(self.clientUrlTls) || self.additionalAdvertisedURLs.clientURLs.members.all(m, m.urls.all(u, u.startsWith('https://')))",message="when clientUrlTls is enabled, all additional advertise client URLs must use https://"
// +kubebuilder:validation:XValidation:rule="!has(self.additionalAdvertisedURLs) || !has(self.additionalAdvertisedURLs.clientURLs) || has(self.clientUrlTls) || self.additionalAdvertisedURLs.clientURLs.members.all(m, m.urls.all(u, u.startsWith('http://')))",message="when clientUrlTls is not enabled, all additional advertise client URLs must use http://"
// +kubebuilder:validation:XValidation:rule="!has(self.bootstrapWithExistingCluster) || !has(self.peerUrlTls) || self.bootstrapWithExistingCluster.members.all(m, m.peerUrls.all(u, u.startsWith('https://')))",message="when peerUrlTls is enabled, all bootstrapWithExistingCluster member peer URLs must use https://"
// +kubebuilder:validation:XValidation:rule="!has(self.bootstrapWithExistingCluster) || has(self.peerUrlTls) || self.bootstrapWithExistingCluster.members.all(m, m.peerUrls.all(u, u.startsWith('http://')))",message="when peerUrlTls is not enabled, all bootstrapWithExistingCluster member peer URLs must use http://"
// +kubebuilder:validation:XValidation:rule="!has(self.bootstrapWithExistingCluster) || !has(self.clientUrlTls) || self.bootstrapWithExistingCluster.clientEndpoints.all(u, u.startsWith('https://'))",message="when clientUrlTls is enabled, all bootstrapWithExistingCluster clientEndpoints must use https://"
// +kubebuilder:validation:XValidation:rule="!has(self.bootstrapWithExistingCluster) || has(self.clientUrlTls) || self.bootstrapWithExistingCluster.clientEndpoints.all(u, u.startsWith('http://'))",message="when clientUrlTls is not enabled, all bootstrapWithExistingCluster clientEndpoints must use http://"
// +kubebuilder:validation:XValidation:rule="!has(self.bootstrapWithExistingCluster) || has(oldSelf.bootstrapWithExistingCluster)",message="etcd.spec.etcd.bootstrapWithExistingCluster cannot be added after the Etcd resource has been created"
// +kubebuilder:validation:XValidation:message="etcd.spec.etcd.externallyManagedMembers field must only be set during creation",rule="has(oldSelf.externallyManagedMembers) == has(self.externallyManagedMembers)"
type EtcdConfig struct {
	// ExternallyManagedMembers configures externally managed etcd members.
	// +optional
	ExternallyManagedMembers *ExternallyManagedMembersConfig `json:"externallyManagedMembers,omitempty"`
	// Quota defines the etcd DB quota.
	// +optional
	Quota *resource.Quantity `json:"quota,omitempty"`
	// SnapshotCount defines the number of applied Raft entries to hold in-memory before compaction.
	// More info: https://etcd.io/docs/v3.5/op-guide/maintenance/#raft-log-retention
	// +optional
	SnapshotCount *int64 `json:"snapshotCount,omitempty"`
	// EnableGRPCGateway enables the gRPC-Gateway proxy for etcd.
	// +optional
	EnableGRPCGateway *bool `json:"enableGRPCGateway,omitempty"`
	// DefragmentationSchedule defines the cron standard schedule for defragmentation of etcd.
	// +optional
	// +kubebuilder:validation:Pattern="^(\\*|[1-5]?[0-9]|[1-5]?[0-9]-[1-5]?[0-9]|(?:[1-9]|[1-4][0-9]|5[0-9])\\/(?:[1-9]|[1-4][0-9]|5[0-9]|60)|\\*\\/(?:[1-9]|[1-4][0-9]|5[0-9]|60))\\s+(\\*|[0-9]|1[0-9]|2[0-3]|[0-9]-(?:[0-9]|1[0-9]|2[0-3])|1[0-9]-(?:1[0-9]|2[0-3])|2[0-3]-2[0-3]|(?:[1-9]|1[0-9]|2[0-3])\\/(?:[1-9]|1[0-9]|2[0-4])|\\*\\/(?:[1-9]|1[0-9]|2[0-4]))\\s+(\\*|[1-9]|[12][0-9]|3[01]|[1-9]-(?:[1-9]|[12][0-9]|3[01])|[12][0-9]-(?:[12][0-9]|3[01])|3[01]-3[01]|(?:[1-9]|[12][0-9]|30)\\/(?:[1-9]|[12][0-9]|3[01])|\\*\\/(?:[1-9]|[12][0-9]|3[01]))\\s+(\\*|[1-9]|1[0-2]|[1-9]-(?:[1-9]|1[0-2])|1[0-2]-1[0-2]|(?:[1-9]|1[0-2])\\/(?:[1-9]|1[0-2])|\\*\\/(?:[1-9]|1[0-2]))\\s+(\\*|[1-7]|[1-6]-[1-7]|[1-6]\\/[1-7]|\\*\\/[1-7])$"
	DefragmentationSchedule *string `json:"defragmentationSchedule,omitempty"`
	// +optional
	ServerPort *int32 `json:"serverPort,omitempty"`
	// +optional
	ClientPort *int32 `json:"clientPort,omitempty"`
	// +optional
	WrapperPort *int32 `json:"wrapperPort,omitempty"`
	// Image defines the etcd container image and tag
	// +optional
	Image *string `json:"image,omitempty"`
	// +optional
	AuthSecretRef *corev1.SecretReference `json:"authSecretRef,omitempty"`
	// Metrics defines the level of detail for exported metrics of etcd, specify 'extensive' to include histogram metrics.
	// +optional
	Metrics *MetricsLevel `json:"metrics,omitempty"`
	// ListenMetricsURLs defines the URLs on which etcd listens for its metrics and /health endpoint.
	// When set, etcd exposes these on a dedicated plain-HTTP listener separate from the (potentially
	// TLS-protected) client URL, allowing monitoring systems to scrape metrics and probe health
	// without requiring client TLS certificates. Only the http scheme is supported: etcd serves TLS
	// on this listener using the peer transport security, which this field does not configure, so an
	// https URL here would leave etcd unable to start.
	// Example: ["http://0.0.0.0:2381"]
	// +optional
	// +listType=atomic
	// +kubebuilder:validation:XValidation:rule="self.all(u, u.startsWith('http://'))",message="listenMetricsURLs must use the http scheme"
	ListenMetricsURLs []string `json:"listenMetricsURLs,omitempty"`
	// Resources defines the compute Resources required by etcd container.
	// More info: https://kubernetes.io/docs/concepts/configuration/manage-compute-resources-container/
	// +optional
	Resources *corev1.ResourceRequirements `json:"resources,omitempty"`
	// ClientUrlTLS contains the ca, server TLS and client TLS secrets for client communication to ETCD cluster
	// +optional
	ClientUrlTLS *TLSConfig `json:"clientUrlTls,omitempty"`
	// AdditionalAdvertisedURLs contains extra per-member URLs for client and peer
	// advertisement. ClientURLs and PeerURLs are configured independently via AdditionalURLsSpec.
	// Has no effect on externally managed members
	// (spec.etcd.externallyManagedMembers.addresses).
	// +optional
	AdditionalAdvertisedURLs *AdditionalAdvertiseURLsSpec `json:"additionalAdvertisedURLs,omitempty"`
	// PeerUrlTLS contains the ca and server TLS secrets for peer communication within ETCD cluster.
	// Currently, PeerUrlTLS does not require client TLS secrets for gardener implementation of ETCD cluster.
	// In addition to the base TLSConfig fields it also exposes the peer-only
	// SkipClientSANVerification knob (see PeerTLSConfig).
	// +optional
	PeerUrlTLS *PeerTLSConfig `json:"peerUrlTls,omitempty"`
	// EtcdDefragTimeout defines the timeout duration for etcd defrag call
	// +optional
	// +kubebuilder:validation:Type=string
	// +kubebuilder:validation:Pattern="^([0-9]+(\\.[0-9]+)?(ns|us|µs|ms|s|m|h))+$"
	EtcdDefragTimeout *metav1.Duration `json:"etcdDefragTimeout,omitempty"`
	// HeartbeatDuration defines the duration for members to send heartbeats. The default value is 10s.
	// +optional
	// +kubebuilder:validation:Type=string
	// +kubebuilder:validation:Pattern="^([0-9]+(\\.[0-9]+)?(ns|us|µs|ms|s|m|h))+$"
	HeartbeatDuration *metav1.Duration `json:"heartbeatDuration,omitempty"`
	// ClientService defines the parameters of the client service that a user can specify
	// +optional
	ClientService *ClientService `json:"clientService,omitempty"`
	// BackendBboltFreelistType specifies the freelist-type used by the bbolt backend storage engine of etcd.
	// Supported values are 'array' (default) and 'map'.
	// It corresponds to the etcd's flag --backend-bbolt-freelist-type which available only from etcd version 3.5.x
	// Note: Although etcd v3.5.x defaults `--backend-bbolt-freelist-type` to "map", etcd-druid default to "array"
	// because for "map", it has been observed to cause significant increase in total database size.
	// The "array" freelist type is more space-efficient for the small databases (a few GBs) clusters.
	// Please refer to this issue for more info: https://github.com/gardener/etcd-druid/issues/1373
	// +optional
	BackendBboltFreelistType *BboltFreelistType `json:"backendBboltFreelistType,omitempty"`
	// BootstrapWithExistingCluster configures this etcd to join an existing cluster.
	// +optional
	BootstrapWithExistingCluster *BootstrapWithExistingCluster `json:"bootstrapWithExistingCluster,omitempty"`
	// EnvVar specifies additional environment variables for the etcd-wrapper container.
	// These are appended after controller-managed env vars; duplicate names are not allowed.
	// Example:
	//   - name: EXAMPLE_VAR
	//     value: example-value
	// +optional
	// +listType=map
	// +listMapKey=name
	// +kubebuilder:validation:MaxItems=5
	EnvVar []corev1.EnvVar `json:"env,omitempty"`
	// VolumeMounts specifies additional volume mounts for the etcd-wrapper container.
	// Each mountPath must be unique and the referenced volume name must appear in spec.volumes.
	// Example:
	//   - name: example-volume
	//     mountPath: /var/example
	//     readOnly: true
	// +optional
	// +listType=map
	// +listMapKey=mountPath
	// +kubebuilder:validation:MaxItems=5
	VolumeMounts []corev1.VolumeMount `json:"volumeMounts,omitempty"`
}

// ClientService defines the parameters of the client service that a user can specify
type ClientService struct {
	// Annotations specify the annotations that should be added to the client service
	// +optional
	Annotations map[string]string `json:"annotations,omitempty"`
	// Labels specify the labels that should be added to the client service
	// +optional
	Labels map[string]string `json:"labels,omitempty"`
	// TrafficDistribution defines the traffic distribution preference that should be added to the client service.
	// More info: https://kubernetes.io/docs/reference/networking/virtual-ips/#traffic-distribution
	// +optional
	// +kubebuilder:validation:Enum=PreferSameZone;PreferSameNode;PreferClose
	TrafficDistribution *string `json:"trafficDistribution,omitempty"`
}

// AdditionalAdvertiseURLsSpec is the top-level container for extra per-member
// client and peer URLs. ClientURLs and PeerURLs are independent.
type AdditionalAdvertiseURLsSpec struct {
	// ClientURLs contains extra per-member client URLs. See AdditionalURLsSpec.
	// +optional
	ClientURLs *AdditionalURLsSpec `json:"clientURLs,omitempty"`
	// PeerURLs contains extra per-member peer URLs. See AdditionalURLsSpec.
	// +optional
	PeerURLs *AdditionalURLsSpec `json:"peerURLs,omitempty"`
}

// AdditionalURLsSpec holds extra per-member URLs (used for both client and peer advertisement).
type AdditionalURLsSpec struct {
	// OverrideDefaultURL, when true, makes each configured member advertise only its
	// listed URLs, dropping the default internal service/pod DNS URL. When false
	// (default), the listed URLs are appended to the default. Members with no entry
	// in Members always use the default URL.
	// +optional
	// +kubebuilder:default=false
	OverrideDefaultURL *bool `json:"overrideDefaultURL,omitempty"`

	// Members lists additional URLs per member. See MemberURLs for the name format.
	// +required
	// +kubebuilder:validation:MinItems=1
	// +kubebuilder:validation:MaxItems=10
	// +listType=atomic
	Members []MemberURLs `json:"members"`
}

// MemberURLs specifies additional URLs for a single etcd member.
type MemberURLs struct {
	// Name is the etcd member name, for example etcd-main-0.
	// Must match {etcd-name}-{index} where index is 0 to (replicas-1).
	// When spec.memberNamePrefix is set, the name must be
	// {memberNamePrefix}-{etcd-name}-{index}.
	// +required
	// +kubebuilder:validation:MaxLength=253
	// +kubebuilder:validation:Pattern=`^[a-z0-9]([-a-z0-9]*[a-z0-9])?-[0-9]+$`
	Name string `json:"name"`

	// URLs is the list of additional URLs for this member. Each entry must be a valid
	// http:// or https:// URL including a host; port is optional (e.g. https://10.0.0.1:2379).
	// +required
	// +kubebuilder:validation:MinItems=1
	// +kubebuilder:validation:MaxItems=5
	// +kubebuilder:validation:items:MaxLength=2048
	// +kubebuilder:validation:items:XValidation:rule="(self.startsWith('http://') || self.startsWith('https://')) && isURL(self)",message="must be a valid http:// or https:// URL (e.g., https://10.0.0.1:2379)"
	// +listType=set
	URLs []string `json:"urls"`
}

// BootstrapExistingMember represents an existing etcd member in a source cluster.
type BootstrapExistingMember struct {
	// Name is the etcd member name in the source cluster.
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=253
	// +kubebuilder:validation:Pattern=`^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`
	Name string `json:"name"`
	// PeerURLs are the peer URLs of this member.
	// Must be valid HTTP or HTTPS URLs with scheme and host; port is optional
	// (e.g., https://10.0.0.1:2380).
	// A maximum of 5 peer URLs can be specified per member (constrained by CEL validation cost budget).
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:MinItems=1
	// +kubebuilder:validation:MaxItems=5
	// +kubebuilder:validation:items:MaxLength=2048
	// +kubebuilder:validation:items:XValidation:rule="(self.startsWith('http://') || self.startsWith('https://')) && isURL(self)",message="must be a valid http:// or https:// URL (e.g., https://10.0.0.1:2380)"
	// +listType=set
	PeerURLs []string `json:"peerUrls"`
}

// BootstrapWithExistingCluster configures bootstrapping of an Etcd by joining
// an existing (source) etcd cluster.
//
// When set, the source cluster's members are appended to the target's
// initial-cluster configuration, and the source's client endpoints are passed
// to backup-restore for member management. The source's serving certificates
// must be signed by a certificate authority already trusted by the target's
// ClientUrlTLS truststore; no separate source CA reference is supported.
//
// This field can only be set at creation time and cannot be added on update.
// Clearing it after a successful join is reserved as the future trigger for
// removing the source members from the joined cluster.
type BootstrapWithExistingCluster struct {
	// Members are the existing etcd members of the source cluster.
	// A maximum of 10 members can be specified (constrained by CEL validation cost budget).
	// +required
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:MinItems=1
	// +kubebuilder:validation:MaxItems=10
	// +listType=atomic
	Members []BootstrapExistingMember `json:"members"`
	// ClientEndpoints are the client endpoints of the source cluster for member management.
	// Must be valid HTTP or HTTPS URLs with scheme and host; port is optional
	// (e.g., https://etcd-source-client.source-ns.svc:2379).
	// A maximum of 10 client endpoints can be specified (constrained by CEL validation cost budget).
	// +required
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:MinItems=1
	// +kubebuilder:validation:MaxItems=10
	// +kubebuilder:validation:items:MaxLength=2048
	// +kubebuilder:validation:items:XValidation:rule="(self.startsWith('http://') || self.startsWith('https://')) && isURL(self)",message="must be a valid http:// or https:// URL (e.g., https://etcd-source-client.source-ns.svc:2379)"
	// +listType=set
	ClientEndpoints []string `json:"clientEndpoints"`
}

// BootstrapJoinedMember describes a single source-cluster member that was
// part of the existing cluster at the time the target finished bootstrapping.
// It is only used inside EtcdStatus.BootstrapWithExistingCluster.Members.
type BootstrapJoinedMember struct {
	// Name is the source-cluster member's name.
	// +required
	Name string `json:"name"`
	// PeerURLs are the source member's peer URLs, copied from
	// spec.etcd.bootstrapWithExistingCluster.members at the time the
	// snapshot was recorded.
	// +required
	// +listType=atomic
	PeerURLs []string `json:"peerUrls"`
}

// BootstrapWithExistingClusterStatus is the snapshot etcd-druid records after
// the target has successfully joined the existing cluster. It is written
// exactly once, when the BootstrappedWithExistingCluster condition first
// transitions to True, and is not updated thereafter.
type BootstrapWithExistingClusterStatus struct {
	// JoinedAt is the time at which the snapshot was recorded.
	// +required
	JoinedAt metav1.Time `json:"joinedAt"`
	// Members are the source-cluster members observed at the time the
	// snapshot was recorded.
	// +required
	// +listType=atomic
	Members []BootstrapJoinedMember `json:"members"`
}

// SharedConfig defines parameters shared and used by Etcd as well as backup-restore sidecar.
type SharedConfig struct {
	// AutoCompactionMode defines the auto-compaction-mode:'periodic' mode or 'revision' mode for etcd and embedded-etcd of backup-restore sidecar.
	// +optional
	AutoCompactionMode *CompactionMode `json:"autoCompactionMode,omitempty"`
	// AutoCompactionRetention defines the auto-compaction-retention length for etcd as well as for embedded-etcd of backup-restore sidecar.
	// +optional
	AutoCompactionRetention *string `json:"autoCompactionRetention,omitempty"`
}

// SchedulingConstraints defines the different scheduling constraints that must be applied to the
// pod spec in the etcd statefulset.
// Currently supported constraints are Affinity, TopologySpreadConstraints and Tolerations.
type SchedulingConstraints struct {
	// Affinity defines the various affinity and anti-affinity rules for a pod
	// that are honoured by the kube-scheduler.
	// +optional
	Affinity *corev1.Affinity `json:"affinity,omitempty"`
	// TopologySpreadConstraints describes how a group of pods ought to spread across topology domains,
	// that are honoured by the kube-scheduler.
	// +optional
	TopologySpreadConstraints []corev1.TopologySpreadConstraint `json:"topologySpreadConstraints,omitempty"`
	// Tolerations defines the pod tolerations that allow etcd pods to be scheduled
	// onto nodes with matching taints, that are honoured by the kube-scheduler.
	// +optional
	Tolerations []corev1.Toleration `json:"tolerations,omitempty"`
}

// EtcdSpec defines the desired state of Etcd
// +kubebuilder:validation:XValidation:message="etcd.spec.memberNamePrefix is an immutable field.",rule="has(oldSelf.memberNamePrefix) == has(self.memberNamePrefix)"
// +kubebuilder:validation:XValidation:message="etcd.spec.storageClass field cannot be added or removed dynamically.",rule="has(oldSelf.storageClass) ==  has(self.storageClass)"
// +kubebuilder:validation:XValidation:message="etcd.spec.volumeClaimTemplate field cannot be added or removed dynamically.",rule="has(oldSelf.volumeClaimTemplate) == has(self.volumeClaimTemplate)"
// +kubebuilder:validation:XValidation:message="etcd.spec.externallyManagedMemberAddresses length must equal to etcd.spec.replicas.",rule="has(self.externallyManagedMemberAddresses) ? self.replicas == self.externallyManagedMemberAddresses.size() : true"
// +kubebuilder:validation:XValidation:message="etcd.spec.externallyManagedMemberAddresses field must only be set during creation.",rule="has(oldSelf.externallyManagedMemberAddresses) == has(self.externallyManagedMemberAddresses)"
// +kubebuilder:validation:XValidation:message="all etcd.volumeMounts must reference a volume declared in spec.volumes",rule="!has(self.etcd.volumeMounts) || self.etcd.volumeMounts.all(vm, has(self.volumes) && self.volumes.exists(v, v.name == vm.name))"
// +kubebuilder:validation:XValidation:message="all backup.volumeMounts must reference a volume declared in spec.volumes",rule="!has(self.backup.volumeMounts) || self.backup.volumeMounts.all(vm, has(self.volumes) && self.volumes.exists(v, v.name == vm.name))"
// +kubebuilder:validation:XValidation:message="etcd.spec.etcd.externallyManagedMembers.addresses length must equal to etcd.spec.replicas",rule="!has(self.etcd.externallyManagedMembers) || !has(self.etcd.externallyManagedMembers.addresses) || self.replicas == self.etcd.externallyManagedMembers.addresses.size()"
// +kubebuilder:validation:XValidation:message="spec.externallyManagedMemberAddresses and spec.etcd.externallyManagedMembers cannot both be set",rule="!has(self.externallyManagedMemberAddresses) || !has(self.etcd.externallyManagedMembers)"
type EtcdSpec struct {
	// MemberNamePrefix defines the prefix for the name of each etcd cluster member. When set, the member name would be `<prefix>-<pod-name>`, otherwise it defaults to the `pod-name`.
	// The combined length of the member-prefix, pod-name, and separator must not exceed 253 characters (DNS subdomain limit for lease names).
	// +optional
	// +kubebuilder:validation:MaxLength=63
	// +kubebuilder:validation:Pattern=`^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`
	// +kubebuilder:validation:XValidation:message="etcd.spec.memberNamePrefix is an immutable field",rule="self == oldSelf"
	MemberNamePrefix *string `json:"memberNamePrefix,omitempty"`
	// selector is a label query over pods that should match the replica count.
	// It must match the pod template's labels.
	// More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/labels/#label-selectors
	// +optional
	// Deprecated: this field will be removed in the future.
	Selector *metav1.LabelSelector `json:"selector"`
	// Labels defines the labels to be applied to the etcd pods backing the etcd cluster.
	// +required
	Labels map[string]string `json:"labels"`
	// Annotations defines the annotations to be applied to the etcd pods backing the etcd cluster.
	// +optional
	Annotations map[string]string `json:"annotations,omitempty"`
	// +required
	Etcd EtcdConfig `json:"etcd"`
	// +required
	Backup BackupSpec `json:"backup"`
	// +optional
	Common SharedConfig `json:"sharedConfig,omitempty"`
	// +optional
	SchedulingConstraints SchedulingConstraints `json:"schedulingConstraints,omitempty"`
	// Replicas defines the number of etcd pods to be deployed, subsequently defining the etcd cluster size.
	// If set to 0, the etcd cluster will be scaled down, i.e., it will cease to run.
	// It can be scaled back up to the previously set value to continue running the etcd cluster.
	// +required
	Replicas int32 `json:"replicas"`
	// PriorityClassName is the name of a priority class that shall be used for the etcd pods.
	// +optional
	PriorityClassName *string `json:"priorityClassName,omitempty"`
	// StorageClass defines the name of the StorageClass required by the claim.
	// More info: https://kubernetes.io/docs/concepts/storage/persistent-volumes#class-1
	// +optional
	// +kubebuilder:validation:XValidation:message="etcd.spec.storageClass is an immutable field",rule="self == oldSelf"
	StorageClass *string `json:"storageClass,omitempty"`
	// StorageCapacity defines the size of persistent volume.
	// +optional
	StorageCapacity *resource.Quantity `json:"storageCapacity,omitempty"`
	// VolumeClaimTemplate defines the volume claim template to be created
	// +optional
	// +kubebuilder:validation:XValidation:message="etcd.spec.VolumeClaimTemplate is an immutable field",rule="self == oldSelf"
	VolumeClaimTemplate *string `json:"volumeClaimTemplate,omitempty"`
	// RunAsRoot defines whether the securityContext of the pod specification should indicate that the containers shall
	// run as root. By default, they run as non-root with user 'nobody'.
	// +optional
	RunAsRoot *bool `json:"runAsRoot,omitempty"`
	// ExternallyManagedMemberAddresses defines the list of addresses of externally managed etcd members. Specifying this
	// will disable components that are involved in management of etcd members like Pods, Services and PDBs.
	// Allowed values include: IPv4/IPv6 addresses and hostnames. Protocol or port shall not be specified.
	// Deprecated: use spec.etcd.externallyManagedMembers.addresses instead.
	// +optional
	// +listType=set
	ExternallyManagedMemberAddresses []string `json:"externallyManagedMemberAddresses,omitempty"`
	// Volumes specifies additional volumes for the pod.
	// These are appended after controller-managed volumes; duplicate names are not allowed.
	// Example (used together with spec.backup.volumeMounts and spec.backup.env):
	//   - name: host-volume
	//     hostPath:
	//       path: /var/host
	// +optional
	// +listType=map
	// +listMapKey=name
	// +kubebuilder:validation:MaxItems=5
	Volumes []corev1.Volume `json:"volumes,omitempty"`
}

// CrossVersionObjectReference contains enough information to let you identify the referred resource.
type CrossVersionObjectReference struct {
	// Kind of the referent
	// +required
	Kind string `json:"kind,omitempty"`
	// Name of the referent
	// +required
	Name string `json:"name,omitempty"`
	// API version of the referent
	// +optional
	APIVersion string `json:"apiVersion,omitempty"`
}

const (
	// ConditionTypeReady is a constant for a condition type indicating that the etcd cluster is ready.
	ConditionTypeReady ConditionType = "Ready"
	// ConditionTypeLastSnapshotCompactionSucceeded is a constant for a condition type indicating the status of last snapshot compaction.
	// If `ConditionTypeLastSnapshotCompactionSucceeded` condition status is `False`, it means the compaction controller is currently retrying the compaction operation.
	// Compaction operation can either be a compaction job or a full snapshot.
	ConditionTypeLastSnapshotCompactionSucceeded ConditionType = "LastSnapshotCompactionSucceeded"
	// ConditionTypeAllMembersReady is a constant for a condition type indicating that all members of the etcd cluster are ready.
	ConditionTypeAllMembersReady ConditionType = "AllMembersReady"
	// ConditionTypeAllMembersUpdated is a constant for a condition type indicating that all members
	// of the etcd cluster have been updated with the desired spec changes.
	ConditionTypeAllMembersUpdated ConditionType = "AllMembersUpdated"
	// ConditionTypeBackupReady is a constant for a condition type indicating that the etcd backup is ready.
	ConditionTypeBackupReady ConditionType = "BackupReady"
	// ConditionTypeDataVolumesReady is a constant for a condition type indicating that the etcd data volumes are ready.
	ConditionTypeDataVolumesReady ConditionType = "DataVolumesReady"
	// ConditionTypeClusterIDMismatch is a constant for a condition type indicating that the etcd cluster has multiple cluster IDs.
	ConditionTypeClusterIDMismatch ConditionType = "ClusterIDMismatch"
	// ConditionTypeBootstrappedWithExistingCluster indicates the bootstrap join state
	// of all members configured in spec.etcd.bootstrapWithExistingCluster. It transitions
	// to True once the target has successfully joined the existing cluster and remains
	// sticky-True thereafter, surviving transient member outages.
	ConditionTypeBootstrappedWithExistingCluster ConditionType = "BootstrappedWithExistingCluster"
	// ConditionTypeScaleOperationComplete indicates whether the etcd cluster is free of an in-flight
	// scale operation (scale-in, scale-out, or bootstrap-member removal). Positive polarity: True when
	// no operation is in progress, False while one is in flight (with the reason naming it).
	ConditionTypeScaleOperationComplete ConditionType = "ScaleOperationComplete"
)

const (
	// ScaleOperationReasonScalingIn indicates an etcd.spec.replicas-driven scale-in is in progress.
	ScaleOperationReasonScalingIn = "ScalingIn"
	// ScaleOperationReasonScalingOut indicates a scale-out is in progress: a spec.replicas increase,
	// or a bootstrapWithExistingCluster join (which also adds members).
	ScaleOperationReasonScalingOut = "ScalingOut"
	// ScaleOperationReasonBootstrapMembersRemoval indicates that source members joined via
	// bootstrapWithExistingCluster are being removed.
	ScaleOperationReasonBootstrapMembersRemoval = "BootstrapMembersRemoval"
	// ScaleOperationReasonNoScaleOperation indicates that no scale operation is in progress.
	ScaleOperationReasonNoScaleOperation = "NoScaleOperation"
)

// EtcdMemberConditionStatus is the status of an etcd cluster member.
type EtcdMemberConditionStatus string

const (
	// EtcdMemberStatusReady indicates that the etcd member is ready.
	EtcdMemberStatusReady EtcdMemberConditionStatus = "Ready"
	// EtcdMemberStatusNotReady indicates that the etcd member is not ready.
	EtcdMemberStatusNotReady EtcdMemberConditionStatus = "NotReady"
	// EtcdMemberStatusUnknown indicates that the status of the etcd member is unknown.
	EtcdMemberStatusUnknown EtcdMemberConditionStatus = "Unknown"
)

// EtcdRole is the role of an etcd cluster member.
type EtcdRole string

const (
	// EtcdRoleLeader describes the etcd role `Leader`.
	EtcdRoleLeader EtcdRole = "Leader"
	// EtcdRoleMember describes the etcd role `Member`.
	EtcdRoleMember EtcdRole = "Member"
)

// EtcdMemberStatus holds information about etcd cluster membership.
type EtcdMemberStatus struct {
	// Name is the name of the etcd member. It matches the member lease name.
	// When EtcdSpec.MemberNamePrefix is set, it is `<prefix>-<pod-name>` otherwise it is the name of the backing `Pod`.
	Name string `json:"name"`
	// ID is the ID of the etcd member.
	// +optional
	ID *string `json:"id,omitempty"`
	// Role is the role in the etcd cluster, either `Leader` or `Member`.
	// +optional
	Role *EtcdRole `json:"role,omitempty"`
	// Status of the condition, one of True, False, Unknown.
	Status EtcdMemberConditionStatus `json:"status"`
	// The reason for the condition's last transition.
	Reason string `json:"reason"`
	// LastTransitionTime is the last time the condition's status changed.
	LastTransitionTime metav1.Time `json:"lastTransitionTime"`
}

// EtcdStatus defines the observed state of Etcd.
type EtcdStatus struct {
	// ObservedGeneration is the most recent generation observed for this resource.
	// +optional
	ObservedGeneration *int64 `json:"observedGeneration,omitempty"`
	// +optional
	Etcd *CrossVersionObjectReference `json:"etcd,omitempty"`
	// Conditions represents the latest available observations of an etcd's current state.
	// +optional
	Conditions []Condition `json:"conditions,omitempty"`
	// LastErrors captures errors that occurred during the last operation.
	// +optional
	LastErrors []druidapicommon.LastError `json:"lastErrors,omitempty"`
	// LastOperation indicates the last operation performed on this resource.
	// +optional
	LastOperation *druidapicommon.LastOperation `json:"lastOperation,omitempty"`
	// CurrentReplicas is the current replica count for the etcd cluster.
	// +optional
	CurrentReplicas int32 `json:"currentReplicas,omitempty"`
	// Replicas is the replica count of the etcd cluster.
	// +optional
	Replicas int32 `json:"replicas,omitempty"`
	// ReadyReplicas is the count of replicas being ready in the etcd cluster.
	// +optional
	ReadyReplicas int32 `json:"readyReplicas,omitempty"`
	// Ready is `true` if all etcd replicas are ready.
	// +optional
	Ready *bool `json:"ready,omitempty"`
	// LabelSelector is a label query over pods that should match the replica count.
	// It must match the pod template's labels.
	// Deprecated: this field will be removed in the future.
	// +optional
	LabelSelector *metav1.LabelSelector `json:"labelSelector,omitempty"`
	// Members represents the members of the etcd cluster
	// +optional
	Members []EtcdMemberStatus `json:"members,omitempty"`
	// PeerUrlTLSEnabled captures the state of peer url TLS being enabled for the etcd member(s)
	// +optional
	PeerUrlTLSEnabled *bool `json:"peerUrlTLSEnabled,omitempty"`
	// Selector is a label query over pods that should match the replica count.
	// It must match the pod template's labels.
	// +optional
	Selector *string `json:"selector,omitempty"`
	// BootstrapWithExistingCluster is the snapshot of the source cluster the
	// target joined. It is set once when the BootstrappedWithExistingCluster
	// condition first transitions to True, and is not updated thereafter.
	// +optional
	BootstrapWithExistingCluster *BootstrapWithExistingClusterStatus `json:"bootstrapWithExistingCluster,omitempty"`
}

const (
	// LastOperationTypeCreate indicates that the last operation was a creation of a new Etcd resource.
	LastOperationTypeCreate druidapicommon.LastOperationType = "Create"
	// LastOperationTypeReconcile indicates that the last operation was a reconciliation of the spec of an Etcd resource.
	LastOperationTypeReconcile druidapicommon.LastOperationType = "Reconcile"
	// LastOperationTypeDelete indicates that the last operation was a deletion of an existing Etcd resource.
	LastOperationTypeDelete druidapicommon.LastOperationType = "Delete"
)

const (
	// LastOperationStateProcessing indicates that an operation is in progress.
	LastOperationStateProcessing druidapicommon.LastOperationState = "Processing"
	// LastOperationStateSucceeded indicates that an operation has completed successfully.
	LastOperationStateSucceeded druidapicommon.LastOperationState = "Succeeded"
	// LastOperationStateError indicates that an operation is completed with errors and will be retried.
	LastOperationStateError druidapicommon.LastOperationState = "Error"
	// LastOperationStateRequeue indicates that an operation is not completed and either due to an error or unfulfilled conditions will be retried.
	LastOperationStateRequeue druidapicommon.LastOperationState = "Requeue"
)

// IsBackupStoreEnabled returns true if backup store has been enabled for the Etcd resource, else returns false.
func (e *Etcd) IsBackupStoreEnabled() bool {
	return e.Spec.Backup.Store != nil
}

// IsReconciliationInProgress returns true if the Etcd resource is currently being reconciled, else returns false.
func (e *Etcd) IsReconciliationInProgress() bool {
	return e.Status.LastOperation != nil &&
		e.Status.LastOperation.Type == LastOperationTypeReconcile &&
		(e.Status.LastOperation.State == LastOperationStateProcessing ||
			e.Status.LastOperation.State == LastOperationStateError ||
			e.Status.LastOperation.State == LastOperationStateRequeue)
}

// IsDeletionInProgress returns true if the Etcd resource is currently being reconciled, else returns false.
func (e *Etcd) IsDeletionInProgress() bool {
	return e.Status.LastOperation != nil &&
		e.Status.LastOperation.Type == LastOperationTypeDelete &&
		(e.Status.LastOperation.State == LastOperationStateProcessing ||
			e.Status.LastOperation.State == LastOperationStateError ||
			e.Status.LastOperation.State == LastOperationStateRequeue)
}

// IsReady checks if the etcd object is ready by examining its conditions.
func (e *Etcd) IsReady() bool {
	for _, condition := range e.Status.Conditions {
		if condition.Type == ConditionTypeReady && condition.Status == ConditionTrue {
			return true
		}
	}
	return false
}
