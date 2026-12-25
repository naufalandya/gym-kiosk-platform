package postgres

import (
	"context"
	"database/sql"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"sort"
	"strings"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

	"gymops/server/internal/auth"
	"gymops/server/internal/gym"
)

//go:embed migrations/*.sql
var migrationFS embed.FS

type Store struct{ db *sql.DB }

func Open(ctx context.Context, databaseURL string) (*Store, error) {
	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return nil, fmt.Errorf("open postgres: %w", err)
	}
	db.SetMaxOpenConns(20)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping postgres: %w", err)
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) Migrate(ctx context.Context) error {
	entries, err := fs.Glob(migrationFS, "migrations/*.sql")
	if err != nil {
		return fmt.Errorf("list migrations: %w", err)
	}
	sort.Strings(entries)
	for _, name := range entries {
		statements, err := migrationFS.ReadFile(name)
		if err != nil {
			return fmt.Errorf("read migration %s: %w", name, err)
		}
		if _, err := s.db.ExecContext(ctx, string(statements)); err != nil {
			return fmt.Errorf("run migration %s: %w", name, err)
		}
	}
	return nil
}

func (s *Store) ListBranches(ctx context.Context) ([]gym.Branch, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, code, name, city, timezone, status, capacity FROM branches ORDER BY name`)
	if err != nil {
		return nil, fmt.Errorf("list branches: %w", err)
	}
	defer rows.Close()
	result := make([]gym.Branch, 0)
	for rows.Next() {
		var item gym.Branch
		if err := rows.Scan(&item.ID, &item.Code, &item.Name, &item.City, &item.Timezone, &item.Status, &item.Capacity); err != nil {
			return nil, fmt.Errorf("scan branch: %w", err)
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (s *Store) GetBranch(ctx context.Context, id string) (gym.Branch, error) {
	var item gym.Branch
	err := s.db.QueryRowContext(ctx, `SELECT id, code, name, city, timezone, status, capacity FROM branches WHERE id=$1`, id).Scan(&item.ID, &item.Code, &item.Name, &item.City, &item.Timezone, &item.Status, &item.Capacity)
	if errors.Is(err, sql.ErrNoRows) {
		return gym.Branch{}, gym.ErrNotFound
	}
	if err != nil {
		return gym.Branch{}, fmt.Errorf("get branch: %w", err)
	}
	return item, nil
}

func (s *Store) SaveBranch(ctx context.Context, branch gym.Branch) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO branches (id,code,name,city,timezone,status,capacity) VALUES ($1,$2,$3,$4,$5,$6,$7) ON CONFLICT (id) DO UPDATE SET code=EXCLUDED.code,name=EXCLUDED.name,city=EXCLUDED.city,timezone=EXCLUDED.timezone,status=EXCLUDED.status,capacity=EXCLUDED.capacity`, branch.ID, branch.Code, branch.Name, branch.City, branch.Timezone, branch.Status, branch.Capacity)
	if err != nil {
		return fmt.Errorf("save branch: %w", err)
	}
	return nil
}

const memberSelect = `SELECT
    m.id, m.member_number, m.full_name, m.preferred_name, m.phone, m.email,
    m.home_branch_id, m.status, m.registered_at, m.first_activated_at,
    m.current_active_since, m.last_visit_at, m.visits_30_days, m.retention_risk,
    m.fingerprint_state, ms.id, ms.plan_code, ms.plan_name, ms.status,
    ms.starts_on, ms.expires_on, ms.cash_confirmed, ms.cash_confirmed_at,
    ms.frozen_at, ms.freeze_ends_on, ms.cancelled_at
FROM members m JOIN memberships ms ON ms.member_id=m.id`

type scanner interface{ Scan(...any) error }

func scanMember(row scanner) (gym.Member, error) {
	var member gym.Member
	err := row.Scan(
		&member.ID, &member.MemberNumber, &member.FullName, &member.PreferredName, &member.Phone, &member.Email,
		&member.HomeBranchID, &member.Status, &member.RegisteredAt, &member.FirstActivatedAt,
		&member.CurrentActiveSince, &member.LastVisitAt, &member.Visits30Days, &member.RetentionRisk,
		&member.FingerprintState, &member.Membership.ID, &member.Membership.PlanCode, &member.Membership.PlanName,
		&member.Membership.Status, &member.Membership.StartsOn, &member.Membership.ExpiresOn,
		&member.Membership.CashConfirmed, &member.Membership.CashConfirmedAt,
		&member.Membership.FrozenAt, &member.Membership.FreezeEndsOn, &member.Membership.CancelledAt,
	)
	return member, err
}

func (s *Store) ListMembers(ctx context.Context) ([]gym.Member, error) {
	rows, err := s.db.QueryContext(ctx, memberSelect+` ORDER BY lower(m.full_name)`)
	if err != nil {
		return nil, fmt.Errorf("list members: %w", err)
	}
	defer rows.Close()
	result := make([]gym.Member, 0)
	for rows.Next() {
		member, err := scanMember(rows)
		if err != nil {
			return nil, fmt.Errorf("scan member: %w", err)
		}
		result = append(result, member)
	}
	return result, rows.Err()
}

func (s *Store) GetMember(ctx context.Context, id string) (gym.Member, error) {
	member, err := scanMember(s.db.QueryRowContext(ctx, memberSelect+` WHERE m.id=$1`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return gym.Member{}, gym.ErrNotFound
	}
	if err != nil {
		return gym.Member{}, fmt.Errorf("get member: %w", err)
	}
	return member, nil
}

func (s *Store) SaveMember(ctx context.Context, member gym.Member) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin save member: %w", err)
	}
	defer tx.Rollback()
	if err := upsertMember(ctx, tx, member); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit member: %w", err)
	}
	return nil
}

func upsertMember(ctx context.Context, tx *sql.Tx, member gym.Member) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO members
        (id, member_number, full_name, preferred_name, phone, email, home_branch_id, status,
         registered_at, first_activated_at, current_active_since, last_visit_at, visits_30_days,
         retention_risk, fingerprint_state)
        VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15)
        ON CONFLICT (id) DO UPDATE SET member_number=EXCLUDED.member_number, full_name=EXCLUDED.full_name,
        preferred_name=EXCLUDED.preferred_name, phone=EXCLUDED.phone, email=EXCLUDED.email,
        home_branch_id=EXCLUDED.home_branch_id, status=EXCLUDED.status,
        first_activated_at=EXCLUDED.first_activated_at, current_active_since=EXCLUDED.current_active_since,
        last_visit_at=EXCLUDED.last_visit_at, visits_30_days=EXCLUDED.visits_30_days,
        retention_risk=EXCLUDED.retention_risk, fingerprint_state=EXCLUDED.fingerprint_state, updated_at=now()`,
		member.ID, member.MemberNumber, member.FullName, member.PreferredName, member.Phone, member.Email,
		member.HomeBranchID, member.Status, member.RegisteredAt, member.FirstActivatedAt,
		member.CurrentActiveSince, member.LastVisitAt, member.Visits30Days, member.RetentionRisk, member.FingerprintState)
	if err != nil {
		return fmt.Errorf("upsert member: %w", err)
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO memberships
        (id, member_id, plan_code, plan_name, status, starts_on, expires_on, cash_confirmed, cash_confirmed_at, frozen_at, freeze_ends_on, cancelled_at)
        VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)
        ON CONFLICT (id) DO UPDATE SET plan_code=EXCLUDED.plan_code, plan_name=EXCLUDED.plan_name,
        status=EXCLUDED.status, starts_on=EXCLUDED.starts_on, expires_on=EXCLUDED.expires_on,
        cash_confirmed=EXCLUDED.cash_confirmed, cash_confirmed_at=EXCLUDED.cash_confirmed_at,
        frozen_at=EXCLUDED.frozen_at, freeze_ends_on=EXCLUDED.freeze_ends_on, cancelled_at=EXCLUDED.cancelled_at,
        updated_at=now()`,
		member.Membership.ID, member.ID, member.Membership.PlanCode, member.Membership.PlanName,
		member.Membership.Status, member.Membership.StartsOn, member.Membership.ExpiresOn,
		member.Membership.CashConfirmed, member.Membership.CashConfirmedAt,
		member.Membership.FrozenAt, member.Membership.FreezeEndsOn, member.Membership.CancelledAt)
	if err != nil {
		return fmt.Errorf("upsert membership: %w", err)
	}
	return nil
}

