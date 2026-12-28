// SPDX-FileCopyrightText: Contributors to the Gardener project
//
// SPDX-License-Identifier: Apache-2.0

package etcd

import (
	"testing"

	. "github.com/onsi/gomega"
)

func TestCanRemoveMemberWithoutLosingQuorum(t *testing.T) {
	tests := []struct {
		name        string
		members     []Member
		candidateID uint64
		want        bool
		wantErr     bool
	}{
		{
			name: "learner candidate is always removable, even if voters are unhealthy",
			members: []Member{
				healthyVoter(1, "e-0"),
				{ID: 2, Name: "e-1", Role: MemberRoleMember, Health: MemberHealthUnhealthy},
				{ID: 3, Name: "e-2", Role: MemberRoleMember, Health: MemberHealthUnknown},
				{ID: 9, Name: "e-3", Role: MemberRoleLearner, Health: MemberHealthHealthy},
			},
			candidateID: 9,
			want:        true,
		},
		{
			name: "3 target + 3 source voters, two source members Unhealthy, remove a healthy source -> 3 of 5 healthy, quorum 3, safe",
			members: []Member{
				{ID: 1, Name: "t-0", Role: MemberRoleLeader, Health: MemberHealthHealthy},
				healthyVoter(2, "t-1"), healthyVoter(3, "t-2"), healthyVoter(4, "s-0"),
				{ID: 5, Name: "s-1", Role: MemberRoleMember, Health: MemberHealthUnhealthy},
				{ID: 6, Name: "s-2", Role: MemberRoleMember, Health: MemberHealthUnhealthy},
			},
			candidateID: 4,
			want:        true,
		},
		{
			name: "5 voters all healthy, remove one voter -> 4 remain healthy, quorum 3, safe",
			members: []Member{
				{ID: 1, Name: "e-0", Role: MemberRoleLeader, Health: MemberHealthHealthy},
				healthyVoter(2, "e-1"), healthyVoter(3, "e-2"), healthyVoter(4, "e-3"), healthyVoter(5, "e-4"),
			},
			candidateID: 5,
			want:        true,
		},
		{
			name: "7 voters all healthy -> 6 remain, quorum 4, safe",
			members: []Member{
				{ID: 1, Name: "e-0", Role: MemberRoleLeader, Health: MemberHealthHealthy},
				healthyVoter(2, "e-1"), healthyVoter(3, "e-2"), healthyVoter(4, "e-3"),
				healthyVoter(5, "e-4"), healthyVoter(6, "e-5"), healthyVoter(7, "e-6"),
			},
			candidateID: 7,
			want:        true,
		},
		{
			name: "3 voters all healthy, remove one -> 2 remain healthy, quorum 2, safe",
			members: []Member{
				{ID: 1, Name: "e-0", Role: MemberRoleLeader, Health: MemberHealthHealthy},
				healthyVoter(2, "e-1"), healthyVoter(3, "e-2"),
			},
			candidateID: 3,
			want:        true,
		},
		{
			name: "3 voters, one surviving voter Unknown -> blocked (fail-closed)",
			members: []Member{
				{ID: 1, Name: "e-0", Role: MemberRoleLeader, Health: MemberHealthHealthy},
				healthyVoter(2, "e-1"),
				{ID: 3, Name: "e-2", Role: MemberRoleMember, Health: MemberHealthUnknown},
			},
			candidateID: 2, // survivors {1 healthy, 3 unknown} -> 1 of 2 healthy, quorum 2 -> blocked
			want:        false,
		},
		{
			name: "3 voters, remove the Unknown member itself while others healthy -> allowed",
			members: []Member{
				{ID: 1, Name: "e-0", Role: MemberRoleLeader, Health: MemberHealthHealthy},
				healthyVoter(2, "e-1"),
				{ID: 3, Name: "e-2", Role: MemberRoleMember, Health: MemberHealthUnknown},
			},
			candidateID: 3, // survivors {1,2} both healthy -> quorum 2 -> safe
			want:        true,
		},
		{
			name: "current quorum already unhealthy (only 1 of 3 healthy) -> no removal is safe",
			members: []Member{
				{ID: 1, Name: "e-0", Role: MemberRoleLeader, Health: MemberHealthHealthy},
				{ID: 2, Name: "e-1", Role: MemberRoleMember, Health: MemberHealthUnhealthy},
				{ID: 3, Name: "e-2", Role: MemberRoleMember, Health: MemberHealthUnknown},
			},
			candidateID: 1,
			want:        false,
		},
		{
			name: "5 voters, one Unhealthy, remove a healthy voter -> 3 of 4 survivors healthy, quorum 3, safe",
			members: []Member{
				{ID: 1, Name: "e-0", Role: MemberRoleLeader, Health: MemberHealthHealthy},
				healthyVoter(2, "e-1"), healthyVoter(3, "e-2"), healthyVoter(4, "e-3"),
				{ID: 5, Name: "e-4", Role: MemberRoleMember, Health: MemberHealthUnhealthy},
			},
			candidateID: 4,
			want:        true,
		},
		{
			name: "5 voters, two Unhealthy, remove a healthy voter -> 2 of 4 survivors healthy, quorum 3, blocked",
			members: []Member{
				{ID: 1, Name: "e-0", Role: MemberRoleLeader, Health: MemberHealthHealthy},
				healthyVoter(2, "e-1"), healthyVoter(3, "e-2"),
				{ID: 4, Name: "e-3", Role: MemberRoleMember, Health: MemberHealthUnhealthy},
				{ID: 5, Name: "e-4", Role: MemberRoleMember, Health: MemberHealthUnhealthy},
			},
			candidateID: 3,
			want:        false,
		},
		{
			name: "removing the last voter is unsafe",
			members: []Member{
				{ID: 1, Name: "e-0", Role: MemberRoleLeader, Health: MemberHealthHealthy},
			},
			candidateID: 1,
			want:        false,
		},
		{
			name: "unknown candidate ID -> error, not a quorum verdict",
			members: []Member{
				{ID: 1, Name: "e-0", Role: MemberRoleLeader, Health: MemberHealthHealthy},
				healthyVoter(2, "e-1"), healthyVoter(3, "e-2"),
			},
			candidateID: 99,
			want:        false,
			wantErr:     true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g := NewWithT(t)
			got, err := CanRemoveMemberWithoutLosingQuorum(tc.members, tc.candidateID)
			if tc.wantErr {
				g.Expect(err).To(HaveOccurred())
			} else {
				g.Expect(err).ToNot(HaveOccurred())
			}
			g.Expect(got).To(Equal(tc.want))
		})
	}
}

