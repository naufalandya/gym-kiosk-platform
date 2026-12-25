package gym

import (
	"context"
	"sort"
	"strings"
	"sync"
	"time"
)

type Store interface {
	ListBranches(context.Context) ([]Branch, error)
	GetBranch(context.Context, string) (Branch, error)
	SaveBranch(context.Context, Branch) error
	ListMembers(context.Context) ([]Member, error)
	GetMember(context.Context, string) (Member, error)
	SaveMember(context.Context, Member) error
	SaveMemberWithAudit(context.Context, Member, AuditEvent) error
	GetCashConfirmationByKey(context.Context, string) (CashConfirmation, bool, error)
	GetCashConfirmationByID(context.Context, string) (CashConfirmation, error)
	ListCashConfirmationsByMember(context.Context, string) ([]CashConfirmation, error)
	ListAuditEventsBySubject(context.Context, string) ([]AuditEvent, error)
	SaveCashConfirmation(context.Context, CashConfirmation, Member, AuditEvent) error
	CreateApprovalRequest(context.Context, ApprovalRequest) error
	GetApprovalRequest(context.Context, string) (ApprovalRequest, error)
	ListApprovalRequests(context.Context) ([]ApprovalRequest, error)
	UpdateApprovalRequest(context.Context, ApprovalRequest) error
	ApplyCashReversal(context.Context, ApprovalRequest, CashConfirmation, AuditEvent) error
	ListPlans(context.Context) ([]Plan, error)
	GetPlan(context.Context, string) (Plan, error)
	SavePlan(context.Context, Plan) error
	ListDocuments(context.Context) ([]Document, error)
	GetLatestDocument(context.Context, string) (Document, bool, error)
	PutDocumentVersion(context.Context, Document) error
	CreateShift(context.Context, Shift) error
	GetShift(context.Context, string) (Shift, error)
	ListShifts(context.Context, string, time.Time, time.Time) ([]Shift, error)
	UpdateShift(context.Context, Shift) error
	ListPTPackages(context.Context) ([]PTPackage, error)
	GetPTPackage(context.Context, string) (PTPackage, error)
	SavePTPackage(context.Context, PTPackage) error
	CreatePTSession(context.Context, PTSession) error
	GetPTSession(context.Context, string) (PTSession, error)
	ListPTSessions(context.Context, string, string, time.Time, time.Time) ([]PTSession, error)
	UpdatePTSession(context.Context, PTSession) error
	CreateClass(context.Context, GymClass) error
	GetClass(context.Context, string) (GymClass, error)
	ListClasses(context.Context, string, time.Time, time.Time) ([]GymClass, error)
	UpdateClass(context.Context, GymClass) error
	ListBookingsByClass(context.Context, string) ([]ClassBooking, error)
	GetBooking(context.Context, string) (ClassBooking, error)
	BookClass(context.Context, ClassBooking, int) (ClassBooking, error)
	CancelBooking(context.Context, string) (ClassBooking, bool, error)
	UpdateBooking(context.Context, ClassBooking) error
	ListConsentsByMember(context.Context, string) ([]ConsentRecord, error)
	PutConsent(context.Context, ConsentRecord, AuditEvent) error
	GetDevice(context.Context, string) (Device, error)
	ListDevices(context.Context) ([]Device, error)
	SaveDevice(context.Context, Device) error
	GetBiometricSubject(context.Context, string) (BiometricSubject, error)
	ListBiometricSubjects(context.Context, string) ([]BiometricSubject, error)
	SaveBiometricSubject(context.Context, BiometricSubject) error
	GetAccessAttempt(context.Context, string) (AccessAttempt, bool, error)
	SaveAccessAttempt(context.Context, AccessAttempt, *Visit) error
	FindRecentVisit(context.Context, string, string, time.Time, time.Time) (Visit, bool, error)
	GetVisit(context.Context, string) (Visit, error)
	SaveVisitCorrection(context.Context, Visit, AuditEvent) error
	ListVisits(context.Context, string, string, int) ([]Visit, error)
	SaveAccessCode(context.Context, AccessCode) error
	GetAccessCodeByHash(context.Context, []byte) (AccessCode, error)
	ConsumeAccessCode(context.Context, AccessCode, AccessAttempt, Visit) error
}