func (s *Store) SaveMemberWithAudit(ctx context.Context, member gym.Member, audit gym.AuditEvent) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin save member with audit: %w", err)
	}
	defer tx.Rollback()
	if err := upsertMember(ctx, tx, member); err != nil {
		return err
	}
	metadata, err := json.Marshal(audit.Metadata)
	if err != nil {
		return fmt.Errorf("encode audit metadata: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO audit_events (id,actor_id,action,subject_id,branch_id,reason,occurred_at,metadata) VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
		audit.ID, audit.ActorID, audit.Action, audit.SubjectID, audit.BranchID, audit.Reason, audit.At, metadata); err != nil {
		return fmt.Errorf("insert audit event: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit member with audit: %w", err)
	}
	return nil
}

const cashSelect = `SELECT id,idempotency_key,member_id,membership_id,branch_id,actor_id,amount_idr,receipt_number,notes,received_at,recorded_at,reversed_at,reversed_by,reversal_reason FROM cash_confirmations`

func scanCash(row scanner) (gym.CashConfirmation, error) {
	var item gym.CashConfirmation
	err := row.Scan(&item.ID, &item.IdempotencyKey, &item.MemberID, &item.MembershipID, &item.BranchID, &item.ActorID, &item.AmountIDR, &item.ReceiptNumber, &item.Notes, &item.ReceivedAt, &item.RecordedAt, &item.ReversedAt, &item.ReversedBy, &item.ReversalReason)
	return item, err
}

func (s *Store) GetCashConfirmationByKey(ctx context.Context, key string) (gym.CashConfirmation, bool, error) {
	item, err := scanCash(s.db.QueryRowContext(ctx, cashSelect+` WHERE idempotency_key=$1`, key))
	if errors.Is(err, sql.ErrNoRows) {
		return gym.CashConfirmation{}, false, nil
	}
	if err != nil {
		return gym.CashConfirmation{}, false, fmt.Errorf("get cash confirmation: %w", err)
	}
	return item, true, nil
}

