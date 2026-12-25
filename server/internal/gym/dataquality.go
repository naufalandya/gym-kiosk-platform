package gym

import (
	"context"
	"time"
)

type DataQualityIssue struct {
	Code            string   `json:"code"`
	Label           string   `json:"label"`
	Severity        string   `json:"severity"`
	Count           int      `json:"count"`
	SampleMemberIDs []string `json:"sampleMemberIds,omitempty"`
}

type DataQualityReport struct {
	GeneratedAt time.Time          `json:"generatedAt"`
	Scope       string             `json:"scope"`
	Members     int                `json:"members"`
	Issues      []DataQualityIssue `json:"issues"`
}

// DataQuality scans in-scope members for actionable data issues.
func (s *Service) DataQuality(ctx context.Context, actor Actor, branchID string) (DataQualityReport, error) {
	if !actor.Authenticated {
		return DataQualityReport{}, ErrUnauthenticated
	}
	if !canApprove(actor) {
		return DataQualityReport{}, ErrForbidden
	}
	if branchID != "" && !canAccessBranch(actor, branchID) {
		return DataQualityReport{}, ErrForbidden
	}
	now := s.now().UTC()
	members, err := s.store.ListMembers(ctx)
	if err != nil {
		return DataQualityReport{}, err
	}
	docs, err := s.store.ListDocuments(ctx)
	if err != nil {
		return DataQualityReport{}, err
	}
	requiredDocs := make([]Document, 0)
	for _, doc := range docs {
		if doc.Active && doc.Required {
			requiredDocs = append(requiredDocs, doc)
		}
	}

	buckets := map[string]*DataQualityIssue{
		"no-email":          {Code: "no-email", Label: "Member tanpa email", Severity: "INFO"},
		"expiring-soon":     {Code: "expiring-soon", Label: "Membership aktif berakhir dalam 7 hari", Severity: "WARN"},
		"in-grace":          {Code: "in-grace", Label: "Membership dalam masa tenggang", Severity: "WARN"},
		"pending-cash-stale": {Code: "pending-cash-stale", Label: "Menunggu cash lebih dari 3 hari", Severity: "WARN"},
		"cash-no-receipt":   {Code: "cash-no-receipt", Label: "Konfirmasi cash tanpa nomor kuitansi", Severity: "INFO"},
		"consent-outstanding": {Code: "consent-outstanding", Label: "Consent wajib belum lengkap", Severity: "WARN"},
	}
	add := func(code, memberID string) {
		b := buckets[code]
		b.Count++
		if len(b.SampleMemberIDs) < 10 {
			b.SampleMemberIDs = append(b.SampleMemberIDs, memberID)
		}
	}

	scanned := 0
	for _, member := range members {
		if !canAccessBranch(actor, member.HomeBranchID) {
			continue
		}
		if branchID != "" && member.HomeBranchID != branchID {
			continue
		}
		scanned++
		member = decorateMember(member, now)
		if member.Email == "" {
			add("no-email", member.ID)
		}
		if member.Membership.Status == MembershipActive && !member.Membership.ExpiresOn.After(now.AddDate(0, 0, 7)) {
			add("expiring-soon", member.ID)
		}
		if member.Membership.Status == MembershipExpired && member.Membership.InGrace {
			add("in-grace", member.ID)
		}
		if member.Membership.Status == MembershipPendingCash && member.RegisteredAt.Before(now.AddDate(0, 0, -3)) {
			add("pending-cash-stale", member.ID)
		}
		confirmations, err := s.store.ListCashConfirmationsByMember(ctx, member.ID)
		if err != nil {
			return DataQualityReport{}, err
		}
		for _, cash := range confirmations {
			if cash.ReversedAt == nil && cash.ReceiptNumber == "" {
				add("cash-no-receipt", member.ID)
				break
			}
		}
		if len(requiredDocs) > 0 {
			consents, err := s.store.ListConsentsByMember(ctx, member.ID)
			if err != nil {
				return DataQualityReport{}, err
			}
			best := make(map[string]int)
			for _, c := range consents {
				if c.DocumentVersion > best[c.DocumentCode] {
					best[c.DocumentCode] = c.DocumentVersion
				}
			}
			for _, doc := range requiredDocs {
				if best[doc.Code] < doc.Version {
					add("consent-outstanding", member.ID)
					break
				}
			}
		}
	}

	order := []string{"expiring-soon", "in-grace", "pending-cash-stale", "consent-outstanding", "cash-no-receipt", "no-email"}
	issues := make([]DataQualityIssue, 0, len(order))
	for _, code := range order {
		issues = append(issues, *buckets[code])
	}
	return DataQualityReport{GeneratedAt: now, Scope: branchID, Members: scanned, Issues: issues}, nil
}
