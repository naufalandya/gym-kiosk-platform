package gym

import (
	"context"
	"strconv"
	"time"
)

// ExportDataset returns a CSV header and rows for a dataset, scoped to the
// actor's branch access. Supported datasets: members, cash, visits.
func (s *Service) ExportDataset(ctx context.Context, actor Actor, dataset, branchID string) ([]string, [][]string, error) {
	if !actor.Authenticated {
		return nil, nil, ErrUnauthenticated
	}
	if !canApprove(actor) {
		return nil, nil, ErrForbidden
	}
	if branchID != "" && !canAccessBranch(actor, branchID) {
		return nil, nil, ErrForbidden
	}
	now := s.now().UTC()
	inScope := func(branch string) bool {
		if !canAccessBranch(actor, branch) {
			return false
		}
		return branchID == "" || branch == branchID
	}

	switch dataset {
	case "members":
		members, err := s.store.ListMembers(ctx)
		if err != nil {
			return nil, nil, err
		}
		header := []string{"member_number", "full_name", "phone", "email", "home_branch_id", "status", "membership_status", "plan_code", "plan_name", "starts_on", "expires_on"}
		rows := make([][]string, 0)
		for _, m := range members {
			if !inScope(m.HomeBranchID) {
				continue
			}
			m = decorateMember(m, now)
			rows = append(rows, []string{
				m.MemberNumber, m.FullName, m.Phone, m.Email, m.HomeBranchID, string(m.Status),
				string(m.Membership.Status), m.Membership.PlanCode, m.Membership.PlanName,
				m.Membership.StartsOn.Format(time.RFC3339), m.Membership.ExpiresOn.Format(time.RFC3339),
			})
		}
		return header, rows, nil

	case "cash":
		members, err := s.store.ListMembers(ctx)
		if err != nil {
			return nil, nil, err
		}
		header := []string{"id", "member_id", "branch_id", "amount_idr", "receipt_number", "received_at", "recorded_at", "reversed"}
		rows := make([][]string, 0)
		for _, m := range members {
			if !inScope(m.HomeBranchID) {
				continue
			}
			confirmations, err := s.store.ListCashConfirmationsByMember(ctx, m.ID)
			if err != nil {
				return nil, nil, err
			}
			for _, c := range confirmations {
				rows = append(rows, []string{
					c.ID, c.MemberID, c.BranchID, strconv.FormatInt(c.AmountIDR, 10), c.ReceiptNumber,
					c.ReceivedAt.Format(time.RFC3339), c.RecordedAt.Format(time.RFC3339),
					strconv.FormatBool(c.ReversedAt != nil),
				})
			}
		}
		return header, rows, nil

	case "visits":
		visits, err := s.store.ListVisits(ctx, branchID, "", 0)
		if err != nil {
			return nil, nil, err
		}
		header := []string{"id", "member_id", "branch_id", "check_in_at", "status", "source"}
		rows := make([][]string, 0)
		for _, v := range visits {
			if !inScope(v.BranchID) {
				continue
			}
			rows = append(rows, []string{v.ID, v.MemberID, v.BranchID, v.CheckInAt.Format(time.RFC3339), v.Status, v.Source})
		}
		return header, rows, nil

	default:
		return nil, nil, ErrInvalidInput
	}
}