func (s *Store) GetCashConfirmationByID(ctx context.Context, id string) (gym.CashConfirmation, error) {
	item, err := scanCash(s.db.QueryRowContext(ctx, cashSelect+` WHERE id=$1`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return gym.CashConfirmation{}, gym.ErrNotFound
	}
	if err != nil {
		return gym.CashConfirmation{}, fmt.Errorf("get cash confirmation by id: %w", err)
	}
	return item, nil
}

func (s *Store) ListCashConfirmationsByMember(ctx context.Context, memberID string) ([]gym.CashConfirmation, error) {
	rows, err := s.db.QueryContext(ctx, cashSelect+` WHERE member_id=$1 ORDER BY recorded_at DESC`, memberID)
	if err != nil {
		return nil, fmt.Errorf("list cash confirmations: %w", err)
	}
	defer rows.Close()
	result := make([]gym.CashConfirmation, 0)
	for rows.Next() {
		item, err := scanCash(rows)
		if err != nil {
			return nil, fmt.Errorf("scan cash confirmation: %w", err)
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (s *Store) ListAuditEventsBySubject(ctx context.Context, subjectID string) ([]gym.AuditEvent, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,actor_id,action,subject_id,branch_id,reason,occurred_at,metadata FROM audit_events WHERE subject_id=$1 ORDER BY occurred_at DESC`, subjectID)
	if err != nil {
		return nil, fmt.Errorf("list audit events: %w", err)
	}
	defer rows.Close()
	result := make([]gym.AuditEvent, 0)
	for rows.Next() {
		var item gym.AuditEvent
		var metadata []byte
		if err := rows.Scan(&item.ID, &item.ActorID, &item.Action, &item.SubjectID, &item.BranchID, &item.Reason, &item.At, &metadata); err != nil {
			return nil, fmt.Errorf("scan audit event: %w", err)
		}
		if len(metadata) > 0 {
			_ = json.Unmarshal(metadata, &item.Metadata)
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (s *Store) SaveCashConfirmation(ctx context.Context, confirmation gym.CashConfirmation, member gym.Member, audit gym.AuditEvent) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin cash confirmation: %w", err)
	}
	defer tx.Rollback()
	var exists bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM cash_confirmations WHERE idempotency_key=$1)`, confirmation.IdempotencyKey).Scan(&exists); err != nil {
		return fmt.Errorf("check idempotency: %w", err)
	}
	if exists {
		return gym.ErrConflict
	}
	if err := upsertMember(ctx, tx, member); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO cash_confirmations (id,idempotency_key,member_id,membership_id,branch_id,actor_id,amount_idr,receipt_number,notes,received_at,recorded_at) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`, confirmation.ID, confirmation.IdempotencyKey, confirmation.MemberID, confirmation.MembershipID, confirmation.BranchID, confirmation.ActorID, confirmation.AmountIDR, confirmation.ReceiptNumber, confirmation.Notes, confirmation.ReceivedAt, confirmation.RecordedAt)
	if err != nil {
		return fmt.Errorf("insert cash confirmation: %w", err)
	}
	metadata, err := json.Marshal(audit.Metadata)
	if err != nil {
		return fmt.Errorf("encode audit metadata: %w", err)
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO audit_events (id,actor_id,action,subject_id,branch_id,reason,occurred_at,metadata) VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`, audit.ID, audit.ActorID, audit.Action, audit.SubjectID, audit.BranchID, audit.Reason, audit.At, metadata)
	if err != nil {
		return fmt.Errorf("insert audit event: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit cash confirmation: %w", err)
	}
	return nil
}

const userSelect = `SELECT id, name, email, password_hash, role, branch_scope, mfa_enabled, mfa_secret, active FROM users`

func scanUser(row scanner) (auth.User, error) {
	var user auth.User
	var scope []byte
	if err := row.Scan(&user.ID, &user.Name, &user.Email, &user.PasswordHash, &user.Role, &scope, &user.MFAEnabled, &user.MFASecret, &user.Active); err != nil {
		return auth.User{}, err
	}
	if len(scope) > 0 {
		if err := json.Unmarshal(scope, &user.BranchScope); err != nil {
			return auth.User{}, fmt.Errorf("decode branch scope: %w", err)
		}
	}
	return user, nil
}

func (s *Store) CreateUser(ctx context.Context, user auth.User) error {
	scope, err := json.Marshal(scopeOrEmpty(user.BranchScope))
	if err != nil {
		return fmt.Errorf("encode branch scope: %w", err)
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO users (id, name, email, password_hash, role, branch_scope, mfa_enabled, mfa_secret, active)
        VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`,
		user.ID, user.Name, user.Email, user.PasswordHash, user.Role, scope, user.MFAEnabled, user.MFASecret, user.Active)
	if err != nil {
		if isUniqueViolation(err) {
			return auth.ErrEmailTaken
		}
		return fmt.Errorf("insert user: %w", err)
	}
	return nil
}

func (s *Store) UpdateUser(ctx context.Context, user auth.User) error {
	scope, err := json.Marshal(scopeOrEmpty(user.BranchScope))
	if err != nil {
		return fmt.Errorf("encode branch scope: %w", err)
	}
	result, err := s.db.ExecContext(ctx, `UPDATE users SET name=$2, email=$3, password_hash=$4, role=$5, branch_scope=$6, mfa_enabled=$7, mfa_secret=$8, active=$9, updated_at=now() WHERE id=$1`,
		user.ID, user.Name, user.Email, user.PasswordHash, user.Role, scope, user.MFAEnabled, user.MFASecret, user.Active)
	if err != nil {
		if isUniqueViolation(err) {
			return auth.ErrEmailTaken
		}
		return fmt.Errorf("update user: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("update user rows: %w", err)
	}
	if affected == 0 {
		return auth.ErrUserNotFound
	}
	return nil
}

func (s *Store) GetUserByEmail(ctx context.Context, email string) (auth.User, bool, error) {
	user, err := scanUser(s.db.QueryRowContext(ctx, userSelect+` WHERE email=$1`, email))
	if errors.Is(err, sql.ErrNoRows) {
		return auth.User{}, false, nil
	}
	if err != nil {
		return auth.User{}, false, fmt.Errorf("get user by email: %w", err)
	}
	return user, true, nil
}

func (s *Store) GetUserByID(ctx context.Context, id string) (auth.User, bool, error) {
	user, err := scanUser(s.db.QueryRowContext(ctx, userSelect+` WHERE id=$1`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return auth.User{}, false, nil
	}
	if err != nil {
		return auth.User{}, false, fmt.Errorf("get user by id: %w", err)
	}
	return user, true, nil
}

func (s *Store) ListUsers(ctx context.Context) ([]auth.User, error) {
	rows, err := s.db.QueryContext(ctx, userSelect+` ORDER BY lower(name)`)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	defer rows.Close()
	result := make([]auth.User, 0)
	for rows.Next() {
		user, err := scanUser(rows)
		if err != nil {
			return nil, fmt.Errorf("scan user: %w", err)
		}
		result = append(result, user)
	}
	return result, rows.Err()
}

func scopeOrEmpty(scope []string) []string {
	if scope == nil {
		return []string{}
	}
	return scope
}

func isUniqueViolation(err error) bool {
	var pgErr interface{ SQLState() string }
	if errors.As(err, &pgErr) {
		return pgErr.SQLState() == "23505"
	}
	return false
}

const approvalSelect = `SELECT id,type,status,subject_id,branch_id,target_id,reason,requested_by,requested_at,decided_by,decided_at,decision_reason,metadata FROM approval_requests`

func scanApproval(row scanner) (gym.ApprovalRequest, error) {
	var item gym.ApprovalRequest
	var metadata []byte
	if err := row.Scan(&item.ID, &item.Type, &item.Status, &item.SubjectID, &item.BranchID, &item.TargetID, &item.Reason, &item.RequestedBy, &item.RequestedAt, &item.DecidedBy, &item.DecidedAt, &item.DecisionReason, &metadata); err != nil {
		return gym.ApprovalRequest{}, err
	}
	if len(metadata) > 0 {
		_ = json.Unmarshal(metadata, &item.Metadata)
	}
	return item, nil
}

func metadataJSON(metadata map[string]any) ([]byte, error) {
	if metadata == nil {
		return []byte("{}"), nil
	}
	return json.Marshal(metadata)
}

func (s *Store) CreateApprovalRequest(ctx context.Context, request gym.ApprovalRequest) error {
	metadata, err := metadataJSON(request.Metadata)
	if err != nil {
		return fmt.Errorf("encode approval metadata: %w", err)
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO approval_requests (id,type,status,subject_id,branch_id,target_id,reason,requested_by,requested_at,decided_by,decided_at,decision_reason,metadata) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)`,
		request.ID, request.Type, request.Status, request.SubjectID, request.BranchID, request.TargetID, request.Reason, request.RequestedBy, request.RequestedAt, request.DecidedBy, request.DecidedAt, request.DecisionReason, metadata)
	if err != nil {
		if isUniqueViolation(err) {
			return gym.ErrConflict
		}
		return fmt.Errorf("insert approval request: %w", err)
	}
	return nil
}

func (s *Store) GetApprovalRequest(ctx context.Context, id string) (gym.ApprovalRequest, error) {
	request, err := scanApproval(s.db.QueryRowContext(ctx, approvalSelect+` WHERE id=$1`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return gym.ApprovalRequest{}, gym.ErrNotFound
	}
	if err != nil {
		return gym.ApprovalRequest{}, fmt.Errorf("get approval request: %w", err)
	}
	return request, nil
}

func (s *Store) ListApprovalRequests(ctx context.Context) ([]gym.ApprovalRequest, error) {
	rows, err := s.db.QueryContext(ctx, approvalSelect+` ORDER BY requested_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("list approval requests: %w", err)
	}
	defer rows.Close()
	result := make([]gym.ApprovalRequest, 0)
	for rows.Next() {
		request, err := scanApproval(rows)
		if err != nil {
			return nil, fmt.Errorf("scan approval request: %w", err)
		}
		result = append(result, request)
	}
	return result, rows.Err()
}

func (s *Store) UpdateApprovalRequest(ctx context.Context, request gym.ApprovalRequest) error {
	metadata, err := metadataJSON(request.Metadata)
	if err != nil {
		return fmt.Errorf("encode approval metadata: %w", err)
	}
	result, err := s.db.ExecContext(ctx, `UPDATE approval_requests SET status=$2, decided_by=$3, decided_at=$4, decision_reason=$5, metadata=$6 WHERE id=$1`,
		request.ID, request.Status, request.DecidedBy, request.DecidedAt, request.DecisionReason, metadata)
	if err != nil {
		return fmt.Errorf("update approval request: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("update approval rows: %w", err)
	}
	if affected == 0 {
		return gym.ErrNotFound
	}
	return nil
}

func (s *Store) ApplyCashReversal(ctx context.Context, request gym.ApprovalRequest, confirmation gym.CashConfirmation, audit gym.AuditEvent) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin cash reversal: %w", err)
	}
	defer tx.Rollback()
	metadata, err := metadataJSON(request.Metadata)
	if err != nil {
		return fmt.Errorf("encode approval metadata: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `UPDATE approval_requests SET status=$2, decided_by=$3, decided_at=$4, decision_reason=$5, metadata=$6 WHERE id=$1`,
		request.ID, request.Status, request.DecidedBy, request.DecidedAt, request.DecisionReason, metadata); err != nil {
		return fmt.Errorf("update approval on reversal: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `UPDATE cash_confirmations SET reversed_at=$2, reversed_by=$3, reversal_reason=$4 WHERE id=$1`,
		confirmation.ID, confirmation.ReversedAt, confirmation.ReversedBy, confirmation.ReversalReason); err != nil {
		return fmt.Errorf("mark cash reversed: %w", err)
	}
	auditMeta, err := json.Marshal(audit.Metadata)
	if err != nil {
		return fmt.Errorf("encode audit metadata: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO audit_events (id,actor_id,action,subject_id,branch_id,reason,occurred_at,metadata) VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
		audit.ID, audit.ActorID, audit.Action, audit.SubjectID, audit.BranchID, audit.Reason, audit.At, auditMeta); err != nil {
		return fmt.Errorf("insert reversal audit: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit cash reversal: %w", err)
	}
	return nil
}

func (s *Store) ListPlans(ctx context.Context) ([]gym.Plan, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT code,name,duration_days,price_idr,active FROM plans ORDER BY duration_days, name`)
	if err != nil {
		return nil, fmt.Errorf("list plans: %w", err)
	}
	defer rows.Close()
	result := make([]gym.Plan, 0)
	for rows.Next() {
		var plan gym.Plan
		if err := rows.Scan(&plan.Code, &plan.Name, &plan.DurationDays, &plan.PriceIDR, &plan.Active); err != nil {
			return nil, fmt.Errorf("scan plan: %w", err)
		}
		result = append(result, plan)
	}
	return result, rows.Err()
}

func (s *Store) GetPlan(ctx context.Context, code string) (gym.Plan, error) {
	var plan gym.Plan
	err := s.db.QueryRowContext(ctx, `SELECT code,name,duration_days,price_idr,active FROM plans WHERE code=$1`, code).Scan(&plan.Code, &plan.Name, &plan.DurationDays, &plan.PriceIDR, &plan.Active)
	if errors.Is(err, sql.ErrNoRows) {
		return gym.Plan{}, gym.ErrNotFound
	}
	if err != nil {
		return gym.Plan{}, fmt.Errorf("get plan: %w", err)
	}
	return plan, nil
}

func (s *Store) SavePlan(ctx context.Context, plan gym.Plan) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO plans (code,name,duration_days,price_idr,active) VALUES ($1,$2,$3,$4,$5)
        ON CONFLICT (code) DO UPDATE SET name=EXCLUDED.name, duration_days=EXCLUDED.duration_days, price_idr=EXCLUDED.price_idr, active=EXCLUDED.active, updated_at=now()`,
		plan.Code, plan.Name, plan.DurationDays, plan.PriceIDR, plan.Active)
	if err != nil {
		return fmt.Errorf("save plan: %w", err)
	}
	return nil
}

func (s *Store) ListDocuments(ctx context.Context) ([]gym.Document, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT DISTINCT ON (code) code,version,title,category,body,required,checksum,active,published_at FROM documents ORDER BY code, version DESC`)
	if err != nil {
		return nil, fmt.Errorf("list documents: %w", err)
	}
	defer rows.Close()
	result := make([]gym.Document, 0)
	for rows.Next() {
		var doc gym.Document
		if err := rows.Scan(&doc.Code, &doc.Version, &doc.Title, &doc.Category, &doc.Body, &doc.Required, &doc.Checksum, &doc.Active, &doc.PublishedAt); err != nil {
			return nil, fmt.Errorf("scan document: %w", err)
		}
		result = append(result, doc)
	}
	return result, rows.Err()
}

func (s *Store) GetLatestDocument(ctx context.Context, code string) (gym.Document, bool, error) {
	var doc gym.Document
	err := s.db.QueryRowContext(ctx, `SELECT code,version,title,category,body,required,checksum,active,published_at FROM documents WHERE code=$1 ORDER BY version DESC LIMIT 1`, code).
		Scan(&doc.Code, &doc.Version, &doc.Title, &doc.Category, &doc.Body, &doc.Required, &doc.Checksum, &doc.Active, &doc.PublishedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return gym.Document{}, false, nil
	}
	if err != nil {
		return gym.Document{}, false, fmt.Errorf("get latest document: %w", err)
	}
	return doc, true, nil
}

func (s *Store) PutDocumentVersion(ctx context.Context, doc gym.Document) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO documents (code,version,title,category,body,required,checksum,active,published_at) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
        ON CONFLICT (code,version) DO UPDATE SET title=EXCLUDED.title, category=EXCLUDED.category, body=EXCLUDED.body, required=EXCLUDED.required, checksum=EXCLUDED.checksum, active=EXCLUDED.active`,
		doc.Code, doc.Version, doc.Title, doc.Category, doc.Body, doc.Required, doc.Checksum, doc.Active, doc.PublishedAt)
	if err != nil {
		return fmt.Errorf("put document version: %w", err)
	}
	return nil
}

func (s *Store) ListConsentsByMember(ctx context.Context, memberID string) ([]gym.ConsentRecord, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,member_id,document_code,document_version,document_title,method,checksum,actor_id,consented_at FROM consent_records WHERE member_id=$1 ORDER BY consented_at DESC`, memberID)
	if err != nil {
		return nil, fmt.Errorf("list consents: %w", err)
	}
	defer rows.Close()
	result := make([]gym.ConsentRecord, 0)
	for rows.Next() {
		var record gym.ConsentRecord
		if err := rows.Scan(&record.ID, &record.MemberID, &record.DocumentCode, &record.DocumentVersion, &record.DocumentTitle, &record.Method, &record.Checksum, &record.ActorID, &record.ConsentedAt); err != nil {
			return nil, fmt.Errorf("scan consent: %w", err)
		}
		result = append(result, record)
	}
	return result, rows.Err()
}

