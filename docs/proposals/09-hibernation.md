---
title: Hibernation and wake-up of an etcd cluster
dep-number: 09
creation-date: 2026-10-25
status: implementable
authors:
- "@priyadharshini-151193"
reviewers:
- "@etcd-druid-maintainers"
---

# DEP-09: Declarative Hibernation and Wake-up for etcd clusters

## Summary

Hibernating an etcd cluster — scaling it to zero to save cost while preserving the ability to restore it later — has no first-class API in `etcd-druid` today. Consumers must implement the hibernation workflow themselves, with no reusable, well-defined signal to express intent or configure behaviour.

This proposal introduces a declarative hibernation API on the `Etcd` resource, allowing consumers to signal hibernation intent and configure its behaviour. `etcd-druid` owns the entire workflow end to end and reports progress so consumers can observe it.

## Terminology

- **Hibernation:** Intentionally stopping an etcd cluster to reduce resource consumption, while preserving the configuration and state required by the selected hibernation policy for later wake-up.
- **Wake-up:** Bringing a hibernated etcd cluster back to operational state at its configured replica count, by reusing retained data volumes or restoring from backup.
- **Scale-to-zero:** Reducing the desired replica count of a managed StatefulSet to zero. The operation completes only after all its etcd pods have terminated.
- **Full snapshot:** A consistent point-in-time snapshot of the etcd database, persisted to the configured backup store by `etcd-backup-restore`.

## Motivation

Consumers may choose to hibernate an etcd cluster to reduce resource consumption and associated costs during idle periods. Scaling the cluster to zero releases the compute resources consumed by its pods. However, retained persistent volumes continue to incur storage costs. Etcd is sensitive to disk I/O latency and typically requires high-performance persistent storage, which can be expensive. Hibernation should therefore support reclaiming compute resources and optionally persistent volumes, with a defined procedure for bringing the cluster back into operation.

Today, consumers such as Gardener orchestrate etcd cluster hibernation, including taking a full snapshot when backups are configured before initiating scale-to-zero. The only way to signal hibernation is by setting `Etcd.spec.replicas` to zero. However, this expresses a desired replica count rather than an explicit hibernation intent. Using this field for hibernation conflates cluster sizing with lifecycle intent. Setting it to zero overwrites the configured running cluster size, which the consumer must remember separately for wake-up. The field also carries no semantics about snapshot requirements, data preservation, or persistent volume retention. Consumers must therefore coordinate the required snapshot, scale-to-zero, and storage operations themselves, together with the corresponding wake-up procedure.

`etcd-druid` already reconciles replica changes and supports snapshot operations. However, it does not expose a dedicated API that combines these capabilities into a policy-driven hibernation and wake-up workflow. Such an API should express lifecycle intent and make progress and completion observable. For hibernation, consumers need confirmation that all members have stopped and any requested storage cleanup has completed. For wake-up, they need confirmation that the cluster is operational. Reporting progress and failures through the Etcd resource would allow consumers to coordinate their workflows without reconstructing lifecycle state from individual resources.

### Use cases

#### Reclaim compute resources while retaining data volumes

A consumer wants to stop an etcd cluster while retaining its persistent volumes and their data. Hibernation releases the compute resources consumed by the pods. On wake-up, the members restart using data from the retained persistent volumes. This use case should also support clusters without a configured backup store.

#### Reclaim compute and storage resources with backup-based recovery

A consumer wants to stop an etcd cluster and release its persistent volumes while preserving data for wake-up. The data must be backed up before the volumes are deleted. Wake-up requires provisioning new volumes and recovering the cluster from backup. Consumers requiring preservation of all acknowledged writes must stop writers before a full snapshot is taken.

### Goals

- Provide a declarative API on the `Etcd` resource to hibernate and wake up a cluster.
- Allow consumers to configure whether and how a full snapshot is taken before scale-to-zero.
- Allow consumers to configure whether persistent volume claims are retained or deleted after scale-to-zero.
- Report hibernation progress and outcome through the `Etcd` resource so consumers can observe the current state.