type MemoryStore struct {
	mu                sync.RWMutex
	branches          map[string]Branch
	members           map[string]Member
	cashConfirmations map[string]CashConfirmation
	approvals         map[string]ApprovalRequest
	plans             map[string]Plan
	documents         map[string][]Document
	consents          []ConsentRecord
	auditEvents       []AuditEvent
	devices           map[string]Device
	biometricSubjects map[string]BiometricSubject
	accessAttempts    map[string]AccessAttempt
	visits            map[string]Visit
	accessCodes       map[string]AccessCode
	shifts            map[string]Shift
	ptPackages        map[string]PTPackage
	ptSessions        map[string]PTSession
	classes           map[string]GymClass
	classBookings     map[string]ClassBooking
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		branches:          make(map[string]Branch),
		members:           make(map[string]Member),
		cashConfirmations: make(map[string]CashConfirmation),
		approvals:         make(map[string]ApprovalRequest),
		plans:             make(map[string]Plan),
		documents:         make(map[string][]Document),
		devices:           make(map[string]Device),
		biometricSubjects: make(map[string]BiometricSubject),
		accessAttempts:    make(map[string]AccessAttempt),
		visits:            make(map[string]Visit),
		accessCodes:       make(map[string]AccessCode),
		shifts:            make(map[string]Shift),
		ptPackages:        make(map[string]PTPackage),
		ptSessions:        make(map[string]PTSession),
		classes:           make(map[string]GymClass),
		classBookings:     make(map[string]ClassBooking),
	}
}

func (s *MemoryStore) ListBranches(context.Context) ([]Branch, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]Branch, 0, len(s.branches))
	for _, branch := range s.branches {
		result = append(result, branch)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Name < result[j].Name })
	return result, nil
}

func (s *MemoryStore) GetBranch(_ context.Context, id string) (Branch, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	branch, ok := s.branches[id]
	if !ok {
		return Branch{}, ErrNotFound
	}
	return branch, nil
}

func (s *MemoryStore) SaveBranch(_ context.Context, branch Branch) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.branches[branch.ID] = branch
	return nil
}

func (s *MemoryStore) ListMembers(context.Context) ([]Member, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]Member, 0, len(s.members))
	for _, member := range s.members {
		result = append(result, member)
	}
	sort.Slice(result, func(i, j int) bool {
		return strings.ToLower(result[i].FullName) < strings.ToLower(result[j].FullName)
	})
	return result, nil
}

func (s *MemoryStore) GetMember(_ context.Context, id string) (Member, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	member, ok := s.members[id]
	if !ok {
		return Member{}, ErrNotFound
	}
	return member, nil
}

func (s *MemoryStore) SaveMember(_ context.Context, member Member) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.members[member.ID] = member
	return nil
}

func (s *MemoryStore) SaveMemberWithAudit(_ context.Context, member Member, audit AuditEvent) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.members[member.ID] = member
	s.auditEvents = append(s.auditEvents, audit)
	return nil
}

func (s *MemoryStore) GetCashConfirmationByKey(_ context.Context, key string) (CashConfirmation, bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	confirmation, ok := s.cashConfirmations[key]
	return confirmation, ok, nil
}

func (s *MemoryStore) GetCashConfirmationByID(_ context.Context, id string) (CashConfirmation, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, confirmation := range s.cashConfirmations {
		if confirmation.ID == id {
			return confirmation, nil
		}
	}
	return CashConfirmation{}, ErrNotFound
}

func (s *MemoryStore) ListCashConfirmationsByMember(_ context.Context, memberID string) ([]CashConfirmation, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]CashConfirmation, 0)
	for _, confirmation := range s.cashConfirmations {
		if confirmation.MemberID == memberID {
			result = append(result, confirmation)
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].RecordedAt.After(result[j].RecordedAt) })
	return result, nil
}