func (s *Store) PutConsent(ctx context.Context, record gym.ConsentRecord, audit gym.AuditEvent) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin consent: %w", err)
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `INSERT INTO consent_records (id,member_id,document_code,document_version,document_title,method,checksum,actor_id,consented_at) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`,
		record.ID, record.MemberID, record.DocumentCode, record.DocumentVersion, record.DocumentTitle, record.Method, record.Checksum, record.ActorID, record.ConsentedAt); err != nil {
		return fmt.Errorf("insert consent: %w", err)
	}
	metadata, err := json.Marshal(audit.Metadata)
	if err != nil {
		return fmt.Errorf("encode audit metadata: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO audit_events (id,actor_id,action,subject_id,branch_id,reason,occurred_at,metadata) VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
		audit.ID, audit.ActorID, audit.Action, audit.SubjectID, audit.BranchID, audit.Reason, audit.At, metadata); err != nil {
		return fmt.Errorf("insert consent audit: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit consent: %w", err)
	}
	return nil
}

func (s *Store) GetDevice(ctx context.Context, id string) (gym.Device, error) {
	var device gym.Device
	err := s.db.QueryRowContext(ctx, `SELECT id,branch_id,name,token_hash,active,app_version,minimum_app_version,scanner_status,last_seen_at,last_heartbeat_at,created_at FROM devices WHERE id=$1`, id).Scan(&device.ID, &device.BranchID, &device.Name, &device.TokenHash, &device.Active, &device.AppVersion, &device.MinimumAppVersion, &device.ScannerStatus, &device.LastSeenAt, &device.LastHeartbeatAt, &device.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return gym.Device{}, gym.ErrNotFound
	}
	if err != nil {
		return gym.Device{}, fmt.Errorf("get device: %w", err)
	}
	return device, nil
}

func (s *Store) ListDevices(ctx context.Context) ([]gym.Device, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,branch_id,name,token_hash,active,app_version,minimum_app_version,scanner_status,last_seen_at,last_heartbeat_at,created_at FROM devices ORDER BY name`)
	if err != nil {
		return nil, fmt.Errorf("list devices: %w", err)
	}
	defer rows.Close()
	result := make([]gym.Device, 0)
	for rows.Next() {
		var device gym.Device
		if err := rows.Scan(&device.ID, &device.BranchID, &device.Name, &device.TokenHash, &device.Active, &device.AppVersion, &device.MinimumAppVersion, &device.ScannerStatus, &device.LastSeenAt, &device.LastHeartbeatAt, &device.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan device: %w", err)
		}
		result = append(result, device)
	}
	return result, rows.Err()
}

func (s *Store) SaveDevice(ctx context.Context, device gym.Device) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO devices (id,branch_id,name,token_hash,active,app_version,minimum_app_version,scanner_status,last_seen_at,last_heartbeat_at,created_at) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11) ON CONFLICT (id) DO UPDATE SET branch_id=EXCLUDED.branch_id,name=EXCLUDED.name,token_hash=EXCLUDED.token_hash,active=EXCLUDED.active,app_version=EXCLUDED.app_version,minimum_app_version=EXCLUDED.minimum_app_version,scanner_status=EXCLUDED.scanner_status,last_seen_at=EXCLUDED.last_seen_at,last_heartbeat_at=EXCLUDED.last_heartbeat_at`, device.ID, device.BranchID, device.Name, device.TokenHash, device.Active, device.AppVersion, device.MinimumAppVersion, device.ScannerStatus, device.LastSeenAt, device.LastHeartbeatAt, device.CreatedAt)
	if err != nil {
		return fmt.Errorf("save device: %w", err)
	}
	return nil
}

func (s *Store) ListBiometricSubjects(ctx context.Context, memberID string) ([]gym.BiometricSubject, error) {
	query := `SELECT reference,member_id,active,created_at,revoked_at FROM biometric_subjects`
	args := []any{}
	if memberID != "" {
		query += ` WHERE member_id=$1`
		args = append(args, memberID)
	}
	query += ` ORDER BY created_at DESC`
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list biometric subjects: %w", err)
	}
	defer rows.Close()
	result := make([]gym.BiometricSubject, 0)
	for rows.Next() {
		var subject gym.BiometricSubject
		if err := rows.Scan(&subject.Reference, &subject.MemberID, &subject.Active, &subject.CreatedAt, &subject.RevokedAt); err != nil {
			return nil, fmt.Errorf("scan biometric subject: %w", err)
		}
		result = append(result, subject)
	}
	return result, rows.Err()
}

func (s *Store) GetBiometricSubject(ctx context.Context, reference string) (gym.BiometricSubject, error) {
	var subject gym.BiometricSubject
	err := s.db.QueryRowContext(ctx, `SELECT reference,member_id,active,created_at,revoked_at FROM biometric_subjects WHERE reference=$1`, reference).Scan(&subject.Reference, &subject.MemberID, &subject.Active, &subject.CreatedAt, &subject.RevokedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return gym.BiometricSubject{}, gym.ErrNotFound
	}
	if err != nil {
		return gym.BiometricSubject{}, fmt.Errorf("get biometric subject: %w", err)
	}
	return subject, nil
}