### Non-Goals

- Draining client traffic before hibernation. When preservation of all acknowledged writes is required and persistent volumes will be deleted, consumers must stop new writes and allow in-flight writes to complete before requesting hibernation.
- Managing schedules for hibernation and wake-up — consumers determine when to request these operations.

## Proposal

### Approach

Hibernation and wake-up are controlled through `spec.hibernate` on the `Etcd` resource. Setting it to `true` requests hibernation. Setting it to `false` requests wake-up. Neither operation changes `spec.replicas`, which continues to specify the desired etcd cluster size. When `spec.hibernate` is `true`, the controller performs hibernation according to `spec.hibernationPolicy`.

The hibernation workflow includes:

1. **Full snapshot** (optional, governed by `spec.hibernationPolicy.fullSnapshot.policy`)
2. **Scale-to-zero** — set `StatefulSet.spec.replicas` to 0 and wait for all pods to terminate
3. **PVC deletion** (optional, governed by `spec.hibernationPolicy.pvcRetentionPolicy`) — wait for PVC objects to be removed from the API server before proceeding
4. **Set `Hibernated` condition to `True / Hibernated`**

The wake-up procedure depends on whether the previous hibernation retained or deleted the data volumes. This is governed by `spec.hibernationPolicy.pvcRetentionPolicy` configuration.

Progress and outcome are reported through a new `Hibernated` condition in `etcd.status.conditions`.

The flow diagrams below illustrate the primary paths:

**Hibernation flow**

```mermaid
flowchart TD
    A([hibernate: true]) --> D{Snapshot Policy?}
    D -- None --> G[Scale to 0]
    D -- BestEffort --> E[Attempt snapshot\nup to maxAttempts times\nproceed even on failure]
    D -- Required --> F[Attempt snapshot\nup to maxAttempts times]
    E --> G
    F -- success --> G
    F -- budget exhausted --> L([False / Blocked\nkeep reconciling])
    G --> I{PVC Retention Policy?}
    I -- Retain --> J([True / Hibernated])
    I -- "Delete (Required only)" --> K[Delete PVCs]
    K --> J
```

**Wake-up flow**

```mermaid
flowchart TD
    A([hibernate: false]) --> B{PVC Retention Policy?}
    B -- Retain --> C[Scale 0 → spec.replicas]
    C --> D[Wait until all members ready]
    D --> Z([False / Awake])
    B -- Delete --> E[Scale 0 → 1]
    E --> F[Restore from last full snapshot]
    F --> G[Wait until first member ready]
    G --> H[Scale 1 → spec.replicas]
    H --> I[Wait until all members ready]
    I --> Z
```

#### Wake-up sequence

**`Retain` — scale `0 → spec.replicas` directly (all members at once).**
The data volumes are intact. Each member restarts from its existing data directory, which still records the full cluster membership. Brought up together, the members re-establish connections and re-form quorum, exactly as in an ordinary cluster restart. This is the single-step scale that `etcd-druid` already performs today. A staged `0 → 1 → N` wake-up must **not** be used here: a lone member resuming a data directory that records an N-member cluster cannot reach quorum on its own (it holds 1 of N votes), never becomes ready, and a readiness-gated scale-out would stall indefinitely. Wake-up completes only after all `spec.replicas` members report ready.

**`Delete` — scale `0 → 1`, wait for readiness, then `1 → spec.replicas` (staged).**
The data volumes were deleted, so there is nothing to resume. The first member comes up with a fresh volume and the `etcd-backup-restore` sidecar restores from the last full snapshot, bootstrapping a **fresh single-member** cluster (quorum 1 of 1) that becomes ready on its own. Only after it is ready does `etcd-druid` scale out; the remaining members come up with fresh volumes and join the running member as learners. A direct `0 → N` must **not** be used here: all members would independently restore the same snapshot and bootstrap disjoint single-member clusters — a split brain. Wake-up completes only after the full set of `spec.replicas` members has joined and all report ready.