func (s *MemoryStore) ListAuditEventsBySubject(_ context.Context, subjectID string) ([]AuditEvent, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]AuditEvent, 0)
	for _, event := range s.auditEvents {
		if event.SubjectID == subjectID {
			result = append(result, event)
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].At.After(result[j].At) })
	return result, nil
}

func (s *MemoryStore) SaveCashConfirmation(
	_ context.Context,
	confirmation CashConfirmation,
	member Member,
	audit AuditEvent,
) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.cashConfirmations[confirmation.IdempotencyKey]; exists {
		return ErrConflict
	}
	s.cashConfirmations[confirmation.IdempotencyKey] = confirmation
	s.members[member.ID] = member
	s.auditEvents = append(s.auditEvents, audit)
	return nil
}

func (s *MemoryStore) CreateApprovalRequest(_ context.Context, request ApprovalRequest) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.approvals[request.ID]; exists {
		return ErrConflict
	}
	s.approvals[request.ID] = request
	return nil
}

func (s *MemoryStore) GetApprovalRequest(_ context.Context, id string) (ApprovalRequest, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	request, ok := s.approvals[id]
	if !ok {
		return ApprovalRequest{}, ErrNotFound
	}
	return request, nil
}

func (s *MemoryStore) ListApprovalRequests(_ context.Context) ([]ApprovalRequest, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]ApprovalRequest, 0, len(s.approvals))
	for _, request := range s.approvals {
		result = append(result, request)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].RequestedAt.After(result[j].RequestedAt) })
	return result, nil
}

func (s *MemoryStore) UpdateApprovalRequest(_ context.Context, request ApprovalRequest) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.approvals[request.ID]; !ok {
		return ErrNotFound
	}
	s.approvals[request.ID] = request
	return nil
}

func (s *MemoryStore) ApplyCashReversal(_ context.Context, request ApprovalRequest, confirmation CashConfirmation, audit AuditEvent) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.approvals[request.ID]; !ok {
		return ErrNotFound
	}
	s.approvals[request.ID] = request
	s.cashConfirmations[confirmation.IdempotencyKey] = confirmation
	s.auditEvents = append(s.auditEvents, audit)
	return nil
}

func (s *MemoryStore) ListPlans(_ context.Context) ([]Plan, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]Plan, 0, len(s.plans))
	for _, plan := range s.plans {
		result = append(result, plan)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].DurationDays < result[j].DurationDays })
	return result, nil
}

func (s *MemoryStore) GetPlan(_ context.Context, code string) (Plan, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	plan, ok := s.plans[code]
	if !ok {
		return Plan{}, ErrNotFound
	}
	return plan, nil
}

func (s *MemoryStore) SavePlan(_ context.Context, plan Plan) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.plans[plan.Code] = plan
	return nil
}

func (s *MemoryStore) ListDocuments(_ context.Context) ([]Document, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]Document, 0, len(s.documents))
	for _, versions := range s.documents {
		if len(versions) > 0 {
			result = append(result, versions[len(versions)-1])
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Code < result[j].Code })
	return result, nil
}

func (s *MemoryStore) GetLatestDocument(_ context.Context, code string) (Document, bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	versions := s.documents[code]
	if len(versions) == 0 {
		return Document{}, false, nil
	}
	return versions[len(versions)-1], true, nil
}

func (s *MemoryStore) PutDocumentVersion(_ context.Context, document Document) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	versions := s.documents[document.Code]
	for i, existing := range versions {
		if existing.Version == document.Version {
			versions[i] = document
			s.documents[document.Code] = versions
			return nil
		}
	}
	s.documents[document.Code] = append(versions, document)
	return nil
}

func (s *MemoryStore) ListConsentsByMember(_ context.Context, memberID string) ([]ConsentRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]ConsentRecord, 0)
	for _, consent := range s.consents {
		if consent.MemberID == memberID {
			result = append(result, consent)
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ConsentedAt.After(result[j].ConsentedAt) })
	return result, nil
}

func (s *MemoryStore) PutConsent(_ context.Context, consent ConsentRecord, audit AuditEvent) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.consents = append(s.consents, consent)
	s.auditEvents = append(s.auditEvents, audit)
	return nil
}