func (s *Store) SaveBiometricSubject(ctx context.Context, subject gym.BiometricSubject) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO biometric_subjects (reference,member_id,active,created_at,revoked_at) VALUES ($1,$2,$3,$4,$5) ON CONFLICT (reference) DO UPDATE SET member_id=EXCLUDED.member_id,active=EXCLUDED.active,revoked_at=EXCLUDED.revoked_at`, subject.Reference, subject.MemberID, subject.Active, subject.CreatedAt, subject.RevokedAt)
	if err != nil {
		return fmt.Errorf("save biometric subject: %w", err)
	}
	return nil
}

func (s *Store) GetAccessAttempt(ctx context.Context, eventID string) (gym.AccessAttempt, bool, error) {
	var attempt gym.AccessAttempt
	err := s.db.QueryRowContext(ctx, `SELECT event_id,device_id,branch_id,subject_reference,coalesce(member_id,''),score_band,match_score,offline,occurred_at,recorded_at,granted,decision_code,safe_message,support_code,visit_id,display_name,membership_label,server_time FROM access_attempts WHERE event_id=$1`, eventID).Scan(&attempt.EventID, &attempt.DeviceID, &attempt.BranchID, &attempt.SubjectReference, &attempt.MemberID, &attempt.ScoreBand, &attempt.MatchScore, &attempt.Offline, &attempt.OccurredAt, &attempt.RecordedAt, &attempt.Decision.Granted, &attempt.Decision.DecisionCode, &attempt.Decision.SafeMessage, &attempt.Decision.SupportCode, &attempt.Decision.VisitID, &attempt.Decision.DisplayName, &attempt.Decision.MembershipLabel, &attempt.Decision.ServerTime)
	if errors.Is(err, sql.ErrNoRows) {
		return gym.AccessAttempt{}, false, nil
	}
	if err != nil {
		return gym.AccessAttempt{}, false, fmt.Errorf("get access attempt: %w", err)
	}
	return attempt, true, nil
}

func (s *Store) SaveAccessAttempt(ctx context.Context, attempt gym.AccessAttempt, visit *gym.Visit) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin access attempt: %w", err)
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(ctx, `INSERT INTO access_attempts (event_id,device_id,branch_id,subject_reference,member_id,score_band,match_score,offline,occurred_at,recorded_at,granted,decision_code,safe_message,support_code,visit_id,display_name,membership_label,server_time) VALUES ($1,$2,$3,$4,NULLIF($5,''),$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18) ON CONFLICT (event_id) DO NOTHING`, attempt.EventID, attempt.DeviceID, attempt.BranchID, attempt.SubjectReference, attempt.MemberID, attempt.ScoreBand, attempt.MatchScore, attempt.Offline, attempt.OccurredAt, attempt.RecordedAt, attempt.Decision.Granted, attempt.Decision.DecisionCode, attempt.Decision.SafeMessage, attempt.Decision.SupportCode, attempt.Decision.VisitID, attempt.Decision.DisplayName, attempt.Decision.MembershipLabel, attempt.Decision.ServerTime)
	if err != nil {
		return fmt.Errorf("insert access attempt: %w", err)
	}
	if rows, _ := result.RowsAffected(); rows == 0 {
		return gym.ErrConflict
	}
	if visit != nil {
		_, err = tx.ExecContext(ctx, `INSERT INTO visits (id,member_id,branch_id,device_id,event_id,check_in_at,source) VALUES ($1,$2,$3,$4,$5,$6,$7)`, visit.ID, visit.MemberID, visit.BranchID, visit.DeviceID, visit.EventID, visit.CheckInAt, visit.Source)
		if err != nil {
			return fmt.Errorf("insert visit: %w", err)
		}
	}
	if _, err := tx.ExecContext(ctx, `UPDATE devices SET last_seen_at=$2 WHERE id=$1`, attempt.DeviceID, attempt.RecordedAt); err != nil {
		return fmt.Errorf("update device heartbeat: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit access attempt: %w", err)
	}
	return nil
}

func (s *Store) FindRecentVisit(ctx context.Context, memberID, branchID string, since, until time.Time) (gym.Visit, bool, error) {
	var visit gym.Visit
	err := s.db.QueryRowContext(ctx, `SELECT id,member_id,branch_id,device_id,event_id,check_in_at,source,status,correction_reason,corrected_by,corrected_at FROM visits WHERE member_id=$1 AND branch_id=$2 AND check_in_at >= $3 AND check_in_at <= $4 AND status='VALID' ORDER BY check_in_at DESC LIMIT 1`, memberID, branchID, since, until).Scan(&visit.ID, &visit.MemberID, &visit.BranchID, &visit.DeviceID, &visit.EventID, &visit.CheckInAt, &visit.Source, &visit.Status, &visit.CorrectionReason, &visit.CorrectedBy, &visit.CorrectedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return gym.Visit{}, false, nil
	}
	if err != nil {
		return gym.Visit{}, false, fmt.Errorf("find recent visit: %w", err)
	}
	return visit, true, nil
}

func (s *Store) ListVisits(ctx context.Context, branchID, searchQuery string, limit int) ([]gym.Visit, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	query := `SELECT v.id,v.member_id,m.full_name,m.member_number,v.branch_id,v.device_id,v.event_id,v.check_in_at,v.source,v.status,v.correction_reason,v.corrected_by,v.corrected_at FROM visits v JOIN members m ON m.id=v.member_id`
	args := make([]any, 0, 3)
	filters := make([]string, 0, 2)
	if branchID != "" {
		args = append(args, branchID)
		filters = append(filters, fmt.Sprintf("v.branch_id=$%d", len(args)))
	}
	if normalized := strings.ToLower(strings.TrimSpace(searchQuery)); normalized != "" {
		args = append(args, "%"+normalized+"%")
		placeholder := fmt.Sprintf("$%d", len(args))
		filters = append(filters, `(lower(m.full_name) LIKE `+placeholder+` OR lower(m.preferred_name) LIKE `+placeholder+` OR lower(m.member_number) LIKE `+placeholder+` OR lower(m.phone) LIKE `+placeholder+`)`)
	}
	if len(filters) > 0 {
		query += ` WHERE ` + strings.Join(filters, ` AND `)
	}
	args = append(args, limit)
	query += fmt.Sprintf(` ORDER BY v.check_in_at DESC LIMIT $%d`, len(args))
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list visits: %w", err)
	}
	defer rows.Close()
	result := make([]gym.Visit, 0)
	for rows.Next() {
		var visit gym.Visit
		if err := rows.Scan(&visit.ID, &visit.MemberID, &visit.MemberName, &visit.MemberNumber, &visit.BranchID, &visit.DeviceID, &visit.EventID, &visit.CheckInAt, &visit.Source, &visit.Status, &visit.CorrectionReason, &visit.CorrectedBy, &visit.CorrectedAt); err != nil {
			return nil, fmt.Errorf("scan visit: %w", err)
		}
		result = append(result, visit)
	}
	return result, rows.Err()
}

func (s *Store) GetVisit(ctx context.Context, id string) (gym.Visit, error) {
	var visit gym.Visit
	err := s.db.QueryRowContext(ctx, `SELECT id,member_id,branch_id,device_id,event_id,check_in_at,source,status,correction_reason,corrected_by,corrected_at FROM visits WHERE id=$1`, id).Scan(&visit.ID, &visit.MemberID, &visit.BranchID, &visit.DeviceID, &visit.EventID, &visit.CheckInAt, &visit.Source, &visit.Status, &visit.CorrectionReason, &visit.CorrectedBy, &visit.CorrectedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return gym.Visit{}, gym.ErrNotFound
	}
	if err != nil {
		return gym.Visit{}, fmt.Errorf("get visit: %w", err)
	}
	return visit, nil
}

func (s *Store) SaveVisitCorrection(ctx context.Context, visit gym.Visit, audit gym.AuditEvent) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin visit correction: %w", err)
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `UPDATE visits SET status=$2,correction_reason=$3,corrected_by=$4,corrected_at=$5 WHERE id=$1`, visit.ID, visit.Status, visit.CorrectionReason, visit.CorrectedBy, visit.CorrectedAt); err != nil {
		return fmt.Errorf("update visit correction: %w", err)
	}
	metadata, err := json.Marshal(audit.Metadata)
	if err != nil {
		return fmt.Errorf("encode visit correction audit: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO audit_events (id,actor_id,action,subject_id,branch_id,reason,occurred_at,metadata) VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`, audit.ID, audit.ActorID, audit.Action, audit.SubjectID, audit.BranchID, audit.Reason, audit.At, metadata); err != nil {
		return fmt.Errorf("insert visit correction audit: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit visit correction: %w", err)
	}
	return nil
}