If members never become ready, wake-up does not complete: the condition stays `False / InProgress` with the cause in `message`, and `spec.hibernate` remains `false` (the controller never mutates consumer intent). This is a health failure surfaced through the condition, not a terminal hibernation state.

### API changes

#### `Etcd` spec

Two new fields are added to `EtcdSpec`:

```go
type EtcdSpec struct {
    // Hibernate specifies whether the etcd cluster should be hibernated.
    // When true, the cluster is hibernated according to HibernationPolicy.
    // When false, the controller reconciles the cluster to the replica count specified by `Replicas`.
    // +optional
    // +kubebuilder:default=false
    Hibernate bool `json:"hibernate,omitempty"`

    // HibernationPolicy configures how hibernation is performed.
    // When omitted, it defaults to an empty policy, which resolves to
    // pvcRetentionPolicy: Retain with fullSnapshot.policy: BestEffort.
    // +optional
    // +kubebuilder:default={}
    HibernationPolicy *HibernationPolicy `json:"hibernationPolicy,omitempty"`
}
```

When `spec.hibernate` is `true` and `spec.hibernationPolicy` is omitted, the policy defaults to `{pvcRetentionPolicy: Retain, fullSnapshot.policy: BestEffort}` — a best-effort snapshot is attempted before scale-to-zero, and data volumes are retained, so the default never risks data loss.

#### `HibernationPolicy`

```go
// HibernationPolicy governs how an etcd cluster is hibernated.
type HibernationPolicy struct {
    // PVCRetentionPolicy controls whether etcd PersistentVolumeClaims are retained
    // or deleted after the cluster is scaled to zero.
    // +optional
    // +kubebuilder:default=Retain
    PVCRetentionPolicy *HibernationPVCRetentionPolicy `json:"pvcRetentionPolicy,omitempty"`

    // FullSnapshot configures the full snapshot taken before scale-to-zero.
    // +optional
    // +kubebuilder:default={}
    FullSnapshot *HibernationSnapshotConfig `json:"fullSnapshot,omitempty"`
}

// HibernationPVCRetentionPolicy defines what happens to etcd PVCs on hibernation.
// Deleting a PVC removes the claim object; whether the underlying PV is released
// or deleted is governed by the StorageClass reclaim policy.
// +kubebuilder:validation:Enum=Retain;Delete
type HibernationPVCRetentionPolicy string

const (
    // HibernationPVCRetentionPolicyRetain keeps PVCs intact so the cluster can
    // restart from existing disks on wake-up. This is the default.
    HibernationPVCRetentionPolicyRetain HibernationPVCRetentionPolicy = "Retain"

    // HibernationPVCRetentionPolicyDelete deletes PVCs after scale-to-zero,
    // releasing the underlying disks.
    HibernationPVCRetentionPolicyDelete HibernationPVCRetentionPolicy = "Delete"
)
```

#### `HibernationSnapshotConfig`

