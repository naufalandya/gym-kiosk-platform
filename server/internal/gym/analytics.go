package gym

import (
	"context"
	"sort"
	"time"
)

type AnalyticsRevenuePoint struct {
	Month     string `json:"month"`
	AmountIDR int64  `json:"amountIdr"`
}

type AnalyticsVisitPoint struct {
	Date  string `json:"date"`
	Count int    `json:"count"`
}

type BranchComparison struct {
	BranchID            string `json:"branchId"`
	BranchName          string `json:"branchName"`
	ActiveMembers       int    `json:"activeMembers"`
	VisitsToday         int    `json:"visitsToday"`
	RevenueThisMonthIDR int64  `json:"revenueThisMonthIdr"`
}

type AnalyticsSummary struct {
	Scope       string    `json:"scope"`
	GeneratedAt time.Time `json:"generatedAt"`

	TotalMembers  int `json:"totalMembers"`
	ActiveMembers int `json:"activeMembers"`
	PendingCash   int `json:"pendingCash"`
	FrozenMembers int `json:"frozenMembers"`
	ExpiringSoon  int `json:"expiringSoon"`

	RetentionRate float64        `json:"retentionRate"`
	ChurnRate     float64        `json:"churnRate"`
	AtRisk        int            `json:"atRisk"`
	RiskBreakdown map[string]int `json:"riskBreakdown"`

	RevenueThisMonthIDR int64                   `json:"revenueThisMonthIdr"`
	RevenueLastMonthIDR int64                   `json:"revenueLastMonthIdr"`
	RevenueTrend        []AnalyticsRevenuePoint `json:"revenueTrend"`

	VisitsToday         int                   `json:"visitsToday"`
	UniqueVisitorsToday int                   `json:"uniqueVisitorsToday"`
	VisitsTrend         []AnalyticsVisitPoint `json:"visitsTrend"`

	Branches []BranchComparison `json:"branches"`
}

// Analytics builds a cross-cutting operational summary for a branch (or all
// accessible branches when branchID is empty), covering membership health,
// retention/churn, revenue from confirmed cash, and attendance. It reuses the
// existing read paths and respects the actor's branch scope.
func (s *Service) Analytics(ctx context.Context, actor Actor, branchID string) (AnalyticsSummary, error) {
	if !actor.Authenticated {
		return AnalyticsSummary{}, ErrUnauthenticated
	}
	if branchID != "" && !canAccessBranch(actor, branchID) {
		return AnalyticsSummary{}, ErrForbidden
	}
	now := s.now().UTC()
	today := now.Format("2006-01-02")

	members, err := s.store.ListMembers(ctx)
	if err != nil {
		return AnalyticsSummary{}, err
	}
	branches, err := s.store.ListBranches(ctx)
	if err != nil {
		return AnalyticsSummary{}, err
	}
	visits, err := s.store.ListVisits(ctx, branchID, "", 0)
	if err != nil {
		return AnalyticsSummary{}, err
	}

	inScope := func(branch string) bool {
		if !canAccessBranch(actor, branch) {
			return false
		}
		return branchID == "" || branch == branchID
	}

	summary := AnalyticsSummary{Scope: branchID, GeneratedAt: now, RiskBreakdown: map[string]int{}}
	perBranch := map[string]*BranchComparison{}
	thisMonth := now.Format("2006-01")
	lastMonth := now.AddDate(0, -1, 0).Format("2006-01")
	revenueByMonth := map[string]int64{}

	var retained, lapsed int
	for _, member := range members {
		if !inScope(member.HomeBranchID) {
			continue
		}
		member = decorateMember(member, now)
		summary.TotalMembers++
		summary.RiskBreakdown[member.RetentionRisk]++
		if member.RetentionRisk == "HIGH" {
			summary.AtRisk++
		}
		bc := branchCompare(perBranch, member.HomeBranchID)
		switch member.Membership.Status {
		case MembershipActive:
			summary.ActiveMembers++
			retained++
			bc.ActiveMembers++
			if !member.Membership.ExpiresOn.After(now.AddDate(0, 0, 30)) {
				summary.ExpiringSoon++
			}
		case MembershipPendingCash:
			summary.PendingCash++
		case MembershipFrozen:
			summary.FrozenMembers++
			retained++
		case MembershipExpired, MembershipCancelled:
			lapsed++
		}

		confirmations, err := s.store.ListCashConfirmationsByMember(ctx, member.ID)
		if err != nil {
			return AnalyticsSummary{}, err
		}
		for _, cash := range confirmations {
			if cash.ReversedAt != nil {
				continue
			}
			month := cash.ReceivedAt.UTC().Format("2006-01")
			revenueByMonth[month] += cash.AmountIDR
			if month == thisMonth {
				bc.RevenueThisMonthIDR += cash.AmountIDR
			}
		}
	}

	if total := retained + lapsed; total > 0 {
		summary.RetentionRate = round1(float64(retained) / float64(total) * 100)
		summary.ChurnRate = round1(float64(lapsed) / float64(total) * 100)
	}
	summary.RevenueThisMonthIDR = revenueByMonth[thisMonth]
	summary.RevenueLastMonthIDR = revenueByMonth[lastMonth]
	summary.RevenueTrend = revenueTrend(revenueByMonth, now, 6)

	visitsByDay := map[string]int{}
	uniqueToday := map[string]bool{}
	for _, visit := range visits {
		if visit.Status != "VALID" || !inScope(visit.BranchID) {
			continue
		}
		day := visit.CheckInAt.UTC().Format("2006-01-02")
		visitsByDay[day]++
		if day == today {
			summary.VisitsToday++
			uniqueToday[visit.MemberID] = true
			branchCompare(perBranch, visit.BranchID).VisitsToday++
		}
	}
	summary.UniqueVisitorsToday = len(uniqueToday)
	summary.VisitsTrend = visitTrend(visitsByDay, now, 14)

	if branchID == "" {
		for _, branch := range branches {
			if !canAccessBranch(actor, branch.ID) {
				continue
			}
			bc := branchCompare(perBranch, branch.ID)
			bc.BranchName = branch.Name
			summary.Branches = append(summary.Branches, *bc)
		}
		sort.Slice(summary.Branches, func(i, j int) bool { return summary.Branches[i].BranchName < summary.Branches[j].BranchName })
	}
	return summary, nil
}

func branchCompare(m map[string]*BranchComparison, branchID string) *BranchComparison {
	if bc, ok := m[branchID]; ok {
		return bc
	}
	bc := &BranchComparison{BranchID: branchID, BranchName: branchID}
	m[branchID] = bc
	return bc
}

func revenueTrend(byMonth map[string]int64, now time.Time, months int) []AnalyticsRevenuePoint {
	out := make([]AnalyticsRevenuePoint, 0, months)
	for i := months - 1; i >= 0; i-- {
		key := now.AddDate(0, -i, 0).Format("2006-01")
		out = append(out, AnalyticsRevenuePoint{Month: key, AmountIDR: byMonth[key]})
	}
	return out
}

func visitTrend(byDay map[string]int, now time.Time, days int) []AnalyticsVisitPoint {
	out := make([]AnalyticsVisitPoint, 0, days)
	for i := days - 1; i >= 0; i-- {
		key := now.AddDate(0, 0, -i).Format("2006-01-02")
		out = append(out, AnalyticsVisitPoint{Date: key, Count: byDay[key]})
	}
	return out
}

func round1(v float64) float64 {
	return float64(int64(v*10+0.5)) / 10
}