func TestCanRestartMemberWithoutLosingQuorum(t *testing.T) {
	tests := []struct {
		name        string
		members     []Member
		candidateID uint64
		want        bool
		wantErr     bool
	}{
		{
			name: "learner candidate is always restartable, even if voters are unhealthy",
			members: []Member{
				healthyVoter(1, "e-0"),
				{ID: 2, Name: "e-1", Role: MemberRoleMember, Health: MemberHealthUnhealthy},
				{ID: 3, Name: "e-2", Role: MemberRoleMember, Health: MemberHealthUnknown},
				{ID: 9, Name: "e-3", Role: MemberRoleLearner, Health: MemberHealthHealthy},
			},
			candidateID: 9,
			want:        true,
		},
		{
			name: "2 voters all healthy, restart one -> 1 of 2 healthy, quorum 2, blocked",
			members: []Member{
				{ID: 1, Name: "e-0", Role: MemberRoleLeader, Health: MemberHealthHealthy},
				healthyVoter(2, "e-1"),
			},
			candidateID: 2,
			want:        false,
		},
		{
			name: "3 voters all healthy, restart one -> 2 of 3 healthy, quorum 2, safe",
			members: []Member{
				{ID: 1, Name: "e-0", Role: MemberRoleLeader, Health: MemberHealthHealthy},
				healthyVoter(2, "e-1"), healthyVoter(3, "e-2"),
			},
			candidateID: 3,
			want:        true,
		},
		{
			name: "3 voters, one Unknown, restart a healthy voter -> 1 of 3 healthy, quorum 2, blocked",
			members: []Member{
				{ID: 1, Name: "e-0", Role: MemberRoleLeader, Health: MemberHealthHealthy},
				healthyVoter(2, "e-1"),
				{ID: 3, Name: "e-2", Role: MemberRoleMember, Health: MemberHealthUnknown},
			},
			candidateID: 2,
			want:        false,
		},
		{
			name: "3 voters, restart the Unknown member itself while others healthy -> 2 of 3 healthy, safe",
			members: []Member{
				{ID: 1, Name: "e-0", Role: MemberRoleLeader, Health: MemberHealthHealthy},
				healthyVoter(2, "e-1"),
				{ID: 3, Name: "e-2", Role: MemberRoleMember, Health: MemberHealthUnknown},
			},
			candidateID: 3,
			want:        true,
		},
		{
			name: "3 voters, only 1 healthy -> no restart is safe",
			members: []Member{
				{ID: 1, Name: "e-0", Role: MemberRoleLeader, Health: MemberHealthHealthy},
				{ID: 2, Name: "e-1", Role: MemberRoleMember, Health: MemberHealthUnhealthy},
				{ID: 3, Name: "e-2", Role: MemberRoleMember, Health: MemberHealthUnknown},
			},
			candidateID: 1,
			want:        false,
		},
		{
			name: "4 voters all healthy, restart one -> 3 of 4 healthy, quorum 3, safe",
			members: []Member{
				{ID: 1, Name: "e-0", Role: MemberRoleLeader, Health: MemberHealthHealthy},
				healthyVoter(2, "e-1"), healthyVoter(3, "e-2"), healthyVoter(4, "e-3"),
			},
			candidateID: 3,
			want:        true,
		},
		{
			name: "4 voters, one Unknown, restart a healthy voter -> 2 of 4 healthy, quorum 3, blocked",
			members: []Member{
				{ID: 1, Name: "e-0", Role: MemberRoleLeader, Health: MemberHealthHealthy},
				healthyVoter(2, "e-1"), healthyVoter(3, "e-2"),
				{ID: 4, Name: "e-3", Role: MemberRoleMember, Health: MemberHealthUnknown},
			},
			candidateID: 3,
			want:        false,
		},
		{
			name: "4 voters, restart the Unhealthy member itself -> 3 of 4 healthy, quorum 3, safe",
			members: []Member{
				{ID: 1, Name: "e-0", Role: MemberRoleLeader, Health: MemberHealthHealthy},
				healthyVoter(2, "e-1"), healthyVoter(3, "e-2"),
				{ID: 4, Name: "e-3", Role: MemberRoleMember, Health: MemberHealthUnhealthy},
			},
			candidateID: 4,
			want:        true,
		},
		{
			name: "5 voters, one Unhealthy, restart a healthy voter -> 3 of 5 healthy, quorum 3, safe",
			members: []Member{
				{ID: 1, Name: "e-0", Role: MemberRoleLeader, Health: MemberHealthHealthy},
				healthyVoter(2, "e-1"), healthyVoter(3, "e-2"), healthyVoter(4, "e-3"),
				{ID: 5, Name: "e-4", Role: MemberRoleMember, Health: MemberHealthUnhealthy},
			},
			candidateID: 4,
			want:        true,
		},
		{
			name: "5 voters, two Unhealthy, restart a healthy voter -> 2 of 5 healthy, quorum 3, blocked",
			members: []Member{
				{ID: 1, Name: "e-0", Role: MemberRoleLeader, Health: MemberHealthHealthy},
				healthyVoter(2, "e-1"), healthyVoter(3, "e-2"),
				{ID: 4, Name: "e-3", Role: MemberRoleMember, Health: MemberHealthUnhealthy},
				{ID: 5, Name: "e-4", Role: MemberRoleMember, Health: MemberHealthUnhealthy},
			},
			candidateID: 3,
			want:        false,
		},
		{
			name: "restarting the only voter is unsafe",
			members: []Member{
				{ID: 1, Name: "e-0", Role: MemberRoleLeader, Health: MemberHealthHealthy},
			},
			candidateID: 1,
			want:        false,
		},
		{
			name: "unknown candidate ID -> error, not a quorum verdict",
			members: []Member{
				{ID: 1, Name: "e-0", Role: MemberRoleLeader, Health: MemberHealthHealthy},
				healthyVoter(2, "e-1"), healthyVoter(3, "e-2"),
			},
			candidateID: 99,
			want:        false,
			wantErr:     true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g := NewWithT(t)
			got, err := CanRestartMemberWithoutLosingQuorum(tc.members, tc.candidateID)
			if tc.wantErr {
				g.Expect(err).To(HaveOccurred())
			} else {
				g.Expect(err).ToNot(HaveOccurred())
			}
			g.Expect(got).To(Equal(tc.want))
		})
	}
}