```go
// HibernationSnapshotConfig configures the full snapshot taken before scale-to-zero.
type HibernationSnapshotConfig struct {
    // Policy controls whether a successful full snapshot is a prerequisite for
    // hibernation:
    //   - None:       no snapshot is taken.
    //   - BestEffort: a snapshot is attempted up to maxAttempts times; hibernation
    //                 proceeds even if all attempts fail.
    //   - Required:   hibernation proceeds only after a successful snapshot, within
    //                 maxAttempts; otherwise it does not proceed.
    // When nil, the default depends on pvcRetentionPolicy:
    //   - Retain  -> BestEffort
    //   - Delete  -> Required
    // +optional
    Policy *FullSnapshotPolicy `json:"policy,omitempty"`

    // TimeoutSeconds overrides the per-attempt timeout for the full snapshot
    // taken before scale-to-zero.
    // +optional
    // +kubebuilder:validation:Minimum=120
    // +kubebuilder:default=900
    TimeoutSeconds *int32 `json:"timeoutSeconds,omitempty"`

    // MaxAttempts is the maximum number of snapshot attempts before the retry
    // budget is considered exhausted. Must be at least 1. Defaults to 3.
    // For BestEffort, hibernation proceeds after the budget is exhausted.
    // For Required, hibernation does not proceed until a snapshot succeeds.
    // +optional
    // +kubebuilder:validation:Minimum=1
    // +kubebuilder:default=3
    MaxAttempts *int32 `json:"maxAttempts,omitempty"`
}

// FullSnapshotPolicy defines whether a successful full snapshot is a
// prerequisite for proceeding with hibernation.
// +kubebuilder:validation:Enum=None;BestEffort;Required
type FullSnapshotPolicy string

const (
    // FullSnapshotPolicyNone takes no full snapshot before scale-to-zero.
    // A backup store is not required. Only valid with pvcRetentionPolicy: Retain.
    FullSnapshotPolicyNone FullSnapshotPolicy = "None"

    // FullSnapshotPolicyBestEffort attempts a full snapshot within the retry
    // budget and proceeds with hibernation even if all attempts fail. A
    // Warning event is emitted on failure. Requires a configured backup store.
    FullSnapshotPolicyBestEffort FullSnapshotPolicy = "BestEffort"

    // FullSnapshotPolicyRequired requires a successful full snapshot before
    // hibernation proceeds. If the retry budget is exhausted without success,
    // hibernation does not scale to zero or delete volumes; the controller
    // keeps reconciling. Requires a configured backup store.
    FullSnapshotPolicyRequired FullSnapshotPolicy = "Required"
)
```

#### Valid policy combinations and validation

CEL validation runs against the **effective** configuration after defaulting. The `fullSnapshot` struct is materialized by static defaulting (`+kubebuilder:default={}`), and its `policy` field is set by the mutating webhook based on `pvcRetentionPolicy` before admission rules are evaluated, so the matrix below is evaluated against a concrete `policy` value rather than nil.

| `pvcRetentionPolicy` | `fullSnapshot.policy` | Backup store | Verdict |
|----------------------|-----------------------|--------------|---------|
| `Retain` | `None` | optional | Valid — retain volumes, no snapshot |
| `Retain` | `BestEffort` | **required** | Valid — snapshot failure does not block hibernation |
| `Retain` | `Required` | **required** | Valid — snapshot failure blocks hibernation |
| `Delete` | `None` | n/a | **Invalid** — `Delete` requires `fullSnapshot.policy: Required` |
| `Delete` | `BestEffort` | n/a | **Invalid** — `Delete` requires `fullSnapshot.policy: Required` |
| `Delete` | `Required` | **required** | Valid — delete only after a successful snapshot |
| any | `BestEffort` or `Required` | absent | **Invalid** — snapshot policy requires a backup store |

The rules, stated plainly:

1. **A snapshot policy requires a backup store.** `fullSnapshot.policy` `BestEffort` or `Required` requires `spec.backup.store` — there is nowhere to write the snapshot without it.
2. **`None` does not require a backup store.** No snapshot is taken, so no store is needed.
3. **`Delete` requires `Required`.** `pvcRetentionPolicy: Delete` is only valid with `fullSnapshot.policy: Required` — deleting volumes without a guaranteed snapshot leaves data unrecoverable on wake-up.

#### CEL validation rules