func (s *MemoryStore) GetDevice(_ context.Context, id string) (Device, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	device, ok := s.devices[id]
	if !ok {
		return Device{}, ErrNotFound
	}
	return device, nil
}

func (s *MemoryStore) ListDevices(context.Context) ([]Device, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]Device, 0, len(s.devices))
	for _, device := range s.devices {
		result = append(result, device)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Name < result[j].Name })
	return result, nil
}

func (s *MemoryStore) SaveDevice(_ context.Context, device Device) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.devices[device.ID] = device
	return nil
}

func (s *MemoryStore) GetBiometricSubject(_ context.Context, reference string) (BiometricSubject, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	subject, ok := s.biometricSubjects[reference]
	if !ok {
		return BiometricSubject{}, ErrNotFound
	}
	return subject, nil
}

func (s *MemoryStore) ListBiometricSubjects(_ context.Context, memberID string) ([]BiometricSubject, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]BiometricSubject, 0)
	for _, subject := range s.biometricSubjects {
		if memberID == "" || subject.MemberID == memberID {
			result = append(result, subject)
		}
	}
	return result, nil
}

func (s *MemoryStore) SaveBiometricSubject(_ context.Context, subject BiometricSubject) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.biometricSubjects[subject.Reference] = subject
	return nil
}

func (s *MemoryStore) GetAccessAttempt(_ context.Context, eventID string) (AccessAttempt, bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	attempt, ok := s.accessAttempts[eventID]
	return attempt, ok, nil
}

func (s *MemoryStore) SaveAccessAttempt(_ context.Context, attempt AccessAttempt, visit *Visit) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.accessAttempts[attempt.EventID]; exists {
		return ErrConflict
	}
	s.accessAttempts[attempt.EventID] = attempt
	if visit != nil {
		s.visits[visit.ID] = *visit
	}
	if device, ok := s.devices[attempt.DeviceID]; ok {
		seen := attempt.RecordedAt
		device.LastSeenAt = &seen
		s.devices[device.ID] = device
	}
	return nil
}

func (s *MemoryStore) FindRecentVisit(_ context.Context, memberID, branchID string, since, until time.Time) (Visit, bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var latest Visit
	found := false
	for _, visit := range s.visits {
		if visit.MemberID == memberID && visit.BranchID == branchID && visit.Status != "VOIDED" && !visit.CheckInAt.Before(since) && !visit.CheckInAt.After(until) && (!found || visit.CheckInAt.After(latest.CheckInAt)) {
			latest, found = visit, true
		}
	}
	return latest, found, nil
}

func (s *MemoryStore) ListVisits(_ context.Context, branchID, query string, limit int) ([]Visit, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	query = strings.ToLower(strings.TrimSpace(query))
	result := make([]Visit, 0)
	for _, visit := range s.visits {
		if branchID != "" && visit.BranchID != branchID {
			continue
		}
		member := s.members[visit.MemberID]
		if query != "" && !strings.Contains(strings.ToLower(member.FullName+" "+member.PreferredName+" "+member.MemberNumber+" "+member.Phone), query) {
			continue
		}
		visit.MemberName = member.FullName
		visit.MemberNumber = member.MemberNumber
		result = append(result, visit)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].CheckInAt.After(result[j].CheckInAt) })
	if limit > 0 && len(result) > limit {
		result = result[:limit]
	}
	return result, nil
}

func (s *MemoryStore) GetVisit(_ context.Context, id string) (Visit, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	visit, ok := s.visits[id]
	if !ok {
		return Visit{}, ErrNotFound
	}
	return visit, nil
}

func (s *MemoryStore) SaveVisitCorrection(_ context.Context, visit Visit, audit AuditEvent) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.visits[visit.ID]; !ok {
		return ErrNotFound
	}
	s.visits[visit.ID] = visit
	s.auditEvents = append(s.auditEvents, audit)
	return nil
}

func (s *MemoryStore) SaveAccessCode(_ context.Context, code AccessCode) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := string(code.CodeHash)
	if _, exists := s.accessCodes[key]; exists {
		return ErrConflict
	}
	s.accessCodes[key] = code
	return nil
}