func (s *Store) SaveAccessCode(ctx context.Context, code gym.AccessCode) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO access_codes (id,member_id,branch_id,code_hash,created_by,created_at,expires_at,used_at) VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`, code.ID, code.MemberID, code.BranchID, code.CodeHash, code.CreatedBy, code.CreatedAt, code.ExpiresAt, code.UsedAt)
	if err != nil {
		return fmt.Errorf("save access code: %w", err)
	}
	return nil
}

func (s *Store) GetAccessCodeByHash(ctx context.Context, hash []byte) (gym.AccessCode, error) {
	var code gym.AccessCode
	err := s.db.QueryRowContext(ctx, `SELECT id,member_id,branch_id,code_hash,created_by,created_at,expires_at,used_at FROM access_codes WHERE code_hash=$1`, hash).Scan(&code.ID, &code.MemberID, &code.BranchID, &code.CodeHash, &code.CreatedBy, &code.CreatedAt, &code.ExpiresAt, &code.UsedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return gym.AccessCode{}, gym.ErrNotFound
	}
	if err != nil {
		return gym.AccessCode{}, fmt.Errorf("get access code: %w", err)
	}
	return code, nil
}

func (s *Store) ConsumeAccessCode(ctx context.Context, code gym.AccessCode, attempt gym.AccessAttempt, visit gym.Visit) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin consume access code: %w", err)
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(ctx, `UPDATE access_codes SET used_at=$2 WHERE id=$1 AND used_at IS NULL`, code.ID, code.UsedAt)
	if err != nil {
		return fmt.Errorf("consume access code: %w", err)
	}
	if rows, _ := result.RowsAffected(); rows != 1 {
		return gym.ErrConflict
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO access_attempts (event_id,device_id,branch_id,subject_reference,member_id,score_band,match_score,offline,occurred_at,recorded_at,granted,decision_code,safe_message,support_code,visit_id,display_name,membership_label,server_time) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18)`, attempt.EventID, attempt.DeviceID, attempt.BranchID, attempt.SubjectReference, attempt.MemberID, attempt.ScoreBand, attempt.MatchScore, attempt.Offline, attempt.OccurredAt, attempt.RecordedAt, attempt.Decision.Granted, attempt.Decision.DecisionCode, attempt.Decision.SafeMessage, attempt.Decision.SupportCode, attempt.Decision.VisitID, attempt.Decision.DisplayName, attempt.Decision.MembershipLabel, attempt.Decision.ServerTime); err != nil {
		return fmt.Errorf("insert fallback access attempt: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO visits (id,member_id,branch_id,device_id,event_id,check_in_at,source,status) VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`, visit.ID, visit.MemberID, visit.BranchID, visit.DeviceID, visit.EventID, visit.CheckInAt, visit.Source, visit.Status); err != nil {
		return fmt.Errorf("insert fallback visit: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit access code: %w", err)
	}
	return nil
}

const shiftSelect = `SELECT id, staff_id, staff_name, branch_id, role, starts_at, ends_at, notes, status, created_by, created_at FROM shifts`

func scanShift(row scanner) (gym.Shift, error) {
	var sh gym.Shift
	err := row.Scan(&sh.ID, &sh.StaffID, &sh.StaffName, &sh.BranchID, &sh.Role, &sh.StartsAt, &sh.EndsAt, &sh.Notes, &sh.Status, &sh.CreatedBy, &sh.CreatedAt)
	return sh, err
}

func (s *Store) CreateShift(ctx context.Context, shift gym.Shift) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO shifts (id, staff_id, staff_name, branch_id, role, starts_at, ends_at, notes, status, created_by, created_at)
        VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`,
		shift.ID, shift.StaffID, shift.StaffName, shift.BranchID, shift.Role, shift.StartsAt, shift.EndsAt, shift.Notes, shift.Status, shift.CreatedBy, shift.CreatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return gym.ErrConflict
		}
		return fmt.Errorf("insert shift: %w", err)
	}
	return nil
}

func (s *Store) GetShift(ctx context.Context, id string) (gym.Shift, error) {
	shift, err := scanShift(s.db.QueryRowContext(ctx, shiftSelect+` WHERE id=$1`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return gym.Shift{}, gym.ErrNotFound
	}
	if err != nil {
		return gym.Shift{}, fmt.Errorf("get shift: %w", err)
	}
	return shift, nil
}

func (s *Store) ListShifts(ctx context.Context, branchID string, from, to time.Time) ([]gym.Shift, error) {
	query := shiftSelect + ` WHERE ($1 = '' OR branch_id = $1) AND ($2::timestamptz IS NULL OR starts_at >= $2) AND ($3::timestamptz IS NULL OR starts_at < $3) ORDER BY starts_at`
	var fromArg, toArg any
	if !from.IsZero() {
		fromArg = from
	}
	if !to.IsZero() {
		toArg = to
	}
	rows, err := s.db.QueryContext(ctx, query, branchID, fromArg, toArg)
	if err != nil {
		return nil, fmt.Errorf("list shifts: %w", err)
	}
	defer rows.Close()
	result := make([]gym.Shift, 0)
	for rows.Next() {
		shift, err := scanShift(rows)
		if err != nil {
			return nil, fmt.Errorf("scan shift: %w", err)
		}
		result = append(result, shift)
	}
	return result, rows.Err()
}

func (s *Store) UpdateShift(ctx context.Context, shift gym.Shift) error {
	result, err := s.db.ExecContext(ctx, `UPDATE shifts SET role=$2, starts_at=$3, ends_at=$4, notes=$5, status=$6 WHERE id=$1`,
		shift.ID, shift.Role, shift.StartsAt, shift.EndsAt, shift.Notes, shift.Status)
	if err != nil {
		return fmt.Errorf("update shift: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("update shift rows: %w", err)
	}
	if affected == 0 {
		return gym.ErrNotFound
	}
	return nil
}

func (s *Store) ListPTPackages(ctx context.Context) ([]gym.PTPackage, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT code,name,sessions,price_idr,active FROM pt_packages ORDER BY sessions, name`)
	if err != nil {
		return nil, fmt.Errorf("list pt packages: %w", err)
	}
	defer rows.Close()
	result := make([]gym.PTPackage, 0)
	for rows.Next() {
		var pkg gym.PTPackage
		if err := rows.Scan(&pkg.Code, &pkg.Name, &pkg.Sessions, &pkg.PriceIDR, &pkg.Active); err != nil {
			return nil, fmt.Errorf("scan pt package: %w", err)
		}
		result = append(result, pkg)
	}
	return result, rows.Err()
}

func (s *Store) GetPTPackage(ctx context.Context, code string) (gym.PTPackage, error) {
	var pkg gym.PTPackage
	err := s.db.QueryRowContext(ctx, `SELECT code,name,sessions,price_idr,active FROM pt_packages WHERE code=$1`, code).Scan(&pkg.Code, &pkg.Name, &pkg.Sessions, &pkg.PriceIDR, &pkg.Active)
	if errors.Is(err, sql.ErrNoRows) {
		return gym.PTPackage{}, gym.ErrNotFound
	}
	if err != nil {
		return gym.PTPackage{}, fmt.Errorf("get pt package: %w", err)
	}
	return pkg, nil
}