The rules are enforced as `+kubebuilder:validation:XValidation` markers on the `Etcd` resource. Rule 1 enforces the backup-store requirement; Rule 2 enforces the `Delete → Required` constraint from the matrix; Rule 3 enforces the [consumer migration guard](#consumer-migration-path); Rule 4 enforces the [`Retain` decrease guard](#specreplicas-changes-while-hibernated).

```go
// Rule 1: BestEffort/Required require a backup store; None is exempt.
// +kubebuilder:validation:XValidation:message="fullSnapshot.policy BestEffort or Required requires spec.backup.store to be configured.",rule="!has(self.spec.hibernationPolicy) || !has(self.spec.hibernationPolicy.fullSnapshot) || self.spec.hibernationPolicy.fullSnapshot.policy == 'None' || has(self.spec.backup.store)"

// Rule 2: pvcRetentionPolicy: Delete requires fullSnapshot.policy: Required.
// +kubebuilder:validation:XValidation:message="pvcRetentionPolicy: Delete requires fullSnapshot.policy: Required.",rule="!has(self.spec.hibernationPolicy) || !has(self.spec.hibernationPolicy.pvcRetentionPolicy) || self.spec.hibernationPolicy.pvcRetentionPolicy != 'Delete' || (has(self.spec.hibernationPolicy.fullSnapshot) && self.spec.hibernationPolicy.fullSnapshot.policy == 'Required')"

// Rule 3: spec.hibernate: true requires spec.replicas > 0.
// +kubebuilder:validation:XValidation:message="spec.hibernate: true cannot be set while spec.replicas is 0.",rule="self.spec.hibernate == false || self.spec.replicas > 0"

// Rule 4: spec.replicas cannot be decreased while hibernated or on wake-up with pvcRetentionPolicy: Retain.
// Reducing replicas under Retain leaves stale membership on retained data dirs; the surviving
// member(s) cannot reach quorum on wake-up. The check covers both the hibernated steady state
// (self.spec.hibernate == true) and the wake-up transition (oldSelf.spec.hibernate == true),
// since a simultaneous hibernate:false + replica decrease in one commit would otherwise bypass the guard.
// +kubebuilder:validation:XValidation:message="spec.replicas cannot be decreased while hibernated with pvcRetentionPolicy: Retain.",rule="!((self.spec.hibernate == true || oldSelf.spec.hibernate == true) && (!has(self.spec.hibernationPolicy) || !has(self.spec.hibernationPolicy.pvcRetentionPolicy) || self.spec.hibernationPolicy.pvcRetentionPolicy == 'Retain') && self.spec.replicas < oldSelf.spec.replicas)"
```

#### `Etcd` status — `Hibernated` condition

A new `Hibernated` condition is added to `etcd.status.conditions`:

```go
const (
    ConditionTypeHibernated ConditionType = "Hibernated"
)
```

| `status` | `reason` | Meaning |
|----------|----------|---------|
| `False` | `Awake` | Cluster is running normally. Set after wake-up completes. |
| `False` | `InProgress` | A hibernation or wake-up operation is actively in progress. |
| `False` | `Blocked` | Hibernation is held because a `Required` full snapshot has not succeeded within `maxAttempts`. The controller keeps reconciling and retries. |
| `True` | `Hibernated` | Cluster is fully hibernated. |

The condition is absent until the first hibernation intent is observed. Once written, it is never removed — like all other druid conditions it persists and transitions. The `message` field carries a human-readable description of the current step (e.g., `"Taking full snapshot before scale-to-zero"`).

#### Snapshot retry behaviour

The snapshot is triggered via an `EtcdOpsTask` (`OnDemandSnapshot`). The controller creates a new task per attempt, gating the next hibernation step on a `Succeeded` outcome. A terminal `Failed` task counts as one attempt; the controller creates a new task on the next reconcile with exponential backoff between attempts. An attempt is defined as one `EtcdOpsTask` reaching a terminal state (`Succeeded` or `Failed`).

| Policy | Retry behaviour | On budget exhaustion |
|--------|----------------|----------------------|
| `BestEffort` | Up to `maxAttempts` attempts with exponential backoff | Emit Warning event; proceed to scale-to-zero |
| `Required` | Up to `maxAttempts` attempts with exponential backoff | Hold; `Hibernated` condition stays `False / Blocked`; controller keeps reconciling |

For `Required`, the controller does not proceed past the snapshot step until a `Succeeded` outcome is observed.

`TimeoutSeconds` governs a single attempt — it is passed through to the `EtcdOpsTask` as the per-task timeout. It is for modest adjustment only — for example, when a snapshot legitimately takes slightly longer than the default timeout (a large database, or slower backup-store uploads on some infrastructure). It is not a lever for total retry effort; `maxAttempts` controls that.

#### State diagram

The diagram below shows the observable states of the `Hibernated` condition and the transitions between them:

```mermaid
stateDiagram-v2
    [*] --> Awake : cluster created

    state "Awake (False / Awake)" as Awake
    state "InProgress (False / InProgress)" as InProgress
    state "Blocked (False / Blocked)" as Blocked
    state "Hibernated (True / Hibernated)" as Hibernated

    Awake --> InProgress : hibernate true
    InProgress --> Hibernated : hibernation steps complete
    InProgress --> Blocked : Required snapshot budget exhausted
    Blocked --> InProgress : snapshot succeeds on retry
    Blocked --> InProgress : hibernate false
    Hibernated --> InProgress : hibernate false
    InProgress --> Awake : wake-up complete
```

### Druid migration path

`etcd-druid` already takes a snapshot before scaling to zero today, as a side-effect of the `StatefulSet` component's `PreSync` step. `ensurePreSyncSnapshotIfNeeded` uses `etcd.spec.replicas == 0` as a proxy for "the cluster is being hibernated": when the backup store is enabled and the spec requests zero replicas, it sequences a full-snapshot `EtcdOpsTask` (`presync-snapshot-hibernation-<generation>-<index>`) via `ensurePreSyncSnapshot` before the StatefulSet is scaled down. This path retries up to a fixed number of attempts (3) and then proceeds with the scale-down regardless of the snapshot outcome.

This proposal does not remove that behaviour. The existing `replicas == 0` proxy path is preserved for consumers that have not yet adopted the new API, and is guarded by a check on `spec.hibernate`:

```go
if !etcd.Spec.Hibernate && etcd.Spec.Replicas == 0 {
    // legacy path: replicas==0 proxy, unchanged
}
```

A consumer that sets `spec.hibernate: true` takes the new path; the legacy path only fires when `spec.hibernate` is `false` (its default), so a consumer still using the `replicas: 0` proxy is unaffected.

#### `spec.replicas` remains the source of truth

Setting `spec.hibernate: true` does **not** change `etcd.spec.replicas`. The configured replica count stays intact throughout hibernation and remains the single source of truth for the cluster size. On wake-up, `etcd-druid` scales the cluster back up to `spec.replicas` — the original count was never lost because it was never overwritten. Any consumer that previously signalled hibernation by setting `spec.replicas: 0` had to remember the original count externally and restore it on wake-up. By leaving `spec.replicas` untouched, `etcd-druid` owns the count itself and no consumer bookkeeping is required.

A consequence is an expected divergence while hibernated: `spec.replicas` reflects the desired cluster size (e.g. `3`), while the `StatefulSet` runs `0` replicas. `etcd-druid` must treat this as the intended steady state and not reconcile the StatefulSet back up to `spec.replicas`.

#### Where hibernation is checked in the code

Two touch-points in the `StatefulSet` component must consult the hibernation signal:

- **StatefulSet replica target** — the component currently patches the StatefulSet to `etcd.Spec.Replicas` unconditionally (`createOrPatch` → `createOrPatchWithReplicas`). When hibernation reaches the scale-down step (i.e. after the full snapshot step has completed per `spec.hibernationPolicy`), the target replica count must be overridden to `0`, so the StatefulSet is scaled down while `spec.replicas` is left unchanged. While hibernation is still in progress on an earlier step — for example, the full snapshot is still being taken — the StatefulSet must not yet be patched to `0`; it retains its current replica count until the scale-down step is reached.
- **Pre-sync snapshot trigger** — `ensurePreSyncSnapshotIfNeeded` currently keys the hibernation snapshot off `etcd.Spec.Replicas == 0`. When `spec.hibernate` is set, this trigger must instead key off `spec.hibernate`, since `spec.replicas` no longer drops to `0` during hibernation.

### Compaction controller guard

The full snapshot trigger (`triggerFullSnapshot`) issues an HTTP request to the `etcd-backup-restore` sidecar. With zero replicas the service has no endpoints — the request fails and the reconcile is requeued indefinitely. The trigger fires on accumulated delta above threshold **and** on a prior deadline-exceeded or snapshot-failure condition; the second case fires even when a snapshot was attempted immediately before scale-to-zero, so the guard is needed regardless of snapshot policy.

Though rare, a guard must be added to skip only the `triggerFullSnapshot` HTTP call in `triggerFullSnapshotAndUpdateStatus` when `StatefulSet.spec.replicas == 0`. The rest of the compaction reconcile loop continues normally.

### Consumer migration path

Any consumer currently using `spec.replicas: 0` as the hibernation signal must migrate to the new API. The migration patch must be atomic: set `spec.hibernate: true` and restore `spec.replicas` to the original cluster size. Setting `spec.hibernate: true` while leaving `spec.replicas: 0` is rejected at admission time by a CEL validation rule.

#### Gardener — current workflow

Currently, Gardener triggers the hibernation of an etcd cluster. The relevant steps are:

1. **`ScaleETCDToZero`** — patches the `Etcd` CR directly: sets `spec.replicas: 0` and adds the `gardener.cloud/operation: reconcile` annotation. This is the actual hibernation signal that druid acts on.
2. **`WaitUntilEtcdsReady`** — polls the `Etcd` CR every 5 seconds (up to 5 minutes) waiting for druid to acknowledge: `status.observedGeneration == metadata.generation` and the annotation removed. When `spec.replicas == 0`, pod readiness checks are skipped entirely.

Gardener retries a failed shoot reconcile for up to 12 hours (`RetryDuration`) before marking it permanently `Failed`.

#### Gardener — proposed changes

To adopt the new API, Gardener replaces the `ScaleETCDToZero` patch with a `spec.hibernate: true` update and configures `spec.hibernationPolicy` to match the desired snapshot and PVC retention behaviour.

The `WaitUntilEtcdsReady` polling logic must be updated. With the new API, `etcd.spec.replicas` is never set to zero, so the existing `spec.replicas == 0` skip condition no longer triggers. Gardener must instead skip pod readiness checks when `spec.hibernate: true` is set or the `Hibernated` condition is `True`.

#### Member lease handling

Member lease handling must depend on `pvcRetentionPolicy`. The member lease is a fallback identity signal: the `etcd-backup-restore` sidecar reads it on startup only when the live cluster is unreachable, to decide whether the member is a returning participant or a fresh one. The lease must therefore stay consistent with what is on the member's data volume.

- **`Retain`** — keep the member leases (the current behaviour). The data volumes are intact, so the preserved leases correctly identify returning members. The component today preserves leases whenever `spec.replicas == 0`; this is correct for `Retain`.
- **`Delete`** — delete the member leases. The data volumes are gone and the woken cluster is reconstructed from a snapshot, so the preserved member IDs and peer URLs are stale. Deleting the lease ensures the fallback correctly identifies the member as new.

### Constraints and behaviour

#### `spec.replicas` changes while hibernated

Changing `spec.replicas` while `spec.hibernate: true` is set is allowed, with one restriction: **decreasing `spec.replicas` is rejected at admission when `pvcRetentionPolicy: Retain`**. Under `Retain`, PVCs for all original members are preserved. Reducing the replica count would leave those members' data directories recording a larger cluster membership; the surviving member(s) would hold insufficient votes to reach quorum on wake-up. Increasing `spec.replicas` or changing it under `pvcRetentionPolicy: Delete` is permitted.

On wake-up, the scale sequence depends on `pvcRetentionPolicy`. Under `Retain`, `etcd-druid` scales directly to the current value of `spec.replicas`; under `Delete`, it scales to 1 first (to allow snapshot restore) and then to `spec.replicas`. If `spec.replicas` was changed while hibernated — for example from 3 to 5 — the cluster wakes up to 5 members.

Continuing the 3→5 example — for `pvcRetentionPolicy: Retain`: only the original 3 PVCs exist. Pods 0–2 reuse them and restart from local disk; the two additional members (pods 3–4) get fresh PVCs provisioned by the StatefulSet controller and restore from the last full snapshot via the backup-restore sidecar, joining the quorate cluster as it scales out.

For `pvcRetentionPolicy: Delete`: all members find empty data dirs and restore from the last full snapshot.

#### No backup store configured

If `spec.backup.store` is not configured, `fullSnapshot.policy: BestEffort` or `Required` is invalid — there is nowhere to write the snapshot. Use `fullSnapshot.policy: None` for clusters with no backup store.

## Metrics

The following metrics will be introduced, following the convention of the existing compaction metrics (namespace `etcddruid`, subsystem `hibernation`, label `etcd_namespace`):

- `etcddruid_hibernation_state`
  Gauge — the current hibernation state of the cluster, so operators can see across a landscape how many clusters are hibernated, awake, or mid-transition.
  Labels:
  - `etcd_namespace` — namespace of the target `Etcd` resource.
  - `state` — one of `awake`, `inProgress`, `blocked`, `hibernated`, mirroring the `Hibernated` condition reasons. The value is `1` for the current state and `0` for the others.

- `etcddruid_hibernation_duration_seconds`
  Histogram — wall-clock time taken to complete a hibernation or wake-up, measured from the first reconcile of the intent to the terminal state (`True / Hibernated` for hibernation, `False / Awake` for wake-up). Surfaces clusters taking abnormally long to hibernate or wake up.
  Labels:
  - `etcd_namespace` — namespace of the target `Etcd` resource.
  - `direction` — one of `hibernate`, `wakeup`.

## Alternatives

### An `acceptDataLoss` flag to permit volume deletion without a snapshot

An earlier design added an `acceptDataLoss` boolean to `HibernationPolicy` that
would allow `pvcRetentionPolicy: Delete` to proceed without a guaranteed full
snapshot. This was rejected for two reasons:

- It conflated two concerns that the `fullSnapshot.policy` enum already
  expresses. `BestEffort` already permits proceeding when a snapshot attempt
  fails, so `acceptDataLoss: false` combined with `fullSnapshot.policy: BestEffort`
  was contradictory, and the field's interaction with the policy enum produced an
  unclean API with overlapping meanings.
- The safety concern it tried to address is better handled structurally. Rather
  than a flag that relaxes the guarantee, the accepted design makes
  `pvcRetentionPolicy: Delete` valid only with `fullSnapshot.policy: Required`, so
  volumes are never deleted without a guaranteed snapshot to restore from. There
  is no relaxation flag to misconfigure.

The risk tolerance an operator wants is therefore expressed entirely through
`fullSnapshot.policy` (`None`, `BestEffort`, `Required`) in combination with
`pvcRetentionPolicy`, as described in [Valid policy combinations and validation](#valid-policy-combinations-and-validation).

### An `ephemeral` cluster flag to allow data loss on hibernation

A related alternative considered an `ephemeral` field on the `Etcd` resource,
marking clusters whose data is not of lasting value (for example a
Gardener etcd-events cluster, which has no backup store configured). The flag
would have re-enabled the `Delete + None` and `Delete + BestEffort` combinations
for such clusters, letting them reclaim both compute and storage without a
backup.

This was rejected because it reintroduces the data-loss combinations that the
policy matrix deliberately forbids, and because the underlying use case is not
hibernation. Hibernation is defined as preserving the cluster's state so it can
be restored on wake-up; a cluster whose data is intentionally discarded is not
being hibernated and woken, it is being destroyed and rebuilt. That intent is
expressed directly by the existing resource lifecycle: the consumer deletes the
`Etcd` resource — which tears down the cluster and its volumes — and creates a
new `Etcd` resource when the cluster is needed again, starting from an empty
database. This is clearer than modelling the same outcome as a hibernation policy
that happens to discard all data, and it keeps the hibernation API's guarantee
unconditional: a hibernated cluster can always be woken with its data intact.

## References

- [etcd-druid issue #922 — Hibernation support](https://github.com/gardener/etcd-druid/issues/922)
- [etcd-druid issue #887 — Support Ephemeral Storage](https://github.com/gardener/etcd-druid/issues/887)