func (s *MemoryStore) GetAccessCodeByHash(_ context.Context, hash []byte) (AccessCode, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	code, ok := s.accessCodes[string(hash)]
	if !ok {
		return AccessCode{}, ErrNotFound
	}
	return code, nil
}

func (s *MemoryStore) ConsumeAccessCode(_ context.Context, code AccessCode, attempt AccessAttempt, visit Visit) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := string(code.CodeHash)
	current, ok := s.accessCodes[key]
	if !ok || current.UsedAt != nil {
		return ErrConflict
	}
	if _, exists := s.accessAttempts[attempt.EventID]; exists {
		return ErrConflict
	}
	s.accessCodes[key] = code
	s.accessAttempts[attempt.EventID] = attempt
	s.visits[visit.ID] = visit
	return nil
}

func (s *MemoryStore) CreateShift(_ context.Context, shift Shift) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.shifts[shift.ID]; exists {
		return ErrConflict
	}
	s.shifts[shift.ID] = shift
	return nil
}

func (s *MemoryStore) GetShift(_ context.Context, id string) (Shift, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	shift, ok := s.shifts[id]
	if !ok {
		return Shift{}, ErrNotFound
	}
	return shift, nil
}

func (s *MemoryStore) ListShifts(_ context.Context, branchID string, from, to time.Time) ([]Shift, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]Shift, 0)
	for _, shift := range s.shifts {
		if branchID != "" && shift.BranchID != branchID {
			continue
		}
		if !from.IsZero() && shift.StartsAt.Before(from) {
			continue
		}
		if !to.IsZero() && !shift.StartsAt.Before(to) {
			continue
		}
		result = append(result, shift)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].StartsAt.Before(result[j].StartsAt) })
	return result, nil
}

func (s *MemoryStore) UpdateShift(_ context.Context, shift Shift) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.shifts[shift.ID]; !ok {
		return ErrNotFound
	}
	s.shifts[shift.ID] = shift
	return nil
}

func (s *MemoryStore) ListPTPackages(_ context.Context) ([]PTPackage, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]PTPackage, 0, len(s.ptPackages))
	for _, pkg := range s.ptPackages {
		result = append(result, pkg)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Sessions < result[j].Sessions })
	return result, nil
}

func (s *MemoryStore) GetPTPackage(_ context.Context, code string) (PTPackage, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	pkg, ok := s.ptPackages[code]
	if !ok {
		return PTPackage{}, ErrNotFound
	}
	return pkg, nil
}

func (s *MemoryStore) SavePTPackage(_ context.Context, pkg PTPackage) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ptPackages[pkg.Code] = pkg
	return nil
}

func (s *MemoryStore) CreatePTSession(_ context.Context, session PTSession) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.ptSessions[session.ID]; exists {
		return ErrConflict
	}
	s.ptSessions[session.ID] = session
	return nil
}

func (s *MemoryStore) GetPTSession(_ context.Context, id string) (PTSession, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	session, ok := s.ptSessions[id]
	if !ok {
		return PTSession{}, ErrNotFound
	}
	return session, nil
}

func (s *MemoryStore) ListPTSessions(_ context.Context, branchID, trainerID string, from, to time.Time) ([]PTSession, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]PTSession, 0)
	for _, session := range s.ptSessions {
		if branchID != "" && session.BranchID != branchID {
			continue
		}
		if trainerID != "" && session.TrainerID != trainerID {
			continue
		}
		if !from.IsZero() && session.StartsAt.Before(from) {
			continue
		}
		if !to.IsZero() && !session.StartsAt.Before(to) {
			continue
		}
		result = append(result, session)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].StartsAt.Before(result[j].StartsAt) })
	return result, nil
}

func (s *MemoryStore) UpdatePTSession(_ context.Context, session PTSession) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.ptSessions[session.ID]; !ok {
		return ErrNotFound
	}
	s.ptSessions[session.ID] = session
	return nil
}

func (s *MemoryStore) CreateClass(_ context.Context, class GymClass) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.classes[class.ID]; exists {
		return ErrConflict
	}
	s.classes[class.ID] = class
	return nil
}