func (s *Store) SavePTPackage(ctx context.Context, pkg gym.PTPackage) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO pt_packages (code,name,sessions,price_idr,active) VALUES ($1,$2,$3,$4,$5)
        ON CONFLICT (code) DO UPDATE SET name=EXCLUDED.name, sessions=EXCLUDED.sessions, price_idr=EXCLUDED.price_idr, active=EXCLUDED.active, updated_at=now()`,
		pkg.Code, pkg.Name, pkg.Sessions, pkg.PriceIDR, pkg.Active)
	if err != nil {
		return fmt.Errorf("save pt package: %w", err)
	}
	return nil
}

const ptSessionSelect = `SELECT id, member_id, member_name, trainer_id, trainer_name, branch_id, package_code, package_name, starts_at, ends_at, status, notes, created_by, created_at FROM pt_sessions`

func scanPTSession(row scanner) (gym.PTSession, error) {
	var ps gym.PTSession
	err := row.Scan(&ps.ID, &ps.MemberID, &ps.MemberName, &ps.TrainerID, &ps.TrainerName, &ps.BranchID, &ps.PackageCode, &ps.PackageName, &ps.StartsAt, &ps.EndsAt, &ps.Status, &ps.Notes, &ps.CreatedBy, &ps.CreatedAt)
	return ps, err
}

func (s *Store) CreatePTSession(ctx context.Context, session gym.PTSession) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO pt_sessions (id, member_id, member_name, trainer_id, trainer_name, branch_id, package_code, package_name, starts_at, ends_at, status, notes, created_by, created_at)
        VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14)`,
		session.ID, session.MemberID, session.MemberName, session.TrainerID, session.TrainerName, session.BranchID, session.PackageCode, session.PackageName, session.StartsAt, session.EndsAt, session.Status, session.Notes, session.CreatedBy, session.CreatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return gym.ErrConflict
		}
		return fmt.Errorf("insert pt session: %w", err)
	}
	return nil
}

