#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 SAP SE or an SAP affiliate company and Gardener contributors
#
# SPDX-License-Identifier: Apache-2.0

# Wraps ci-e2e-kind.sh to deploy etcd-druid with the QuorumAwareUpdates feature gate enabled
# and run the OnDelete e2e tests, which are skipped when the gate is off.
# Some of these tests cordon the kind node and scale etcd-druid down, so by default only the
# controller package is run to keep other e2e packages from running alongside them.

set -o errexit
set -o nounset
set -o pipefail

export QUORUM_AWARE_UPDATES_WITH_ONDELETE=true
export TEST_PATH="${TEST_PATH:-controller}"
export GO_TEST_ARGS="${GO_TEST_ARGS:--run TestOnDelete}"
exec "$(dirname "$0")/ci-e2e-kind.sh" "$@"