func (s *MemoryStore) GetClass(_ context.Context, id string) (GymClass, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	class, ok := s.classes[id]
	if !ok {
		return GymClass{}, ErrNotFound
	}
	return class, nil
}

func (s *MemoryStore) ListClasses(_ context.Context, branchID string, from, to time.Time) ([]GymClass, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]GymClass, 0)
	for _, class := range s.classes {
		if branchID != "" && class.BranchID != branchID {
			continue
		}
		if !from.IsZero() && class.StartsAt.Before(from) {
			continue
		}
		if !to.IsZero() && !class.StartsAt.Before(to) {
			continue
		}
		result = append(result, class)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].StartsAt.Before(result[j].StartsAt) })
	return result, nil
}

func (s *MemoryStore) UpdateClass(_ context.Context, class GymClass) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.classes[class.ID]; !ok {
		return ErrNotFound
	}
	s.classes[class.ID] = class
	return nil
}

func (s *MemoryStore) ListBookingsByClass(_ context.Context, classID string) ([]ClassBooking, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.bookingsByClassLocked(classID), nil
}

func (s *MemoryStore) bookingsByClassLocked(classID string) []ClassBooking {
	result := make([]ClassBooking, 0)
	for _, b := range s.classBookings {
		if b.ClassID == classID {
			result = append(result, b)
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].BookedAt.Before(result[j].BookedAt) })
	return result
}

func (s *MemoryStore) GetBooking(_ context.Context, id string) (ClassBooking, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	b, ok := s.classBookings[id]
	if !ok {
		return ClassBooking{}, ErrNotFound
	}
	return b, nil
}

func (s *MemoryStore) BookClass(_ context.Context, booking ClassBooking, capacity int) (ClassBooking, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	booked, waitlisted := 0, 0
	for _, b := range s.classBookings {
		if b.ClassID != booking.ClassID {
			continue
		}
		if b.MemberID == booking.MemberID && (b.Status == BookingBooked || b.Status == BookingWaitlisted) {
			return ClassBooking{}, ErrConflict
		}
		switch b.Status {
		case BookingBooked:
			booked++
		case BookingWaitlisted:
			waitlisted++
		}
	}
	if booked < capacity {
		booking.Status = BookingBooked
		booking.Position = 0
	} else {
		booking.Status = BookingWaitlisted
		booking.Position = waitlisted + 1
	}
	s.classBookings[booking.ID] = booking
	return booking, nil
}

func (s *MemoryStore) CancelBooking(_ context.Context, bookingID string) (ClassBooking, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	booking, ok := s.classBookings[bookingID]
	if !ok {
		return ClassBooking{}, false, ErrNotFound
	}
	wasBooked := booking.Status == BookingBooked
	booking.Status = BookingCancelled
	s.classBookings[bookingID] = booking
	if !wasBooked {
		return ClassBooking{}, false, nil
	}
	// promote earliest waitlisted booking
	var head *ClassBooking
	for _, b := range s.bookingsByClassLocked(booking.ClassID) {
		if b.Status == BookingWaitlisted {
			candidate := b
			head = &candidate
			break
		}
	}
	if head == nil {
		return ClassBooking{}, false, nil
	}
	head.Status = BookingBooked
	head.Position = 0
	s.classBookings[head.ID] = *head
	return *head, true, nil
}

func (s *MemoryStore) UpdateBooking(_ context.Context, booking ClassBooking) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.classBookings[booking.ID]; !ok {
		return ErrNotFound
	}
	s.classBookings[booking.ID] = booking
	return nil
}

func (s *MemoryStore) AddBranch(branch Branch) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.branches[branch.ID] = branch
}

func (s *MemoryStore) AddMember(member Member) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.members[member.ID] = member
}

func (s *MemoryStore) AddVisit(visit Visit) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.visits[visit.ID] = visit
}

func (s *MemoryStore) AddDevice(device Device) { _ = s.SaveDevice(context.Background(), device) }
func (s *MemoryStore) AddBiometricSubject(subject BiometricSubject) {
	_ = s.SaveBiometricSubject(context.Background(), subject)
}
