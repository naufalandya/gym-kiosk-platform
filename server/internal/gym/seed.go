package gym

import (
	"fmt"
	"time"
)

func SeedDemoData(store *MemoryStore) {
	now := time.Now().UTC()
	branches, members := DemoData(now)
	for _, branch := range branches {
		store.AddBranch(branch)
	}
	for _, member := range members {
		store.AddMember(member)
	}
	store.AddDevice(Device{ID: "device-jks-kiosk-01", BranchID: "branch-jkt-selatan", Name: "Kiosk Jakarta Selatan 01", TokenHash: HashDeviceToken("gymops-kiosk-demo-token"), Active: true, AppVersion: 1, MinimumAppVersion: 1, ScannerStatus: "READY", CreatedAt: now})
	store.AddDevice(Device{ID: "device-bks-kiosk-01", BranchID: "branch-bekasi", Name: "Kiosk Bekasi Barat 01", TokenHash: HashDeviceToken("gymops-kiosk-demo-token"), Active: true, AppVersion: 1, MinimumAppVersion: 1, ScannerStatus: "READY", CreatedAt: now})
	store.AddDevice(Device{ID: "device-bdg-kiosk-01", BranchID: "branch-bandung", Name: "Kiosk Bandung Dago 01", TokenHash: HashDeviceToken("gymops-kiosk-demo-token"), Active: true, AppVersion: 1, MinimumAppVersion: 1, ScannerStatus: "READY", CreatedAt: now})
	store.AddBiometricSubject(BiometricSubject{Reference: "subject-active-001", MemberID: "member-001", Active: true, CreatedAt: time.Now().UTC()})
	store.AddBiometricSubject(BiometricSubject{Reference: "subject-expired-002", MemberID: "member-005", Active: true, CreatedAt: time.Now().UTC()})
	for _, visit := range DemoVisits(now, members) {
		store.AddVisit(visit)
	}
}

func DemoData(now time.Time) ([]Branch, []Member) {
	branches := []Branch{
		{ID: "branch-jkt-selatan", Code: "JKS", Name: "Jakarta Selatan", City: "Jakarta", Timezone: "Asia/Jakarta", Status: BranchActive, Capacity: 180},
		{ID: "branch-bekasi", Code: "BKS", Name: "Bekasi Barat", City: "Bekasi", Timezone: "Asia/Jakarta", Status: BranchActive, Capacity: 140},
		{ID: "branch-bandung", Code: "BDG", Name: "Bandung Dago", City: "Bandung", Timezone: "Asia/Jakarta", Status: BranchActive, Capacity: 160},
	}
	lastVisit := now.Add(-2 * time.Hour)
	activated := now.AddDate(-1, -2, 0)
	members := []Member{
		{
			ID: "member-001", MemberNumber: "GO-001284", FullName: "Nadia Putri", PreferredName: "Nadia", Phone: "081234567890", Email: "nadia@example.test", HomeBranchID: branches[0].ID,
			Status: MemberActive, RegisteredAt: activated, FirstActivatedAt: &activated, CurrentActiveSince: &activated, LastVisitAt: &lastVisit, Visits30Days: 24, RetentionRisk: "LOW", FingerprintState: "ENROLLED",
			Membership: Membership{ID: "membership-001", PlanCode: "ALLCLUB_12M", PlanName: "All Club 12 Bulan", Status: MembershipActive, StartsOn: activated, ExpiresOn: now.AddDate(0, 8, 0), CashConfirmed: true, CashConfirmedAt: &activated},
		},
		{
			ID: "member-002", MemberNumber: "GO-002491", FullName: "Rizky Maulana", PreferredName: "Rizky", Phone: "081298765430", Email: "rizky@example.test", HomeBranchID: branches[0].ID,
			Status: MemberRegistered, RegisteredAt: now.Add(-48 * time.Hour), Visits30Days: 0, RetentionRisk: "NEW", FingerprintState: "NOT_ENROLLED",
			Membership: Membership{ID: "membership-002", PlanCode: "BASIC_1M", PlanName: "Basic 1 Bulan", Status: MembershipPendingCash, StartsOn: now, ExpiresOn: now.AddDate(0, 1, 0)},
		},
		{
			ID: "member-003", MemberNumber: "GO-003012", FullName: "Samuel Wijaya", PreferredName: "Samuel", Phone: "082112345678", Email: "samuel@example.test", HomeBranchID: branches[1].ID,
			Status: MemberActive, RegisteredAt: now.AddDate(0, -7, 0), FirstActivatedAt: ptrTime(now.AddDate(0, -7, 0)), CurrentActiveSince: ptrTime(now.AddDate(0, -7, 0)), LastVisitAt: ptrTime(now.AddDate(0, 0, -5)), Visits30Days: 7, RetentionRisk: "MEDIUM", FingerprintState: "ENROLLED",
			Membership: Membership{ID: "membership-003", PlanCode: "BASIC_12M", PlanName: "Basic 12 Bulan", Status: MembershipActive, StartsOn: now.AddDate(0, -7, 0), ExpiresOn: now.AddDate(0, 5, 0), CashConfirmed: true, CashConfirmedAt: ptrTime(now.AddDate(0, -7, 0))},
		},
		{
			ID: "member-004", MemberNumber: "GO-003845", FullName: "Ayu Lestari", PreferredName: "Ayu", Phone: "085711223344", Email: "ayu@example.test", HomeBranchID: branches[2].ID,
			Status: MemberActive, RegisteredAt: now.AddDate(-2, 0, 0), FirstActivatedAt: ptrTime(now.AddDate(-2, 0, 0)), CurrentActiveSince: ptrTime(now.AddDate(0, -3, 0)), LastVisitAt: ptrTime(now.Add(-1 * time.Hour)), Visits30Days: 28, RetentionRisk: "LOW", FingerprintState: "ENROLLED",
			Membership: Membership{ID: "membership-004", PlanCode: "ALLCLUB_12M", PlanName: "All Club 12 Bulan", Status: MembershipActive, StartsOn: now.AddDate(0, -3, 0), ExpiresOn: now.AddDate(0, 9, 0), CashConfirmed: true, CashConfirmedAt: ptrTime(now.AddDate(0, -3, 0))},
		},
		{
			ID: "member-005", MemberNumber: "GO-004201", FullName: "Dimas Pratama", PreferredName: "Dimas", Phone: "087788990011", Email: "dimas@example.test", HomeBranchID: branches[0].ID,
			Status: MemberInactive, RegisteredAt: now.AddDate(-1, -6, 0), FirstActivatedAt: ptrTime(now.AddDate(-1, -6, 0)), LastVisitAt: ptrTime(now.AddDate(0, 0, -45)), Visits30Days: 0, RetentionRisk: "HIGH", FingerprintState: "REVOKED",
			Membership: Membership{ID: "membership-005", PlanCode: "BASIC_12M", PlanName: "Basic 12 Bulan", Status: MembershipExpired, StartsOn: now.AddDate(-1, -6, 0), ExpiresOn: now.AddDate(0, -6, 0), CashConfirmed: true},
		},
	}
	return branches, members
}

