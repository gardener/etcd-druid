# API Reference

## Packages
- [config.druid.gardener.cloud/v1alpha1](#configdruidgardenercloudv1alpha1)
- [druid.gardener.cloud/common](#druidgardenercloudcommon)
- [druid.gardener.cloud/v1alpha1](#druidgardenercloudv1alpha1)


## config.druid.gardener.cloud/v1alpha1




#### ClientConnectionConfiguration



ClientConnectionConfiguration defines the configuration for constructing a client.Client to connect to k8s kube-apiserver.



_Appears in:_
- [OperatorConfiguration](#operatorconfiguration)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `qps` _float_ | QPS controls the number of queries per second allowed for a connection.<br />Setting this to a negative value will disable client-side rate limiting. |  |  |
| `burst` _integer_ | Burst allows extra queries to accumulate when a client is exceeding its rate. |  |  |
| `contentType` _string_ | ContentType is the content type used when sending data to the server from this client. |  |  |
| `acceptContentTypes` _string_ | AcceptContentTypes defines the Accept header sent by clients when connecting to the server,<br />overriding the default value of 'application/json'. This field will control all connections<br />to the server used by a particular client. |  |  |


#### CompactionControllerConfiguration



CompactionControllerConfiguration defines the configuration for the compaction controller.



_Appears in:_
- [ControllerConfiguration](#controllerconfiguration)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | Enabled specifies whether backup compaction should be enabled. |  |  |
| `concurrentSyncs` _integer_ | ConcurrentSyncs is the max number of concurrent workers that can be run, each worker servicing a reconcile request. |  | Optional: \{\} <br /> |
| `eventsThreshold` _integer_ | EventsThreshold denotes total number of etcd events to be reached upon which a backup compaction job is triggered. |  |  |
| `triggerFullSnapshotThreshold` _integer_ | TriggerFullSnapshotThreshold denotes the upper threshold for the number of etcd events before giving up on compaction job and triggering a full snapshot. |  |  |
| `activeDeadlineDuration` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.29/#duration-v1-meta)_ | ActiveDeadlineDuration is the duration after which a running compaction job will be killed. |  |  |
| `metricsScrapeWaitDuration` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.29/#duration-v1-meta)_ | MetricsScrapeWaitDuration is the duration to wait for after compaction job is completed, to allow Prometheus metrics to be scraped |  |  |


#### ControllerConfiguration



ControllerConfiguration defines the configuration for the controllers.



_Appears in:_
- [OperatorConfiguration](#operatorconfiguration)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `disableLeaseCache` _boolean_ | DisableLeaseCache disables the cache for lease.coordination.k8s.io resources.<br />Deprecated: This field will be eventually removed. It is recommended to not use this.<br />It has only been introduced to allow for backward compatibility with the old CLI flags. |  | Optional: \{\} <br /> |
| `etcd` _[EtcdControllerConfiguration](#etcdcontrollerconfiguration)_ | Etcd is the configuration for the Etcd controller. |  |  |
| `compaction` _[CompactionControllerConfiguration](#compactioncontrollerconfiguration)_ | Compaction is the configuration for the compaction controller. |  |  |
| `etcdCopyBackupsTask` _[EtcdCopyBackupsTaskControllerConfiguration](#etcdcopybackupstaskcontrollerconfiguration)_ | EtcdCopyBackupsTask is the configuration for the EtcdCopyBackupsTask controller. |  |  |
| `secret` _[SecretControllerConfiguration](#secretcontrollerconfiguration)_ | Secret is the configuration for the Secret controller. |  |  |
| `etcdOpsTask` _[EtcdOpsTaskControllerConfiguration](#etcdopstaskcontrollerconfiguration)_ | EtcdOpsTask is the configuration for the EtcdOpsTask controller. |  |  |


#### EtcdComponentProtectionWebhookConfiguration



EtcdComponentProtectionWebhookConfiguration defines the configuration for EtcdComponentProtection webhook.
NOTE: At least one of ReconcilerServiceAccountFQDN or ServiceAccountInfo must be set. It is recommended to switch to ServiceAccountInfo.



_Appears in:_
- [WebhookConfiguration](#webhookconfiguration)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | Enabled indicates whether the EtcdComponentProtection webhook is enabled. |  |  |
| `reconcilerServiceAccountFQDN` _string_ | ReconcilerServiceAccountFQDN is the FQDN of the reconciler service account used by the etcd-druid operator.<br />Deprecated: Please use ServiceAccountInfo instead and ensure that both Name and Namespace are set via projected volumes and downward API in the etcd-druid deployment spec. |  |  |
| `serviceAccountInfo` _[ServiceAccountInfo](#serviceaccountinfo)_ | ServiceAccountInfo contains paths to gather etcd-druid service account information. |  |  |
| `exemptServiceAccounts` _string array_ | ExemptServiceAccounts is a list of service accounts that are exempt from Etcd Components Webhook checks. |  |  |


#### EtcdControllerConfiguration



EtcdControllerConfiguration defines the configuration for the Etcd controller.



_Appears in:_
- [ControllerConfiguration](#controllerconfiguration)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `concurrentSyncs` _integer_ | ConcurrentSyncs is the max number of concurrent workers that can be run, each worker servicing a reconcile request. |  | Optional: \{\} <br /> |
| `enableEtcdSpecAutoReconcile` _boolean_ | EnableEtcdSpecAutoReconcile controls how the Etcd Spec is reconciled. If set to true, then any change in Etcd spec<br />will automatically trigger a reconciliation of the Etcd resource. If set to false, then an operator needs to<br />explicitly set gardener.cloud/operation=reconcile annotation on the Etcd resource to trigger reconciliation<br />of the Etcd spec.<br />NOTE: Decision to enable it should be carefully taken as spec updates could potentially result in rolling update<br />of the StatefulSet which will cause a minor downtime for a single node etcd cluster and can potentially cause a<br />downtime for a multi-node etcd cluster. |  |  |
| `disableEtcdServiceAccountAutomount` _boolean_ | DisableEtcdServiceAccountAutomount controls the auto-mounting of service account token for etcd StatefulSets. |  |  |
| `etcdStatusSyncPeriod` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.29/#duration-v1-meta)_ | EtcdStatusSyncPeriod is the duration after which an event will be re-queued ensuring etcd status synchronization. |  |  |
| `etcdMember` _[EtcdMemberConfiguration](#etcdmemberconfiguration)_ | EtcdMember holds configuration related to etcd members. |  |  |


#### EtcdCopyBackupsTaskControllerConfiguration



EtcdCopyBackupsTaskControllerConfiguration defines the configuration for the EtcdCopyBackupsTask controller.



_Appears in:_
- [ControllerConfiguration](#controllerconfiguration)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | Enabled specifies whether EtcdCopyBackupsTaskController should be enabled. |  |  |
| `concurrentSyncs` _integer_ | ConcurrentSyncs is the max number of concurrent workers that can be run, each worker servicing a reconcile request. |  |  |


#### EtcdMemberConfiguration



EtcdMemberConfiguration holds configuration related to etcd members.



_Appears in:_
- [EtcdControllerConfiguration](#etcdcontrollerconfiguration)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `notReadyThreshold` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.29/#duration-v1-meta)_ | NotReadyThreshold is the duration after which an etcd member's state is considered `NotReady`. |  |  |
| `unknownThreshold` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.29/#duration-v1-meta)_ | UnknownThreshold is the duration after which an etcd member's state is considered `Unknown`. |  |  |


#### EtcdOpsTaskControllerConfiguration



EtcdOpsTaskControllerConfiguration defines the configuration for the EtcdOpsTask controller.



_Appears in:_
- [ControllerConfiguration](#controllerconfiguration)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `concurrentSyncs` _integer_ | ConcurrentSyncs is the max number of concurrent workers that can be run, each worker servicing a reconcile request. |  | Optional: \{\} <br /> |
| `requeueInterval` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.29/#duration-v1-meta)_ | RequeueInterval is the duration to wait before re-queuing a reconcile request for EtcdOpsTask. |  | Optional: \{\} <br /> |


#### LeaderElectionConfiguration



LeaderElectionConfiguration defines the configuration for the leader election.
It should be enabled when you deploy etcd-druid in HA mode. For single replica etcd-druid deployments
it will not really serve any purpose.



_Appears in:_
- [OperatorConfiguration](#operatorconfiguration)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | Enabled specifies whether leader election is enabled. Set this<br />to true when running replicated instances of the operator for high availability. |  |  |
| `leaseDuration` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.29/#duration-v1-meta)_ | LeaseDuration is the duration that non-leader candidates will wait<br />after observing a leadership renewal until attempting to acquire<br />leadership of the occupied but un-renewed leader slot. This is effectively the<br />maximum duration that a leader can be stopped before it is replaced<br />by another candidate. This is only applicable if leader election is<br />enabled. |  |  |
| `renewDeadline` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.29/#duration-v1-meta)_ | RenewDeadline is the interval between attempts by the acting leader to<br />renew its leadership before it stops leading. This must be less than or<br />equal to the lease duration.<br />This is only applicable if leader election is enabled. |  |  |
| `retryPeriod` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.29/#duration-v1-meta)_ | RetryPeriod is the duration leader elector clients should wait<br />between attempting acquisition and renewal of leadership.<br />This is only applicable if leader election is enabled. |  |  |
| `resourceLock` _string_ | ResourceLock determines which resource lock to use for leader election.<br />This is only applicable if leader election is enabled. |  |  |
| `resourceName` _string_ | ResourceName determines the name of the resource that leader election<br />will use for holding the leader lock.<br />This is only applicable if leader election is enabled. |  |  |


#### LogConfiguration



LogConfiguration contains the configuration for logging.



_Appears in:_
- [OperatorConfiguration](#operatorconfiguration)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `logLevel` _[LogLevel](#loglevel)_ | LogLevel is the level/severity for the logs. Must be one of [info,debug,error]. |  |  |
| `logFormat` _[LogFormat](#logformat)_ | LogFormat is the output format for the logs. Must be one of [text,json]. |  |  |


#### LogFormat

_Underlying type:_ _string_

LogFormat is the format of the log.



_Appears in:_
- [LogConfiguration](#logconfiguration)

| Field | Description |
| --- | --- |
| `json` | LogFormatJSON is the JSON log format.<br /> |
| `text` | LogFormatText is the text log format.<br /> |


#### LogLevel

_Underlying type:_ _string_

LogLevel represents the level for logging.



_Appears in:_
- [LogConfiguration](#logconfiguration)

| Field | Description |
| --- | --- |
| `debug` | LogLevelDebug is the debug log level, i.e. the most verbose.<br /> |
| `info` | LogLevelInfo is the default log level.<br /> |
| `error` | LogLevelError is a log level where only errors are logged.<br /> |




#### SecretControllerConfiguration



SecretControllerConfiguration defines the configuration for the Secret controller.



_Appears in:_
- [ControllerConfiguration](#controllerconfiguration)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `concurrentSyncs` _integer_ | ConcurrentSyncs is the max number of concurrent workers that can be run, each worker servicing a reconcile request. |  | Optional: \{\} <br /> |


#### Server



Server contains information for HTTP(S) server configuration.



_Appears in:_
- [ServerConfiguration](#serverconfiguration)
- [TLSServer](#tlsserver)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `bindAddress` _string_ | BindAddress is the IP address on which to listen for the specified port. |  |  |
| `port` _integer_ | Port is the port on which to serve unsecured, unauthenticated access. |  |  |


#### ServerConfiguration



ServerConfiguration contains the server configurations.



_Appears in:_
- [OperatorConfiguration](#operatorconfiguration)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `webhooks` _[TLSServer](#tlsserver)_ | Webhooks is the configuration for the TLS webhook server. |  | Optional: \{\} <br /> |
| `metrics` _[Server](#server)_ | Metrics is the configuration for serving the metrics endpoint. |  | Optional: \{\} <br /> |


#### ServiceAccountInfo



ServiceAccountInfo contains paths to gather etcd-druid service account information.
Usually downward API and projected volumes are used in the deployment specification of etcd-druid to provide this information as mounted volume files.



_Appears in:_
- [EtcdComponentProtectionWebhookConfiguration](#etcdcomponentprotectionwebhookconfiguration)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name is the name of the service account associated with etcd-druid deployment. |  |  |
| `namespace` _string_ | Namespace is the namespace in which the service account has been deployed.<br />Usually this information is usually available at /var/run/secrets/kubernetes.io/serviceaccount/namespace.<br />However, if automountServiceAccountToken is set to false then this file will not be available. |  |  |


#### TLSServer



TLSServer is the configuration for a TLS enabled server.



_Appears in:_
- [ServerConfiguration](#serverconfiguration)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `bindAddress` _string_ | BindAddress is the IP address on which to listen for the specified port. |  |  |
| `port` _integer_ | Port is the port on which to serve unsecured, unauthenticated access. |  |  |
| `serverCertDir` _string_ | ServerCertDir is the path to a directory containing the server's TLS certificate and key (the files must be<br />named tls.crt and tls.key respectively). |  |  |


#### WebhookConfiguration



WebhookConfiguration defines the configuration for admission webhooks.



_Appears in:_
- [OperatorConfiguration](#operatorconfiguration)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `etcdComponentProtection` _[EtcdComponentProtectionWebhookConfiguration](#etcdcomponentprotectionwebhookconfiguration)_ | EtcdComponentProtection is the configuration for EtcdComponentProtection webhook. |  |  |



## druid.gardener.cloud/common




#### ErrorCode

_Underlying type:_ _string_

ErrorCode is a string alias representing an error code that identifies an error.



_Appears in:_
- [LastError](#lasterror)



#### LastError



LastError stores details of the most recent error encountered for a resource.



_Appears in:_
- [EtcdOpsTaskStatus](#etcdopstaskstatus)
- [EtcdStatus](#etcdstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `code` _[ErrorCode](#errorcode)_ | Code is an error code that uniquely identifies an error. |  |  |
| `description` _string_ | Description is a human-readable message indicating details of the error. |  |  |
| `observedAt` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.29/#time-v1-meta)_ | ObservedAt is the time the error was observed. |  |  |


#### LastOperation



LastOperation holds the information on the last operation done on the resource.



_Appears in:_
- [EtcdOpsTaskStatus](#etcdopstaskstatus)
- [EtcdStatus](#etcdstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `type` _[LastOperationType](#lastoperationtype)_ | Type is the type of last operation. |  |  |
| `state` _[LastOperationState](#lastoperationstate)_ | State is the state of the last operation. |  |  |
| `description` _string_ | Description describes the last operation. |  |  |
| `runID` _string_ | RunID correlates an operation with a reconciliation run.<br />Every time the resource is reconciled (barring status reconciliation which is periodic), a unique ID is<br />generated which can be used to correlate all actions done as part of a single reconcile run. Capturing this<br />as part of LastOperation aids in establishing this correlation. This further helps in also easily filtering<br />reconcile logs as all structured logs in a reconciliation run should have the `runID` referenced. |  |  |
| `lastUpdateTime` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.29/#time-v1-meta)_ | LastUpdateTime is the time at which the operation was last updated. |  |  |


#### LastOperationState

_Underlying type:_ _string_

LastOperationState is a string alias representing the state of the last operation.



_Appears in:_
- [LastOperation](#lastoperation)



#### LastOperationType

_Underlying type:_ _string_

LastOperationType is a string alias representing type of the last operation.



_Appears in:_
- [LastOperation](#lastoperation)




## druid.gardener.cloud/v1alpha1

Package v1alpha1 contains API Schema definitions for the druid v1alpha1 API group

### Resource Types
- [Etcd](#etcd)
- [EtcdCopyBackupsTask](#etcdcopybackupstask)
- [EtcdOpsTask](#etcdopstask)



#### AdditionalAdvertiseURLsSpec



AdditionalAdvertiseURLsSpec is the top-level container for extra per-member
client and peer URLs. ClientURLs and PeerURLs are independent.



_Appears in:_
- [EtcdConfig](#etcdconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `clientURLs` _[AdditionalURLsSpec](#additionalurlsspec)_ | ClientURLs contains extra per-member client URLs. See AdditionalURLsSpec. |  | Optional: \{\} <br /> |
| `peerURLs` _[AdditionalURLsSpec](#additionalurlsspec)_ | PeerURLs contains extra per-member peer URLs. See AdditionalURLsSpec. |  | Optional: \{\} <br /> |


#### AdditionalURLsSpec



AdditionalURLsSpec holds extra per-member URLs (used for both client and peer advertisement).



_Appears in:_
- [AdditionalAdvertiseURLsSpec](#additionaladvertiseurlsspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `overrideDefaultURL` _boolean_ | OverrideDefaultURL, when true, makes each configured member advertise only its<br />listed URLs, dropping the default internal service/pod DNS URL. When false<br />(default), the listed URLs are appended to the default. Members with no entry<br />in Members always use the default URL. | false | Optional: \{\} <br /> |
| `members` _[MemberURLs](#memberurls) array_ | Members lists additional URLs per member. See MemberURLs for the name format. |  | MaxItems: 10 <br />MinItems: 1 <br />Required: \{\} <br /> |


#### BackupSpec



BackupSpec defines parameters associated with the full and delta snapshots of etcd.



_Appears in:_
- [EtcdSpec](#etcdspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `port` _integer_ | Port define the port on which etcd-backup-restore server will be exposed. |  | Optional: \{\} <br /> |
| `tls` _[TLSConfig](#tlsconfig)_ |  |  | Optional: \{\} <br /> |
| `image` _string_ | Image defines the etcd container image and tag |  | Optional: \{\} <br /> |
| `store` _[StoreSpec](#storespec)_ | Store defines the specification of object store provider for storing backups. |  | Optional: \{\} <br /> |
| `resources` _[ResourceRequirements](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.29/#resourcerequirements-v1-core)_ | Resources defines compute Resources required by backup-restore container.<br />More info: https://kubernetes.io/docs/concepts/configuration/manage-compute-resources-container/ |  | Optional: \{\} <br /> |
| `snapshotCompaction` _[SnapshotCompactionSpec](#snapshotcompactionspec)_ | SnapshotCompaction defines the specification for compaction of backups. |  | Optional: \{\} <br /> |
| `fullSnapshotSchedule` _string_ | FullSnapshotSchedule defines the cron standard schedule for full snapshots. |  | Pattern: `^(\*\|[1-5]?[0-9]\|[1-5]?[0-9]-[1-5]?[0-9]\|(?:[1-9]\|[1-4][0-9]\|5[0-9])\/(?:[1-9]\|[1-4][0-9]\|5[0-9]\|60)\|\*\/(?:[1-9]\|[1-4][0-9]\|5[0-9]\|60))\s+(\*\|[0-9]\|1[0-9]\|2[0-3]\|[0-9]-(?:[0-9]\|1[0-9]\|2[0-3])\|1[0-9]-(?:1[0-9]\|2[0-3])\|2[0-3]-2[0-3]\|(?:[1-9]\|1[0-9]\|2[0-3])\/(?:[1-9]\|1[0-9]\|2[0-4])\|\*\/(?:[1-9]\|1[0-9]\|2[0-4]))\s+(\*\|[1-9]\|[12][0-9]\|3[01]\|[1-9]-(?:[1-9]\|[12][0-9]\|3[01])\|[12][0-9]-(?:[12][0-9]\|3[01])\|3[01]-3[01]\|(?:[1-9]\|[12][0-9]\|30)\/(?:[1-9]\|[12][0-9]\|3[01])\|\*\/(?:[1-9]\|[12][0-9]\|3[01]))\s+(\*\|[1-9]\|1[0-2]\|[1-9]-(?:[1-9]\|1[0-2])\|1[0-2]-1[0-2]\|(?:[1-9]\|1[0-2])\/(?:[1-9]\|1[0-2])\|\*\/(?:[1-9]\|1[0-2]))\s+(\*\|[1-7]\|[1-6]-[1-7]\|[1-6]\/[1-7]\|\*\/[1-7])$` <br />Optional: \{\} <br /> |
| `garbageCollectionPolicy` _[GarbageCollectionPolicy](#garbagecollectionpolicy)_ | GarbageCollectionPolicy defines the policy for garbage collecting old backups |  | Enum: [Exponential LimitBased] <br />Optional: \{\} <br /> |
| `maxBackupsLimitBasedGC` _integer_ | MaxBackupsLimitBasedGC defines the maximum number of Full snapshots to retain in Limit Based GarbageCollectionPolicy<br />All full snapshots beyond this limit will be garbage collected. |  | Optional: \{\} <br /> |
| `garbageCollectionPeriod` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.29/#duration-v1-meta)_ | GarbageCollectionPeriod defines the period for garbage collecting old backups |  | Pattern: `^([0-9]+(\.[0-9]+)?(ns\|us\|µs\|ms\|s\|m\|h))+$` <br />Type: string <br />Optional: \{\} <br /> |
| `deltaSnapshotPeriod` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.29/#duration-v1-meta)_ | DeltaSnapshotPeriod defines the period after which delta snapshots will be taken |  | Pattern: `^([0-9]+(\.[0-9]+)?(ns\|us\|µs\|ms\|s\|m\|h))+$` <br />Type: string <br />Optional: \{\} <br /> |
| `deltaSnapshotMemoryLimit` _[Quantity](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.29/#quantity-resource-api)_ | DeltaSnapshotMemoryLimit defines the memory limit after which delta snapshots will be taken |  | Optional: \{\} <br /> |
| `deltaSnapshotRetentionPeriod` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.29/#duration-v1-meta)_ | DeltaSnapshotRetentionPeriod defines the duration for which delta snapshots will be retained, excluding the latest snapshot set.<br />The value should be a string formatted as a duration (e.g., '1s', '2m', '3h', '4d') |  | Pattern: `^([0-9]+(\.[0-9]+)?(ns\|us\|µs\|ms\|s\|m\|h))+$` <br />Type: string <br />Optional: \{\} <br /> |
| `compression` _[CompressionSpec](#compressionspec)_ | SnapshotCompression defines the specification for compression of Snapshots. |  | Optional: \{\} <br /> |
| `enableProfiling` _boolean_ | EnableProfiling defines if profiling should be enabled for the etcd-backup-restore-sidecar |  | Optional: \{\} <br /> |
| `etcdSnapshotTimeout` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.29/#duration-v1-meta)_ | EtcdSnapshotTimeout defines the timeout duration for etcd FullSnapshot operation |  | Pattern: `^([0-9]+(\.[0-9]+)?(ns\|us\|µs\|ms\|s\|m\|h))+$` <br />Type: string <br />Optional: \{\} <br /> |
| `leaderElection` _[LeaderElectionSpec](#leaderelectionspec)_ | LeaderElection defines parameters related to the LeaderElection configuration. |  | Optional: \{\} <br /> |
| `env` _[EnvVar](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.29/#envvar-v1-core) array_ | EnvVar specifies additional environment variables for the backup-restore container.<br />These are appended after controller-managed env vars; duplicate names are not allowed.<br />Example (used together with spec.volumes and spec.backup.volumeMounts):<br />  - name: ENDPOINTS<br />    value: /var/host/endpoints |  | MaxItems: 5 <br />Optional: \{\} <br /> |
| `volumeMounts` _[VolumeMount](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.29/#volumemount-v1-core) array_ | VolumeMounts specifies additional volume mounts for the backup-restore container.<br />Each mountPath must be unique and the referenced volume name must appear in spec.volumes.<br />Example (used together with spec.volumes and spec.backup.env):<br />  - name: host-volume<br />    mountPath: /var/host<br />    readOnly: true |  | MaxItems: 5 <br />Optional: \{\} <br /> |


#### BboltFreelistType

_Underlying type:_ _string_

BboltFreelistType specifies the freelist type used by the bbolt backend storage engine of etcd.

_Validation:_
- Enum: [array map]

_Appears in:_
- [EtcdConfig](#etcdconfig)

| Field | Description |
| --- | --- |
| `array` | BboltFreelistArray is the array-based freelist type for bbolt backend.<br /> |
| `map` | BboltFreelistMap is the hashmap-based freelist type for bbolt backend.<br /> |


#### BootstrapExistingMember



BootstrapExistingMember represents an existing etcd member in a source cluster.



_Appears in:_
- [BootstrapWithExistingCluster](#bootstrapwithexistingcluster)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name is the etcd member name in the source cluster. |  | MaxLength: 253 <br />MinLength: 1 <br />Pattern: `^[a-z0-9]([-a-z0-9]*[a-z0-9])?$` <br />Required: \{\} <br /> |
| `peerUrls` _string array_ | PeerURLs are the peer URLs of this member.<br />Must be valid HTTP or HTTPS URLs with scheme and host; port is optional<br />(e.g., https://10.0.0.1:2380).<br />A maximum of 5 peer URLs can be specified per member (constrained by CEL validation cost budget). |  | MaxItems: 5 <br />MinItems: 1 <br />Required: \{\} <br />items:MaxLength: 2048 <br />items:XValidation: \{(self.startsWith('http://') \|\| self.startsWith('https://')) && isURL(self) must be a valid http:// or https:// URL (e.g., https://10.0.0.1:2380)\} <br /> |


#### BootstrapJoinedMember



BootstrapJoinedMember describes a single source-cluster member that was
part of the existing cluster at the time the target finished bootstrapping.
It is only used inside EtcdStatus.BootstrapWithExistingCluster.Members.



_Appears in:_
- [BootstrapWithExistingClusterStatus](#bootstrapwithexistingclusterstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name is the source-cluster member's name. |  | Required: \{\} <br /> |
| `peerUrls` _string array_ | PeerURLs are the source member's peer URLs, copied from<br />spec.etcd.bootstrapWithExistingCluster.members at the time the<br />snapshot was recorded. |  | Required: \{\} <br /> |


#### BootstrapWithExistingCluster



BootstrapWithExistingCluster configures bootstrapping of an Etcd by joining
an existing (source) etcd cluster.

When set, the source cluster's members are appended to the target's
initial-cluster configuration, and the source's client endpoints are passed
to backup-restore for member management. The source's serving certificates
must be signed by a certificate authority already trusted by the target's
ClientUrlTLS truststore; no separate source CA reference is supported.

This field can only be set at creation time and cannot be added on update.
Clearing it after a successful join is reserved as the future trigger for
removing the source members from the joined cluster.



_Appears in:_
- [EtcdConfig](#etcdconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `members` _[BootstrapExistingMember](#bootstrapexistingmember) array_ | Members are the existing etcd members of the source cluster.<br />A maximum of 10 members can be specified (constrained by CEL validation cost budget). |  | MaxItems: 10 <br />MinItems: 1 <br />Required: \{\} <br />Required: \{\} <br /> |
| `clientEndpoints` _string array_ | ClientEndpoints are the client endpoints of the source cluster for member management.<br />Must be valid HTTP or HTTPS URLs with scheme and host; port is optional<br />(e.g., https://etcd-source-client.source-ns.svc:2379).<br />A maximum of 10 client endpoints can be specified (constrained by CEL validation cost budget). |  | MaxItems: 10 <br />MinItems: 1 <br />Required: \{\} <br />items:MaxLength: 2048 <br />items:XValidation: \{(self.startsWith('http://') \|\| self.startsWith('https://')) && isURL(self) must be a valid http:// or https:// URL (e.g., https://etcd-source-client.source-ns.svc:2379)\} <br />Required: \{\} <br /> |


#### BootstrapWithExistingClusterStatus



BootstrapWithExistingClusterStatus is the snapshot etcd-druid records after
the target has successfully joined the existing cluster. It is written
exactly once, when the BootstrappedWithExistingCluster condition first
transitions to True, and is not updated thereafter.



_Appears in:_
- [EtcdStatus](#etcdstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `joinedAt` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.29/#time-v1-meta)_ | JoinedAt is the time at which the snapshot was recorded. |  | Required: \{\} <br /> |
| `members` _[BootstrapJoinedMember](#bootstrapjoinedmember) array_ | Members are the source-cluster members observed at the time the<br />snapshot was recorded. |  | Required: \{\} <br /> |


#### ClientService



ClientService defines the parameters of the client service that a user can specify



_Appears in:_
- [EtcdConfig](#etcdconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `annotations` _object (keys:string, values:string)_ | Annotations specify the annotations that should be added to the client service |  | Optional: \{\} <br /> |
| `labels` _object (keys:string, values:string)_ | Labels specify the labels that should be added to the client service |  | Optional: \{\} <br /> |
| `trafficDistribution` _string_ | TrafficDistribution defines the traffic distribution preference that should be added to the client service.<br />More info: https://kubernetes.io/docs/reference/networking/virtual-ips/#traffic-distribution |  | Enum: [PreferSameZone PreferSameNode PreferClose] <br />Optional: \{\} <br /> |


#### CompactionMode

_Underlying type:_ _string_

CompactionMode defines the auto-compaction-mode: 'periodic' or 'revision'.
'periodic' for duration based retention and 'revision' for revision number based retention.

_Validation:_
- Enum: [periodic revision]

_Appears in:_
- [SharedConfig](#sharedconfig)

| Field | Description |
| --- | --- |
| `periodic` | Periodic is a constant to set auto-compaction-mode 'periodic' for duration based retention.<br /> |
| `revision` | Revision is a constant to set auto-compaction-mode 'revision' for revision number based retention.<br /> |


#### CompressionPolicy

_Underlying type:_ _string_

CompressionPolicy defines the type of policy for compression of snapshots.

_Validation:_
- Enum: [gzip lzw zlib]

_Appears in:_
- [CompressionSpec](#compressionspec)

| Field | Description |
| --- | --- |
| `gzip` | GzipCompression is constant for gzip compression policy.<br /> |
| `lzw` | LzwCompression is constant for lzw compression policy.<br /> |
| `zlib` | ZlibCompression is constant for zlib compression policy.<br /> |


#### CompressionSpec



CompressionSpec defines parameters related to compression of Snapshots(full as well as delta).



_Appears in:_
- [BackupSpec](#backupspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ |  |  | Optional: \{\} <br /> |
| `policy` _[CompressionPolicy](#compressionpolicy)_ |  |  | Enum: [gzip lzw zlib] <br />Optional: \{\} <br /> |


#### Condition



Condition holds the information about the state of a resource.



_Appears in:_
- [EtcdCopyBackupsTaskStatus](#etcdcopybackupstaskstatus)
- [EtcdStatus](#etcdstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `type` _[ConditionType](#conditiontype)_ | Type of the Etcd condition. |  |  |
| `status` _[ConditionStatus](#conditionstatus)_ | Status of the condition, one of True, False, Unknown. |  |  |
| `lastTransitionTime` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.29/#time-v1-meta)_ | Last time the condition transitioned from one status to another. |  |  |
| `lastUpdateTime` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.29/#time-v1-meta)_ | Last time the condition was updated. |  |  |
| `reason` _string_ | The reason for the condition's last transition. |  |  |
| `message` _string_ | A human-readable message indicating details about the transition. |  |  |


#### ConditionStatus

_Underlying type:_ _string_

ConditionStatus is the status of a condition.



_Appears in:_
- [Condition](#condition)

| Field | Description |
| --- | --- |
| `True` | ConditionTrue means a resource is in the condition.<br /> |
| `False` | ConditionFalse means a resource is not in the condition.<br /> |
| `Unknown` | ConditionUnknown means Gardener can't decide if a resource is in the condition or not.<br /> |
| `Progressing` | ConditionProgressing means the condition was seen true, failed but stayed within a predefined failure threshold.<br />In the future, we could add other intermediate conditions, e.g. ConditionDegraded.<br />Deprecated: Will be removed in the future since druid conditions will be replaced by metav1.Condition<br />which has only three status options: True, False, Unknown.<br /> |
| `ConditionCheckError` | ConditionCheckError is a constant for a reason in condition.<br />Deprecated: Will be removed in the future since druid conditions will be replaced by metav1.Condition<br />which has only three status options: True, False, Unknown.<br /> |


#### ConditionType

_Underlying type:_ _string_

ConditionType is the type of condition.



_Appears in:_
- [Condition](#condition)

| Field | Description |
| --- | --- |
| `Ready` | ConditionTypeReady is a constant for a condition type indicating that the etcd cluster is ready.<br /> |
| `LastSnapshotCompactionSucceeded` | ConditionTypeLastSnapshotCompactionSucceeded is a constant for a condition type indicating the status of last snapshot compaction.<br />If `ConditionTypeLastSnapshotCompactionSucceeded` condition status is `False`, it means the compaction controller is currently retrying the compaction operation.<br />Compaction operation can either be a compaction job or a full snapshot.<br /> |
| `AllMembersReady` | ConditionTypeAllMembersReady is a constant for a condition type indicating that all members of the etcd cluster are ready.<br /> |
| `AllMembersUpdated` | ConditionTypeAllMembersUpdated is a constant for a condition type indicating that all members<br />of the etcd cluster have been updated with the desired spec changes.<br /> |
| `BackupReady` | ConditionTypeBackupReady is a constant for a condition type indicating that the etcd backup is ready.<br /> |
| `DataVolumesReady` | ConditionTypeDataVolumesReady is a constant for a condition type indicating that the etcd data volumes are ready.<br /> |
| `ClusterIDMismatch` | ConditionTypeClusterIDMismatch is a constant for a condition type indicating that the etcd cluster has multiple cluster IDs.<br /> |
| `BootstrappedWithExistingCluster` | ConditionTypeBootstrappedWithExistingCluster indicates the bootstrap join state<br />of all members configured in spec.etcd.bootstrapWithExistingCluster. It transitions<br />to True once the target has successfully joined the existing cluster and remains<br />sticky-True thereafter, surviving transient member outages.<br /> |
| `ScaleOperationComplete` | ConditionTypeScaleOperationComplete indicates whether the etcd cluster is free of an in-flight<br />scale operation (scale-in, scale-out, or bootstrap-member removal). Positive polarity: True when<br />no operation is in progress, False while one is in flight (with the reason naming it).<br /> |
| `Succeeded` | EtcdCopyBackupsTaskSucceeded is a condition type indicating that a EtcdCopyBackupsTask has succeeded.<br /> |
| `Failed` | EtcdCopyBackupsTaskFailed is a condition type indicating that a EtcdCopyBackupsTask has failed.<br /> |


#### CrossVersionObjectReference



CrossVersionObjectReference contains enough information to let you identify the referred resource.



_Appears in:_
- [EtcdStatus](#etcdstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `kind` _string_ | Kind of the referent |  | Required: \{\} <br /> |
| `name` _string_ | Name of the referent |  | Required: \{\} <br /> |
| `apiVersion` _string_ | API version of the referent |  | Optional: \{\} <br /> |


#### EndpointsDiscoveryConfig



EndpointsDiscoveryConfig configures etcd endpoint discovery via an ENDPOINTS file.
When configured, etcd-backup-restore reads client endpoints from the file instead of static ConfigMap entries.



_Appears in:_
- [ExternallyManagedMembersConfig](#externallymanagedmembersconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `endpointsFilePath` _string_ | EndpointsFilePath is the path to the ENDPOINTS file on the host node.<br />Its parent directory is mounted into the backup-restore container. |  | MinLength: 1 <br />Optional: \{\} <br /> |
| `refreshEnabled` _boolean_ | RefreshEnabled enables the periodic refresh of the ENDPOINTS file from the live etcd member list. |  | Optional: \{\} <br /> |
| `refreshInterval` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.29/#duration-v1-meta)_ | RefreshInterval is the interval at which the ENDPOINTS file is refreshed.<br />If omitted, etcd-backup-restore uses its default of 30s.<br />When specified, must be > 0 when RefreshEnabled is true. |  | Pattern: `^([0-9]+(\.[0-9]+)?(ns\|us\|µs\|ms\|s\|m\|h))+$` <br />Type: string <br />Optional: \{\} <br /> |


#### Etcd



Etcd is the Schema for the etcds API





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `druid.gardener.cloud/v1alpha1` | | |
| `kind` _string_ | `Etcd` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.29/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[EtcdSpec](#etcdspec)_ |  |  |  |
| `status` _[EtcdStatus](#etcdstatus)_ |  |  |  |


#### EtcdConfig



EtcdConfig defines the configuration for the etcd cluster to be deployed.



_Appears in:_
- [EtcdSpec](#etcdspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `externallyManagedMembers` _[ExternallyManagedMembersConfig](#externallymanagedmembersconfig)_ | ExternallyManagedMembers configures externally managed etcd members. |  | Optional: \{\} <br /> |
| `quota` _[Quantity](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.29/#quantity-resource-api)_ | Quota defines the etcd DB quota. |  | Optional: \{\} <br /> |
| `snapshotCount` _integer_ | SnapshotCount defines the number of applied Raft entries to hold in-memory before compaction.<br />More info: https://etcd.io/docs/v3.5/op-guide/maintenance/#raft-log-retention |  | Optional: \{\} <br /> |
| `enableGRPCGateway` _boolean_ | EnableGRPCGateway enables the gRPC-Gateway proxy for etcd. |  | Optional: \{\} <br /> |
| `defragmentationSchedule` _string_ | DefragmentationSchedule defines the cron standard schedule for defragmentation of etcd. |  | Pattern: `^(\*\|[1-5]?[0-9]\|[1-5]?[0-9]-[1-5]?[0-9]\|(?:[1-9]\|[1-4][0-9]\|5[0-9])\/(?:[1-9]\|[1-4][0-9]\|5[0-9]\|60)\|\*\/(?:[1-9]\|[1-4][0-9]\|5[0-9]\|60))\s+(\*\|[0-9]\|1[0-9]\|2[0-3]\|[0-9]-(?:[0-9]\|1[0-9]\|2[0-3])\|1[0-9]-(?:1[0-9]\|2[0-3])\|2[0-3]-2[0-3]\|(?:[1-9]\|1[0-9]\|2[0-3])\/(?:[1-9]\|1[0-9]\|2[0-4])\|\*\/(?:[1-9]\|1[0-9]\|2[0-4]))\s+(\*\|[1-9]\|[12][0-9]\|3[01]\|[1-9]-(?:[1-9]\|[12][0-9]\|3[01])\|[12][0-9]-(?:[12][0-9]\|3[01])\|3[01]-3[01]\|(?:[1-9]\|[12][0-9]\|30)\/(?:[1-9]\|[12][0-9]\|3[01])\|\*\/(?:[1-9]\|[12][0-9]\|3[01]))\s+(\*\|[1-9]\|1[0-2]\|[1-9]-(?:[1-9]\|1[0-2])\|1[0-2]-1[0-2]\|(?:[1-9]\|1[0-2])\/(?:[1-9]\|1[0-2])\|\*\/(?:[1-9]\|1[0-2]))\s+(\*\|[1-7]\|[1-6]-[1-7]\|[1-6]\/[1-7]\|\*\/[1-7])$` <br />Optional: \{\} <br /> |
| `serverPort` _integer_ |  |  | Optional: \{\} <br /> |
| `clientPort` _integer_ |  |  | Optional: \{\} <br /> |
| `wrapperPort` _integer_ |  |  | Optional: \{\} <br /> |
| `image` _string_ | Image defines the etcd container image and tag |  | Optional: \{\} <br /> |
| `authSecretRef` _[SecretReference](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.29/#secretreference-v1-core)_ |  |  | Optional: \{\} <br /> |
| `metrics` _[MetricsLevel](#metricslevel)_ | Metrics defines the level of detail for exported metrics of etcd, specify 'extensive' to include histogram metrics. |  | Enum: [basic extensive] <br />Optional: \{\} <br /> |
| `resources` _[ResourceRequirements](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.29/#resourcerequirements-v1-core)_ | Resources defines the compute Resources required by etcd container.<br />More info: https://kubernetes.io/docs/concepts/configuration/manage-compute-resources-container/ |  | Optional: \{\} <br /> |
| `clientUrlTls` _[TLSConfig](#tlsconfig)_ | ClientUrlTLS contains the ca, server TLS and client TLS secrets for client communication to ETCD cluster |  | Optional: \{\} <br /> |
| `additionalAdvertisedURLs` _[AdditionalAdvertiseURLsSpec](#additionaladvertiseurlsspec)_ | AdditionalAdvertisedURLs contains extra per-member URLs for client and peer<br />advertisement. ClientURLs and PeerURLs are configured independently via AdditionalURLsSpec.<br />Has no effect on externally managed members<br />(spec.etcd.externallyManagedMembers.addresses). |  | Optional: \{\} <br /> |
| `peerUrlTls` _[PeerTLSConfig](#peertlsconfig)_ | PeerUrlTLS contains the ca and server TLS secrets for peer communication within ETCD cluster.<br />Currently, PeerUrlTLS does not require client TLS secrets for gardener implementation of ETCD cluster.<br />In addition to the base TLSConfig fields it also exposes the peer-only<br />SkipClientSANVerification knob (see PeerTLSConfig). |  | Optional: \{\} <br /> |
| `etcdDefragTimeout` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.29/#duration-v1-meta)_ | EtcdDefragTimeout defines the timeout duration for etcd defrag call |  | Pattern: `^([0-9]+(\.[0-9]+)?(ns\|us\|µs\|ms\|s\|m\|h))+$` <br />Type: string <br />Optional: \{\} <br /> |
| `heartbeatDuration` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.29/#duration-v1-meta)_ | HeartbeatDuration defines the duration for members to send heartbeats. The default value is 10s. |  | Pattern: `^([0-9]+(\.[0-9]+)?(ns\|us\|µs\|ms\|s\|m\|h))+$` <br />Type: string <br />Optional: \{\} <br /> |
| `clientService` _[ClientService](#clientservice)_ | ClientService defines the parameters of the client service that a user can specify |  | Optional: \{\} <br /> |
| `backendBboltFreelistType` _[BboltFreelistType](#bboltfreelisttype)_ | BackendBboltFreelistType specifies the freelist-type used by the bbolt backend storage engine of etcd.<br />Supported values are 'array' (default) and 'map'.<br />It corresponds to the etcd's flag --backend-bbolt-freelist-type which available only from etcd version 3.5.x<br />Note: Although etcd v3.5.x defaults `--backend-bbolt-freelist-type` to "map", etcd-druid default to "array"<br />because for "map", it has been observed to cause significant increase in total database size.<br />The "array" freelist type is more space-efficient for the small databases (a few GBs) clusters.<br />Please refer to this issue for more info: https://github.com/gardener/etcd-druid/issues/1373 |  | Enum: [array map] <br />Optional: \{\} <br /> |
| `bootstrapWithExistingCluster` _[BootstrapWithExistingCluster](#bootstrapwithexistingcluster)_ | BootstrapWithExistingCluster configures this etcd to join an existing cluster. |  | Optional: \{\} <br /> |
| `env` _[EnvVar](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.29/#envvar-v1-core) array_ | EnvVar specifies additional environment variables for the etcd-wrapper container.<br />These are appended after controller-managed env vars; duplicate names are not allowed.<br />Example:<br />  - name: EXAMPLE_VAR<br />    value: example-value |  | MaxItems: 5 <br />Optional: \{\} <br /> |
| `volumeMounts` _[VolumeMount](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.29/#volumemount-v1-core) array_ | VolumeMounts specifies additional volume mounts for the etcd-wrapper container.<br />Each mountPath must be unique and the referenced volume name must appear in spec.volumes.<br />Example:<br />  - name: example-volume<br />    mountPath: /var/example<br />    readOnly: true |  | MaxItems: 5 <br />Optional: \{\} <br /> |


#### EtcdCopyBackupsTask



EtcdCopyBackupsTask is a task for copying etcd backups from a source to a target store.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `druid.gardener.cloud/v1alpha1` | | |
| `kind` _string_ | `EtcdCopyBackupsTask` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.29/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[EtcdCopyBackupsTaskSpec](#etcdcopybackupstaskspec)_ |  |  |  |
| `status` _[EtcdCopyBackupsTaskStatus](#etcdcopybackupstaskstatus)_ |  |  |  |


#### EtcdCopyBackupsTaskSpec



EtcdCopyBackupsTaskSpec defines the parameters for the copy backups task.



_Appears in:_
- [EtcdCopyBackupsTask](#etcdcopybackupstask)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `podLabels` _object (keys:string, values:string)_ | PodLabels is a set of labels that will be added to pod(s) created by the copy backups task. |  | Optional: \{\} <br /> |
| `sourceStore` _[StoreSpec](#storespec)_ | SourceStore defines the specification of the source object store provider for storing backups. |  |  |
| `targetStore` _[StoreSpec](#storespec)_ | TargetStore defines the specification of the target object store provider for storing backups. |  |  |
| `maxBackupAge` _integer_ | MaxBackupAge is the maximum age in days that a backup must have in order to be copied.<br />By default, all backups will be copied. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `maxBackups` _integer_ | MaxBackups is the maximum number of backups that will be copied starting with the most recent ones. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `waitForFinalSnapshot` _[WaitForFinalSnapshotSpec](#waitforfinalsnapshotspec)_ | WaitForFinalSnapshot defines the parameters for waiting for a final full snapshot before copying backups. |  | Optional: \{\} <br /> |


#### EtcdCopyBackupsTaskStatus



EtcdCopyBackupsTaskStatus defines the observed state of the copy backups task.



_Appears in:_
- [EtcdCopyBackupsTask](#etcdcopybackupstask)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `conditions` _[Condition](#condition) array_ | Conditions represents the latest available observations of an object's current state. |  | Optional: \{\} <br /> |
| `observedGeneration` _integer_ | ObservedGeneration is the most recent generation observed for this resource. |  | Optional: \{\} <br /> |
| `lastError` _string_ | LastError represents the last occurred error. |  | Optional: \{\} <br /> |


#### EtcdMemberConditionStatus

_Underlying type:_ _string_

EtcdMemberConditionStatus is the status of an etcd cluster member.



_Appears in:_
- [EtcdMemberStatus](#etcdmemberstatus)

| Field | Description |
| --- | --- |
| `Ready` | EtcdMemberStatusReady indicates that the etcd member is ready.<br /> |
| `NotReady` | EtcdMemberStatusNotReady indicates that the etcd member is not ready.<br /> |
| `Unknown` | EtcdMemberStatusUnknown indicates that the status of the etcd member is unknown.<br /> |


#### EtcdMemberStatus



EtcdMemberStatus holds information about etcd cluster membership.



_Appears in:_
- [EtcdStatus](#etcdstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name is the name of the etcd member. It matches the member lease name.<br />When EtcdSpec.MemberNamePrefix is set, it is `<prefix>-<pod-name>` otherwise it is the name of the backing `Pod`. |  |  |
| `id` _string_ | ID is the ID of the etcd member. |  | Optional: \{\} <br /> |
| `role` _[EtcdRole](#etcdrole)_ | Role is the role in the etcd cluster, either `Leader` or `Member`. |  | Optional: \{\} <br /> |
| `status` _[EtcdMemberConditionStatus](#etcdmemberconditionstatus)_ | Status of the condition, one of True, False, Unknown. |  |  |
| `reason` _string_ | The reason for the condition's last transition. |  |  |
| `lastTransitionTime` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.29/#time-v1-meta)_ | LastTransitionTime is the last time the condition's status changed. |  |  |


#### EtcdOpsTask



EtcdOpsTask represents a task to perform operations on an Etcd cluster.
It defines the desired configuration in Spec and tracks the observed state in Status.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `druid.gardener.cloud/v1alpha1` | | |
| `kind` _string_ | `EtcdOpsTask` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.29/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[EtcdOpsTaskSpec](#etcdopstaskspec)_ | Spec defines the desired specification of the EtcdOpsTask. |  | Required: \{\} <br /> |
| `status` _[EtcdOpsTaskStatus](#etcdopstaskstatus)_ | Status defines the observed state of the EtcdOpsTask. |  | Optional: \{\} <br /> |


#### EtcdOpsTaskConfig



EtcdOpsTaskConfig holds the configuration for the specific operation.
Exactly one of its members must be set according to the operation to be performed.

_Validation:_
- MaxProperties: 1
- MinProperties: 1

_Appears in:_
- [EtcdOpsTaskSpec](#etcdopstaskspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `onDemandSnapshot` _[OnDemandSnapshotConfig](#ondemandsnapshotconfig)_ | OnDemandSnapshot defines the configuration for an on-demand snapshot task. |  | Optional: \{\} <br /> |
| `recoverFromQuorumLoss` _[RecoverFromQuorumLossConfig](#recoverfromquorumlossconfig)_ | RecoverFromQuorumLoss defines the configuration for a task that recovers<br />a multi-member etcd cluster from a permanent quorum loss. |  | Optional: \{\} <br /> |


#### EtcdOpsTaskSpec



EtcdOpsTaskSpec defines the desired state of an EtcdOpsTask.



_Appears in:_
- [EtcdOpsTask](#etcdopstask)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `config` _[EtcdOpsTaskConfig](#etcdopstaskconfig)_ | Config specifies the configuration for the operation to be performed.<br />Exactly one of the members of EtcdOpsTaskConfig must be set. |  | MaxProperties: 1 <br />MinProperties: 1 <br />Required: \{\} <br /> |
| `ttlSecondsAfterFinished` _integer_ | TTLSecondsAfterFinished is the duration in seconds after which a finished task (status.state == Succeeded\|Failed\|Rejected) will be garbage-collected. | 3600 | Minimum: 1 <br />Optional: \{\} <br /> |
| `etcdName` _string_ | EtcdName refers to the name of the Etcd resource that this task will operate on. |  | Optional: \{\} <br /> |


#### EtcdOpsTaskStatus



EtcdOpsTaskStatus defines the observed state of an EtcdOpsTask.



_Appears in:_
- [EtcdOpsTask](#etcdopstask)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `state` _[TaskState](#taskstate)_ | State represents the current state of the task. |  | Enum: [Pending InProgress Succeeded Failed Rejected] <br />Optional: \{\} <br /> |
| `lastTransitionTime` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.29/#time-v1-meta)_ | LastTransitionTime is the last time the state transitioned from one value to another. |  | Optional: \{\} <br /> |
| `startedAt` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.29/#time-v1-meta)_ | StartedAt is the time at which the task transitioned from Pending to InProgress. |  | Optional: \{\} <br /> |
| `lastErrors` _[LastError](#lasterror) array_ | LastErrors is a list of the most recent errors observed during the task's execution.<br />A maximum of 10 latest errors will be recorded. |  | MaxItems: 10 <br />Optional: \{\} <br /> |
| `lastOperation` _[LastOperation](#lastoperation)_ | LastOperation tracks the fine-grained progress of the task's execution.<br />The controller initializes this field when processing the task. |  | Optional: \{\} <br /> |


#### EtcdRole

_Underlying type:_ _string_

EtcdRole is the role of an etcd cluster member.



_Appears in:_
- [EtcdMemberStatus](#etcdmemberstatus)

| Field | Description |
| --- | --- |
| `Leader` | EtcdRoleLeader describes the etcd role `Leader`.<br /> |
| `Member` | EtcdRoleMember describes the etcd role `Member`.<br /> |


#### EtcdSpec



EtcdSpec defines the desired state of Etcd



_Appears in:_
- [Etcd](#etcd)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `memberNamePrefix` _string_ | MemberNamePrefix defines the prefix for the name of each etcd cluster member. When set, the member name would be `<prefix>-<pod-name>`, otherwise it defaults to the `pod-name`.<br />The combined length of the member-prefix, pod-name, and separator must not exceed 253 characters (DNS subdomain limit for lease names). |  | MaxLength: 63 <br />Pattern: `^[a-z0-9]([-a-z0-9]*[a-z0-9])?$` <br />Optional: \{\} <br /> |
| `selector` _[LabelSelector](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.29/#labelselector-v1-meta)_ | selector is a label query over pods that should match the replica count.<br />It must match the pod template's labels.<br />More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/labels/#label-selectors<br />Deprecated: this field will be removed in the future. |  | Optional: \{\} <br /> |
| `labels` _object (keys:string, values:string)_ | Labels defines the labels to be applied to the etcd pods backing the etcd cluster. |  | Required: \{\} <br /> |
| `annotations` _object (keys:string, values:string)_ | Annotations defines the annotations to be applied to the etcd pods backing the etcd cluster. |  | Optional: \{\} <br /> |
| `etcd` _[EtcdConfig](#etcdconfig)_ |  |  | Required: \{\} <br /> |
| `backup` _[BackupSpec](#backupspec)_ |  |  | Required: \{\} <br /> |
| `sharedConfig` _[SharedConfig](#sharedconfig)_ |  |  | Optional: \{\} <br /> |
| `schedulingConstraints` _[SchedulingConstraints](#schedulingconstraints)_ |  |  | Optional: \{\} <br /> |
| `replicas` _integer_ | Replicas defines the number of etcd pods to be deployed, subsequently defining the etcd cluster size.<br />If set to 0, the etcd cluster will be scaled down, i.e., it will cease to run.<br />It can be scaled back up to the previously set value to continue running the etcd cluster. |  | Required: \{\} <br /> |
| `priorityClassName` _string_ | PriorityClassName is the name of a priority class that shall be used for the etcd pods. |  | Optional: \{\} <br /> |
| `storageClass` _string_ | StorageClass defines the name of the StorageClass required by the claim.<br />More info: https://kubernetes.io/docs/concepts/storage/persistent-volumes#class-1 |  | Optional: \{\} <br /> |
| `storageCapacity` _[Quantity](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.29/#quantity-resource-api)_ | StorageCapacity defines the size of persistent volume. |  | Optional: \{\} <br /> |
| `volumeClaimTemplate` _string_ | VolumeClaimTemplate defines the volume claim template to be created |  | Optional: \{\} <br /> |
| `runAsRoot` _boolean_ | RunAsRoot defines whether the securityContext of the pod specification should indicate that the containers shall<br />run as root. By default, they run as non-root with user 'nobody'. |  | Optional: \{\} <br /> |
| `externallyManagedMemberAddresses` _string array_ | ExternallyManagedMemberAddresses defines the list of addresses of externally managed etcd members. Specifying this<br />will disable components that are involved in management of etcd members like Pods, Services and PDBs.<br />Allowed values include: IPv4/IPv6 addresses and hostnames. Protocol or port shall not be specified.<br />Deprecated: use spec.etcd.externallyManagedMembers.addresses instead. |  | Optional: \{\} <br /> |
| `volumes` _[Volume](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.29/#volume-v1-core) array_ | Volumes specifies additional volumes for the pod.<br />These are appended after controller-managed volumes; duplicate names are not allowed.<br />Example (used together with spec.backup.volumeMounts and spec.backup.env):<br />  - name: host-volume<br />    hostPath:<br />      path: /var/host |  | MaxItems: 5 <br />Optional: \{\} <br /> |


#### EtcdStatus



EtcdStatus defines the observed state of Etcd.



_Appears in:_
- [Etcd](#etcd)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `observedGeneration` _integer_ | ObservedGeneration is the most recent generation observed for this resource. |  | Optional: \{\} <br /> |
| `etcd` _[CrossVersionObjectReference](#crossversionobjectreference)_ |  |  | Optional: \{\} <br /> |
| `conditions` _[Condition](#condition) array_ | Conditions represents the latest available observations of an etcd's current state. |  | Optional: \{\} <br /> |
| `lastErrors` _[LastError](#lasterror) array_ | LastErrors captures errors that occurred during the last operation. |  | Optional: \{\} <br /> |
| `lastOperation` _[LastOperation](#lastoperation)_ | LastOperation indicates the last operation performed on this resource. |  | Optional: \{\} <br /> |
| `currentReplicas` _integer_ | CurrentReplicas is the current replica count for the etcd cluster. |  | Optional: \{\} <br /> |
| `replicas` _integer_ | Replicas is the replica count of the etcd cluster. |  | Optional: \{\} <br /> |
| `readyReplicas` _integer_ | ReadyReplicas is the count of replicas being ready in the etcd cluster. |  | Optional: \{\} <br /> |
| `ready` _boolean_ | Ready is `true` if all etcd replicas are ready. |  | Optional: \{\} <br /> |
| `labelSelector` _[LabelSelector](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.29/#labelselector-v1-meta)_ | LabelSelector is a label query over pods that should match the replica count.<br />It must match the pod template's labels.<br />Deprecated: this field will be removed in the future. |  | Optional: \{\} <br /> |
| `members` _[EtcdMemberStatus](#etcdmemberstatus) array_ | Members represents the members of the etcd cluster |  | Optional: \{\} <br /> |
| `peerUrlTLSEnabled` _boolean_ | PeerUrlTLSEnabled captures the state of peer url TLS being enabled for the etcd member(s) |  | Optional: \{\} <br /> |
| `selector` _string_ | Selector is a label query over pods that should match the replica count.<br />It must match the pod template's labels. |  | Optional: \{\} <br /> |
| `bootstrapWithExistingCluster` _[BootstrapWithExistingClusterStatus](#bootstrapwithexistingclusterstatus)_ | BootstrapWithExistingCluster is the snapshot of the source cluster the<br />target joined. It is set once when the BootstrappedWithExistingCluster<br />condition first transitions to True, and is not updated thereafter. |  | Optional: \{\} <br /> |


#### ExternallyManagedMembersConfig



ExternallyManagedMembersConfig configures externally managed etcd members and their endpoint discovery.



_Appears in:_
- [EtcdConfig](#etcdconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `addresses` _string array_ | Addresses defines the addresses of externally managed etcd members.<br />Specifying addresses disables management of member Pods, Services and PDBs.<br />Allowed values include IPv4/IPv6 addresses and hostnames, without a protocol or port. |  | Optional: \{\} <br /> |
| `endpointsDiscovery` _[EndpointsDiscoveryConfig](#endpointsdiscoveryconfig)_ | EndpointsDiscovery configures endpoint discovery for etcd-backup-restore via an ENDPOINTS file. |  | Optional: \{\} <br /> |


#### GarbageCollectionPolicy

_Underlying type:_ _string_

GarbageCollectionPolicy defines the type of policy for snapshot garbage collection.

_Validation:_
- Enum: [Exponential LimitBased]

_Appears in:_
- [BackupSpec](#backupspec)



#### LeaderElectionSpec



LeaderElectionSpec defines parameters related to the LeaderElection configuration.



_Appears in:_
- [BackupSpec](#backupspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `reelectionPeriod` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.29/#duration-v1-meta)_ | ReelectionPeriod defines the Period after which leadership status of corresponding etcd is checked. |  | Pattern: `^([0-9]+(\.[0-9]+)?(ns\|us\|µs\|ms\|s\|m\|h))+$` <br />Type: string <br />Optional: \{\} <br /> |
| `etcdConnectionTimeout` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.29/#duration-v1-meta)_ | EtcdConnectionTimeout defines the timeout duration for etcd client connection during leader election. |  | Pattern: `^([0-9]+(\.[0-9]+)?(ns\|us\|µs\|ms\|s\|m\|h))+$` <br />Type: string <br />Optional: \{\} <br /> |


#### MemberURLs



MemberURLs specifies additional URLs for a single etcd member.



_Appears in:_
- [AdditionalURLsSpec](#additionalurlsspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name is the etcd member name, for example etcd-main-0.<br />Must match \{etcd-name\}-\{index\} where index is 0 to (replicas-1).<br />When spec.memberNamePrefix is set, the name must be<br />\{memberNamePrefix\}-\{etcd-name\}-\{index\}. |  | MaxLength: 253 <br />Pattern: `^[a-z0-9]([-a-z0-9]*[a-z0-9])?-[0-9]+$` <br />Required: \{\} <br /> |
| `urls` _string array_ | URLs is the list of additional URLs for this member. Each entry must be a valid<br />http:// or https:// URL including a host; port is optional (e.g. https://10.0.0.1:2379). |  | MaxItems: 5 <br />MinItems: 1 <br />items:MaxLength: 2048 <br />items:XValidation: \{(self.startsWith('http://') \|\| self.startsWith('https://')) && isURL(self) must be a valid http:// or https:// URL (e.g., https://10.0.0.1:2379)\} <br />Required: \{\} <br /> |


#### MetricsLevel

_Underlying type:_ _string_

MetricsLevel defines the level 'basic' or 'extensive'.

_Validation:_
- Enum: [basic extensive]

_Appears in:_
- [EtcdConfig](#etcdconfig)

| Field | Description |
| --- | --- |
| `basic` | Basic is a constant for metrics level basic.<br /> |
| `extensive` | Extensive is a constant for metrics level extensive.<br /> |


#### OnDemandSnapshotConfig



OnDemandSnapshotConfig defines the configuration for an on-demand snapshot task.



_Appears in:_
- [EtcdOpsTaskConfig](#etcdopstaskconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `type` _[OnDemandSnapshotType](#ondemandsnapshottype)_ | Type specifies whether the snapshot is a 'full' or 'delta' snapshot.<br />Use 'full' for a complete backup of the etcd database, or 'delta' for incremental changes since the last snapshot. |  | Enum: [full delta] <br />Required: \{\} <br /> |
| `isFinal` _boolean_ | IsFinal indicates whether the snapshot of type: full is marked as final. This is subject to change. |  | Optional: \{\} <br /> |
| `timeoutSecondsDelta` _integer_ | TimeoutSeconds is the timeout for the delta snapshot operation.<br />Defaults to 60 seconds. | 60 | Minimum: 10 <br />Optional: \{\} <br /> |
| `timeoutSecondsFull` _integer_ | TimeoutSecondsFull is the timeout for full snapshot operations.<br />Defaults to 900 seconds (15 minutes). | 900 | Minimum: 120 <br />Optional: \{\} <br /> |


#### OnDemandSnapshotType

_Underlying type:_ _string_

OnDemandSnapshotType defines the type of on-demand snapshot.

_Validation:_
- Enum: [full delta]

_Appears in:_
- [OnDemandSnapshotConfig](#ondemandsnapshotconfig)

| Field | Description |
| --- | --- |
| `full` | OnDemandSnapshotTypeFull indicates a full snapshot, capturing the entire etcd database state.<br /> |
| `delta` | OnDemandSnapshotTypeDelta indicates a delta snapshot, capturing only changes since the last snapshot.<br /> |


#### PeerTLSConfig



PeerTLSConfig holds TLS configuration for etcd peer (server-to-server)
communication. It inline-embeds TLSConfig and adds peer-only knobs that
map to fields on etcd's config.PeerTLSInfo (e.g. SkipClientSANVerification).
The wire format under spec.etcd.peerUrlTls is identical to TLSConfig plus
the optional SkipClientSANVerification field; existing manifests using only
the base TLSConfig fields stay valid without changes.



_Appears in:_
- [EtcdConfig](#etcdconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `tlsCASecretRef` _[SecretReference](#secretreference)_ |  |  | Required: \{\} <br /> |
| `serverTLSSecretRef` _[SecretReference](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.29/#secretreference-v1-core)_ |  |  | Required: \{\} <br /> |
| `clientTLSSecretRef` _[SecretReference](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.29/#secretreference-v1-core)_ |  |  | Optional: \{\} <br /> |
| `skipClientSANVerification` _boolean_ | SkipClientSANVerification, when true, skips verification of Subject<br />Alternative Names on the client certificate during peer mTLS<br />handshakes. The CA-based identity check still applies — any<br />certificate signed by the configured peer CA is accepted regardless<br />of its SAN. Only effective when peerUrlTls is configured (which is<br />structurally required: this field cannot be set without setting<br />peerUrlTls itself).<br />Mirrors etcd's config.PeerTLSInfo.SkipClientSANVerification;<br />rendered under peer-transport-security in the etcd config ConfigMap.<br />Behavior across etcd versions:<br />  - etcd v3.6+: the YAML key skip-client-san-verification under<br />    peer-transport-security is honored natively — see<br />    https://github.com/etcd-io/etcd/blob/release-3.6/server/embed/config.go#L485<br />    and https://github.com/etcd-io/etcd/blob/release-3.6/server/etcdmain/config.go#L122<br />    (the experimental CLI flag is deprecated in v3.6).<br />  - etcd v3.4 / v3.5: the YAML key is not honored natively; etcd-wrapper<br />    translates this field into the<br />    --experimental-peer-skip-client-san-verification CLI flag — see<br />    https://github.com/etcd-io/etcd/blob/release-3.5/server/etcdmain/config.go#L302<br />    and the bridge in https://github.com/gardener/etcd-wrapper/pull/92. |  | Optional: \{\} <br /> |


#### RecoverFromQuorumLossConfig



RecoverFromQuorumLossConfig defines the configuration for the RecoverFromQuorumLoss task.
This task automates the recovery of a multi-member etcd cluster from a permanent quorum loss.



_Appears in:_
- [EtcdOpsTaskConfig](#etcdopstaskconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `scaleDownTimeout` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.29/#duration-v1-meta)_ | ScaleDownTimeout is the timeout to wait for the StatefulSet to fully scale down to 0 replicas<br />during quorum loss recovery. Defaults to 60 seconds. |  | Pattern: `^([0-9]+(\.[0-9]+)?(ns\|us\|µs\|ms\|s\|m\|h))+$` <br />Type: string <br />Optional: \{\} <br /> |
| `podReadyTimeout` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.29/#duration-v1-meta)_ | PodReadyTimeout is the timeout to wait for the single-member etcd pod (ordinal 0) to become<br />ready after the StatefulSet is scaled up to 1 during quorum loss recovery.<br />Defaults to 180 seconds. |  | Pattern: `^([0-9]+(\.[0-9]+)?(ns\|us\|µs\|ms\|s\|m\|h))+$` <br />Type: string <br />Optional: \{\} <br /> |
| `etcdReadyTimeout` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.29/#duration-v1-meta)_ | EtcdReadyTimeout is the timeout to wait for all etcd cluster members to become ready<br />(the AllMembersReady condition reports True) after etcd-druid reconciliation has been<br />re-enabled at the end of the recovery flow. Defaults to 300 seconds (5 minutes). |  | Pattern: `^([0-9]+(\.[0-9]+)?(ns\|us\|µs\|ms\|s\|m\|h))+$` <br />Type: string <br />Optional: \{\} <br /> |
| `allowDataLoss` _boolean_ | AllowDataLoss permits the recovery to proceed even when no backup store is configured for the<br />referenced Etcd. The recovery flow brings the cluster up with `initial-cluster-state: new`,<br />so the rebuilt single-member cluster will start with an empty data set; setting this to true<br />is an explicit acknowledgement that all existing etcd data will be lost. When unset (or false),<br />the admit check rejects the task if no backup store is configured. |  | Optional: \{\} <br /> |


#### SchedulingConstraints



SchedulingConstraints defines the different scheduling constraints that must be applied to the
pod spec in the etcd statefulset.
Currently supported constraints are Affinity, TopologySpreadConstraints and Tolerations.



_Appears in:_
- [EtcdSpec](#etcdspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `affinity` _[Affinity](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.29/#affinity-v1-core)_ | Affinity defines the various affinity and anti-affinity rules for a pod<br />that are honoured by the kube-scheduler. |  | Optional: \{\} <br /> |
| `topologySpreadConstraints` _[TopologySpreadConstraint](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.29/#topologyspreadconstraint-v1-core) array_ | TopologySpreadConstraints describes how a group of pods ought to spread across topology domains,<br />that are honoured by the kube-scheduler. |  | Optional: \{\} <br /> |
| `tolerations` _[Toleration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.29/#toleration-v1-core) array_ | Tolerations defines the pod tolerations that allow etcd pods to be scheduled<br />onto nodes with matching taints, that are honoured by the kube-scheduler. |  | Optional: \{\} <br /> |


#### SecretReference



SecretReference defines a reference to a secret.



_Appears in:_
- [PeerTLSConfig](#peertlsconfig)
- [TLSConfig](#tlsconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | name is unique within a namespace to reference a secret resource. |  | Optional: \{\} <br /> |
| `namespace` _string_ | namespace defines the space within which the secret name must be unique. |  | Optional: \{\} <br /> |
| `dataKey` _string_ | DataKey is the name of the key in the data map containing the credentials. |  | Optional: \{\} <br /> |


#### SharedConfig



SharedConfig defines parameters shared and used by Etcd as well as backup-restore sidecar.



_Appears in:_
- [EtcdSpec](#etcdspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `autoCompactionMode` _[CompactionMode](#compactionmode)_ | AutoCompactionMode defines the auto-compaction-mode:'periodic' mode or 'revision' mode for etcd and embedded-etcd of backup-restore sidecar. |  | Enum: [periodic revision] <br />Optional: \{\} <br /> |
| `autoCompactionRetention` _string_ | AutoCompactionRetention defines the auto-compaction-retention length for etcd as well as for embedded-etcd of backup-restore sidecar. |  | Optional: \{\} <br /> |


#### SnapshotCompactionSpec



SnapshotCompactionSpec defines parameters related to the compaction job configuration.



_Appears in:_
- [BackupSpec](#backupspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `resources` _[ResourceRequirements](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.29/#resourcerequirements-v1-core)_ | Resources defines compute Resources required by compaction job.<br />More info: https://kubernetes.io/docs/concepts/configuration/manage-compute-resources-container/ |  | Optional: \{\} <br /> |
| `eventsThreshold` _integer_ | EventsThreshold defines the threshold for the number of etcd events before triggering a compaction job |  | Optional: \{\} <br /> |
| `triggerFullSnapshotThreshold` _integer_ | TriggerFullSnapshotThreshold defines the upper threshold for the number of etcd events before giving up on compaction job and triggering a full snapshot. |  | Optional: \{\} <br /> |


#### StorageProvider

_Underlying type:_ _string_

StorageProvider defines the type of object store provider for storing backups.



_Appears in:_
- [StoreSpec](#storespec)



#### StoreSpec



StoreSpec defines parameters related to ObjectStore persisting backups



_Appears in:_
- [BackupSpec](#backupspec)
- [EtcdCopyBackupsTaskSpec](#etcdcopybackupstaskspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `container` _string_ | Container is the name of the container the backup is stored at. |  | MaxLength: 63 <br />Pattern: `^[a-zA-Z0-9][a-zA-Z0-9._-]\{1,61\}[a-zA-Z0-9]$` <br />Optional: \{\} <br /> |
| `endpointOverride` _string_ | EndpointOverride denotes the storage endpoint that will be used to override the storage provider's default endpoint. |  | Optional: \{\} <br /> |
| `prefix` _string_ | Prefix is the prefix used for the store. |  | Required: \{\} <br /> |
| `provider` _[StorageProvider](#storageprovider)_ | Provider is the name of the backup provider. |  | Optional: \{\} <br /> |
| `secretRef` _[SecretReference](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.29/#secretreference-v1-core)_ | SecretRef is the reference to the secret which is used to connect to the backup store.<br />It is optional: when omitted, backup-restore falls back to the pod's cloud identity<br />(the provider SDK's default credential chain). On clusters where no such identity is<br />configured, omitting SecretRef will cause backup-restore to fail to create the snapstore. |  | Optional: \{\} <br /> |


#### TLSConfig



TLSConfig hold the TLS configuration details.



_Appears in:_
- [BackupSpec](#backupspec)
- [EtcdConfig](#etcdconfig)
- [PeerTLSConfig](#peertlsconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `tlsCASecretRef` _[SecretReference](#secretreference)_ |  |  | Required: \{\} <br /> |
| `serverTLSSecretRef` _[SecretReference](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.29/#secretreference-v1-core)_ |  |  | Required: \{\} <br /> |
| `clientTLSSecretRef` _[SecretReference](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.29/#secretreference-v1-core)_ |  |  | Optional: \{\} <br /> |


#### TaskState

_Underlying type:_ _string_

TaskState represents the current state of an EtcdOpsTask.

Transitions (irreversible):

	Pending  → InProgress → Succeeded
	   ↘                 ↘ Failed
	    └────────────────→ Rejected

_Validation:_
- Enum: [Pending InProgress Succeeded Failed Rejected]

_Appears in:_
- [EtcdOpsTaskStatus](#etcdopstaskstatus)

| Field | Description |
| --- | --- |
| `Pending` | TaskStatePending indicates that the task has been accepted but not yet acted upon.<br /> |
| `InProgress` | TaskStateInProgress indicates that the task is currently being executed.<br /> |
| `Succeeded` | TaskStateSucceeded indicates that the task has been completed successfully.<br /> |
| `Failed` | TaskStateFailed indicates that the task has failed.<br /> |
| `Rejected` | TaskStateRejected indicates that the task has been rejected as it failed to fulfill required preconditions.<br /> |


#### WaitForFinalSnapshotSpec



WaitForFinalSnapshotSpec defines the parameters for waiting for a final full snapshot before copying backups.



_Appears in:_
- [EtcdCopyBackupsTaskSpec](#etcdcopybackupstaskspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | Enabled specifies whether to wait for a final full snapshot before copying backups. |  |  |
| `timeout` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.29/#duration-v1-meta)_ | Timeout is the timeout for waiting for a final full snapshot. When this timeout expires, the copying of backups<br />will be performed anyway. No timeout or 0 means wait forever. |  | Pattern: `^(0\|([0-9]+(\.[0-9]+)?(ns\|us\|µs\|ms\|s\|m\|h))+)$` <br />Type: string <br />Optional: \{\} <br /> |