func (s *Store) GetPTSession(ctx context.Context, id string) (gym.PTSession, error) {
	session, err := scanPTSession(s.db.QueryRowContext(ctx, ptSessionSelect+` WHERE id=$1`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return gym.PTSession{}, gym.ErrNotFound
	}
	if err != nil {
		return gym.PTSession{}, fmt.Errorf("get pt session: %w", err)
	}
	return session, nil
}

func (s *Store) ListPTSessions(ctx context.Context, branchID, trainerID string, from, to time.Time) ([]gym.PTSession, error) {
	query := ptSessionSelect + ` WHERE ($1 = '' OR branch_id = $1) AND ($2 = '' OR trainer_id = $2) AND ($3::timestamptz IS NULL OR starts_at >= $3) AND ($4::timestamptz IS NULL OR starts_at < $4) ORDER BY starts_at`
	var fromArg, toArg any
	if !from.IsZero() {
		fromArg = from
	}
	if !to.IsZero() {
		toArg = to
	}
	rows, err := s.db.QueryContext(ctx, query, branchID, trainerID, fromArg, toArg)
	if err != nil {
		return nil, fmt.Errorf("list pt sessions: %w", err)
	}
	defer rows.Close()
	result := make([]gym.PTSession, 0)
	for rows.Next() {
		session, err := scanPTSession(rows)
		if err != nil {
			return nil, fmt.Errorf("scan pt session: %w", err)
		}
		result = append(result, session)
	}
	return result, rows.Err()
}

func (s *Store) UpdatePTSession(ctx context.Context, session gym.PTSession) error {
	result, err := s.db.ExecContext(ctx, `UPDATE pt_sessions SET starts_at=$2, ends_at=$3, status=$4, notes=$5 WHERE id=$1`,
		session.ID, session.StartsAt, session.EndsAt, session.Status, session.Notes)
	if err != nil {
		return fmt.Errorf("update pt session: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("update pt session rows: %w", err)
	}
	if affected == 0 {
		return gym.ErrNotFound
	}
	return nil
}

const classSelect = `SELECT id, title, branch_id, trainer_id, trainer_name, capacity, starts_at, ends_at, status, notes, created_by, created_at FROM classes`

func scanClass(row scanner) (gym.GymClass, error) {
	var c gym.GymClass
	err := row.Scan(&c.ID, &c.Title, &c.BranchID, &c.TrainerID, &c.TrainerName, &c.Capacity, &c.StartsAt, &c.EndsAt, &c.Status, &c.Notes, &c.CreatedBy, &c.CreatedAt)
	return c, err
}

func (s *Store) CreateClass(ctx context.Context, class gym.GymClass) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO classes (id,title,branch_id,trainer_id,trainer_name,capacity,starts_at,ends_at,status,notes,created_by,created_at)
        VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`,
		class.ID, class.Title, class.BranchID, class.TrainerID, class.TrainerName, class.Capacity, class.StartsAt, class.EndsAt, class.Status, class.Notes, class.CreatedBy, class.CreatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return gym.ErrConflict
		}
		return fmt.Errorf("insert class: %w", err)
	}
	return nil
}

func (s *Store) GetClass(ctx context.Context, id string) (gym.GymClass, error) {
	class, err := scanClass(s.db.QueryRowContext(ctx, classSelect+` WHERE id=$1`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return gym.GymClass{}, gym.ErrNotFound
	}
	if err != nil {
		return gym.GymClass{}, fmt.Errorf("get class: %w", err)
	}
	return class, nil
}

func (s *Store) ListClasses(ctx context.Context, branchID string, from, to time.Time) ([]gym.GymClass, error) {
	query := classSelect + ` WHERE ($1 = '' OR branch_id = $1) AND ($2::timestamptz IS NULL OR starts_at >= $2) AND ($3::timestamptz IS NULL OR starts_at < $3) ORDER BY starts_at`
	var fromArg, toArg any
	if !from.IsZero() {
		fromArg = from
	}
	if !to.IsZero() {
		toArg = to
	}
	rows, err := s.db.QueryContext(ctx, query, branchID, fromArg, toArg)
	if err != nil {
		return nil, fmt.Errorf("list classes: %w", err)
	}
	defer rows.Close()
	result := make([]gym.GymClass, 0)
	for rows.Next() {
		class, err := scanClass(rows)
		if err != nil {
			return nil, fmt.Errorf("scan class: %w", err)
		}
		result = append(result, class)
	}
	return result, rows.Err()
}

func (s *Store) UpdateClass(ctx context.Context, class gym.GymClass) error {
	result, err := s.db.ExecContext(ctx, `UPDATE classes SET title=$2, capacity=$3, starts_at=$4, ends_at=$5, status=$6, notes=$7 WHERE id=$1`,
		class.ID, class.Title, class.Capacity, class.StartsAt, class.EndsAt, class.Status, class.Notes)
	if err != nil {
		return fmt.Errorf("update class: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("update class rows: %w", err)
	}
	if affected == 0 {
		return gym.ErrNotFound
	}
	return nil
}

func scanBooking(row scanner) (gym.ClassBooking, error) {
	var b gym.ClassBooking
	err := row.Scan(&b.ID, &b.ClassID, &b.MemberID, &b.MemberName, &b.Status, &b.Position, &b.BookedAt, &b.DecidedBy)
	return b, err
}

const bookingSelect = `SELECT id, class_id, member_id, member_name, status, position, booked_at, decided_by FROM class_bookings`

func (s *Store) ListBookingsByClass(ctx context.Context, classID string) ([]gym.ClassBooking, error) {
	rows, err := s.db.QueryContext(ctx, bookingSelect+` WHERE class_id=$1 ORDER BY booked_at`, classID)
	if err != nil {
		return nil, fmt.Errorf("list bookings: %w", err)
	}
	defer rows.Close()
	result := make([]gym.ClassBooking, 0)
	for rows.Next() {
		b, err := scanBooking(rows)
		if err != nil {
			return nil, fmt.Errorf("scan booking: %w", err)
		}
		result = append(result, b)
	}
	return result, rows.Err()
}

func (s *Store) GetBooking(ctx context.Context, id string) (gym.ClassBooking, error) {
	b, err := scanBooking(s.db.QueryRowContext(ctx, bookingSelect+` WHERE id=$1`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return gym.ClassBooking{}, gym.ErrNotFound
	}
	if err != nil {
		return gym.ClassBooking{}, fmt.Errorf("get booking: %w", err)
	}
	return b, nil
}

func (s *Store) BookClass(ctx context.Context, booking gym.ClassBooking, capacity int) (gym.ClassBooking, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return gym.ClassBooking{}, fmt.Errorf("begin booking: %w", err)
	}
	defer tx.Rollback()
	// Serialize concurrent bookings for the same class.
	var lockedID string
	if err := tx.QueryRowContext(ctx, `SELECT id FROM classes WHERE id=$1 FOR UPDATE`, booking.ClassID).Scan(&lockedID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return gym.ClassBooking{}, gym.ErrNotFound
		}
		return gym.ClassBooking{}, fmt.Errorf("lock class: %w", err)
	}
	var dup bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM class_bookings WHERE class_id=$1 AND member_id=$2 AND status IN ('BOOKED','WAITLISTED'))`, booking.ClassID, booking.MemberID).Scan(&dup); err != nil {
		return gym.ClassBooking{}, fmt.Errorf("check duplicate booking: %w", err)
	}
	if dup {
		return gym.ClassBooking{}, gym.ErrConflict
	}
	var booked, waitlisted int
	if err := tx.QueryRowContext(ctx, `SELECT
        count(*) FILTER (WHERE status='BOOKED'),
        count(*) FILTER (WHERE status='WAITLISTED')
        FROM class_bookings WHERE class_id=$1`, booking.ClassID).Scan(&booked, &waitlisted); err != nil {
		return gym.ClassBooking{}, fmt.Errorf("count bookings: %w", err)
	}
	if booked < capacity {
		booking.Status = gym.BookingBooked
		booking.Position = 0
	} else {
		booking.Status = gym.BookingWaitlisted
		booking.Position = waitlisted + 1
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO class_bookings (id,class_id,member_id,member_name,status,position,booked_at,decided_by) VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
		booking.ID, booking.ClassID, booking.MemberID, booking.MemberName, booking.Status, booking.Position, booking.BookedAt, booking.DecidedBy); err != nil {
		return gym.ClassBooking{}, fmt.Errorf("insert booking: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return gym.ClassBooking{}, fmt.Errorf("commit booking: %w", err)
	}
	return booking, nil
}

func (s *Store) CancelBooking(ctx context.Context, bookingID string) (gym.ClassBooking, bool, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return gym.ClassBooking{}, false, fmt.Errorf("begin cancel: %w", err)
	}
	defer tx.Rollback()
	booking, err := scanBooking(tx.QueryRowContext(ctx, bookingSelect+` WHERE id=$1`, bookingID))
	if errors.Is(err, sql.ErrNoRows) {
		return gym.ClassBooking{}, false, gym.ErrNotFound
	}
	if err != nil {
		return gym.ClassBooking{}, false, fmt.Errorf("get booking for cancel: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `SELECT id FROM classes WHERE id=$1 FOR UPDATE`, booking.ClassID); err != nil {
		return gym.ClassBooking{}, false, fmt.Errorf("lock class: %w", err)
	}
	wasBooked := booking.Status == gym.BookingBooked
	if _, err := tx.ExecContext(ctx, `UPDATE class_bookings SET status='CANCELLED' WHERE id=$1`, bookingID); err != nil {
		return gym.ClassBooking{}, false, fmt.Errorf("cancel booking: %w", err)
	}
	var promoted gym.ClassBooking
	didPromote := false
	if wasBooked {
		head, err := scanBooking(tx.QueryRowContext(ctx, bookingSelect+` WHERE class_id=$1 AND status='WAITLISTED' ORDER BY position, booked_at LIMIT 1`, booking.ClassID))
		if err == nil {
			if _, err := tx.ExecContext(ctx, `UPDATE class_bookings SET status='BOOKED', position=0 WHERE id=$1`, head.ID); err != nil {
				return gym.ClassBooking{}, false, fmt.Errorf("promote booking: %w", err)
			}
			head.Status = gym.BookingBooked
			head.Position = 0
			promoted = head
			didPromote = true
		} else if !errors.Is(err, sql.ErrNoRows) {
			return gym.ClassBooking{}, false, fmt.Errorf("find waitlist head: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return gym.ClassBooking{}, false, fmt.Errorf("commit cancel: %w", err)
	}
	return promoted, didPromote, nil
}

func (s *Store) UpdateBooking(ctx context.Context, booking gym.ClassBooking) error {
	result, err := s.db.ExecContext(ctx, `UPDATE class_bookings SET status=$2, position=$3 WHERE id=$1`, booking.ID, booking.Status, booking.Position)
	if err != nil {
		return fmt.Errorf("update booking: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("update booking rows: %w", err)
	}
	if affected == 0 {
		return gym.ErrNotFound
	}
	return nil
}

func (s *Store) SeedDemo(ctx context.Context, branches []gym.Branch, members []gym.Member) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin seed: %w", err)
	}
	defer tx.Rollback()
	for _, branch := range branches {
		_, err := tx.ExecContext(ctx, `INSERT INTO branches (id,code,name,city,timezone,status,capacity) VALUES ($1,$2,$3,$4,$5,$6,$7) ON CONFLICT (id) DO NOTHING`, branch.ID, branch.Code, branch.Name, branch.City, branch.Timezone, branch.Status, branch.Capacity)
		if err != nil {
			return fmt.Errorf("seed branch: %w", err)
		}
	}
	for _, member := range members {
		var exists bool
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM members WHERE id=$1)`, member.ID).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			if err := upsertMember(ctx, tx, member); err != nil {
				return err
			}
		}
	}
	devices := []gym.Device{
		{ID: "device-jks-kiosk-01", BranchID: "branch-jkt-selatan", Name: "Kiosk Jakarta Selatan 01"},
		{ID: "device-bks-kiosk-01", BranchID: "branch-bekasi", Name: "Kiosk Bekasi Barat 01"},
		{ID: "device-bdg-kiosk-01", BranchID: "branch-bandung", Name: "Kiosk Bandung Dago 01"},
	}
	for _, device := range devices {
		_, err = tx.ExecContext(ctx, `INSERT INTO devices (id,branch_id,name,token_hash,active,app_version,minimum_app_version,scanner_status,created_at) VALUES ($1,$2,$3,$4,true,1,1,'READY',now()) ON CONFLICT (id) DO NOTHING`, device.ID, device.BranchID, device.Name, gym.HashDeviceToken("gymops-kiosk-demo-token"))
		if err != nil {
			return fmt.Errorf("seed device: %w", err)
		}
	}
	for reference, memberID := range map[string]string{"subject-active-001": "member-001", "subject-expired-002": "member-005"} {
		if _, err := tx.ExecContext(ctx, `INSERT INTO biometric_subjects (reference,member_id,active,created_at) VALUES ($1,$2,true,now()) ON CONFLICT (reference) DO NOTHING`, reference, memberID); err != nil {
			return fmt.Errorf("seed biometric subject: %w", err)
		}
	}
	for _, visit := range gym.DemoVisits(time.Now().UTC(), members) {
		if _, err := tx.ExecContext(ctx, `INSERT INTO visits (id,member_id,branch_id,device_id,event_id,check_in_at,source,status) VALUES ($1,$2,$3,$4,$5,$6,$7,$8) ON CONFLICT (id) DO NOTHING`, visit.ID, visit.MemberID, visit.BranchID, visit.DeviceID, visit.EventID, visit.CheckInAt, visit.Source, visit.Status); err != nil {
			return fmt.Errorf("seed demo visit: %w", err)
		}
	}
	if _, err := tx.ExecContext(ctx, `UPDATE members m SET last_visit_at=summary.last_visit_at, visits_30_days=summary.visits_30_days FROM (SELECT member_id, max(check_in_at) FILTER (WHERE status <> 'VOIDED') AS last_visit_at, count(*) FILTER (WHERE status <> 'VOIDED' AND check_in_at >= now() - interval '30 days')::integer AS visits_30_days FROM visits GROUP BY member_id) summary WHERE m.id=summary.member_id`); err != nil {
		return fmt.Errorf("refresh demo member attendance summary: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit seed: %w", err)
	}
	return nil
}