// DemoVisits creates a dense but deterministic attendance history. Every row
// points at an existing demo member, that member's home branch, and a kiosk in
// the same branch so the data remains valid under foreign-key constraints.
func DemoVisits(now time.Time, members []Member) []Visit {
	type visitPattern struct {
		count   int
		first   time.Duration
		spacing time.Duration
	}
	patterns := map[string]visitPattern{
		"member-001": {count: 24, first: 2 * time.Hour, spacing: 26 * time.Hour},
		"member-003": {count: 7, first: 5 * 24 * time.Hour, spacing: 72 * time.Hour},
		"member-004": {count: 28, first: time.Hour, spacing: 22 * time.Hour},
		"member-005": {count: 12, first: 45 * 24 * time.Hour, spacing: 4 * 24 * time.Hour},
	}
	devices := map[string]string{
		"branch-jkt-selatan": "device-jks-kiosk-01",
		"branch-bekasi":      "device-bks-kiosk-01",
		"branch-bandung":     "device-bdg-kiosk-01",
	}
	visits := make([]Visit, 0, 71)
	for _, member := range members {
		pattern, ok := patterns[member.ID]
		if !ok {
			continue
		}
		for index := 0; index < pattern.count; index++ {
			id := member.ID + "-" + fmt.Sprintf("%03d", index+1)
			source := "BIOMETRIC"
			if index%9 == 8 {
				source = "FALLBACK_CODE"
			}
			visits = append(visits, Visit{
				ID: "demo-visit-" + id, MemberID: member.ID, MemberName: member.FullName,
				MemberNumber: member.MemberNumber, BranchID: member.HomeBranchID,
				DeviceID: devices[member.HomeBranchID], EventID: "demo-event-" + id,
				CheckInAt: now.Add(-pattern.first - time.Duration(index)*pattern.spacing),
				Source:    source, Status: "VALID",
			})
		}
	}
	return visits
}

func ptrTime(value time.Time) *time.Time { return &value }

// DefaultDocuments is the initial consent/waiver catalog seeded at startup.
func DefaultDocuments() []Document {
	return []Document{
		{Code: "terms", Title: "Ketentuan Keanggotaan", Category: "membership", Required: true, Body: "Ketentuan keanggotaan gym: hak, kewajiban, jam operasional, dan tata tertib fasilitas."},
		{Code: "waiver", Title: "Pernyataan Risiko dan Waiver", Category: "safety", Required: true, Body: "Member menyatakan sehat untuk berolahraga dan memahami risiko cedera selama menggunakan fasilitas."},
		{Code: "biometric-consent", Title: "Consent Pemrosesan Fingerprint", Category: "biometric", Required: false, Body: "Persetujuan pemrosesan template fingerprint untuk identifikasi dan attendance. Raw image tidak disimpan. Consent dapat dicabut dengan metode akses alternatif."},
	}
}

// DefaultPTPackages is the initial personal-training catalog seeded at startup.
func DefaultPTPackages() []PTPackage {
	return []PTPackage{
		{Code: "PT_5", Name: "PT 5 Sesi", Sessions: 5, PriceIDR: 1_500_000, Active: true},
		{Code: "PT_10", Name: "PT 10 Sesi", Sessions: 10, PriceIDR: 2_800_000, Active: true},
		{Code: "PT_20", Name: "PT 20 Sesi", Sessions: 20, PriceIDR: 5_000_000, Active: true},
	}
}

// DefaultPlans is the initial membership catalog seeded at startup.
func DefaultPlans() []Plan {
	return []Plan{
		{Code: "BASIC_1M", Name: "Basic 1 Bulan", DurationDays: 30, PriceIDR: 350_000, Active: true},
		{Code: "BASIC_12M", Name: "Basic 12 Bulan", DurationDays: 365, PriceIDR: 3_000_000, Active: true},
		{Code: "ALLCLUB_12M", Name: "All Club 12 Bulan", DurationDays: 365, PriceIDR: 4_800_000, Active: true},
	}
}
