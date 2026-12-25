import { FormEvent, useCallback, useEffect, useMemo, useState } from "react";
import {
  Activity,
  AlertTriangle,
  ArrowLeft,
  ArrowUpRight,
  Ban,
  BarChart3,
  Building2,
  CalendarClock,
  CalendarDays,
  Check,
  ChevronLeft,
  ChevronRight,
  CircleDollarSign,
  ClipboardCheck,
  Copy,
  Download,
  Dumbbell,
  FileCheck,
  FileText,
  Fingerprint,
  Gavel,
  HeartPulse,
  KeyRound,
  LayoutDashboard,
  LoaderCircle,
  LockKeyhole,
  LogOut,
  Mail,
  MapPin,
  Menu,
  Phone,
  Plus,
  Power,
  ReceiptText,
  Repeat,
  Search,
  ShieldAlert,
  ShieldCheck,
  Snowflake,
  Sparkles,
  Sun,
  Tags,
  Undo2,
  UserCog,
  UserRound,
  UsersRound,
  X,
} from "lucide-react";
import { Link, NavLink, Route, Routes, useParams } from "react-router-dom";
import { api } from "./api";
import { Sidebar } from "./Sidebar";
import type { AnalyticsSummary, ApprovalRequest, AssignableStaff, Branch, ClassBooking, CashConfirmation, CreateBranchInput, CreateStaffInput, DashboardSummary, DataQualityReport, Device, Document, GymClass, MemberConsentStatus, Member, MemberProfile, Plan, PTPackage, PTSession, RegisterMemberInput, Role, SessionUser, Shift, Staff, Trainer, Visit } from "./types";

const roleOptions: { value: Role; label: string }[] = [
  { value: "SUPERADMIN", label: "Superadmin" },
  { value: "AREA_MANAGER", label: "Area manager" },
  { value: "BRANCH_ADMIN", label: "Admin cabang" },
  { value: "FRONT_DESK", label: "Front desk" },
  { value: "TRAINER", label: "Trainer" },
];

function canApproveRole(role: Role) { return role === "SUPERADMIN" || role === "AREA_MANAGER" || role === "BRANCH_ADMIN"; }

type LifecycleAction = "renew" | "reactivate" | "freeze" | "unfreeze" | "cancel";

const idr = new Intl.NumberFormat("id-ID");
const dateFormat = new Intl.DateTimeFormat("id-ID", { day: "2-digit", month: "short", year: "numeric" });
const visitTimeFormat = new Intl.DateTimeFormat("id-ID", { day: "2-digit", month: "short", year: "numeric", hour: "2-digit", minute: "2-digit" });
const dashboardDateFormat = new Intl.DateTimeFormat("id-ID", { weekday: "long", day: "2-digit", month: "long", year: "numeric" });

type Toast = { kind: "success" | "error"; message: string } | null;
type SortDirection = "asc" | "desc";

function filterAndSort<T>(items: T[], query: string, searchable: (item: T) => string, sortable = searchable, direction: SortDirection = "asc") {
  const normalizedQuery = query.trim().toLocaleLowerCase("id-ID");
  return items
    .filter((item) => !normalizedQuery || searchable(item).toLocaleLowerCase("id-ID").includes(normalizedQuery))
    .slice()
    .sort((left, right) => sortable(left).localeCompare(sortable(right), "id-ID", { numeric: true }) * (direction === "asc" ? 1 : -1));
}

function DirectoryControls({ id, query, onQueryChange, sort, onSortChange, placeholder, resultCount, label }: { id: string; query: string; onQueryChange: (value: string) => void; sort: SortDirection; onSortChange: (value: SortDirection) => void; placeholder: string; resultCount: number; label: string }) {
  return <div className="directory-controls">
    <label className="search-box" htmlFor={id}><Search size={18} /><span className="sr-only">Cari {label}</span><input id={id} type="search" value={query} onChange={(event) => onQueryChange(event.target.value)} placeholder={placeholder} /></label>
    <span className="directory-controls__count" aria-live="polite">{resultCount} {label}</span>
    <label className="directory-controls__sort"><span>Urutkan</span><select value={sort} onChange={(event) => onSortChange(event.target.value as SortDirection)}><option value="asc">A–Z</option><option value="desc">Z–A</option></select></label>
  </div>;
}

function useDialogAccessibilityManager() {
  useEffect(() => {
    let activeDialog: HTMLElement | null = null;
    let opener: HTMLElement | null = null;
    let disposed = false;
    const focusableSelector = 'button:not([disabled]), [href], input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])';

    function topDialog() {
      if (typeof document === "undefined") return null;
      const dialogs = document.querySelectorAll<HTMLElement>('.dialog[role="dialog"]');
      return dialogs.length ? dialogs[dialogs.length - 1] : null;
    }

    function syncDialog() {
      if (disposed) return;
      const nextDialog = topDialog();
      if (nextDialog === activeDialog) return;
      if (!nextDialog) {
        const restoreTarget = opener;
        activeDialog = null;
        opener = null;
        if (restoreTarget?.isConnected) window.requestAnimationFrame(() => restoreTarget.focus());
        return;
      }
      opener = document.activeElement instanceof HTMLElement && !nextDialog.contains(document.activeElement) ? document.activeElement : opener;
      activeDialog = nextDialog;
      if (!activeDialog.hasAttribute("tabindex")) activeDialog.tabIndex = -1;
      window.requestAnimationFrame(() => {
        const preferred = activeDialog?.querySelector<HTMLElement>('[autofocus], input:not([disabled]), select:not([disabled]), textarea:not([disabled]), button:not([disabled])');
        (preferred ?? activeDialog)?.focus();
      });
    }

    function handleKeyDown(event: KeyboardEvent) {
      const dialog = topDialog();
      if (!dialog) return;
      if (event.key === "Escape") {
        event.preventDefault();
        dialog.querySelector<HTMLButtonElement>('.dialog__close, .dialog__actions button[type="button"]')?.click();
        return;
      }
      if (event.key !== "Tab") return;
      const focusable = Array.from(dialog.querySelectorAll<HTMLElement>(focusableSelector)).filter((element) => element.getClientRects().length > 0);
      if (focusable.length === 0) { event.preventDefault(); dialog.focus(); return; }
      const first = focusable[0];
      const last = focusable[focusable.length - 1];
      if (event.shiftKey && document.activeElement === first) { event.preventDefault(); last.focus(); }
      else if (!event.shiftKey && document.activeElement === last) { event.preventDefault(); first.focus(); }
    }

    function rememberOutsideFocus(event: FocusEvent) {
      if (!topDialog() && event.target instanceof HTMLElement) opener = event.target;
    }

    const observer = new MutationObserver(syncDialog);
    observer.observe(document.body, { childList: true, subtree: true });
    document.addEventListener("keydown", handleKeyDown);
    document.addEventListener("focusin", rememberOutsideFocus);
    syncDialog();
    return () => { disposed = true; observer.disconnect(); document.removeEventListener("keydown", handleKeyDown); document.removeEventListener("focusin", rememberOutsideFocus); };
  }, []);
}

function usePagination<T>(items: T[], resetKey = "", initialPageSize = 10) {
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(initialPageSize);
  const totalPages = Math.max(1, Math.ceil(items.length / pageSize));

  useEffect(() => { setPage(1); }, [resetKey]);
  useEffect(() => { setPage((current) => Math.min(current, totalPages)); }, [totalPages]);

  const pageItems = useMemo(() => {
    const start = (page - 1) * pageSize;
    return items.slice(start, start + pageSize);
  }, [items, page, pageSize]);

  return { page, pageSize, pageItems, totalPages, setPage, setPageSize };
}

function DataPagination({ page, pageSize, totalItems, totalPages, label = "data", onPageChange, onPageSizeChange }: { page: number; pageSize: number; totalItems: number; totalPages: number; label?: string; onPageChange: (page: number) => void; onPageSizeChange: (size: number) => void }) {
  const start = totalItems === 0 ? 0 : (page - 1) * pageSize + 1;
  const end = Math.min(totalItems, page * pageSize);
  const firstVisible = Math.max(1, Math.min(page - 2, totalPages - 4));
  const pages = Array.from({ length: Math.min(5, totalPages) }, (_, index) => firstVisible + index);

  return <nav className="data-pagination" aria-label={`Pagination ${label}`}>
    <span className="data-pagination__summary">{start}–{end} dari {totalItems} {label}</span>
    <div className="data-pagination__pages">
      <button type="button" className="pagination-button" aria-label="Halaman sebelumnya" disabled={page === 1} onClick={() => onPageChange(page - 1)}><ChevronLeft size={16} /></button>
      {pages.map((number) => <button type="button" className={`pagination-button${number === page ? " pagination-button--active" : ""}`} aria-current={number === page ? "page" : undefined} key={number} onClick={() => onPageChange(number)}>{number}</button>)}
      <button type="button" className="pagination-button" aria-label="Halaman berikutnya" disabled={page === totalPages} onClick={() => onPageChange(page + 1)}><ChevronRight size={16} /></button>
    </div>
    <label className="data-pagination__size"><span>Baris</span><select value={pageSize} onChange={(event) => { onPageSizeChange(Number(event.target.value)); onPageChange(1); }}><option value="10">10</option><option value="25">25</option><option value="50">50</option></select></label>
  </nav>;
}

export function App() {
  useDialogAccessibilityManager();
  const [user, setUser] = useState<SessionUser | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    api.session().then(setUser).catch(() => setUser(null)).finally(() => setLoading(false));
  }, []);

  if (loading) return <div className="auth-loading" role="status"><span className="brand__mark"><Dumbbell /></span><LoaderCircle className="spin" /> Menyiapkan ruang kerja…</div>;
  if (!user) return <LoginPage onAuthenticated={setUser} />;
  return <WorkspaceApp user={user} onLogout={() => setUser(null)} />;
}

function WorkspaceApp({ user, onLogout }: { user: SessionUser; onLogout: () => void }) {
  const [branches, setBranches] = useState<Branch[]>([]);
  const [plans, setPlans] = useState<Plan[]>([]);
  const [branchId, setBranchId] = useState("");
  const [toast, setToast] = useState<Toast>(null);

  const loadBranches = useCallback(
    () => api.branches().then(setBranches).catch((error: Error) => setToast({ kind: "error", message: error.message })),
    [],
  );

  useEffect(() => {
    void loadBranches();
    api.plans().then(setPlans).catch(() => setPlans([]));
  }, [loadBranches]);

  useEffect(() => {
    if (!toast) return;
    const timeout = window.setTimeout(() => setToast(null), 4200);
    return () => window.clearTimeout(timeout);
  }, [toast]);

  const branchName = branches.find((branch) => branch.id === branchId)?.name ?? "Semua cabang";

  return (
    <div className="app-shell">
      <a className="skip-link" href="#main-content">Lewati ke konten utama</a>
      <Sidebar user={user} onLogout={onLogout} />

      <main className="main" id="main-content">
        <header className="topbar">
          <div className="branch-control">
            <Building2 size={18} />
            <label htmlFor="branch-select" className="sr-only">Pilih cabang</label>
            <select id="branch-select" value={branchId} onChange={(event) => setBranchId(event.target.value)}>
              <option value="">Semua cabang</option>
              {branches.map((branch) => <option value={branch.id} key={branch.id}>{branch.name}</option>)}
            </select>
          </div>
          <div className="system-status"><span /> Sistem operasional</div>
        </header>

        <Routes>
          <Route path="/" element={<Dashboard user={user} branchId={branchId} branchName={branchName} branches={branches} plans={plans} setToast={setToast} />} />
          <Route path="/members" element={<Members branchId={branchId} branches={branches} plans={plans} setToast={setToast} />} />
          <Route path="/members/:memberId" element={<MemberDetail setToast={setToast} user={user} plans={plans} />} />
          <Route path="/attendance" element={<AttendancePage branchId={branchId} branches={branches} user={user} setToast={setToast} />} />
          <Route path="/personal-trainer" element={<PTPage branchId={branchId} branches={branches} user={user} setToast={setToast} />} />
          {(canApproveRole(user.role) || user.role === "FRONT_DESK") && <Route path="/classes" element={<ClassesPage branchId={branchId} branches={branches} setToast={setToast} />} />}
          {canApproveRole(user.role) && <Route path="/analytics" element={<AnalyticsPage branchId={branchId} branchName={branchName} setToast={setToast} />} />}
          {canApproveRole(user.role) && <Route path="/reports" element={<ReportsPage branchId={branchId} branchName={branchName} setToast={setToast} />} />}
          {canApproveRole(user.role) && <Route path="/shifts" element={<ShiftsPage branchId={branchId} branches={branches} setToast={setToast} />} />}
          {canApproveRole(user.role) && <Route path="/approvals" element={<ApprovalsPage branches={branches} setToast={setToast} currentUserId={user.id} />} />}
          {user.role === "SUPERADMIN" && <Route path="/plans" element={<PlansPage setToast={setToast} onChanged={() => api.plans().then(setPlans).catch(() => {})} />} />}
          {user.role === "SUPERADMIN" && <Route path="/documents" element={<DocumentsPage setToast={setToast} />} />}
          {user.role === "SUPERADMIN" && <Route path="/staff" element={<StaffPage branches={branches} setToast={setToast} currentUserId={user.id} />} />}
          {user.role === "SUPERADMIN" && <Route path="/branches" element={<BranchesPage branches={branches} setToast={setToast} onChanged={loadBranches} />} />}
		  {user.role === "SUPERADMIN" && <Route path="/devices" element={<DevicesPage branches={branches} setToast={setToast} />} />}
        </Routes>
      </main>

      {toast && <div className={`toast toast--${toast.kind}`} role="status">{toast.kind === "success" ? <Check /> : <AlertTriangle />}{toast.message}</div>}
    </div>
  );
}

function LoginPage({ onAuthenticated }: { onAuthenticated: (user: SessionUser) => void }) {
  const [email, setEmail] = useState(import.meta.env.DEV ? "admin@gymops.local" : "");
  const [password, setPassword] = useState(import.meta.env.DEV ? "GymOpsDemo!2026" : "");
  const [challengeId, setChallengeId] = useState("");
  const [code, setCode] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState("");

  async function submit(event: FormEvent) {
    event.preventDefault(); setSubmitting(true); setError("");
    try {
      if (challengeId) { onAuthenticated(await api.verifyMFA(challengeId, code)); return; }
      const result = await api.login(email, password);
      if (result.mfaRequired && result.challengeId) { setChallengeId(result.challengeId); setSubmitting(false); return; }
      onAuthenticated(result.user);
    } catch (nextError) { setError((nextError as Error).message); setSubmitting(false); }
  }

  return <main className="login-page">
    <section className="login-story" aria-label="Tentang GymOps">
      <div className="brand brand--login"><span className="brand__mark"><Dumbbell size={21} /></span><span><strong>GYM</strong>OPS</span></div>
      <div><span className="login-kicker">MULTI-BRANCH CONTROL ROOM</span><h1>Satu pusat kendali.<br /><em>Semua cabang.</em></h1><p>Member, kehadiran, retensi, dan operasi harian tersambung dalam satu alur yang dapat diaudit.</p></div>
      <div className="login-signal"><ShieldCheck /><span><strong>Session terlindungi</strong><small>HttpOnly cookie · CSRF · role & branch scope</small></span></div>
    </section>
    <section className="login-form-wrap">
      <form className="login-form" onSubmit={submit}>
        <span className="dialog__icon"><LockKeyhole /></span>
        <span className="eyebrow">AKSES INTERNAL</span>
        <h2>{challengeId ? "Verifikasi MFA" : "Masuk ke GymOps"}</h2>
        <p>{challengeId ? "Masukkan 6 digit kode dari aplikasi authenticator." : "Gunakan akun staf yang telah ditugaskan ke cabang Anda."}</p>
        {challengeId ? <Field label="Kode autentikasi"><input inputMode="numeric" pattern="[0-9]{6}" maxLength={6} autoFocus required value={code} onChange={(event) => setCode(event.target.value.replace(/\D/g, ""))} placeholder="000000" /></Field> : <>
          <Field label="Email"><input type="email" autoComplete="username" required value={email} onChange={(event) => setEmail(event.target.value)} /></Field>
          <Field label="Password"><input type="password" autoComplete="current-password" required value={password} onChange={(event) => setPassword(event.target.value)} /></Field>
        </>}
        {error && <div className="form-error"><AlertTriangle size={16} />{error}</div>}
        <button className="button button--primary login-submit" disabled={submitting}>{submitting ? <LoaderCircle className="spin" /> : <ShieldCheck />} {challengeId ? "Verifikasi & masuk" : "Masuk aman"}</button>
        {challengeId && <button type="button" className="login-back" onClick={() => { setChallengeId(""); setCode(""); setError(""); }}>Kembali ke login</button>}
        {import.meta.env.DEV && <div className="demo-credentials"><strong>Demo lokal</strong><span>admin@gymops.local</span><span>GymOpsDemo!2026</span></div>}
      </form>
    </section>
  </main>;
}

function Dashboard({ user, branchId, branchName, branches, plans, setToast }: { user: SessionUser; branchId: string; branchName: string; branches: Branch[]; plans: Plan[]; setToast: (toast: Toast) => void }) {
  const [summary, setSummary] = useState<DashboardSummary | null>(null);
  const [members, setMembers] = useState<Member[]>([]);
  const [loading, setLoading] = useState(true);
  const [selected, setSelected] = useState<Member | null>(null);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const [nextSummary, nextMembers] = await Promise.all([api.dashboard(branchId), api.members(branchId)]);
      setSummary(nextSummary);
      setMembers(nextMembers);
    } catch (error) {
      setToast({ kind: "error", message: (error as Error).message });
    } finally {
      setLoading(false);
    }
  }, [branchId, setToast]);

  useEffect(() => { void load(); }, [load]);

  const pending = members.filter((member) => member.membership.status === "PENDING_CASH");
  const risky = members.filter((member) => member.retentionRisk === "HIGH");
  const riskPage = usePagination(risky, branchId);
  const occupancy = summary ? Math.min(100, Math.round((summary.occupancy / summary.occupancyCapacity) * 100)) : 0;

  return (
    <div className="page">
      <PageHeading eyebrow="PUSAT KENDALI" title={`Selamat pagi, ${user.name.split(" ")[0]}`} description={`${branchName} · ${dashboardDateFormat.format(new Date())}`} />
      {loading || !summary ? <LoadingState /> : <>
        <section className="metric-grid" aria-label="Ringkasan operasional">
          <Metric icon={<UsersRound />} label="Member aktif" value={summary.activeMembers.toLocaleString("id-ID")} detail="status aktif saat ini" tone="lime" />
          <Metric icon={<Fingerprint />} label="Kunjungan hari ini" value={summary.visitsToday.toLocaleString("id-ID")} detail="dari semua akses masuk" tone="blue" />
          <Metric icon={<CircleDollarSign />} label="Menunggu cash" value={summary.pendingCash.toLocaleString("id-ID")} detail="perlu konfirmasi staf" tone="amber" />
          <Metric icon={<Activity />} label="Retensi" value={`${summary.retentionRate}%`} detail={`${summary.atRiskMembers} member berisiko`} tone="violet" />
        </section>

        <section className="dashboard-grid">
          <article className="panel panel--occupancy">
            <PanelHeading icon={<Activity />} title="Kapasitas saat ini" subtitle="Estimasi berdasarkan akses masuk" />
            <div className="occupancy-number"><strong>{summary.occupancy}</strong><span>/ {summary.occupancyCapacity} orang</span></div>
            <div className="progress-track"><span style={{ width: `${occupancy}%` }} /></div>
            <div className="occupancy-foot"><span>{occupancy}% terisi</span><strong className="healthy-dot">Normal</strong></div>
            <div className="mini-bars" aria-label="Tren kapasitas per jam">
              {[26, 35, 53, 72, 59, 45, 38, 63, 82, 69, 48, 31].map((height, index) => <span key={index} style={{ height: `${height}%` }} />)}
            </div>
            <div className="mini-axis"><span>06.00</span><span>12.00</span><span>18.00</span><span>22.00</span></div>
          </article>

          <article className="panel">
            <PanelHeading icon={<CircleDollarSign />} title="Konfirmasi cash" subtitle="Antrean aktivasi membership" action={<NavLink to="/members">Lihat semua <ArrowUpRight size={15} /></NavLink>} />
            <div className="queue-list">
              {pending.length === 0 ? <EmptyInline text="Tidak ada pembayaran cash yang menunggu." /> : pending.slice(0, 4).map((member) => (
                <button className="queue-item" key={member.id} onClick={() => setSelected(member)}>
                  <MemberAvatar name={member.fullName} />
                  <span><strong>{member.fullName}</strong><small>{member.membership.planName}</small></span>
                  <b>Proses</b>
                </button>
              ))}
            </div>
          </article>

          <article className="panel panel--wide">
            <PanelHeading icon={<AlertTriangle />} title="Perlu perhatian" subtitle="Member dengan sinyal risiko tinggi" action={<span className="panel-count">{risky.length} orang</span>} />
            <div className="risk-table table-scroll">
              <table>
                <thead><tr><th>Member</th><th>Cabang</th><th>Kunjungan 30 hari</th><th>Kunjungan terakhir</th><th>Status</th></tr></thead>
                <tbody>{riskPage.pageItems.map((member) => (
                  <tr key={member.id}>
                    <td><div className="member-cell"><MemberAvatar name={member.fullName} /><span><strong>{member.fullName}</strong><small>{member.memberNumber}</small></span></div></td>
                    <td>{branches.find((branch) => branch.id === member.homeBranchId)?.name ?? "—"}</td>
                    <td>{member.visits30Days} kali</td>
                    <td>{member.lastVisitAt ? dateFormat.format(new Date(member.lastVisitAt)) : "Belum pernah"}</td>
                    <td><StatusBadge status="HIGH" /></td>
                  </tr>
                ))}</tbody>
              </table>
            </div>
            <DataPagination page={riskPage.page} pageSize={riskPage.pageSize} totalItems={risky.length} totalPages={riskPage.totalPages} label="member berisiko" onPageChange={riskPage.setPage} onPageSizeChange={riskPage.setPageSize} />
          </article>
        </section>
      </>}
      {selected && <CashDialog member={selected} plans={plans} onClose={() => setSelected(null)} onSuccess={() => { setSelected(null); setToast({ kind: "success", message: `${selected.fullName} berhasil diaktifkan.` }); void load(); }} />}
    </div>
  );
}

function Members({ branchId, branches, plans, setToast }: { branchId: string; branches: Branch[]; plans: Plan[]; setToast: (toast: Toast) => void }) {
  const [members, setMembers] = useState<Member[]>([]);
  const [query, setQuery] = useState("");
  const [loading, setLoading] = useState(true);
  const [registerOpen, setRegisterOpen] = useState(false);
  const [cashMember, setCashMember] = useState<Member | null>(null);

  const load = useCallback(async () => {
    setLoading(true);
    try { setMembers(await api.members(branchId, query)); }
    catch (error) { setToast({ kind: "error", message: (error as Error).message }); }
    finally { setLoading(false); }
  }, [branchId, query, setToast]);

  useEffect(() => {
    const timeout = window.setTimeout(() => void load(), 250);
    return () => window.clearTimeout(timeout);
  }, [load]);

  const counts = useMemo(() => ({ active: members.filter((m) => m.status === "ACTIVE").length, pending: members.filter((m) => m.membership.status === "PENDING_CASH").length }), [members]);
  const memberPage = usePagination(members, `${branchId}|${query}`);

  return (
    <div className="page">
      <PageHeading eyebrow="MEMBER" title="Direktori member" description={`${members.length} data ditemukan · ${counts.active} aktif · ${counts.pending} menunggu cash`} action={<button className="button button--primary" onClick={() => setRegisterOpen(true)}><Plus size={18} /> Tambah member</button>} />
      <section className="panel member-panel">
        <div className="toolbar">
          <label className="search-box"><Search size={18} /><span className="sr-only">Cari member</span><input value={query} onChange={(event) => setQuery(event.target.value)} placeholder="Cari nama, nomor, atau telepon…" /></label>
          <span className="toolbar-note"><ClipboardCheck size={17} /> Data operasional realtime</span>
        </div>
        {loading ? <LoadingState compact /> : members.length === 0 ? <EmptyInline text="Member tidak ditemukan. Coba kata kunci lain." /> : (
          <><div className="table-scroll">
            <table className="member-table">
              <thead><tr><th>Member</th><th>Cabang asal</th><th>Membership</th><th>Aktif sejak</th><th>Fingerprint</th><th><span className="sr-only">Aksi</span></th></tr></thead>
              <tbody>{memberPage.pageItems.map((member) => (
                <tr key={member.id}>
                  <td><div className="member-cell"><MemberAvatar name={member.fullName} /><span><strong>{member.fullName}</strong><small>{member.memberNumber} · {member.phone}</small></span></div></td>
                  <td>{branches.find((branch) => branch.id === member.homeBranchId)?.name ?? "—"}</td>
                  <td><StatusBadge status={member.membership.status} /><small className="table-subtext">{member.membership.planName}</small></td>
                  <td>{member.currentActiveSince ? dateFormat.format(new Date(member.currentActiveSince)) : "—"}</td>
                  <td><span className={`fingerprint-state fingerprint-state--${member.fingerprintState.toLowerCase()}`}><Fingerprint size={16} />{fingerprintLabel(member.fingerprintState)}</span></td>
                  <td><div className="row-actions">{member.membership.status === "PENDING_CASH" && <button className="button button--small" onClick={() => setCashMember(member)}>Konfirmasi cash</button>}<Link className="icon-button row-action" to={`/members/${member.id}`} aria-label={`Lihat ${member.fullName}`}><ArrowUpRight size={18} /></Link></div></td>
                </tr>
              ))}</tbody>
            </table>
          </div><DataPagination page={memberPage.page} pageSize={memberPage.pageSize} totalItems={members.length} totalPages={memberPage.totalPages} label="member" onPageChange={memberPage.setPage} onPageSizeChange={memberPage.setPageSize} /></>
        )}
      </section>
      {registerOpen && <RegisterDialog branches={branches} plans={plans} defaultBranchId={branchId} onClose={() => setRegisterOpen(false)} onSuccess={(member) => { setRegisterOpen(false); setToast({ kind: "success", message: `${member.fullName} terdaftar dan menunggu pembayaran cash.` }); void load(); }} />}
      {cashMember && <CashDialog member={cashMember} plans={plans} onClose={() => setCashMember(null)} onSuccess={() => { const name = cashMember.fullName; setCashMember(null); setToast({ kind: "success", message: `Cash dikonfirmasi. ${name} sekarang aktif.` }); void load(); }} />}
    </div>
  );
}

function MemberDetail({ setToast, user, plans }: { setToast: (toast: Toast) => void; user: SessionUser; plans: Plan[] }) {
  const { memberId = "" } = useParams();
  const [profile, setProfile] = useState<MemberProfile | null>(null);
  const [consents, setConsents] = useState<MemberConsentStatus[]>([]);
  const [loading, setLoading] = useState(true);
  const [action, setAction] = useState<LifecycleAction | null>(null);
  const [reversal, setReversal] = useState<CashConfirmation | null>(null);
  const [consentBusy, setConsentBusy] = useState("");
	const [accessDialog, setAccessDialog] = useState<"enroll" | "fallback" | null>(null);

  const load = useCallback(async () => {
    try {
      const [nextProfile, nextConsents] = await Promise.all([api.memberProfile(memberId), api.memberConsents(memberId).catch(() => [])]);
      setProfile(nextProfile);
      setConsents(nextConsents);
    } catch (error) { setToast({ kind: "error", message: (error as Error).message }); }
    finally { setLoading(false); }
  }, [memberId, setToast]);

  useEffect(() => { setLoading(true); void load(); }, [load]);

  const timelineItems = profile?.timeline ?? [];
  const cashItems = profile?.cashConfirmations ?? [];
  const timelinePage = usePagination(timelineItems, memberId);
  const cashPage = usePagination(cashItems, memberId);
  const consentPage = usePagination(consents, memberId);

  if (loading) return <div className="page"><LoadingState /></div>;
  if (!profile) return <div className="page"><EmptyInline text="Profil member tidak dapat dimuat." /></div>;
  const { member, homeBranch, timeline, cashConfirmations } = profile;
  const status = member.membership.status;
  const canCancel = user.role === "SUPERADMIN" || user.role === "AREA_MANAGER" || user.role === "BRANCH_ADMIN";

  function onDone(message: string) { setAction(null); setToast({ kind: "success", message }); void load(); }

  async function recordConsent(consent: MemberConsentStatus) {
    setConsentBusy(consent.code);
    try {
      await api.recordConsent(member.id, consent.code);
      setToast({ kind: "success", message: `Consent "${consent.title}" direkam.` });
      await load();
    } catch (error) { setToast({ kind: "error", message: (error as Error).message }); }
    finally { setConsentBusy(""); }
  }

  return <div className="page member-detail-page">
    <Link to="/members" className="back-link"><ArrowLeft size={16} /> Kembali ke direktori</Link>
    <section className="member-hero panel">
      <span className="member-avatar member-avatar--large">{initials(member.fullName)}</span>
      <div className="member-hero__identity"><div><span className="eyebrow">{member.memberNumber}</span><h1>{member.fullName}</h1></div><StatusBadge status={member.membership.status} />{member.membership.inGrace && <span className="status status--pending-cash">Masa tenggang</span>}</div>
      <div className="member-contact"><span><Phone />{member.phone || "—"}</span><span><Mail />{member.email || "Belum ada email"}</span><span><MapPin />{homeBranch.name}</span></div>
      <div className="member-actions">
        {(status === "ACTIVE" || status === "EXPIRED") && <button className="button button--primary" onClick={() => setAction("renew")}><Repeat size={16} /> Perpanjang</button>}
        {status === "ACTIVE" && <button className="button" onClick={() => setAction("freeze")}><Snowflake size={16} /> Bekukan</button>}
        {status === "FROZEN" && <button className="button button--primary" onClick={() => setAction("unfreeze")}><Sun size={16} /> Cairkan</button>}
        {status === "CANCELLED" && <button className="button button--primary" onClick={() => setAction("reactivate")}><Repeat size={16} /> Aktifkan kembali</button>}
        {canCancel && status !== "CANCELLED" && status !== "PENDING_CASH" && <button className="button button--danger" onClick={() => setAction("cancel")}><Ban size={16} /> Batalkan</button>}
      </div>
    </section>

    <section className="profile-grid">
      <article className="panel membership-card">
        <PanelHeading icon={<Dumbbell />} title="Membership saat ini" subtitle={member.membership.planCode} />
        <strong className="membership-name">{member.membership.planName}</strong>
        <div className="membership-dates"><div><span>Mulai</span><strong>{dateFormat.format(new Date(member.membership.startsOn))}</strong></div><div><span>Berakhir</span><strong>{dateFormat.format(new Date(member.membership.expiresOn))}</strong></div></div>
        {status === "FROZEN" && member.membership.freezeEndsOn && <div className="lifecycle-note"><Snowflake size={15} /> Dibekukan hingga {dateFormat.format(new Date(member.membership.freezeEndsOn))}</div>}
        {member.membership.inGrace && <div className="lifecycle-note lifecycle-note--warn"><AlertTriangle size={15} /> Dalam masa tenggang — perpanjang segera.</div>}
        <dl className="profile-facts"><div><dt>Member sejak</dt><dd>{dateFormat.format(new Date(member.registeredAt))}</dd></div><div><dt>Aktif sejak</dt><dd>{member.currentActiveSince ? dateFormat.format(new Date(member.currentActiveSince)) : "Belum aktif"}</dd></div><div><dt>Kunjungan 30 hari</dt><dd>{member.visits30Days} kali</dd></div><div><dt>Risiko retensi</dt><dd><StatusBadge status={member.retentionRisk} /></dd></div><div><dt>Fingerprint</dt><dd><span className={`fingerprint-state fingerprint-state--${member.fingerprintState.toLowerCase()}`}><Fingerprint size={16} />{fingerprintLabel(member.fingerprintState)}</span></dd></div></dl>
      </article>

      <article className="panel timeline-card">
        <PanelHeading icon={<Activity />} title="Timeline member" subtitle="Riwayat penting yang dapat diaudit" />
        <div className="timeline">{timelinePage.pageItems.map((event) => <div className="timeline-item" key={event.id}><span className="timeline-dot" /><div><strong>{event.label}</strong><small>{event.detail}</small><time>{dateFormat.format(new Date(event.at))}{event.actorId ? ` · ${event.actorId}` : ""}</time></div></div>)}</div>
        <DataPagination page={timelinePage.page} pageSize={timelinePage.pageSize} totalItems={timeline.length} totalPages={timelinePage.totalPages} label="aktivitas" onPageChange={timelinePage.setPage} onPageSizeChange={timelinePage.setPageSize} />
      </article>

      <article className="panel cash-history">
        <PanelHeading icon={<ReceiptText />} title="Riwayat cash" subtitle="Pencatatan penerimaan uang di cabang" action={<span className="panel-count panel-count--neutral">{cashConfirmations.length} catatan</span>} />
        {cashConfirmations.length === 0 ? <EmptyInline text="Belum ada konfirmasi cash tersimpan." /> : <><div className="cash-history-list">{cashPage.pageItems.map((cash) => (
          <div key={cash.id} className={cash.reversedAt ? "cash-row cash-row--reversed" : "cash-row"}>
            <span><strong>Rp {idr.format(cash.amountIdr ?? 0)}</strong><small>{cash.receiptNumber || "Tanpa nomor kuitansi"}</small></span>
            <span><strong>{dateFormat.format(new Date(cash.receivedAt))}</strong><small>oleh {cash.actorId}</small></span>
            {cash.reversedAt ? <span className="status status--cancelled" title={cash.reversalReason}>Dibatalkan</span> : user.role !== "TRAINER" ? <button className="button button--small" onClick={() => setReversal(cash)}><Undo2 size={14} /> Ajukan batal</button> : <span />}
          </div>
        ))}</div><DataPagination page={cashPage.page} pageSize={cashPage.pageSize} totalItems={cashConfirmations.length} totalPages={cashPage.totalPages} label="transaksi" onPageChange={cashPage.setPage} onPageSizeChange={cashPage.setPageSize} /></>}
      </article>

      <article className="panel consent-card">
        <PanelHeading icon={<FileCheck />} title="Consent & dokumen" subtitle="Persetujuan versi terbaru yang dapat diaudit" action={<span className="panel-count panel-count--neutral">{consents.filter((c) => c.status === "CONSENTED").length}/{consents.length} lengkap</span>} />
        {consents.length === 0 ? <EmptyInline text="Belum ada dokumen consent aktif." /> : <><div className="consent-list">{consentPage.pageItems.map((consent) => (
          <div className="consent-row" key={consent.code}>
            <span className="consent-row__doc"><strong>{consent.title}{consent.required && <em className="consent-required"> · wajib</em>}</strong><small>versi {consent.version}{consent.consentedAt ? ` · direkam ${dateFormat.format(new Date(consent.consentedAt))}` : ""}</small></span>
            <span className={`status status--${consent.status === "CONSENTED" ? "active" : consent.status === "SUPERSEDED" ? "pending-cash" : "cancelled"}`}>{consent.status === "CONSENTED" ? "Setuju" : consent.status === "SUPERSEDED" ? "Perlu ulang" : "Belum"}</span>
            {consent.status !== "CONSENTED" && user.role !== "TRAINER" ? <button className="button button--small" disabled={consentBusy === consent.code} onClick={() => void recordConsent(consent)}><FileCheck size={14} /> Rekam</button> : <span />}
          </div>
        ))}</div><DataPagination page={consentPage.page} pageSize={consentPage.pageSize} totalItems={consents.length} totalPages={consentPage.totalPages} label="dokumen" onPageChange={consentPage.setPage} onPageSizeChange={consentPage.setPageSize} /></>}
      </article>

	  <article className="panel consent-card">
		<PanelHeading icon={<Fingerprint />} title="Akses & fingerprint" subtitle="Enrollment harus memiliki biometric consent versi terbaru" />
		<div className="member-actions">
			{user.role !== "TRAINER" && <button className="button button--primary" onClick={() => setAccessDialog("enroll")}><Fingerprint size={16} /> Daftarkan template</button>}
			{user.role !== "TRAINER" && status === "ACTIVE" && <button className="button" onClick={() => setAccessDialog("fallback")}><KeyRound size={16} /> Buat kode fallback</button>}
		</div>
		<p className="table-subtext">Kode fallback berlaku 10 menit dan hanya dapat dipakai sekali pada cabang {homeBranch.name}.</p>
	  </article>
    </section>
    {action && <LifecycleDialog action={action} member={member} plans={plans} onClose={() => setAction(null)} onDone={onDone} />}
    {reversal && <ReversalDialog member={member} confirmation={reversal} onClose={() => setReversal(null)} onDone={(message) => { setReversal(null); setToast({ kind: "success", message }); void load(); }} />}
	{accessDialog && <MemberAccessDialog mode={accessDialog} member={member} onClose={() => setAccessDialog(null)} onDone={(message) => { setAccessDialog(null); setToast({ kind: "success", message }); void load(); }} />}
  </div>;
}

function MemberAccessDialog({ mode, member, onClose, onDone }: { mode: "enroll" | "fallback"; member: Member; onClose: () => void; onDone: (message: string) => void }) {
	const [reference, setReference] = useState(`template-${member.memberNumber.toLowerCase()}-${Date.now()}`);
	const [issuedCode, setIssuedCode] = useState("");
	const [expiresAt, setExpiresAt] = useState("");
	const [submitting, setSubmitting] = useState(false);
	const [error, setError] = useState("");
	async function submit(event: FormEvent) {
		event.preventDefault(); setSubmitting(true); setError("");
		try {
			if (mode === "enroll") { await api.enrollBiometric(member.id, reference); onDone("Fingerprint berhasil dipetakan setelah consent diverifikasi."); }
			else { const result = await api.issueAccessCode(member.id, member.homeBranchId); setIssuedCode(result.code); setExpiresAt(result.accessCode.expiresAt); setSubmitting(false); }
		} catch (nextError) { setError((nextError as Error).message); setSubmitting(false); }
	}
	return <div className="dialog-backdrop" role="presentation" onMouseDown={(event) => { if (event.target === event.currentTarget) onClose(); }}><section className="dialog" role="dialog" aria-modal="true" aria-labelledby="member-access-title">
		<button className="icon-button dialog__close" onClick={onClose} aria-label="Tutup"><X /></button><span className="dialog__icon">{mode === "enroll" ? <Fingerprint /> : <KeyRound />}</span>
		<h2 id="member-access-title">{mode === "enroll" ? "Daftarkan fingerprint" : "Kode akses sementara"}</h2>
		<p>{mode === "enroll" ? "Masukkan referensi template dari scanner enrollment. Raw image fingerprint tidak disimpan." : "Kode sekali pakai dapat dimasukkan melalui tombol fallback pada kiosk."}</p>
		{issuedCode ? <><div className="secret-box"><code>{issuedCode}</code><button className="icon-button" aria-label="Salin kode" onClick={() => void navigator.clipboard?.writeText(issuedCode)}><Copy size={16} /></button></div><div className="form-note"><Check size={15} /> Berlaku sampai {visitTimeFormat.format(new Date(expiresAt))}</div><div className="dialog__actions"><button className="button button--primary" onClick={onClose}>Selesai</button></div></> : <form onSubmit={submit}>
			{mode === "enroll" && <Field label="Referensi template"><input required value={reference} onChange={(event) => setReference(event.target.value)} /></Field>}
			{error && <div className="form-error"><AlertTriangle size={16} />{error}</div>}
			<div className="dialog__actions"><button type="button" className="button button--ghost" onClick={onClose}>Batal</button><button className="button button--primary" disabled={submitting}>{submitting ? <LoaderCircle className="spin" size={18} /> : <Check size={18} />} {mode === "enroll" ? "Simpan enrollment" : "Buat kode"}</button></div>
		</form>}
	</section></div>;
}

function ReversalDialog({ member, confirmation, onClose, onDone }: { member: Member; confirmation: CashConfirmation; onClose: () => void; onDone: (message: string) => void }) {
  const [reason, setReason] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState("");

  async function submit(event: FormEvent) {
    event.preventDefault(); setSubmitting(true); setError("");
    try { await api.requestCashReversal(member.id, confirmation.id, reason); onDone("Pengajuan pembatalan dikirim untuk persetujuan."); }
    catch (nextError) { setError((nextError as Error).message); setSubmitting(false); }
  }

  return <div className="dialog-backdrop" role="presentation" onMouseDown={(event) => { if (event.target === event.currentTarget) onClose(); }}>
    <section className="dialog" role="dialog" aria-modal="true" aria-labelledby="reversal-title">
      <button className="icon-button dialog__close" onClick={onClose} aria-label="Tutup"><X /></button>
      <span className="dialog__icon"><Undo2 /></span>
      <h2 id="reversal-title">Ajukan pembatalan cash</h2>
      <p>Konfirmasi tidak dihapus. Pengajuan ini menunggu persetujuan approver sebelum ditandai batal.</p>
      <div className="member-summary"><MemberAvatar name={member.fullName} /><span><strong>Rp {idr.format(confirmation.amountIdr ?? 0)}</strong><small>{confirmation.receiptNumber || "Tanpa nomor kuitansi"} · {dateFormat.format(new Date(confirmation.receivedAt))}</small></span></div>
      <form onSubmit={submit}>
        <Field label="Alasan pembatalan (wajib)"><textarea required rows={3} value={reason} onChange={(e) => setReason(e.target.value)} placeholder="Contoh: salah input nominal, dobel pencatatan" /></Field>
        {error && <div className="form-error"><AlertTriangle size={16} />{error}</div>}
        <div className="dialog__actions"><button type="button" className="button button--ghost" onClick={onClose}>Batal</button><button className="button button--primary" disabled={submitting}>{submitting ? <LoaderCircle className="spin" size={18} /> : <Undo2 size={18} />} Kirim pengajuan</button></div>
      </form>
    </section>
  </div>;
}

function LifecycleDialog({ action, member, plans, onClose, onDone }: { action: LifecycleAction; member: Member; plans: Plan[]; onClose: () => void; onDone: (message: string) => void }) {
  const meta: Record<LifecycleAction, { icon: React.ReactNode; title: string; desc: string; cta: string }> = {
    renew: { icon: <Repeat />, title: "Perpanjang membership", desc: "Pilih paket; masa berlaku dihitung dari durasi paket.", cta: "Perpanjang" },
    reactivate: { icon: <Repeat />, title: "Aktifkan kembali membership", desc: "Membership yang dibatalkan akan aktif lagi sesuai durasi paket.", cta: "Aktifkan" },
    freeze: { icon: <Snowflake />, title: "Bekukan membership", desc: "Masa berlaku akan diperpanjang sesuai jumlah hari pembekuan.", cta: "Bekukan" },
    unfreeze: { icon: <Sun />, title: "Cairkan pembekuan", desc: "Sisa hari beku yang belum terpakai akan dikembalikan.", cta: "Cairkan" },
    cancel: { icon: <Ban />, title: "Batalkan membership", desc: "Membership akan berstatus dibatalkan. Tindakan ini tercatat di audit.", cta: "Batalkan membership" },
  };
  const info = meta[action];
  const withTerm = action === "renew" || action === "reactivate";
  const activePlans = plans.filter((p) => p.active);
  const [planCode, setPlanCode] = useState(activePlans.find((p) => p.code === member.membership.planCode)?.code ?? activePlans[0]?.code ?? "");
  const [days, setDays] = useState("30");
  const [receipt, setReceipt] = useState("");
  const [reason, setReason] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState("");

  const selectedPlan = activePlans.find((p) => p.code === planCode);
  const base = action === "renew" && new Date(member.membership.expiresOn) > new Date() ? new Date(member.membership.expiresOn) : new Date();
  const computedExpiry = selectedPlan ? new Date(base.getTime() + selectedPlan.durationDays * 86_400_000) : null;

  async function submit(event: FormEvent) {
    event.preventDefault(); setSubmitting(true); setError("");
    try {
      const iso = computedExpiry ? computedExpiry.toISOString() : "";
      if (action === "renew") await api.renewMembership(member.id, { expiresOn: iso, planCode, receiptNumber: receipt, reason });
      else if (action === "reactivate") await api.reactivateMembership(member.id, { expiresOn: iso, planCode, reason });
      else if (action === "freeze") await api.freezeMembership(member.id, Number(days), reason);
      else if (action === "unfreeze") await api.unfreezeMembership(member.id, reason);
      else await api.cancelMembership(member.id, reason);
      onDone(`${member.fullName}: ${info.cta.toLowerCase()} berhasil.`);
    } catch (nextError) { setError((nextError as Error).message); setSubmitting(false); }
  }

  return <div className="dialog-backdrop" role="presentation" onMouseDown={(event) => { if (event.target === event.currentTarget) onClose(); }}>
    <section className="dialog" role="dialog" aria-modal="true" aria-labelledby="lifecycle-title">
      <button className="icon-button dialog__close" onClick={onClose} aria-label="Tutup"><X /></button>
      <span className="dialog__icon">{info.icon}</span>
      <h2 id="lifecycle-title">{info.title}</h2>
      <p>{info.desc}</p>
      <div className="member-summary"><MemberAvatar name={member.fullName} /><span><strong>{member.fullName}</strong><small>{member.memberNumber} · {member.membership.planName}</small></span></div>
      <form onSubmit={submit}>
        {withTerm && <><Field label="Paket"><select value={planCode} onChange={(e) => setPlanCode(e.target.value)}>{activePlans.map((p) => <option value={p.code} key={p.code}>{p.name} · Rp {idr.format(p.priceIdr)}</option>)}</select></Field>
          {computedExpiry && <div className="lifecycle-note"><Repeat size={15} /> Berlaku sampai {dateFormat.format(computedExpiry)} ({selectedPlan?.durationDays} hari)</div>}</>}
        {action === "renew" && <Field label="Nomor kuitansi (opsional)"><input value={receipt} onChange={(e) => setReceipt(e.target.value)} placeholder="Contoh: KMG-240915-018" /></Field>}
        {action === "freeze" && <Field label="Jumlah hari pembekuan"><input type="number" min="1" max="180" required value={days} onChange={(e) => setDays(e.target.value)} /></Field>}
        <Field label="Alasan (wajib, tercatat di audit)"><textarea required rows={2} value={reason} onChange={(e) => setReason(e.target.value)} placeholder="Contoh: permintaan member karena cuti kerja" /></Field>
        {error && <div className="form-error"><AlertTriangle size={16} />{error}</div>}
        <div className="dialog__actions"><button type="button" className="button button--ghost" onClick={onClose}>Batal</button><button className={`button ${action === "cancel" ? "button--danger" : "button--primary"}`} disabled={submitting}>{submitting ? <LoaderCircle className="spin" size={18} /> : <Check size={18} />} {info.cta}</button></div>
      </form>
    </section>
  </div>;
}

function ApprovalsPage({ branches, setToast, currentUserId }: { branches: Branch[]; setToast: (toast: Toast) => void; currentUserId: string }) {
  const [requests, setRequests] = useState<ApprovalRequest[]>([]);
  const [loading, setLoading] = useState(true);
  const [filter, setFilter] = useState("PENDING");
  const [decision, setDecision] = useState<{ request: ApprovalRequest; mode: "approve" | "reject" } | null>(null);

  const load = useCallback(async () => {
    setLoading(true);
    try { setRequests(await api.approvals(filter)); }
    catch (error) { setToast({ kind: "error", message: (error as Error).message }); }
    finally { setLoading(false); }
  }, [filter, setToast]);

  useEffect(() => { void load(); }, [load]);

  const branchName = (id: string) => branches.find((branch) => branch.id === id)?.name ?? id;
  const pendingCount = requests.filter((r) => r.status === "PENDING").length;
  const requestPage = usePagination(requests, filter);

  return (
    <div className="page">
      <PageHeading eyebrow="ADMINISTRASI" title="Persetujuan" description={filter === "PENDING" ? `${pendingCount} pengajuan menunggu keputusan` : `Menampilkan status ${filter.toLowerCase()}`} action={
        <div className="branch-control"><Gavel size={16} /><label htmlFor="approval-filter" className="sr-only">Filter status</label><select id="approval-filter" value={filter} onChange={(e) => setFilter(e.target.value)}><option value="PENDING">Menunggu</option><option value="APPROVED">Disetujui</option><option value="REJECTED">Ditolak</option><option value="">Semua</option></select></div>
      } />
      <section className="panel member-panel">
        <div className="toolbar"><span className="toolbar-note"><ShieldCheck size={17} /> Pembatalan cash memerlukan persetujuan approver (bukan pengaju)</span></div>
        {loading ? <LoadingState compact /> : requests.length === 0 ? <EmptyInline text="Tidak ada pengajuan pada filter ini." /> : (
          <><div className="table-scroll">
            <table className="member-table">
              <thead><tr><th>Jenis</th><th>Nominal</th><th>Alasan</th><th>Diajukan</th><th>Cabang</th><th>Status</th><th><span className="sr-only">Aksi</span></th></tr></thead>
              <tbody>{requestPage.pageItems.map((request) => {
                const amount = typeof request.metadata?.amountIdr === "number" ? request.metadata.amountIdr as number : 0;
                const isOwn = request.requestedBy === currentUserId;
                return <tr key={request.id}>
                  <td>Pembatalan cash</td>
                  <td>Rp {idr.format(amount)}</td>
                  <td><span className="approval-reason">{request.reason}</span></td>
                  <td>{dateFormat.format(new Date(request.requestedAt))}<small className="table-subtext">oleh {request.requestedBy}</small></td>
                  <td>{branchName(request.branchId)}</td>
                  <td><span className={`status status--${request.status === "APPROVED" ? "active" : request.status === "REJECTED" ? "cancelled" : "pending-cash"}`}>{request.status === "APPROVED" ? "Disetujui" : request.status === "REJECTED" ? "Ditolak" : "Menunggu"}</span></td>
                  <td>{request.status === "PENDING" ? (isOwn ? <span className="table-subtext">Pengaju sendiri</span> : <div className="row-actions"><button className="button button--small" onClick={() => setDecision({ request, mode: "approve" })}><Check size={14} /> Setujui</button><button className="button button--small button--danger" onClick={() => setDecision({ request, mode: "reject" })}><X size={14} /> Tolak</button></div>) : <small className="table-subtext">{request.decisionReason || "—"}</small>}</td>
                </tr>;
              })}</tbody>
            </table>
          </div><DataPagination page={requestPage.page} pageSize={requestPage.pageSize} totalItems={requests.length} totalPages={requestPage.totalPages} label="pengajuan" onPageChange={requestPage.setPage} onPageSizeChange={requestPage.setPageSize} /></>
        )}
      </section>
      {decision && <ApprovalDecisionDialog decision={decision} onClose={() => setDecision(null)} onDone={(message) => { setDecision(null); setToast({ kind: "success", message }); void load(); }} />}
    </div>
  );
}

function ApprovalDecisionDialog({ decision, onClose, onDone }: { decision: { request: ApprovalRequest; mode: "approve" | "reject" }; onClose: () => void; onDone: (message: string) => void }) {
  const approving = decision.mode === "approve";
  const [reason, setReason] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState("");

  async function submit(event: FormEvent) {
    event.preventDefault(); setSubmitting(true); setError("");
    try {
      if (approving) await api.approveApproval(decision.request.id, reason);
      else await api.rejectApproval(decision.request.id, reason);
      onDone(approving ? "Pengajuan disetujui, cash ditandai batal." : "Pengajuan ditolak.");
    } catch (nextError) { setError((nextError as Error).message); setSubmitting(false); }
  }

  return <div className="dialog-backdrop" role="presentation" onMouseDown={(event) => { if (event.target === event.currentTarget) onClose(); }}>
    <section className="dialog" role="dialog" aria-modal="true" aria-labelledby="decision-title">
      <button className="icon-button dialog__close" onClick={onClose} aria-label="Tutup"><X /></button>
      <span className="dialog__icon">{approving ? <Check /> : <Ban />}</span>
      <h2 id="decision-title">{approving ? "Setujui pembatalan" : "Tolak pengajuan"}</h2>
      <p>Alasan pengaju: <em>{decision.request.reason}</em></p>
      <form onSubmit={submit}>
        <Field label={approving ? "Catatan keputusan (opsional)" : "Alasan penolakan (wajib)"}><textarea required={!approving} rows={2} value={reason} onChange={(e) => setReason(e.target.value)} placeholder={approving ? "Catatan tambahan bila perlu" : "Jelaskan alasan penolakan"} /></Field>
        {error && <div className="form-error"><AlertTriangle size={16} />{error}</div>}
        <div className="dialog__actions"><button type="button" className="button button--ghost" onClick={onClose}>Batal</button><button className={`button ${approving ? "button--primary" : "button--danger"}`} disabled={submitting}>{submitting ? <LoaderCircle className="spin" size={18} /> : approving ? <Check size={18} /> : <Ban size={18} />} {approving ? "Setujui" : "Tolak"}</button></div>
      </form>
    </section>
  </div>;
}

function PlansPage({ setToast, onChanged }: { setToast: (toast: Toast) => void; onChanged: () => void }) {
  const [plans, setPlans] = useState<Plan[]>([]);
  const [loading, setLoading] = useState(true);
  const [dialog, setDialog] = useState<{ mode: "create" } | { mode: "edit"; plan: Plan } | null>(null);
  const [busy, setBusy] = useState("");
  const [query, setQuery] = useState("");
  const [sort, setSort] = useState<SortDirection>("asc");

  const load = useCallback(async () => {
    setLoading(true);
    try { setPlans(await api.plans()); }
    catch (error) { setToast({ kind: "error", message: (error as Error).message }); }
    finally { setLoading(false); }
  }, [setToast]);

  useEffect(() => { void load(); }, [load]);
  const visiblePlans = useMemo(() => filterAndSort(plans, query, (plan) => `${plan.code} ${plan.name}`, (plan) => plan.name, sort), [plans, query, sort]);
  const planPage = usePagination(visiblePlans, `${query}|${sort}`);

  async function toggle(plan: Plan) {
    setBusy(plan.code);
    try {
      await api.updatePlan(plan.code, { active: !plan.active });
      setToast({ kind: "success", message: `Paket ${plan.name} ${plan.active ? "dinonaktifkan" : "diaktifkan"}.` });
      await load(); onChanged();
    } catch (error) { setToast({ kind: "error", message: (error as Error).message }); }
    finally { setBusy(""); }
  }

  return (
    <div className="page">
      <PageHeading eyebrow="ADMINISTRASI" title="Katalog paket" description={`${plans.length} paket · ${plans.filter((p) => p.active).length} aktif`} action={<button className="button button--primary" onClick={() => setDialog({ mode: "create" })}><Plus size={18} /> Tambah paket</button>} />
      <section className="panel member-panel">
        <DirectoryControls id="plan-search" query={query} onQueryChange={setQuery} sort={sort} onSortChange={setSort} placeholder="Cari kode atau nama paket…" resultCount={visiblePlans.length} label="paket" />
        {loading ? <LoadingState compact /> : plans.length === 0 ? <EmptyInline text="Belum ada paket." /> : visiblePlans.length === 0 ? <EmptyInline text="Paket tidak ditemukan. Coba kata kunci lain." /> : (
          <><div className="table-scroll">
            <table className="member-table">
              <thead><tr><th>Kode</th><th>Nama</th><th>Durasi</th><th>Harga referensi</th><th>Status</th><th><span className="sr-only">Aksi</span></th></tr></thead>
              <tbody>{planPage.pageItems.map((plan) => (
                <tr key={plan.code}>
                  <td><code>{plan.code}</code></td>
                  <td>{plan.name}</td>
                  <td>{plan.durationDays} hari</td>
                  <td>Rp {idr.format(plan.priceIdr)}</td>
                  <td><span className={`status status--${plan.active ? "active" : "cancelled"}`}>{plan.active ? "Aktif" : "Nonaktif"}</span></td>
                  <td><div className="row-actions"><button className="button button--small" onClick={() => setDialog({ mode: "edit", plan })}><UserCog size={14} /> Ubah</button><button className="button button--small" disabled={busy === plan.code} onClick={() => void toggle(plan)}><Power size={14} /> {plan.active ? "Nonaktifkan" : "Aktifkan"}</button></div></td>
                </tr>
              ))}</tbody>
            </table>
          </div><DataPagination page={planPage.page} pageSize={planPage.pageSize} totalItems={visiblePlans.length} totalPages={planPage.totalPages} label="paket" onPageChange={planPage.setPage} onPageSizeChange={planPage.setPageSize} /></>
        )}
      </section>
      {dialog && <PlanDialog dialog={dialog} onClose={() => setDialog(null)} onSaved={(message) => { setDialog(null); setToast({ kind: "success", message }); void load(); onChanged(); }} />}
    </div>
  );
}

function PlanDialog({ dialog, onClose, onSaved }: { dialog: { mode: "create" } | { mode: "edit"; plan: Plan }; onClose: () => void; onSaved: (message: string) => void }) {
  const editing = dialog.mode === "edit" ? dialog.plan : null;
  const [code, setCode] = useState(editing?.code ?? "");
  const [name, setName] = useState(editing?.name ?? "");
  const [durationDays, setDurationDays] = useState(String(editing?.durationDays ?? 30));
  const [priceIdr, setPriceIdr] = useState(String(editing?.priceIdr ?? 0));
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState("");

  async function submit(event: FormEvent) {
    event.preventDefault(); setSubmitting(true); setError("");
    try {
      if (editing) { await api.updatePlan(editing.code, { name, durationDays: Number(durationDays), priceIdr: Number(priceIdr) }); onSaved(`Paket ${name} diperbarui.`); }
      else { const created = await api.createPlan({ code: code.trim().toUpperCase(), name, durationDays: Number(durationDays), priceIdr: Number(priceIdr) }); onSaved(`Paket ${created.name} ditambahkan.`); }
    } catch (nextError) { setError((nextError as Error).message); setSubmitting(false); }
  }

  return <div className="dialog-backdrop" role="presentation" onMouseDown={(event) => { if (event.target === event.currentTarget) onClose(); }}>
    <section className="dialog" role="dialog" aria-modal="true" aria-labelledby="plan-title">
      <button className="icon-button dialog__close" onClick={onClose} aria-label="Tutup"><X /></button>
      <span className="dialog__icon"><Tags /></span>
      <h2 id="plan-title">{editing ? "Ubah paket" : "Tambah paket"}</h2>
      <p>{editing ? "Perbarui nama, durasi, atau harga referensi paket." : "Kode paket dipakai sebagai identitas dan tidak dapat diubah setelah dibuat."}</p>
      <form onSubmit={submit}>
        <div className="form-grid">
          <Field label="Kode paket">{editing ? <input value={code} disabled /> : <input autoFocus required value={code} onChange={(e) => setCode(e.target.value.toUpperCase())} placeholder="Contoh: BASIC_1M" />}</Field>
          <Field label="Nama paket"><input required value={name} onChange={(e) => setName(e.target.value)} placeholder="Basic 1 Bulan" /></Field>
          <Field label="Durasi (hari)"><input type="number" min="1" required value={durationDays} onChange={(e) => setDurationDays(e.target.value)} /></Field>
          <Field label="Harga referensi (Rp)"><input type="number" min="0" required value={priceIdr} onChange={(e) => setPriceIdr(e.target.value)} /></Field>
        </div>
        {error && <div className="form-error"><AlertTriangle size={16} />{error}</div>}
        <div className="dialog__actions"><button type="button" className="button button--ghost" onClick={onClose}>Batal</button><button className="button button--primary" disabled={submitting}>{submitting ? <LoaderCircle className="spin" size={18} /> : <Check size={18} />} {editing ? "Simpan" : "Buat paket"}</button></div>
      </form>
    </section>
  </div>;
}

function DocumentsPage({ setToast }: { setToast: (toast: Toast) => void }) {
  const [docs, setDocs] = useState<Document[]>([]);
  const [loading, setLoading] = useState(true);
  const [dialog, setDialog] = useState<{ mode: "new" } | { mode: "version"; doc: Document } | null>(null);
  const [busy, setBusy] = useState("");
  const [query, setQuery] = useState("");
  const [sort, setSort] = useState<SortDirection>("asc");

  const load = useCallback(async () => {
    setLoading(true);
    try { setDocs(await api.documents()); }
    catch (error) { setToast({ kind: "error", message: (error as Error).message }); }
    finally { setLoading(false); }
  }, [setToast]);

  useEffect(() => { void load(); }, [load]);
  const visibleDocs = useMemo(() => filterAndSort(docs, query, (doc) => `${doc.code} ${doc.title} ${doc.category}`, (doc) => doc.title, sort), [docs, query, sort]);
  const documentPage = usePagination(visibleDocs, `${query}|${sort}`);

  async function toggle(doc: Document) {
    setBusy(doc.code);
    try {
      await api.setDocumentActive(doc.code, !doc.active);
      setToast({ kind: "success", message: `Dokumen ${doc.title} ${doc.active ? "dinonaktifkan" : "diaktifkan"}.` });
      await load();
    } catch (error) { setToast({ kind: "error", message: (error as Error).message }); }
    finally { setBusy(""); }
  }

  return (
    <div className="page">
      <PageHeading eyebrow="ADMINISTRASI" title="Dokumen & consent" description={`${docs.length} dokumen · ${docs.filter((d) => d.active).length} aktif`} action={<button className="button button--primary" onClick={() => setDialog({ mode: "new" })}><Plus size={18} /> Dokumen baru</button>} />
      <section className="panel member-panel">
        <DirectoryControls id="document-search" query={query} onQueryChange={setQuery} sort={sort} onSortChange={setSort} placeholder="Cari kode, judul, atau kategori…" resultCount={visibleDocs.length} label="dokumen" />
        {loading ? <LoadingState compact /> : docs.length === 0 ? <EmptyInline text="Belum ada dokumen." /> : visibleDocs.length === 0 ? <EmptyInline text="Dokumen tidak ditemukan. Coba kata kunci lain." /> : (
          <><div className="table-scroll">
            <table className="member-table">
              <thead><tr><th>Kode</th><th>Judul</th><th>Kategori</th><th>Versi</th><th>Wajib</th><th>Status</th><th><span className="sr-only">Aksi</span></th></tr></thead>
              <tbody>{documentPage.pageItems.map((doc) => (
                <tr key={doc.code}>
                  <td><code>{doc.code}</code></td>
                  <td>{doc.title}</td>
                  <td>{doc.category || "—"}</td>
                  <td>v{doc.version}</td>
                  <td>{doc.required ? "Ya" : "Tidak"}</td>
                  <td><span className={`status status--${doc.active ? "active" : "cancelled"}`}>{doc.active ? "Aktif" : "Nonaktif"}</span></td>
                  <td><div className="row-actions"><button className="button button--small" onClick={() => setDialog({ mode: "version", doc })}><FileText size={14} /> Versi baru</button><button className="button button--small" disabled={busy === doc.code} onClick={() => void toggle(doc)}><Power size={14} /> {doc.active ? "Nonaktifkan" : "Aktifkan"}</button></div></td>
                </tr>
              ))}</tbody>
            </table>
          </div><DataPagination page={documentPage.page} pageSize={documentPage.pageSize} totalItems={visibleDocs.length} totalPages={documentPage.totalPages} label="dokumen" onPageChange={documentPage.setPage} onPageSizeChange={documentPage.setPageSize} /></>
        )}
      </section>
      {dialog && <DocumentDialog dialog={dialog} onClose={() => setDialog(null)} onSaved={(message) => { setDialog(null); setToast({ kind: "success", message }); void load(); }} />}
    </div>
  );
}

function DocumentDialog({ dialog, onClose, onSaved }: { dialog: { mode: "new" } | { mode: "version"; doc: Document }; onClose: () => void; onSaved: (message: string) => void }) {
  const base = dialog.mode === "version" ? dialog.doc : null;
  const [code, setCode] = useState(base?.code ?? "");
  const [title, setTitle] = useState(base?.title ?? "");
  const [category, setCategory] = useState(base?.category ?? "");
  const [body, setBody] = useState(base?.body ?? "");
  const [required, setRequired] = useState(base?.required ?? false);
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState("");

  async function submit(event: FormEvent) {
    event.preventDefault(); setSubmitting(true); setError("");
    try {
      const doc = await api.publishDocument({ code: code.trim(), title, category, body, required });
      onSaved(`${doc.title} v${doc.version} dipublikasikan.`);
    } catch (nextError) { setError((nextError as Error).message); setSubmitting(false); }
  }

  return <div className="dialog-backdrop" role="presentation" onMouseDown={(event) => { if (event.target === event.currentTarget) onClose(); }}>
    <section className="dialog dialog--wide" role="dialog" aria-modal="true" aria-labelledby="doc-title">
      <button className="icon-button dialog__close" onClick={onClose} aria-label="Tutup"><X /></button>
      <span className="dialog__icon"><FileText /></span>
      <h2 id="doc-title">{base ? `Versi baru: ${base.title}` : "Dokumen baru"}</h2>
      <p>{base ? "Perubahan material membuat member perlu consent ulang. Versi lama tetap tersimpan." : "Kode dokumen menjadi identitas untuk seluruh versinya."}</p>
      <form onSubmit={submit}>
        <div className="form-grid">
          <Field label="Kode">{base ? <input value={code} disabled /> : <input autoFocus required value={code} onChange={(e) => setCode(e.target.value)} placeholder="Contoh: waiver" />}</Field>
          <Field label="Judul"><input required value={title} onChange={(e) => setTitle(e.target.value)} /></Field>
          <Field label="Kategori"><input value={category} onChange={(e) => setCategory(e.target.value)} placeholder="safety, biometric, membership" /></Field>
          <Field label="Wajib consent"><select value={required ? "yes" : "no"} onChange={(e) => setRequired(e.target.value === "yes")}><option value="no">Tidak</option><option value="yes">Ya</option></select></Field>
        </div>
        <Field label="Isi / ringkasan dokumen"><textarea required rows={5} value={body} onChange={(e) => setBody(e.target.value)} placeholder="Ringkasan atau isi dokumen yang disetujui member" /></Field>
        {error && <div className="form-error"><AlertTriangle size={16} />{error}</div>}
        <div className="dialog__actions"><button type="button" className="button button--ghost" onClick={onClose}>Batal</button><button className="button button--primary" disabled={submitting}>{submitting ? <LoaderCircle className="spin" size={18} /> : <Check size={18} />} {base ? "Publikasikan versi baru" : "Publikasikan"}</button></div>
      </form>
    </section>
  </div>;
}

function StaffPage({ branches, setToast, currentUserId }: { branches: Branch[]; setToast: (toast: Toast) => void; currentUserId: string }) {
  const [staff, setStaff] = useState<Staff[]>([]);
  const [loading, setLoading] = useState(true);
  const [dialog, setDialog] = useState<{ mode: "create" } | { mode: "edit"; staff: Staff } | null>(null);
  const [mfaResult, setMfaResult] = useState<{ staff: Staff; secret: string; otpauthUrl: string } | null>(null);
  const [busyId, setBusyId] = useState("");
  const [query, setQuery] = useState("");
  const [sort, setSort] = useState<SortDirection>("asc");

  const load = useCallback(async () => {
    setLoading(true);
    try { setStaff(await api.staff()); }
    catch (error) { setToast({ kind: "error", message: (error as Error).message }); }
    finally { setLoading(false); }
  }, [setToast]);

  useEffect(() => { void load(); }, [load]);

  const branchName = useCallback((id: string) => branches.find((branch) => branch.id === id)?.name ?? id, [branches]);

  async function toggleActive(member: Staff) {
    if (member.active && !window.confirm(`Nonaktifkan akun ${member.name}? Pengguna ini tidak akan bisa masuk sampai diaktifkan kembali.`)) return;
    setBusyId(member.id);
    try {
      await api.updateStaff(member.id, { active: !member.active });
      setToast({ kind: "success", message: `${member.name} ${member.active ? "dinonaktifkan" : "diaktifkan"}.` });
      await load();
    } catch (error) { setToast({ kind: "error", message: (error as Error).message }); }
    finally { setBusyId(""); }
  }

  async function handleMFA(member: Staff) {
    setBusyId(member.id);
    try {
      if (member.mfaEnabled) {
        await api.disableStaffMFA(member.id);
        setToast({ kind: "success", message: `MFA ${member.name} dimatikan.` });
        await load();
      } else {
        const result = await api.enableStaffMFA(member.id);
        setMfaResult({ staff: member, ...result });
        await load();
      }
    } catch (error) { setToast({ kind: "error", message: (error as Error).message }); }
    finally { setBusyId(""); }
  }

  const counts = useMemo(() => ({ active: staff.filter((s) => s.active).length, mfa: staff.filter((s) => s.mfaEnabled).length }), [staff]);
  const visibleStaff = useMemo(() => filterAndSort(staff, query, (member) => `${member.name} ${member.email} ${roleLabel(member.role)} ${member.branchScope.map(branchName).join(" ")}`, (member) => member.name, sort), [branchName, query, sort, staff]);
  const staffPage = usePagination(visibleStaff, `${query}|${sort}`);

  return (
    <div className="page">
      <PageHeading eyebrow="ADMINISTRASI" title="Manajemen staf" description={`${staff.length} akun · ${counts.active} aktif · ${counts.mfa} dengan MFA`} action={<button className="button button--primary" onClick={() => setDialog({ mode: "create" })}><Plus size={18} /> Tambah staf</button>} />
      <section className="panel member-panel">
        <DirectoryControls id="staff-search" query={query} onQueryChange={setQuery} sort={sort} onSortChange={setSort} placeholder="Cari nama, email, role, atau cabang…" resultCount={visibleStaff.length} label="akun" />
        {loading ? <LoadingState compact /> : staff.length === 0 ? <EmptyInline text="Belum ada akun staf." /> : visibleStaff.length === 0 ? <EmptyInline text="Akun staf tidak ditemukan. Coba kata kunci lain." /> : (
          <><div className="table-scroll">
            <table className="member-table">
              <thead><tr><th>Staf</th><th>Role</th><th>Cabang</th><th>MFA</th><th>Status</th><th><span className="sr-only">Aksi</span></th></tr></thead>
              <tbody>{staffPage.pageItems.map((member) => (
                <tr key={member.id}>
                  <td><div className="member-cell"><MemberAvatar name={member.name} /><span><strong>{member.name}</strong><small>{member.email}</small></span></div></td>
                  <td>{roleLabel(member.role)}</td>
                  <td>{member.role === "SUPERADMIN" ? <span className="table-subtext">Semua cabang</span> : member.branchScope.length === 0 ? <span className="table-subtext">—</span> : <div className="scope-chips">{member.branchScope.map((id) => <span className="scope-chip" key={id}>{branchName(id)}</span>)}</div>}</td>
                  <td>{member.mfaEnabled ? <span className="status status--active">Aktif</span> : <span className="status status--pending-cash">Nonaktif</span>}</td>
                  <td>{member.active ? <span className="status status--active">Aktif</span> : <span className="status status--cancelled">Nonaktif</span>}</td>
                  <td>
                    <div className="row-actions">
                      <button className="button button--small" onClick={() => setDialog({ mode: "edit", staff: member })}><UserCog size={15} /> Kelola</button>
                      <button className="icon-button row-action" title={member.mfaEnabled ? "Matikan MFA" : "Aktifkan MFA"} aria-label={`${member.mfaEnabled ? "Matikan" : "Aktifkan"} MFA ${member.name}`} disabled={busyId === member.id} onClick={() => void handleMFA(member)}>{member.mfaEnabled ? <ShieldAlert size={17} /> : <ShieldCheck size={17} />}</button>
                      <button className="icon-button row-action" title={member.active ? "Nonaktifkan" : "Aktifkan"} aria-label={`${member.active ? "Nonaktifkan" : "Aktifkan"} akun ${member.name}`} disabled={busyId === member.id || member.id === currentUserId} onClick={() => void toggleActive(member)}><Power size={17} /></button>
                    </div>
                  </td>
                </tr>
              ))}</tbody>
            </table>
          </div><DataPagination page={staffPage.page} pageSize={staffPage.pageSize} totalItems={visibleStaff.length} totalPages={staffPage.totalPages} label="akun" onPageChange={staffPage.setPage} onPageSizeChange={staffPage.setPageSize} /></>
        )}
      </section>
      {dialog && <StaffDialog dialog={dialog} branches={branches} currentUserId={currentUserId} onClose={() => setDialog(null)} onSaved={(message) => { setDialog(null); setToast({ kind: "success", message }); void load(); }} setToast={setToast} />}
      {mfaResult && <MFADialog result={mfaResult} onClose={() => setMfaResult(null)} />}
    </div>
  );
}

function StaffDialog({ dialog, branches, currentUserId, lockedRole, onClose, onSaved, setToast }: { dialog: { mode: "create" } | { mode: "edit"; staff: Staff }; branches: Branch[]; currentUserId: string; lockedRole?: Role; onClose: () => void; onSaved: (message: string) => void; setToast: (toast: Toast) => void }) {
  const editing = dialog.mode === "edit" ? dialog.staff : null;
  const [name, setName] = useState(editing?.name ?? "");
  const [email, setEmail] = useState(editing?.email ?? "");
  const [password, setPassword] = useState("");
  const [role, setRole] = useState<Role>(lockedRole ?? editing?.role ?? "FRONT_DESK");
  const [scope, setScope] = useState<string[]>(editing?.branchScope ?? []);
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState("");
  const scopeDisabled = role === "SUPERADMIN";
  const isSelf = editing?.id === currentUserId;

  function toggleScope(id: string) {
    setScope((current) => current.includes(id) ? current.filter((value) => value !== id) : [...current, id]);
  }

  async function submit(event: FormEvent) {
    event.preventDefault(); setSubmitting(true); setError("");
    try {
      if (editing) {
        await api.updateStaff(editing.id, { name, role, branchScope: scopeDisabled ? [] : scope });
        if (password) await api.resetStaffPassword(editing.id, password);
        onSaved(`${name} diperbarui.`);
      } else {
        const input: CreateStaffInput = { name, email, password, role, branchScope: scopeDisabled ? [] : scope };
        const created = await api.createStaff(input);
        onSaved(`${created.name} ditambahkan sebagai ${roleLabel(created.role).toLowerCase()}.`);
      }
    } catch (nextError) { setError((nextError as Error).message); setSubmitting(false); }
  }

  return <div className="dialog-backdrop" role="presentation" onMouseDown={(event) => { if (event.target === event.currentTarget) onClose(); }}>
    <section className="dialog dialog--wide" role="dialog" aria-modal="true" aria-labelledby="staff-title">
      <button className="icon-button dialog__close" onClick={onClose} aria-label="Tutup"><X /></button>
      <span className="dialog__icon"><UserCog /></span>
      <h2 id="staff-title">{lockedRole === "TRAINER" ? (editing ? "Kelola trainer" : "Tambah trainer") : (editing ? "Kelola akun staf" : "Tambah akun staf")}</h2>
      <p>{editing ? "Perbarui cakupan cabang atau reset password akun." : "Akun dibuat aktif dan langsung dapat masuk ke sistem."}</p>
      <form onSubmit={submit}>
        <div className="form-grid">
          <Field label="Nama lengkap"><input autoFocus required value={name} onChange={(e) => setName(e.target.value)} /></Field>
          <Field label="Email">{editing ? <input value={email} disabled /> : <input type="email" required value={email} onChange={(e) => setEmail(e.target.value)} />}</Field>
          <Field label="Role">
            <select value={role} onChange={(e) => setRole(e.target.value as Role)} disabled={isSelf || Boolean(lockedRole)}>{roleOptions.map((option) => <option value={option.value} key={option.value}>{option.label}</option>)}</select>
          </Field>
          <Field label={editing ? "Password baru (opsional, min 12)" : "Password (min 12 karakter)"}><input type="password" autoComplete="new-password" minLength={12} required={!editing} value={password} onChange={(e) => setPassword(e.target.value)} placeholder={editing ? "Kosongkan bila tidak diubah" : ""} /></Field>
        </div>
        <fieldset className="scope-picker" disabled={scopeDisabled}>
          <legend>Cakupan cabang {scopeDisabled && <span className="table-subtext">(superadmin mengakses semua cabang)</span>}</legend>
          <div className="scope-options">{branches.map((branch) => (
            <label className="scope-option" key={branch.id}><input type="checkbox" checked={scope.includes(branch.id)} onChange={() => toggleScope(branch.id)} /> {branch.name}</label>
          ))}</div>
        </fieldset>
        {isSelf && <div className="form-note"><ShieldAlert size={15} /> Anda tidak dapat mengubah role akun sendiri.</div>}
        {error && <div className="form-error"><AlertTriangle size={16} />{error}</div>}
        <div className="dialog__actions"><button type="button" className="button button--ghost" onClick={onClose}>Batal</button><button className="button button--primary" disabled={submitting}>{submitting ? <LoaderCircle className="spin" size={18} /> : <Check size={18} />} {editing ? "Simpan perubahan" : "Buat akun"}</button></div>
      </form>
      {editing && <button type="button" className="login-back" onClick={() => { void navigator.clipboard?.writeText(editing.id); setToast({ kind: "success", message: "ID staf disalin." }); }}>Salin ID staf</button>}
    </section>
  </div>;
}

function MFADialog({ result, onClose }: { result: { staff: Staff; secret: string; otpauthUrl: string }; onClose: () => void }) {
  const [copied, setCopied] = useState("");
  function copy(value: string, label: string) { void navigator.clipboard?.writeText(value); setCopied(label); window.setTimeout(() => setCopied(""), 1800); }
  return <div className="dialog-backdrop" role="presentation" onMouseDown={(event) => { if (event.target === event.currentTarget) onClose(); }}>
    <section className="dialog" role="dialog" aria-modal="true" aria-labelledby="mfa-title">
      <button className="icon-button dialog__close" onClick={onClose} aria-label="Tutup"><X /></button>
      <span className="dialog__icon"><KeyRound /></span>
      <h2 id="mfa-title">MFA diaktifkan</h2>
      <p>Bagikan rahasia ini ke <strong>{result.staff.name}</strong> untuk dipindai di aplikasi authenticator. Rahasia hanya ditampilkan sekali.</p>
      <div className="secret-box"><code>{result.secret}</code><button className="icon-button" aria-label="Salin secret" onClick={() => copy(result.secret, "secret")}><Copy size={16} /></button></div>
      <div className="secret-box"><code className="secret-url">{result.otpauthUrl}</code><button className="icon-button" aria-label="Salin URL" onClick={() => copy(result.otpauthUrl, "url")}><Copy size={16} /></button></div>
      {copied && <div className="form-note"><Check size={15} /> {copied === "secret" ? "Secret" : "URL"} disalin.</div>}
      <div className="dialog__actions"><button className="button button--primary" onClick={onClose}>Selesai</button></div>
    </section>
  </div>;
}

function DevicesPage({ branches, setToast }: { branches: Branch[]; setToast: (toast: Toast) => void }) {
  const [devices, setDevices] = useState<Device[]>([]);
  const [loading, setLoading] = useState(true);
  const [name, setName] = useState("");
  const [branchId, setBranchId] = useState(branches[0]?.id ?? "");
  const [token, setToken] = useState("");
  const [query, setQuery] = useState("");
  const [sort, setSort] = useState<SortDirection>("asc");

  const load = useCallback(async () => {
    setLoading(true);
    try { setDevices(await api.devices()); }
    catch (error) { setToast({ kind: "error", message: (error as Error).message }); }
    finally { setLoading(false); }
  }, [setToast]);
  useEffect(() => { void load(); }, [load]);
  useEffect(() => { if (!branchId && branches[0]) setBranchId(branches[0].id); }, [branchId, branches]);
  const visibleDevices = useMemo(() => filterAndSort(devices, query, (device) => `${device.name} ${device.id} ${branches.find((branch) => branch.id === device.branchId)?.name ?? device.branchId} ${device.scannerStatus}`, (device) => device.name, sort), [branches, devices, query, sort]);
  const devicePage = usePagination(visibleDevices, `${query}|${sort}`);

  async function register(event: FormEvent) {
    event.preventDefault();
    try {
      const result = await api.registerDevice(branchId, name);
      setToken(result.token); setName(""); await load();
      setToast({ kind: "success", message: "Perangkat didaftarkan. Salin token sekarang—token hanya tampil sekali." });
    } catch (error) { setToast({ kind: "error", message: (error as Error).message }); }
  }

  async function update(device: Device, input: { active?: boolean; minimumAppVersion?: number }) {
    if (input.active === false && !window.confirm(`Cabut akses ${device.name}? Perangkat ini tidak dapat mengirim check-in sampai diaktifkan kembali.`)) return;
    try { await api.updateDevice(device.id, input); await load(); }
    catch (error) { setToast({ kind: "error", message: (error as Error).message }); }
  }

  return <div className="page">
    <PageHeading eyebrow="PERANGKAT" title="Kiosk fingerprint" description="Pairing, health, remote revoke, dan kebijakan versi seluruh kiosk cabang." />
    <section className="panel">
      <PanelHeading icon={<Fingerprint />} title="Daftarkan kiosk" subtitle="Token rahasia hanya ditampilkan satu kali setelah registrasi" />
      <form className="device-register" onSubmit={register}>
        <Field label="Nama perangkat"><input required value={name} onChange={(event) => setName(event.target.value)} placeholder="Kiosk Jakarta Selatan 02" /></Field>
        <Field label="Cabang"><select required value={branchId} onChange={(event) => setBranchId(event.target.value)}>{branches.map((branch) => <option value={branch.id} key={branch.id}>{branch.name}</option>)}</select></Field>
        <button className="button button--primary"><Plus size={17} /> Daftarkan</button>
      </form>
      {token && <div className="secret-box"><code className="secret-url">{token}</code><button className="button button--small" onClick={() => void navigator.clipboard?.writeText(token)}><Copy size={15} /> Salin token</button></div>}
    </section>
    <section className="panel member-panel">
      <DirectoryControls id="device-search" query={query} onQueryChange={setQuery} sort={sort} onSortChange={setSort} placeholder="Cari nama, ID, cabang, atau status…" resultCount={visibleDevices.length} label="perangkat" />
      {loading ? <LoadingState compact /> : devices.length === 0 ? <EmptyInline text="Belum ada perangkat terdaftar." /> : visibleDevices.length === 0 ? <EmptyInline text="Perangkat tidak ditemukan. Coba kata kunci lain." /> : <><div className="table-scroll"><table className="member-table">
        <thead><tr><th>Perangkat</th><th>Cabang</th><th>Scanner</th><th>Versi</th><th>Heartbeat</th><th>Aksi</th></tr></thead>
        <tbody>{devicePage.pageItems.map((device) => <tr key={device.id}>
          <td><strong>{device.name}</strong><small className="table-subtext">{device.id}</small></td>
          <td>{branches.find((branch) => branch.id === device.branchId)?.name ?? device.branchId}</td>
          <td><span className={`status status--${device.scannerStatus === "READY" ? "active" : "pending-cash"}`}>{device.scannerStatus || "UNKNOWN"}</span></td>
          <td>v{device.appVersion || "—"}<small className="table-subtext">minimum v{device.minimumAppVersion}</small></td>
          <td>{device.lastHeartbeatAt ? visitTimeFormat.format(new Date(device.lastHeartbeatAt)) : "Belum pernah"}</td>
          <td><div className="row-actions"><button className="button button--small" onClick={() => void update(device, { minimumAppVersion: Math.max(1, device.appVersion + 1) })}>Wajibkan update</button><button className={`button button--small ${device.active ? "button--danger" : ""}`} onClick={() => void update(device, { active: !device.active })}>{device.active ? "Cabut akses" : "Aktifkan"}</button></div></td>
        </tr>)}</tbody>
      </table></div><DataPagination page={devicePage.page} pageSize={devicePage.pageSize} totalItems={visibleDevices.length} totalPages={devicePage.totalPages} label="perangkat" onPageChange={devicePage.setPage} onPageSizeChange={devicePage.setPageSize} /></>}
    </section>
  </div>;
}

function AttendancePage({ branchId, branches, user, setToast }: { branchId: string; branches: Branch[]; user: SessionUser; setToast: (toast: Toast) => void }) {
  const [visits, setVisits] = useState<Visit[]>([]);
  const [summaryVisits, setSummaryVisits] = useState<Visit[]>([]);
  const [query, setQuery] = useState("");
  const [loading, setLoading] = useState(true);
	const [correction, setCorrection] = useState<Visit | null>(null);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const normalizedQuery = query.trim();
      const [nextVisits, nextSummaryVisits] = await Promise.all([
        api.visits(branchId, 100, normalizedQuery),
        normalizedQuery ? api.visits(branchId, 100) : Promise.resolve(null),
      ]);
      setVisits(nextVisits);
      setSummaryVisits(nextSummaryVisits ?? nextVisits);
    } catch (error) {
      setToast({ kind: "error", message: (error as Error).message });
    } finally {
      setLoading(false);
    }
  }, [branchId, query, setToast]);

  useEffect(() => {
    const timeout = window.setTimeout(() => void load(), 250);
    return () => window.clearTimeout(timeout);
  }, [load]);

  const branchById = useMemo(() => new Map(branches.map((branch) => [branch.id, branch])), [branches]);
  const today = new Date().toDateString();
  const todayVisits = summaryVisits.filter((visit) => visit.status !== "VOIDED" && new Date(visit.checkInAt).toDateString() === today);
  const uniqueToday = new Set(todayVisits.map((visit) => visit.memberId)).size;
  const activeDevices = new Set(todayVisits.map((visit) => visit.deviceId)).size;
  const visitPage = usePagination(visits, `${branchId}|${query}`);

  return <div className="page">
    <PageHeading
      eyebrow="KEHADIRAN"
      title="Riwayat akses masuk"
      description="Catatan check-in fingerprint dari kiosk yang telah lolos validasi membership dan aturan cabang."
      action={<button className="button button--ghost" onClick={() => void load()} disabled={loading}><Repeat className={loading ? "spin" : ""} size={17} /> Muat ulang</button>}
    />
    <section className="metric-grid metric-grid--3" aria-label="Ringkasan kehadiran">
      <Metric icon={<Fingerprint />} label="Check-in hari ini" value={String(todayVisits.length)} detail="akses berhasil tercatat" tone="lime" />
      <Metric icon={<UsersRound />} label="Member unik" value={String(uniqueToday)} detail="member hadir hari ini" tone="blue" />
      <Metric icon={<ShieldCheck />} label="Kiosk aktif" value={String(activeDevices)} detail="mengirim akses hari ini" tone="violet" />
    </section>
    <section className="panel member-panel">
      <div className="toolbar">
        <label className="search-box"><Search size={18} /><span className="sr-only">Cari kehadiran berdasarkan member</span><input value={query} onChange={(event) => setQuery(event.target.value)} placeholder="Cari nama, nomor, atau telepon member…" /></label>
        <span className="result-count" aria-live="polite">{visits.length} kunjungan ditemukan</span>
      </div>
      {loading ? <LoadingState compact /> : visits.length === 0 ? <EmptyInline text="Belum ada check-in. Jalankan pemindaian dari kiosk Android untuk mencatat kunjungan pertama." /> : <><div className="table-scroll">
        <table className="member-table">
          <thead><tr><th>Member</th><th>Waktu masuk</th><th>Cabang</th><th>Sumber</th><th>Status</th><th>Perangkat</th><th><span className="sr-only">Aksi</span></th></tr></thead>
          <tbody>{visitPage.pageItems.map((visit) => {
            return <tr key={visit.id}>
              <td><div className="member-cell"><MemberAvatar name={visit.memberName ?? "Member"} /><span><strong>{visit.memberName ?? visit.memberId}</strong><small>{visit.memberNumber ?? `Visit ${visit.id.slice(0, 12)}`}</small></span></div></td>
              <td><strong>{visitTimeFormat.format(new Date(visit.checkInAt))}</strong></td>
              <td>{branchById.get(visit.branchId)?.name ?? visit.branchId}</td>
              <td><span className="fingerprint-state fingerprint-state--enrolled">{visit.source === "FALLBACK_CODE" ? <KeyRound size={16} /> : <Fingerprint size={16} />}{visit.source === "FALLBACK_CODE" ? "Kode fallback" : "Fingerprint"}</span></td>
			  <td><span className={`status status--${visit.status === "VOIDED" ? "cancelled" : "active"}`}>{visit.status === "VOIDED" ? "Dikoreksi" : "Valid"}</span>{visit.correctionReason && <small className="table-subtext">{visit.correctionReason}</small>}</td>
              <td><span className="table-subtext device-id" title={visit.deviceId}>{visit.deviceId}</span></td>
			  <td>{visit.status !== "VOIDED" && canApproveRole(user.role) ? <button className="button button--small button--neutral" onClick={() => setCorrection(visit)}><Undo2 size={14} /> Koreksi</button> : null}</td>
            </tr>;
          })}</tbody>
        </table>
      </div><DataPagination page={visitPage.page} pageSize={visitPage.pageSize} totalItems={visits.length} totalPages={visitPage.totalPages} label="kunjungan" onPageChange={visitPage.setPage} onPageSizeChange={visitPage.setPageSize} /></>}
    </section>
	{correction && <VisitCorrectionDialog visit={correction} onClose={() => setCorrection(null)} onDone={() => { setCorrection(null); setToast({ kind: "success", message: "Visit ditandai sebagai koreksi dan audit tersimpan." }); void load(); }} />}
  </div>;
}

function VisitCorrectionDialog({ visit, onClose, onDone }: { visit: Visit; onClose: () => void; onDone: () => void }) {
	const [reason, setReason] = useState("");
	const [submitting, setSubmitting] = useState(false);
	const [error, setError] = useState("");
	async function submit(event: FormEvent) {
		event.preventDefault(); setSubmitting(true); setError("");
		try { await api.voidVisit(visit.id, reason); onDone(); }
		catch (nextError) { setError((nextError as Error).message); setSubmitting(false); }
	}
	return <div className="dialog-backdrop" role="presentation" onMouseDown={(event) => { if (event.target === event.currentTarget) onClose(); }}><section className="dialog" role="dialog" aria-modal="true" aria-labelledby="visit-correction-title">
		<button className="icon-button dialog__close" onClick={onClose} aria-label="Tutup"><X /></button><span className="dialog__icon"><Undo2 /></span>
		<h2 id="visit-correction-title">Koreksi kunjungan</h2><p>Visit tidak dihapus. Status akan menjadi dikoreksi dan alasan tersimpan di audit trail.</p>
		<form onSubmit={submit}><Field label="Alasan koreksi"><textarea required rows={3} value={reason} onChange={(event) => setReason(event.target.value)} /></Field>{error && <div className="form-error"><AlertTriangle size={16} />{error}</div>}<div className="dialog__actions"><button type="button" className="button button--ghost" onClick={onClose}>Batal</button><button className="button button--danger" disabled={submitting}>{submitting ? <LoaderCircle className="spin" size={18} /> : <Undo2 size={18} />} Simpan koreksi</button></div></form>
	</section></div>;
}

const timeFormat = new Intl.DateTimeFormat("id-ID", { hour: "2-digit", minute: "2-digit" });
const dayFormat = new Intl.DateTimeFormat("id-ID", { weekday: "long", day: "2-digit", month: "short" });

function ShiftsPage({ branchId, branches, setToast }: { branchId: string; branches: Branch[]; setToast: (toast: Toast) => void }) {
  const [shifts, setShifts] = useState<Shift[]>([]);
  const [loading, setLoading] = useState(true);
  const [weekStart, setWeekStart] = useState(() => new Date().toISOString().slice(0, 10));
  const [dialogOpen, setDialogOpen] = useState(false);
  const [busy, setBusy] = useState("");

  const from = new Date(`${weekStart}T00:00:00+07:00`);
  const to = new Date(from.getTime() + 7 * 86_400_000);

  const load = useCallback(async () => {
    setLoading(true);
    try { setShifts(await api.shifts(branchId, from.toISOString(), to.toISOString())); }
    catch (error) { setToast({ kind: "error", message: (error as Error).message }); }
    finally { setLoading(false); }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [branchId, weekStart, setToast]);

  useEffect(() => { void load(); }, [load]);

  const branchName = (id: string) => branches.find((b) => b.id === id)?.name ?? id;
  const shiftPage = usePagination(shifts, `${branchId}|${weekStart}`);
  const grouped = useMemo(() => {
    const map = new Map<string, Shift[]>();
    for (const shift of shiftPage.pageItems) {
      const key = shift.startsAt.slice(0, 10);
      map.set(key, [...(map.get(key) ?? []), shift]);
    }
    return [...map.entries()].sort((a, b) => a[0].localeCompare(b[0]));
  }, [shiftPage.pageItems]);

  async function cancel(shift: Shift) {
    if (!window.confirm(`Batalkan shift ${shift.staffName}? Status pembatalan akan terlihat pada jadwal.`)) return;
    setBusy(shift.id);
    try { await api.updateShift(shift.id, { status: "CANCELLED" }); setToast({ kind: "success", message: `Shift ${shift.staffName} dibatalkan.` }); await load(); }
    catch (error) { setToast({ kind: "error", message: (error as Error).message }); }
    finally { setBusy(""); }
  }

  function shiftWeek(days: number) {
    setWeekStart(new Date(from.getTime() + days * 86_400_000).toISOString().slice(0, 10));
  }

  return (
    <div className="page">
      <PageHeading eyebrow="OPERASIONAL" title="Jadwal shift" description={`${shifts.length} shift · ${dayFormat.format(from)} – ${dayFormat.format(new Date(to.getTime() - 86_400_000))}`} action={<button className="button button--primary" onClick={() => setDialogOpen(true)}><Plus size={18} /> Tambah shift</button>} />
      <section className="panel member-panel">
        <div className="toolbar">
          <div className="week-nav">
            <button className="button button--small" onClick={() => shiftWeek(-7)}><ArrowLeft size={14} /> Minggu lalu</button>
            <label className="sr-only" htmlFor="week-start">Mulai minggu</label>
            <input id="week-start" type="date" value={weekStart} onChange={(e) => setWeekStart(e.target.value)} />
            <button className="button button--small" onClick={() => shiftWeek(7)}>Minggu depan <ArrowUpRight size={14} /></button>
          </div>
          <span className="toolbar-note"><CalendarClock size={17} /> Jadwal kerja staf per cabang</span>
        </div>
        {loading ? <LoadingState compact /> : grouped.length === 0 ? <EmptyInline text="Belum ada shift pada rentang ini." /> : (
          <><div className="shift-groups">{grouped.map(([day, dayShifts]) => (
            <div className="shift-group" key={day}>
              <h3 className="shift-day">{dayFormat.format(new Date(`${day}T00:00:00+07:00`))}</h3>
              {dayShifts.map((shift) => (
                <div className={`shift-row ${shift.status === "CANCELLED" ? "shift-row--cancelled" : ""}`} key={shift.id}>
                  <span className="shift-time">{timeFormat.format(new Date(shift.startsAt))}–{timeFormat.format(new Date(shift.endsAt))}</span>
                  <span className="shift-who"><strong>{shift.staffName}</strong><small>{shift.role || "—"} · {branchName(shift.branchId)}</small></span>
                  {shift.notes ? <span className="shift-note">{shift.notes}</span> : <span />}
                  {shift.status === "CANCELLED" ? <span className="status status--cancelled">Dibatalkan</span> : <button className="button button--small button--danger" disabled={busy === shift.id} onClick={() => void cancel(shift)}><Ban size={14} /> Batal</button>}
                </div>
              ))}
            </div>
          ))}</div><DataPagination page={shiftPage.page} pageSize={shiftPage.pageSize} totalItems={shifts.length} totalPages={shiftPage.totalPages} label="shift" onPageChange={shiftPage.setPage} onPageSizeChange={shiftPage.setPageSize} /></>
        )}
      </section>
      {dialogOpen && <ShiftDialog branches={branches} defaultBranchId={branchId} defaultDate={weekStart} setToast={setToast} onClose={() => setDialogOpen(false)} onSaved={() => { setDialogOpen(false); setToast({ kind: "success", message: "Shift ditambahkan." }); void load(); }} />}
    </div>
  );
}

function ShiftDialog({ branches, defaultBranchId, defaultDate, onClose, onSaved, setToast }: { branches: Branch[]; defaultBranchId: string; defaultDate: string; onClose: () => void; onSaved: () => void; setToast: (toast: Toast) => void }) {
  const [staff, setStaff] = useState<AssignableStaff[]>([]);
  const [form, setForm] = useState({ staffId: "", branchId: defaultBranchId || branches[0]?.id || "", role: "", date: defaultDate, startTime: "09:00", endTime: "17:00", notes: "" });
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState("");
  const update = (key: string, value: string) => setForm((current) => ({ ...current, [key]: value }));

  useEffect(() => { api.assignableStaff().then(setStaff).catch((e: Error) => setToast({ kind: "error", message: e.message })); }, [setToast]);

  async function submit(event: FormEvent) {
    event.preventDefault(); setSubmitting(true); setError("");
    try {
      await api.createShift({
        staffId: form.staffId,
        branchId: form.branchId,
        role: form.role,
        startsAt: new Date(`${form.date}T${form.startTime}:00+07:00`).toISOString(),
        endsAt: new Date(`${form.date}T${form.endTime}:00+07:00`).toISOString(),
        notes: form.notes,
      });
      onSaved();
    } catch (nextError) { setError((nextError as Error).message); setSubmitting(false); }
  }

  return <div className="dialog-backdrop" role="presentation" onMouseDown={(event) => { if (event.target === event.currentTarget) onClose(); }}>
    <section className="dialog dialog--wide" role="dialog" aria-modal="true" aria-labelledby="shift-title">
      <button className="icon-button dialog__close" onClick={onClose} aria-label="Tutup"><X /></button>
      <span className="dialog__icon"><CalendarClock /></span>
      <h2 id="shift-title">Tambah shift</h2>
      <p>Jadwalkan staf pada cabang. Staf yang tampil sesuai cakupan cabang Anda.</p>
      <form onSubmit={submit}>
        <div className="form-grid">
          <Field label="Staf"><select required value={form.staffId} onChange={(e) => update("staffId", e.target.value)}><option value="" disabled>Pilih staf…</option>{staff.map((s) => <option value={s.id} key={s.id}>{s.name} · {roleLabel(s.role)}</option>)}</select></Field>
          <Field label="Cabang"><select required value={form.branchId} onChange={(e) => update("branchId", e.target.value)}>{branches.map((b) => <option value={b.id} key={b.id}>{b.name}</option>)}</select></Field>
          <Field label="Posisi/peran"><input value={form.role} onChange={(e) => update("role", e.target.value)} placeholder="Front desk, trainer, kebersihan…" /></Field>
          <Field label="Tanggal"><input type="date" required value={form.date} onChange={(e) => update("date", e.target.value)} /></Field>
          <Field label="Jam mulai"><input type="time" required value={form.startTime} onChange={(e) => update("startTime", e.target.value)} /></Field>
          <Field label="Jam selesai"><input type="time" required value={form.endTime} onChange={(e) => update("endTime", e.target.value)} /></Field>
        </div>
        <Field label="Catatan (opsional)"><textarea rows={2} value={form.notes} onChange={(e) => update("notes", e.target.value)} placeholder="Catatan jadwal" /></Field>
        {error && <div className="form-error"><AlertTriangle size={16} />{error}</div>}
        <div className="dialog__actions"><button type="button" className="button button--ghost" onClick={onClose}>Batal</button><button className="button button--primary" disabled={submitting || !form.staffId}>{submitting ? <LoaderCircle className="spin" size={18} /> : <Check size={18} />} Simpan shift</button></div>
      </form>
    </section>
  </div>;
}

const ptStatusMeta: Record<PTSession["status"], { label: string; cls: string }> = {
  SCHEDULED: { label: "Terjadwal", cls: "scheduled" },
  COMPLETED: { label: "Selesai", cls: "active" },
  CANCELLED: { label: "Dibatalkan", cls: "cancelled" },
  NO_SHOW: { label: "Tidak hadir", cls: "high" },
};

type PTTab = "schedule" | "trainers" | "packages";

function PTPage({ branchId, branches, user, setToast }: { branchId: string; branches: Branch[]; user: SessionUser; setToast: (toast: Toast) => void }) {
  const [sessions, setSessions] = useState<PTSession[]>([]);
  const [loading, setLoading] = useState(true);
  const [weekStart, setWeekStart] = useState(() => new Date().toISOString().slice(0, 10));
  const [dialogOpen, setDialogOpen] = useState(false);
  const [busy, setBusy] = useState("");
  const [activeTab, setActiveTab] = useState<PTTab>("schedule");
  const canManage = canApproveRole(user.role) || user.role === "FRONT_DESK";

  const from = new Date(`${weekStart}T00:00:00+07:00`);
  const to = new Date(from.getTime() + 7 * 86_400_000);

  const load = useCallback(async () => {
    setLoading(true);
    try { setSessions(await api.ptSessions(branchId, "", from.toISOString(), to.toISOString())); }
    catch (error) { setToast({ kind: "error", message: (error as Error).message }); }
    finally { setLoading(false); }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [branchId, weekStart, setToast]);

  useEffect(() => { void load(); }, [load]);

  const branchName = (id: string) => branches.find((b) => b.id === id)?.name ?? id;
  const sessionPage = usePagination(sessions, `${branchId}|${weekStart}`);
  const grouped = useMemo(() => {
    const map = new Map<string, PTSession[]>();
    for (const s of sessionPage.pageItems) { const key = s.startsAt.slice(0, 10); map.set(key, [...(map.get(key) ?? []), s]); }
    return [...map.entries()].sort((a, b) => a[0].localeCompare(b[0]));
  }, [sessionPage.pageItems]);

  const canAct = (s: PTSession) => canManage || (user.role === "TRAINER" && s.trainerId === user.id);

  async function setStatus(s: PTSession, status: PTSession["status"]) {
    setBusy(s.id);
    try { await api.updatePTSession(s.id, { status }); setToast({ kind: "success", message: `Sesi ${s.memberName}: ${ptStatusMeta[status].label.toLowerCase()}.` }); await load(); }
    catch (error) { setToast({ kind: "error", message: (error as Error).message }); }
    finally { setBusy(""); }
  }

  function shiftWeek(days: number) { setWeekStart(new Date(from.getTime() + days * 86_400_000).toISOString().slice(0, 10)); }

  return (
    <div className="page">
      <PageHeading eyebrow="OPERASIONAL" title="Personal trainer" description={activeTab === "schedule" ? `${sessions.length} sesi · ${dayFormat.format(from)} – ${dayFormat.format(new Date(to.getTime() - 86_400_000))}` : activeTab === "trainers" ? "Kelola akun trainer dan penempatan cabang" : "Kelola katalog paket personal trainer"} action={activeTab === "schedule" && canManage ? <button className="button button--primary" onClick={() => setDialogOpen(true)}><Plus size={18} /> Jadwalkan sesi</button> : undefined} />
      {user.role === "SUPERADMIN" && <nav className="section-tabs" aria-label="Bagian personal trainer">
        <button type="button" className={activeTab === "schedule" ? "section-tab section-tab--active" : "section-tab"} aria-current={activeTab === "schedule" ? "page" : undefined} onClick={() => setActiveTab("schedule")}><CalendarDays size={17} /> Jadwal</button>
        <button type="button" className={activeTab === "trainers" ? "section-tab section-tab--active" : "section-tab"} aria-current={activeTab === "trainers" ? "page" : undefined} onClick={() => setActiveTab("trainers")}><UserRound size={17} /> Trainer</button>
        <button type="button" className={activeTab === "packages" ? "section-tab section-tab--active" : "section-tab"} aria-current={activeTab === "packages" ? "page" : undefined} onClick={() => setActiveTab("packages")}><Tags size={17} /> Paket PT</button>
      </nav>}
      {activeTab === "schedule" && <section className="panel member-panel">
        <div className="toolbar">
          <div className="week-nav">
            <button className="button button--small" onClick={() => shiftWeek(-7)}><ArrowLeft size={14} /> Minggu lalu</button>
            <label className="sr-only" htmlFor="pt-week">Mulai minggu</label>
            <input id="pt-week" type="date" value={weekStart} onChange={(e) => setWeekStart(e.target.value)} />
            <button className="button button--small" onClick={() => shiftWeek(7)}>Minggu depan <ArrowUpRight size={14} /></button>
          </div>
          <span className="toolbar-note"><HeartPulse size={17} /> Sesi personal trainer per cabang</span>
        </div>
        {loading ? <LoadingState compact /> : grouped.length === 0 ? <div className="empty-state"><span className="empty-state__icon"><CalendarDays size={21} /></span><strong>Belum ada sesi PT</strong><p>Tidak ada sesi pada rentang minggu ini.</p>{canManage && <button className="button button--primary" onClick={() => setDialogOpen(true)}><Plus size={17} /> Jadwalkan sesi pertama</button>}</div> : (
          <><div className="shift-groups">{grouped.map(([day, list]) => (
            <div className="shift-group" key={day}>
              <h3 className="shift-day">{dayFormat.format(new Date(`${day}T00:00:00+07:00`))}</h3>
              {list.map((s) => (
                <div className={`shift-row ${s.status === "CANCELLED" || s.status === "NO_SHOW" ? "shift-row--cancelled" : ""}`} key={s.id}>
                  <span className="shift-time">{timeFormat.format(new Date(s.startsAt))}–{timeFormat.format(new Date(s.endsAt))}</span>
                  <span className="shift-who"><strong>{s.memberName}</strong><small>bersama {s.trainerName} · {s.packageName || "tanpa paket"} · {branchName(s.branchId)}</small></span>
                  <span className={`status status--${ptStatusMeta[s.status].cls}`}>{ptStatusMeta[s.status].label}</span>
                  {s.status === "SCHEDULED" && canAct(s) ? <div className="row-actions">
                    <button className="button button--small" disabled={busy === s.id} onClick={() => void setStatus(s, "COMPLETED")}><Check size={14} /> Selesai</button>
                    <button className="button button--small" disabled={busy === s.id} onClick={() => void setStatus(s, "NO_SHOW")}>No-show</button>
                    <button className="button button--small button--danger" aria-label={`Batalkan sesi ${s.memberName}`} title="Batalkan sesi" disabled={busy === s.id} onClick={() => void setStatus(s, "CANCELLED")}><Ban size={14} /></button>
                  </div> : <span />}
                </div>
              ))}
            </div>
          ))}</div><DataPagination page={sessionPage.page} pageSize={sessionPage.pageSize} totalItems={sessions.length} totalPages={sessionPage.totalPages} label="sesi" onPageChange={sessionPage.setPage} onPageSizeChange={sessionPage.setPageSize} /></>
        )}
      </section>
      }
      {user.role === "SUPERADMIN" && activeTab === "trainers" && <TrainerManagementPanel branches={branches} currentUserId={user.id} setToast={setToast} />}
      {user.role === "SUPERADMIN" && activeTab === "packages" && <PTPackagesPanel setToast={setToast} />}
      {dialogOpen && <PTSessionDialog branches={branches} defaultBranchId={branchId} defaultDate={weekStart} setToast={setToast} onManageTrainers={user.role === "SUPERADMIN" ? () => { setDialogOpen(false); setActiveTab("trainers"); } : undefined} onClose={() => setDialogOpen(false)} onSaved={() => { setDialogOpen(false); setToast({ kind: "success", message: "Sesi PT dijadwalkan." }); void load(); }} />}
    </div>
  );
}

function TrainerManagementPanel({ branches, currentUserId, setToast }: { branches: Branch[]; currentUserId: string; setToast: (toast: Toast) => void }) {
  const [trainers, setTrainers] = useState<Staff[]>([]);
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState("");
  const [dialog, setDialog] = useState<{ mode: "create" } | { mode: "edit"; staff: Staff } | null>(null);
  const [query, setQuery] = useState("");
  const [sort, setSort] = useState<SortDirection>("asc");

  const load = useCallback(async () => {
    setLoading(true);
    try { setTrainers((await api.staff()).filter((member) => member.role === "TRAINER")); }
    catch (error) { setToast({ kind: "error", message: (error as Error).message }); }
    finally { setLoading(false); }
  }, [setToast]);

  useEffect(() => { void load(); }, [load]);
  const branchName = (id: string) => branches.find((branch) => branch.id === id)?.name ?? id;
  const visibleTrainers = useMemo(() => filterAndSort(trainers, query, (trainer) => `${trainer.name} ${trainer.email} ${trainer.branchScope.map(branchName).join(" ")}`, (trainer) => trainer.name, sort), [branches, query, sort, trainers]);
  const trainerPage = usePagination(visibleTrainers, `${query}|${sort}`);

  async function toggleActive(trainer: Staff) {
    if (trainer.active && !window.confirm(`Nonaktifkan trainer ${trainer.name}? Trainer tidak akan muncul untuk penjadwalan baru.`)) return;
    setBusy(trainer.id);
    try {
      await api.updateStaff(trainer.id, { active: !trainer.active });
      setToast({ kind: "success", message: `${trainer.name} ${trainer.active ? "dinonaktifkan" : "diaktifkan"}.` });
      await load();
    } catch (error) { setToast({ kind: "error", message: (error as Error).message }); }
    finally { setBusy(""); }
  }

  return <section className="panel member-panel">
    <div className="toolbar">
      <span className="toolbar-note"><UserRound size={17} /> {trainers.length} trainer · {trainers.filter((trainer) => trainer.active).length} aktif</span>
      <button className="button button--small" onClick={() => setDialog({ mode: "create" })}><Plus size={14} /> Tambah trainer</button>
    </div>
    <DirectoryControls id="trainer-search" query={query} onQueryChange={setQuery} sort={sort} onSortChange={setSort} placeholder="Cari nama, email, atau cabang trainer…" resultCount={visibleTrainers.length} label="trainer" />
    {loading ? <LoadingState compact /> : trainers.length === 0 ? <EmptyInline text="Belum ada trainer. Tambahkan akun trainer untuk mulai menjadwalkan sesi." /> : visibleTrainers.length === 0 ? <EmptyInline text="Trainer tidak ditemukan. Coba kata kunci lain." /> : <><div className="table-scroll"><table className="member-table">
      <thead><tr><th>Trainer</th><th>Cabang</th><th>Status</th><th><span className="sr-only">Aksi</span></th></tr></thead>
      <tbody>{trainerPage.pageItems.map((trainer) => <tr key={trainer.id}>
        <td><div className="member-cell"><MemberAvatar name={trainer.name} /><span><strong>{trainer.name}</strong><small>{trainer.email}</small></span></div></td>
        <td>{trainer.branchScope.length === 0 ? <span className="table-subtext">Belum ditentukan</span> : <div className="scope-chips">{trainer.branchScope.map((id) => <span className="scope-chip" key={id}>{branchName(id)}</span>)}</div>}</td>
        <td><span className={`status status--${trainer.active ? "active" : "cancelled"}`}>{trainer.active ? "Aktif" : "Nonaktif"}</span></td>
        <td><div className="row-actions"><button className="button button--small" onClick={() => setDialog({ mode: "edit", staff: trainer })}><UserCog size={14} /> Kelola</button><button className={`button button--small ${trainer.active ? "button--danger" : ""}`} disabled={busy === trainer.id} onClick={() => void toggleActive(trainer)}><Power size={13} /> {trainer.active ? "Nonaktifkan" : "Aktifkan"}</button></div></td>
      </tr>)}</tbody>
    </table></div><DataPagination page={trainerPage.page} pageSize={trainerPage.pageSize} totalItems={visibleTrainers.length} totalPages={trainerPage.totalPages} label="trainer" onPageChange={trainerPage.setPage} onPageSizeChange={trainerPage.setPageSize} /></>}
    {dialog && <StaffDialog dialog={dialog} branches={branches} currentUserId={currentUserId} lockedRole="TRAINER" onClose={() => setDialog(null)} onSaved={(message) => { setDialog(null); setToast({ kind: "success", message }); void load(); }} setToast={setToast} />}
  </section>;
}

function PTPackagesPanel({ setToast }: { setToast: (toast: Toast) => void }) {
  const [packages, setPackages] = useState<PTPackage[]>([]);
  const [adding, setAdding] = useState(false);
  const [form, setForm] = useState({ code: "", name: "", sessions: "5", priceIdr: "0" });
  const [busy, setBusy] = useState("");
  const [query, setQuery] = useState("");
  const [sort, setSort] = useState<SortDirection>("asc");

  const load = useCallback(async () => {
    try { setPackages(await api.ptPackages()); } catch (error) { setToast({ kind: "error", message: (error as Error).message }); }
  }, [setToast]);
  useEffect(() => { void load(); }, [load]);
  const visiblePackages = useMemo(() => filterAndSort(packages, query, (pkg) => `${pkg.code} ${pkg.name}`, (pkg) => pkg.name, sort), [packages, query, sort]);
  const packagePage = usePagination(visiblePackages, `${query}|${sort}`);

  async function create(event: FormEvent) {
    event.preventDefault(); setBusy("new");
    try {
      await api.createPTPackage({ code: form.code.trim().toUpperCase(), name: form.name, sessions: Number(form.sessions), priceIdr: Number(form.priceIdr) });
      setForm({ code: "", name: "", sessions: "5", priceIdr: "0" }); setAdding(false); setToast({ kind: "success", message: "Paket PT ditambahkan." }); await load();
    } catch (error) { setToast({ kind: "error", message: (error as Error).message }); }
    finally { setBusy(""); }
  }
  async function toggle(pkg: PTPackage) {
    setBusy(pkg.code);
    try { await api.updatePTPackage(pkg.code, { active: !pkg.active }); await load(); }
    catch (error) { setToast({ kind: "error", message: (error as Error).message }); }
    finally { setBusy(""); }
  }

  return <section className="panel">
    <PanelHeading icon={<Tags />} title="Paket PT" subtitle="Katalog paket personal trainer" action={<button className="button button--small" onClick={() => setAdding((v) => !v)}><Plus size={14} /> Paket</button>} />
    {adding && <form className="form-grid" style={{ marginBottom: 4 }} onSubmit={create}>
      <Field label="Kode"><input required value={form.code} onChange={(e) => setForm((c) => ({ ...c, code: e.target.value.toUpperCase() }))} placeholder="PT_5" /></Field>
      <Field label="Nama"><input required value={form.name} onChange={(e) => setForm((c) => ({ ...c, name: e.target.value }))} /></Field>
      <Field label="Jumlah sesi"><input type="number" min="1" required value={form.sessions} onChange={(e) => setForm((c) => ({ ...c, sessions: e.target.value }))} /></Field>
      <Field label="Harga (Rp)"><input type="number" min="0" required value={form.priceIdr} onChange={(e) => setForm((c) => ({ ...c, priceIdr: e.target.value }))} /></Field>
      <div className="dialog__actions" style={{ gridColumn: "1 / -1" }}><button className="button button--primary" disabled={busy === "new"}>{busy === "new" ? <LoaderCircle className="spin" size={16} /> : <Check size={16} />} Simpan</button></div>
    </form>}
    <DirectoryControls id="pt-package-search" query={query} onQueryChange={setQuery} sort={sort} onSortChange={setSort} placeholder="Cari kode atau nama paket PT…" resultCount={visiblePackages.length} label="paket PT" />
    {packages.length === 0 ? <EmptyInline text="Belum ada paket PT." /> : visiblePackages.length === 0 ? <EmptyInline text="Paket PT tidak ditemukan. Coba kata kunci lain." /> : <>
    <div className="table-scroll"><table className="member-table">
      <thead><tr><th>Kode</th><th>Nama</th><th>Sesi</th><th>Harga</th><th>Status</th><th /></tr></thead>
      <tbody>{packagePage.pageItems.map((pkg) => <tr key={pkg.code}>
        <td><code>{pkg.code}</code></td><td>{pkg.name}</td><td>{pkg.sessions}</td><td>Rp {idr.format(pkg.priceIdr)}</td>
        <td><span className={`status status--${pkg.active ? "active" : "cancelled"}`}>{pkg.active ? "Aktif" : "Nonaktif"}</span></td>
        <td><button className="button button--small" disabled={busy === pkg.code} onClick={() => void toggle(pkg)}><Power size={13} /> {pkg.active ? "Nonaktif" : "Aktif"}</button></td>
      </tr>)}</tbody>
    </table></div>
    <DataPagination page={packagePage.page} pageSize={packagePage.pageSize} totalItems={visiblePackages.length} totalPages={packagePage.totalPages} label="paket PT" onPageChange={packagePage.setPage} onPageSizeChange={packagePage.setPageSize} />
    </>}
  </section>;
}

function PTSessionDialog({ branches, defaultBranchId, defaultDate, onClose, onSaved, onManageTrainers, setToast }: { branches: Branch[]; defaultBranchId: string; defaultDate: string; onClose: () => void; onSaved: () => void; onManageTrainers?: () => void; setToast: (toast: Toast) => void }) {
  const [trainers, setTrainers] = useState<Trainer[]>([]);
  const [packages, setPackages] = useState<PTPackage[]>([]);
  const [member, setMember] = useState<Member | null>(null);
  const [form, setForm] = useState({ trainerId: "", branchId: defaultBranchId || branches[0]?.id || "", packageCode: "", date: defaultDate, startTime: "10:00", endTime: "11:00", notes: "" });
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState("");
  const update = (key: string, value: string) => setForm((current) => ({ ...current, [key]: value }));

  useEffect(() => {
    api.trainers().then(setTrainers).catch((e: Error) => setToast({ kind: "error", message: e.message }));
    api.ptPackages().then((p) => setPackages(p.filter((x) => x.active))).catch(() => setPackages([]));
  }, [setToast]);

  const availableTrainers = useMemo(
    () => trainers.filter((trainer) => trainer.branchScope.length === 0 || trainer.branchScope.includes(form.branchId)),
    [form.branchId, trainers],
  );

  useEffect(() => {
    if (form.trainerId && !availableTrainers.some((trainer) => trainer.id === form.trainerId)) {
      setForm((current) => ({ ...current, trainerId: "" }));
    }
  }, [availableTrainers, form.trainerId]);

  async function submit(event: FormEvent) {
    event.preventDefault();
    if (!member) { setError("Pilih member dulu."); return; }
    if (!form.trainerId) { setError("Pilih trainer yang tersedia di cabang ini."); return; }
    if (form.endTime <= form.startTime) { setError("Jam selesai harus lebih akhir dari jam mulai."); return; }
    setSubmitting(true); setError("");
    try {
      await api.createPTSession({
        memberId: member.id, trainerId: form.trainerId, branchId: form.branchId, packageCode: form.packageCode,
        startsAt: new Date(`${form.date}T${form.startTime}:00+07:00`).toISOString(),
        endsAt: new Date(`${form.date}T${form.endTime}:00+07:00`).toISOString(),
        notes: form.notes,
      });
      onSaved();
    } catch (nextError) { setError((nextError as Error).message); setSubmitting(false); }
  }

  return <div className="dialog-backdrop" role="presentation" onMouseDown={(event) => { if (event.target === event.currentTarget) onClose(); }}>
    <section className="dialog dialog--wide" role="dialog" aria-modal="true" aria-labelledby="pt-title">
      <button className="icon-button dialog__close" onClick={onClose} aria-label="Tutup"><X /></button>
      <span className="dialog__icon"><HeartPulse /></span>
      <h2 id="pt-title">Jadwalkan sesi PT</h2>
      <p>Pilih member, trainer, dan waktu sesi.</p>
      <Field label="Member">
        {member ? <div className="member-summary"><MemberAvatar name={member.fullName} /><span><strong>{member.fullName}</strong><small>{member.memberNumber}</small></span><button type="button" className="button button--small" onClick={() => setMember(null)}>Ganti</button></div>
          : <MemberPicker branchId={form.branchId} onPick={setMember} />}
      </Field>
      <form onSubmit={submit}>
        <div className="form-grid">
          <div className="field"><span>Trainer <em className="required-mark">*</em></span>{availableTrainers.length > 0 ? <select required value={form.trainerId} onChange={(e) => update("trainerId", e.target.value)}><option value="" disabled>Pilih trainer…</option>{availableTrainers.map((t) => <option value={t.id} key={t.id}>{t.name}</option>)}</select> : <div className="field-recovery"><strong>Belum ada trainer di cabang ini</strong><small>{onManageTrainers ? "Tambahkan trainer sebelum menjadwalkan sesi." : "Hubungi superadmin untuk menambahkan trainer."}</small>{onManageTrainers && <button type="button" className="button button--small" onClick={onManageTrainers}><Plus size={14} /> Tambah trainer</button>}</div>}</div>
          <Field label="Paket (opsional)"><select value={form.packageCode} onChange={(e) => update("packageCode", e.target.value)}><option value="">Tanpa paket</option>{packages.map((p) => <option value={p.code} key={p.code}>{p.name}</option>)}</select></Field>
          <Field label="Cabang *"><select required value={form.branchId} onChange={(e) => update("branchId", e.target.value)}>{branches.map((b) => <option value={b.id} key={b.id}>{b.name}</option>)}</select></Field>
          <Field label="Tanggal *"><input type="date" required value={form.date} onChange={(e) => update("date", e.target.value)} /></Field>
          <Field label="Jam mulai *"><input type="time" required value={form.startTime} onChange={(e) => update("startTime", e.target.value)} /></Field>
          <Field label="Jam selesai *"><input type="time" required value={form.endTime} onChange={(e) => update("endTime", e.target.value)} /></Field>
        </div>
        <Field label="Catatan (opsional)"><textarea rows={2} value={form.notes} onChange={(e) => update("notes", e.target.value)} /></Field>
        {error && <div className="form-error" role="alert"><AlertTriangle size={16} />{error}</div>}
        <div className="dialog__actions"><button type="button" className="button button--ghost" onClick={onClose}>Batal</button><button className="button button--primary" disabled={submitting || !member || !form.trainerId}>{submitting ? <LoaderCircle className="spin" size={18} /> : <Check size={18} />} Jadwalkan</button></div>
      </form>
    </section>
  </div>;
}

function MemberPicker({ branchId, onPick }: { branchId: string; onPick: (m: Member) => void }) {
  const [query, setQuery] = useState("");
  const [results, setResults] = useState<Member[]>([]);
  const [loading, setLoading] = useState(false);
  useEffect(() => {
    if (query.trim().length < 2) { setResults([]); setLoading(false); return; }
    let active = true;
    setLoading(true);
    const t = window.setTimeout(() => {
      api.searchMembers(query, branchId, 8)
        .then((members) => { if (active) setResults(members); })
        .catch(() => { if (active) setResults([]); })
        .finally(() => { if (active) setLoading(false); });
    }, 250);
    return () => { active = false; window.clearTimeout(t); };
  }, [query, branchId]);
  const hasQuery = query.trim().length >= 2;
  return <><div className="member-search"><Search size={17} /><input role="combobox" aria-expanded={results.length > 0} aria-controls="member-search-results" aria-autocomplete="list" value={query} onChange={(e) => setQuery(e.target.value)} placeholder="Cari nama, nomor, atau telepon…" />{loading && <LoaderCircle className="spin" size={16} />}</div>
    {hasQuery && !loading && results.length === 0 && <small className="member-search__empty">Member tidak ditemukan pada cabang ini.</small>}
    {results.length > 0 && <div className="member-picker" id="member-search-results" role="listbox">{results.map((m) => <button type="button" role="option" aria-selected="false" className="member-picker__item" key={m.id} onClick={() => { onPick(m); setQuery(""); setResults([]); }}><MemberAvatar name={m.fullName} /><span><strong>{m.fullName}</strong><small>{m.memberNumber} · {m.phone}</small></span></button>)}</div>}
  </>;
}

const bookingStatusMeta: Record<ClassBooking["status"], { label: string; cls: string }> = {
  BOOKED: { label: "Terdaftar", cls: "active" },
  WAITLISTED: { label: "Waitlist", cls: "scheduled" },
  ATTENDED: { label: "Hadir", cls: "active" },
  NO_SHOW: { label: "Tidak hadir", cls: "high" },
  CANCELLED: { label: "Batal", cls: "cancelled" },
};

function ClassesPage({ branchId, branches, setToast }: { branchId: string; branches: Branch[]; setToast: (toast: Toast) => void }) {
  const [classes, setClasses] = useState<GymClass[]>([]);
  const [loading, setLoading] = useState(true);
  const [weekStart, setWeekStart] = useState(() => new Date().toISOString().slice(0, 10));
  const [dialogOpen, setDialogOpen] = useState(false);
  const [rosterId, setRosterId] = useState<string | null>(null);

  const from = new Date(`${weekStart}T00:00:00+07:00`);
  const to = new Date(from.getTime() + 7 * 86_400_000);

  const load = useCallback(async () => {
    setLoading(true);
    try { setClasses(await api.classes(branchId, from.toISOString(), to.toISOString())); }
    catch (error) { setToast({ kind: "error", message: (error as Error).message }); }
    finally { setLoading(false); }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [branchId, weekStart, setToast]);

  useEffect(() => { void load(); }, [load]);

  const branchName = (id: string) => branches.find((b) => b.id === id)?.name ?? id;
  const classPage = usePagination(classes, `${branchId}|${weekStart}`);
  const grouped = useMemo(() => {
    const map = new Map<string, GymClass[]>();
    for (const c of classPage.pageItems) { const key = c.startsAt.slice(0, 10); map.set(key, [...(map.get(key) ?? []), c]); }
    return [...map.entries()].sort((a, b) => a[0].localeCompare(b[0]));
  }, [classPage.pageItems]);

  function shiftWeek(days: number) { setWeekStart(new Date(from.getTime() + days * 86_400_000).toISOString().slice(0, 10)); }

  return (
    <div className="page">
      <PageHeading eyebrow="OPERASIONAL" title="Kelas & booking" description={`${classes.length} kelas · ${dayFormat.format(from)} – ${dayFormat.format(new Date(to.getTime() - 86_400_000))}`} action={<button className="button button--primary" onClick={() => setDialogOpen(true)}><Plus size={18} /> Tambah kelas</button>} />
      <section className="panel member-panel">
        <div className="toolbar">
          <div className="week-nav">
            <button className="button button--small" onClick={() => shiftWeek(-7)}><ArrowLeft size={14} /> Minggu lalu</button>
            <label className="sr-only" htmlFor="class-week">Mulai minggu</label>
            <input id="class-week" type="date" value={weekStart} onChange={(e) => setWeekStart(e.target.value)} />
            <button className="button button--small" onClick={() => shiftWeek(7)}>Minggu depan <ArrowUpRight size={14} /></button>
          </div>
          <span className="toolbar-note"><CalendarDays size={17} /> Jadwal kelas, kapasitas, dan waitlist</span>
        </div>
        {loading ? <LoadingState compact /> : grouped.length === 0 ? <EmptyInline text="Belum ada kelas pada rentang ini." /> : (
          <><div className="shift-groups">{grouped.map(([day, list]) => (
            <div className="shift-group" key={day}>
              <h3 className="shift-day">{dayFormat.format(new Date(`${day}T00:00:00+07:00`))}</h3>
              {list.map((c) => (
                <button className={`shift-row class-row ${c.status === "CANCELLED" ? "shift-row--cancelled" : ""}`} key={c.id} onClick={() => setRosterId(c.id)}>
                  <span className="shift-time">{timeFormat.format(new Date(c.startsAt))}–{timeFormat.format(new Date(c.endsAt))}</span>
                  <span className="shift-who"><strong>{c.title}</strong><small>{c.trainerName || "tanpa trainer"} · {branchName(c.branchId)}</small></span>
                  <span className="class-cap">{c.bookedCount}/{c.capacity}{c.waitlistCount > 0 ? ` · +${c.waitlistCount} waitlist` : ""}</span>
                  {c.status === "CANCELLED" ? <span className="status status--cancelled">Dibatalkan</span> : <ArrowUpRight size={16} className="row-action" />}
                </button>
              ))}
            </div>
          ))}</div><DataPagination page={classPage.page} pageSize={classPage.pageSize} totalItems={classes.length} totalPages={classPage.totalPages} label="kelas" onPageChange={classPage.setPage} onPageSizeChange={classPage.setPageSize} /></>
        )}
      </section>
      {dialogOpen && <ClassDialog branches={branches} defaultBranchId={branchId} defaultDate={weekStart} setToast={setToast} onClose={() => setDialogOpen(false)} onSaved={() => { setDialogOpen(false); setToast({ kind: "success", message: "Kelas ditambahkan." }); void load(); }} />}
      {rosterId && <ClassRosterDialog classId={rosterId} branchName={branchName} setToast={setToast} onClose={() => setRosterId(null)} onChanged={() => void load()} />}
    </div>
  );
}

function ClassDialog({ branches, defaultBranchId, defaultDate, onClose, onSaved, setToast }: { branches: Branch[]; defaultBranchId: string; defaultDate: string; onClose: () => void; onSaved: () => void; setToast: (toast: Toast) => void }) {
  const [trainers, setTrainers] = useState<Trainer[]>([]);
  const [form, setForm] = useState({ title: "", branchId: defaultBranchId || branches[0]?.id || "", trainerId: "", capacity: "12", date: defaultDate, startTime: "07:00", endTime: "08:00", notes: "" });
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState("");
  const update = (key: string, value: string) => setForm((c) => ({ ...c, [key]: value }));

  useEffect(() => { api.trainers().then(setTrainers).catch(() => setTrainers([])); }, []);
  const availableTrainers = useMemo(() => trainers.filter((trainer) => trainer.branchScope.length === 0 || trainer.branchScope.includes(form.branchId)), [form.branchId, trainers]);

  useEffect(() => {
    if (form.trainerId && !availableTrainers.some((trainer) => trainer.id === form.trainerId)) {
      setForm((current) => ({ ...current, trainerId: "" }));
    }
  }, [availableTrainers, form.trainerId]);

  async function submit(event: FormEvent) {
    event.preventDefault(); setSubmitting(true); setError("");
    try {
      await api.createClass({
        title: form.title, branchId: form.branchId, trainerId: form.trainerId, capacity: Number(form.capacity),
        startsAt: new Date(`${form.date}T${form.startTime}:00+07:00`).toISOString(),
        endsAt: new Date(`${form.date}T${form.endTime}:00+07:00`).toISOString(),
        notes: form.notes,
      });
      onSaved();
    } catch (nextError) { setError((nextError as Error).message); setSubmitting(false); }
  }
  void setToast;

  return <div className="dialog-backdrop" role="presentation" onMouseDown={(event) => { if (event.target === event.currentTarget) onClose(); }}>
    <section className="dialog dialog--wide" role="dialog" aria-modal="true" aria-labelledby="class-title">
      <button className="icon-button dialog__close" onClick={onClose} aria-label="Tutup"><X /></button>
      <span className="dialog__icon"><CalendarDays /></span>
      <h2 id="class-title">Tambah kelas</h2>
      <p>Jadwalkan kelas dengan kapasitas; kelebihan pendaftar masuk waitlist.</p>
      <form onSubmit={submit}>
        <div className="form-grid">
          <Field label="Nama kelas"><input autoFocus required value={form.title} onChange={(e) => update("title", e.target.value)} placeholder="Yoga, HIIT, Spinning…" /></Field>
          <Field label="Trainer (opsional)"><select value={form.trainerId} onChange={(e) => update("trainerId", e.target.value)}><option value="">{availableTrainers.length === 0 ? "Belum ada trainer di cabang ini" : "Tanpa trainer"}</option>{availableTrainers.map((t) => <option value={t.id} key={t.id}>{t.name}</option>)}</select></Field>
          <Field label="Cabang"><select required value={form.branchId} onChange={(e) => update("branchId", e.target.value)}>{branches.map((b) => <option value={b.id} key={b.id}>{b.name}</option>)}</select></Field>
          <Field label="Kapasitas"><input type="number" min="1" required value={form.capacity} onChange={(e) => update("capacity", e.target.value)} /></Field>
          <Field label="Tanggal"><input type="date" required value={form.date} onChange={(e) => update("date", e.target.value)} /></Field>
          <Field label="Jam mulai"><input type="time" required value={form.startTime} onChange={(e) => update("startTime", e.target.value)} /></Field>
          <Field label="Jam selesai"><input type="time" required value={form.endTime} onChange={(e) => update("endTime", e.target.value)} /></Field>
        </div>
        <Field label="Catatan (opsional)"><textarea rows={2} value={form.notes} onChange={(e) => update("notes", e.target.value)} /></Field>
        {error && <div className="form-error"><AlertTriangle size={16} />{error}</div>}
        <div className="dialog__actions"><button type="button" className="button button--ghost" onClick={onClose}>Batal</button><button className="button button--primary" disabled={submitting}>{submitting ? <LoaderCircle className="spin" size={18} /> : <Check size={18} />} Simpan kelas</button></div>
      </form>
    </section>
  </div>;
}

function ClassRosterDialog({ classId, branchName, onClose, onChanged, setToast }: { classId: string; branchName: (id: string) => string; onClose: () => void; onChanged: () => void; setToast: (toast: Toast) => void }) {
  const [data, setData] = useState<{ class: GymClass; bookings: ClassBooking[] } | null>(null);
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState("");
  const [adding, setAdding] = useState(false);

  const load = useCallback(async () => {
    setLoading(true);
    try { setData(await api.classRoster(classId)); }
    catch (error) { setToast({ kind: "error", message: (error as Error).message }); }
    finally { setLoading(false); }
  }, [classId, setToast]);

  useEffect(() => { void load(); }, [load]);

  async function book(member: Member) {
    setBusy("book");
    try { const b = await api.bookClass(classId, member.id); setToast({ kind: "success", message: b.status === "WAITLISTED" ? `${member.fullName} masuk waitlist.` : `${member.fullName} terdaftar.` }); setAdding(false); await load(); onChanged(); }
    catch (error) { setToast({ kind: "error", message: (error as Error).message }); }
    finally { setBusy(""); }
  }
  async function setBookingStatus(b: ClassBooking, status: ClassBooking["status"]) {
    setBusy(b.id);
    try { await api.updateClassBooking(b.id, status); await load(); onChanged(); }
    catch (error) { setToast({ kind: "error", message: (error as Error).message }); }
    finally { setBusy(""); }
  }
  async function cancelClass() {
    if (!data) return;
    if (!window.confirm(`Batalkan kelas ${data.class.title}? Booking peserta tetap tersimpan sebagai histori.`)) return;
    setBusy("class");
    try { await api.updateClass(classId, { status: "CANCELLED" }); setToast({ kind: "success", message: "Kelas dibatalkan." }); await load(); onChanged(); }
    catch (error) { setToast({ kind: "error", message: (error as Error).message }); }
    finally { setBusy(""); }
  }

  const active = data?.bookings.filter((b) => b.status !== "CANCELLED") ?? [];
  const rosterPage = usePagination(active, classId);

  return <div className="dialog-backdrop" role="presentation" onMouseDown={(event) => { if (event.target === event.currentTarget) onClose(); }}>
    <section className="dialog dialog--wide" role="dialog" aria-modal="true" aria-labelledby="roster-title">
      <button className="icon-button dialog__close" onClick={onClose} aria-label="Tutup"><X /></button>
      {loading || !data ? <LoadingState /> : <>
        <span className="dialog__icon"><CalendarDays /></span>
        <h2 id="roster-title">{data.class.title}</h2>
        <p>{dayFormat.format(new Date(data.class.startsAt))} · {timeFormat.format(new Date(data.class.startsAt))}–{timeFormat.format(new Date(data.class.endsAt))} · {branchName(data.class.branchId)} · {data.class.bookedCount}/{data.class.capacity} terisi{data.class.waitlistCount > 0 ? ` · ${data.class.waitlistCount} waitlist` : ""}</p>
        {data.class.status === "CANCELLED" ? <div className="lifecycle-note lifecycle-note--warn"><AlertTriangle size={15} /> Kelas ini dibatalkan.</div> : <>
          {adding ? <Field label="Tambah peserta"><MemberPicker branchId={data.class.branchId} onPick={(m) => void book(m)} /></Field>
            : <button className="button button--small" onClick={() => setAdding(true)}><Plus size={14} /> Tambah peserta</button>}
        </>}
        <div className="consent-list" style={{ marginTop: 8 }}>
          {active.length === 0 ? <EmptyInline text="Belum ada peserta." /> : rosterPage.pageItems.map((b) => (
            <div className="consent-row" key={b.id}>
              <span className="consent-row__doc"><strong>{b.memberName}</strong><small>{b.status === "WAITLISTED" ? `waitlist #${b.position}` : bookingStatusMeta[b.status].label}</small></span>
              <span className={`status status--${bookingStatusMeta[b.status].cls}`}>{bookingStatusMeta[b.status].label}</span>
              {data.class.status !== "CANCELLED" && <div className="row-actions">
                {b.status === "BOOKED" && <><button className="button button--small" disabled={busy === b.id} onClick={() => void setBookingStatus(b, "ATTENDED")}><Check size={13} /> Hadir</button><button className="button button--small" disabled={busy === b.id} onClick={() => void setBookingStatus(b, "NO_SHOW")}>No-show</button></>}
                {(b.status === "BOOKED" || b.status === "WAITLISTED") && <button className="button button--small button--danger" aria-label={`Batalkan booking ${b.memberName}`} title="Batalkan booking" disabled={busy === b.id} onClick={() => void setBookingStatus(b, "CANCELLED")}><Ban size={13} /></button>}
              </div>}
            </div>
          ))}
        </div>
        <DataPagination page={rosterPage.page} pageSize={rosterPage.pageSize} totalItems={active.length} totalPages={rosterPage.totalPages} label="peserta" onPageChange={rosterPage.setPage} onPageSizeChange={rosterPage.setPageSize} />
        {data.class.status !== "CANCELLED" && <div className="dialog__actions"><button className="button button--danger" disabled={busy === "class"} onClick={() => void cancelClass()}><Ban size={16} /> Batalkan kelas</button><button className="button button--primary" onClick={onClose}>Selesai</button></div>}
      </>}
    </section>
  </div>;
}

function ReportsPage({ branchId, branchName, setToast }: { branchId: string; branchName: string; setToast: (toast: Toast) => void }) {
  const [report, setReport] = useState<DataQualityReport | null>(null);
  const [loading, setLoading] = useState(true);
  const [downloading, setDownloading] = useState("");

  useEffect(() => {
    setLoading(true);
    api.dataQuality(branchId).then(setReport).catch((error: Error) => setToast({ kind: "error", message: error.message })).finally(() => setLoading(false));
  }, [branchId, setToast]);

  async function download(dataset: string) {
    setDownloading(dataset);
    try { await api.downloadExport(dataset, branchId); setToast({ kind: "success", message: `Export ${dataset} diunduh.` }); }
    catch (error) { setToast({ kind: "error", message: (error as Error).message }); }
    finally { setDownloading(""); }
  }

  const exports = [
    { dataset: "members", label: "Member", desc: "Data member, status, dan membership" },
    { dataset: "cash", label: "Konfirmasi cash", desc: "Riwayat penerimaan cash (termasuk reversal)" },
    { dataset: "visits", label: "Kunjungan", desc: "Check-in valid per cabang" },
  ];
  const issues = report?.issues ?? [];
  const issuePage = usePagination(issues, branchId);

  return (
    <div className="page">
      <PageHeading eyebrow="ADMINISTRASI" title="Laporan & export" description={`${branchName} · unduh CSV dan pantau kualitas data`} />
      <section className="dashboard-grid">
        <article className="panel">
          <PanelHeading icon={<Download />} title="Export data (CSV)" subtitle="Unduh sesuai cakupan cabang Anda" />
          <div className="export-list">{exports.map((item) => (
            <div className="export-row" key={item.dataset}>
              <span><strong>{item.label}</strong><small>{item.desc}</small></span>
              <button className="button button--small" disabled={downloading === item.dataset} onClick={() => void download(item.dataset)}>{downloading === item.dataset ? <LoaderCircle className="spin" size={14} /> : <Download size={14} />} CSV</button>
            </div>
          ))}</div>
          <p className="form-note"><AlertTriangle size={14} /> Export terjadwal otomatis menyusul; saat ini unduh manual.</p>
        </article>

        <article className="panel">
          <PanelHeading icon={<ShieldCheck />} title="Kualitas data" subtitle={report ? `${report.members} member dipindai` : "Memindai…"} />
          {loading || !report ? <LoadingState compact /> : (
            <><div className="consent-list">{issuePage.pageItems.map((issue) => (
              <div className="consent-row" key={issue.code}>
                <span className="consent-row__doc"><strong>{issue.label}</strong><small>{issue.severity === "WARN" ? "Perlu tindakan" : "Informasi"}</small></span>
                <span className={`status status--${issue.count === 0 ? "active" : issue.severity === "WARN" ? "pending-cash" : "scheduled"}`}>{issue.count}</span>
              </div>
            ))}</div><DataPagination page={issuePage.page} pageSize={issuePage.pageSize} totalItems={issues.length} totalPages={issuePage.totalPages} label="indikator" onPageChange={issuePage.setPage} onPageSizeChange={issuePage.setPageSize} /></>
          )}
        </article>
      </section>
    </div>
  );
}

function AnalyticsPage({ branchId, branchName, setToast }: { branchId: string; branchName: string; setToast: (toast: Toast) => void }) {
  const [data, setData] = useState<AnalyticsSummary | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    setLoading(true);
    api.analytics(branchId).then(setData).catch((error: Error) => setToast({ kind: "error", message: error.message })).finally(() => setLoading(false));
  }, [branchId, setToast]);

  const branchComparisons = data?.branches ?? [];
  const comparisonPage = usePagination(branchComparisons, branchId);

  const monthLabel = (m: string) => ["Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agu", "Sep", "Okt", "Nov", "Des"][Number(m.slice(5, 7)) - 1] ?? m;

  return <div className="page">
    <PageHeading eyebrow="ANALITIK" title="Analitik operasional" description={data ? `${branchName} · diperbarui ${dateFormat.format(new Date(data.generatedAt))}` : branchName} />
    {loading || !data ? <LoadingState /> : (() => {
      const revMax = Math.max(1, ...data.revenueTrend.map((p) => p.amountIdr));
      const visMax = Math.max(1, ...data.visitsTrend.map((p) => p.count));
      return <>
        <section className="metric-grid" aria-label="Ringkasan analitik">
          <Metric icon={<UsersRound />} label="Member aktif" value={data.activeMembers.toLocaleString("id-ID")} detail={`${data.totalMembers} total · ${data.expiringSoon} segera berakhir`} tone="lime" />
          <Metric icon={<Activity />} label="Retensi" value={`${data.retentionRate}%`} detail={`churn ${data.churnRate}% · ${data.atRisk} berisiko`} tone="violet" />
          <Metric icon={<CircleDollarSign />} label="Revenue bulan ini" value={`Rp ${idr.format(data.revenueThisMonthIdr)}`} detail={`bulan lalu Rp ${idr.format(data.revenueLastMonthIdr)}`} tone="amber" />
          <Metric icon={<Fingerprint />} label="Kunjungan hari ini" value={data.visitsToday.toLocaleString("id-ID")} detail={`${data.uniqueVisitorsToday} member unik`} tone="blue" />
        </section>

        <section className="dashboard-grid">
          <article className="panel">
            <PanelHeading icon={<CircleDollarSign />} title="Revenue 6 bulan" subtitle="Dari konfirmasi cash (tanpa yang dibatalkan)" />
            <div className="bar-chart">{data.revenueTrend.map((p) => (
              <div className="bar-col" key={p.month} title={`Rp ${idr.format(p.amountIdr)}`}>
                <span className="bar" style={{ height: `${Math.round((p.amountIdr / revMax) * 100)}%` }} />
                <small>{monthLabel(p.month)}</small>
              </div>
            ))}</div>
          </article>
          <article className="panel">
            <PanelHeading icon={<Fingerprint />} title="Kunjungan 14 hari" subtitle="Check-in valid per hari" />
            <div className="bar-chart">{data.visitsTrend.map((p) => (
              <div className="bar-col" key={p.date} title={`${p.count} kunjungan`}>
                <span className="bar bar--blue" style={{ height: `${Math.round((p.count / visMax) * 100)}%` }} />
                <small>{p.date.slice(8, 10)}</small>
              </div>
            ))}</div>
          </article>
        </section>

        <section className="dashboard-grid">
          <article className="panel">
            <PanelHeading icon={<Activity />} title="Retensi & risiko" subtitle="Distribusi status dan risiko member" />
            <dl className="profile-facts">
              <div><dt>Retention rate</dt><dd>{data.retentionRate}%</dd></div>
              <div><dt>Churn rate</dt><dd>{data.churnRate}%</dd></div>
              <div><dt>Menunggu cash</dt><dd>{data.pendingCash}</dd></div>
              <div><dt>Dibekukan</dt><dd>{data.frozenMembers}</dd></div>
              <div><dt>Segera berakhir (30 hari)</dt><dd>{data.expiringSoon}</dd></div>
            </dl>
            <div className="scope-chips analytics-risk">{Object.entries(data.riskBreakdown).map(([risk, n]) => <span className="scope-chip" key={risk}>{risk}: {n}</span>)}</div>
          </article>
          {data.branches && data.branches.length > 0 && <article className="panel member-panel">
            <PanelHeading icon={<Building2 />} title="Perbandingan cabang" subtitle="Aktif · kunjungan hari ini · revenue bulan ini" />
            <div className="table-scroll"><table className="member-table">
              <thead><tr><th>Cabang</th><th>Aktif</th><th>Hari ini</th><th>Revenue</th></tr></thead>
              <tbody>{comparisonPage.pageItems.map((b) => <tr key={b.branchId}><td>{b.branchName}</td><td>{b.activeMembers}</td><td>{b.visitsToday}</td><td>Rp {idr.format(b.revenueThisMonthIdr)}</td></tr>)}</tbody>
            </table></div>
            <DataPagination page={comparisonPage.page} pageSize={comparisonPage.pageSize} totalItems={branchComparisons.length} totalPages={comparisonPage.totalPages} label="cabang" onPageChange={comparisonPage.setPage} onPageSizeChange={comparisonPage.setPageSize} />
          </article>}
        </section>
      </>;
    })()}
  </div>;
}

function PageHeading({ eyebrow, title, description, action }: { eyebrow: string; title: string; description: string; action?: React.ReactNode }) {
  return <div className="page-heading"><div><span className="eyebrow">{eyebrow}</span><h1>{title}</h1><p>{description}</p></div>{action}</div>;
}

function Metric({ icon, label, value, detail, tone }: { icon: React.ReactNode; label: string; value: string; detail: string; tone: string }) {
  return <article className="metric"><span className={`metric__icon metric__icon--${tone}`}>{icon}</span><div><span>{label}</span><strong>{value}</strong><small>{detail}</small></div></article>;
}

function PanelHeading({ icon, title, subtitle, action }: { icon: React.ReactNode; title: string; subtitle: string; action?: React.ReactNode }) {
  return <div className="panel-heading"><span className="panel-heading__icon">{icon}</span><div><h2>{title}</h2><p>{subtitle}</p></div>{action && <div className="panel-heading__action">{action}</div>}</div>;
}

function MemberAvatar({ name }: { name: string }) {
  const initials = name.split(" ").slice(0, 2).map((part) => part[0]).join("").toUpperCase();
  // Inline sizing so the stray `.member-cell > span` rule can't stretch it into an oval.
  return <span className="member-avatar" aria-hidden="true" style={{ width: 34, height: 34, minWidth: 34, maxWidth: 34, flex: "0 0 auto", borderRadius: "50%", display: "grid", placeItems: "center" }}>{initials}</span>;
}

function BranchesPage({ branches, setToast, onChanged }: { branches: Branch[]; setToast: (toast: Toast) => void; onChanged: () => Promise<void> | void }) {
  const [dialog, setDialog] = useState<{ mode: "create" } | { mode: "edit"; branch: Branch } | null>(null);
  const [busy, setBusy] = useState("");
  const [query, setQuery] = useState("");
  const [sort, setSort] = useState<SortDirection>("asc");
  const active = branches.filter((branch) => branch.status === "ACTIVE").length;
  const visibleBranches = useMemo(() => filterAndSort(branches, query, (branch) => `${branch.code} ${branch.name} ${branch.city} ${branch.timezone}`, (branch) => branch.name, sort), [branches, query, sort]);
  const branchPage = usePagination(visibleBranches, `${query}|${sort}`);

  async function toggleStatus(branch: Branch) {
    if (branch.status === "ACTIVE" && !window.confirm(`Tutup sementara cabang ${branch.name}? Pastikan jadwal, staf, dan kiosk sudah diinformasikan.`)) return;
    setBusy(branch.id);
    const next = branch.status === "ACTIVE" ? "TEMPORARILY_CLOSED" : "ACTIVE";
    try {
      await api.updateBranch(branch.id, { status: next });
      setToast({ kind: "success", message: `Cabang ${branch.name} ${next === "ACTIVE" ? "diaktifkan" : "ditutup sementara"}.` });
      await onChanged();
    } catch (error) { setToast({ kind: "error", message: (error as Error).message }); }
    finally { setBusy(""); }
  }

  return (
    <div className="page">
      <PageHeading eyebrow="ADMINISTRASI" title="Cabang" description={`${branches.length} cabang · ${active} aktif`} action={<button className="button button--primary" onClick={() => setDialog({ mode: "create" })}><Plus size={18} /> Tambah cabang</button>} />
      <section className="panel member-panel">
        <DirectoryControls id="branch-search" query={query} onQueryChange={setQuery} sort={sort} onSortChange={setSort} placeholder="Cari kode, nama, kota, atau zona waktu…" resultCount={visibleBranches.length} label="cabang" />
        {branches.length === 0 ? <EmptyInline text="Belum ada cabang. Tambah cabang pertama Anda." /> : visibleBranches.length === 0 ? <EmptyInline text="Cabang tidak ditemukan. Coba kata kunci lain." /> : (
          <><div className="table-scroll">
            <table className="member-table">
              <thead><tr><th>Kode</th><th>Nama</th><th>Kota</th><th>Zona waktu</th><th>Kapasitas</th><th>Status</th><th><span className="sr-only">Aksi</span></th></tr></thead>
              <tbody>{branchPage.pageItems.map((branch) => (
                <tr key={branch.id}>
                  <td><code>{branch.code}</code></td>
                  <td><strong>{branch.name}</strong></td>
                  <td>{branch.city || "—"}</td>
                  <td>{branch.timezone}</td>
                  <td>{branch.capacity} orang</td>
                  <td><span className={`status status--${branch.status === "ACTIVE" ? "active" : "frozen"}`}>{branch.status === "ACTIVE" ? "Aktif" : "Tutup sementara"}</span></td>
                  <td><div className="row-actions"><button className="button button--small" onClick={() => setDialog({ mode: "edit", branch })}><UserCog size={14} /> Ubah</button><button className="button button--small" disabled={busy === branch.id} onClick={() => void toggleStatus(branch)}><Power size={14} /> {branch.status === "ACTIVE" ? "Tutup" : "Aktifkan"}</button></div></td>
                </tr>
              ))}</tbody>
            </table>
          </div><DataPagination page={branchPage.page} pageSize={branchPage.pageSize} totalItems={visibleBranches.length} totalPages={branchPage.totalPages} label="cabang" onPageChange={branchPage.setPage} onPageSizeChange={branchPage.setPageSize} /></>
        )}
      </section>
      {dialog && <BranchDialog dialog={dialog} onClose={() => setDialog(null)} onSaved={async (message) => { setDialog(null); setToast({ kind: "success", message }); await onChanged(); }} />}
    </div>
  );
}

function BranchDialog({ dialog, onClose, onSaved }: { dialog: { mode: "create" } | { mode: "edit"; branch: Branch }; onClose: () => void; onSaved: (message: string) => void }) {
  const editing = dialog.mode === "edit" ? dialog.branch : null;
  const [name, setName] = useState(editing?.name ?? "");
  const [city, setCity] = useState(editing?.city ?? "");
  const [code, setCode] = useState("");
  const [capacity, setCapacity] = useState(String(editing?.capacity ?? 100));
  const [status, setStatus] = useState<"ACTIVE" | "TEMPORARILY_CLOSED">(editing?.status ?? "ACTIVE");
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState("");

  async function submit(event: FormEvent) {
    event.preventDefault(); setSubmitting(true); setError("");
    try {
      if (editing) {
        const branch = await api.updateBranch(editing.id, { name, city, capacity: Number(capacity), status });
        onSaved(`Cabang ${branch.name} diperbarui.`);
      } else {
        const input: CreateBranchInput = { name, city, capacity: Number(capacity), status };
        if (code.trim()) input.code = code.trim();
        const branch = await api.createBranch(input);
        onSaved(`Cabang ${branch.name} (${branch.code}) berhasil dibuat.`);
      }
    } catch (nextError) { setError((nextError as Error).message); setSubmitting(false); }
  }

  return <div className="dialog-backdrop" role="presentation" onMouseDown={(event) => { if (event.target === event.currentTarget) onClose(); }}>
    <section className="dialog" role="dialog" aria-modal="true" aria-labelledby="branch-title">
      <button className="icon-button dialog__close" onClick={onClose} aria-label="Tutup"><X /></button>
      <span className="dialog__icon"><Building2 /></span>
      <h2 id="branch-title">{editing ? "Ubah cabang" : "Tambah cabang"}</h2>
      <p>{editing ? `Perbarui data cabang ${editing.code}. Kode cabang tidak dapat diubah.` : "Buat cabang baru. Kode dibuat otomatis dari nama bila dikosongkan."}</p>
      <form onSubmit={submit}>
        <Field label="Nama cabang"><input required autoFocus value={name} onChange={(e) => setName(e.target.value)} placeholder="Contoh: Jakarta Kelapa Gading" /></Field>
        <div className="form-grid">
          <Field label="Kota"><input value={city} onChange={(e) => setCity(e.target.value)} placeholder="Contoh: Jakarta" /></Field>
          {editing ? <Field label="Kode"><input value={editing.code} disabled /></Field> : <Field label="Kode (opsional)"><input value={code} onChange={(e) => setCode(e.target.value.toUpperCase())} placeholder="Otomatis dari nama" /></Field>}
          <Field label="Kapasitas"><input type="number" min="0" max="100000" required value={capacity} onChange={(e) => setCapacity(e.target.value)} /></Field>
          <Field label="Status"><select value={status} onChange={(e) => setStatus(e.target.value as "ACTIVE" | "TEMPORARILY_CLOSED")}><option value="ACTIVE">Aktif</option><option value="TEMPORARILY_CLOSED">Tutup sementara</option></select></Field>
        </div>
        {error && <div className="form-error"><AlertTriangle size={16} />{error}</div>}
        <div className="dialog__actions"><button type="button" className="button button--ghost" onClick={onClose}>Batal</button><button className="button button--primary" disabled={submitting}>{submitting ? <LoaderCircle className="spin" size={18} /> : <Check size={18} />} {editing ? "Simpan perubahan" : "Simpan cabang"}</button></div>
      </form>
    </section>
  </div>;
}

function StatusBadge({ status }: { status: string }) {
  const labels: Record<string, string> = { ACTIVE: "Aktif", PENDING_CASH: "Menunggu cash", FROZEN: "Dibekukan", EXPIRED: "Berakhir", SCHEDULED: "Terjadwal", CANCELLED: "Dibatalkan", HIGH: "Risiko tinggi" };
  return <span className={`status status--${status.toLowerCase().replace("_", "-")}`}>{labels[status] ?? status}</span>;
}

function LoadingState({ compact = false }: { compact?: boolean }) {
  return <div className={`loading ${compact ? "loading--compact" : ""}`} role="status"><LoaderCircle className="spin" /> Memuat data operasional…</div>;
}

function EmptyInline({ text }: { text: string }) {
  return <div className="empty-inline"><Sparkles size={19} />{text}</div>;
}

function CashDialog({ member, plans, onClose, onSuccess }: { member: Member; plans: Plan[]; onClose: () => void; onSuccess: () => void }) {
  const planPrice = plans.find((p) => p.code === member.membership.planCode)?.priceIdr;
  const [amount, setAmount] = useState(String(planPrice ?? 350000));
  const [receipt, setReceipt] = useState("");
  const [notes, setNotes] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState("");

  async function submit(event: FormEvent) {
    event.preventDefault(); setSubmitting(true); setError("");
    try { await api.confirmCash(member.id, member.homeBranchId, Number(amount), receipt, notes); onSuccess(); }
    catch (nextError) { setError((nextError as Error).message); setSubmitting(false); }
  }

  return <div className="dialog-backdrop" role="presentation" onMouseDown={(event) => { if (event.target === event.currentTarget) onClose(); }}>
    <section className="dialog" role="dialog" aria-modal="true" aria-labelledby="cash-title">
      <button className="icon-button dialog__close" onClick={onClose} aria-label="Tutup"><X /></button>
      <span className="dialog__icon"><CircleDollarSign /></span>
      <h2 id="cash-title">Konfirmasi pembayaran cash</h2>
      <p>Pastikan uang sudah diterima sebelum mengubah status membership.</p>
      <div className="member-summary"><MemberAvatar name={member.fullName} /><span><strong>{member.fullName}</strong><small>{member.memberNumber} · {member.membership.planName}</small></span></div>
      <form onSubmit={submit}>
        <Field label="Nominal diterima (Rp)"><input type="number" min="0" required value={amount} onChange={(event) => setAmount(event.target.value)} /></Field>
        <Field label="Nomor kuitansi (opsional)"><input value={receipt} onChange={(event) => setReceipt(event.target.value)} placeholder="Contoh: KMG-240915-018" /></Field>
        <Field label="Catatan (opsional)"><textarea value={notes} onChange={(event) => setNotes(event.target.value)} rows={2} placeholder="Catatan serah terima kas" /></Field>
        <div className="cash-total"><span>Total dicatat</span><strong>Rp {idr.format(Number(amount) || 0)}</strong></div>
        {error && <div className="form-error"><AlertTriangle size={16} />{error}</div>}
        <div className="dialog__actions"><button type="button" className="button button--ghost" onClick={onClose}>Batal</button><button className="button button--primary" disabled={submitting}>{submitting ? <LoaderCircle className="spin" size={18} /> : <Check size={18} />} Konfirmasi & aktifkan</button></div>
      </form>
    </section>
  </div>;
}

function RegisterDialog({ branches, plans, defaultBranchId, onClose, onSuccess }: { branches: Branch[]; plans: Plan[]; defaultBranchId: string; onClose: () => void; onSuccess: (member: Member) => void }) {
  const today = new Date().toISOString().slice(0, 10);
  const activePlans = plans.filter((p) => p.active);
  const [form, setForm] = useState({ fullName: "", preferredName: "", phone: "", email: "", homeBranchId: defaultBranchId || branches[0]?.id || "", plan: activePlans[0]?.code ?? "", startsOn: today });
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState("");
  const update = (key: string, value: string) => setForm((current) => ({ ...current, [key]: value }));

  const selectedPlan = activePlans.find((p) => p.code === form.plan);
  const computedExpiry = selectedPlan ? new Date(new Date(`${form.startsOn}T00:00:00+07:00`).getTime() + selectedPlan.durationDays * 86_400_000) : null;

  async function submit(event: FormEvent) {
    event.preventDefault(); setSubmitting(true); setError("");
    const input: RegisterMemberInput = { fullName: form.fullName, preferredName: form.preferredName, phone: form.phone, email: form.email, homeBranchId: form.homeBranchId, planCode: form.plan, startsOn: new Date(`${form.startsOn}T00:00:00+07:00`).toISOString() };
    try { onSuccess(await api.registerMember(input)); }
    catch (nextError) { setError((nextError as Error).message); setSubmitting(false); }
  }

  return <div className="dialog-backdrop" role="presentation" onMouseDown={(event) => { if (event.target === event.currentTarget) onClose(); }}>
    <section className="dialog dialog--wide" role="dialog" aria-modal="true" aria-labelledby="register-title">
      <button className="icon-button dialog__close" onClick={onClose} aria-label="Tutup"><X /></button>
      <span className="dialog__icon"><UserRound /></span><h2 id="register-title">Registrasi member baru</h2><p>Member dibuat dalam status menunggu cash sampai dikonfirmasi staf.</p>
      <form onSubmit={submit}>
        <div className="form-grid"><Field label="Nama lengkap"><input autoFocus required value={form.fullName} onChange={(e) => update("fullName", e.target.value)} /></Field><Field label="Nama panggilan"><input value={form.preferredName} onChange={(e) => update("preferredName", e.target.value)} /></Field><Field label="Nomor telepon"><input required value={form.phone} onChange={(e) => update("phone", e.target.value)} /></Field><Field label="Email"><input type="email" value={form.email} onChange={(e) => update("email", e.target.value)} /></Field><Field label="Cabang asal"><select required value={form.homeBranchId} onChange={(e) => update("homeBranchId", e.target.value)}>{branches.map((branch) => <option value={branch.id} key={branch.id}>{branch.name}</option>)}</select></Field><Field label="Paket"><select required value={form.plan} onChange={(e) => update("plan", e.target.value)}>{activePlans.map((p) => <option value={p.code} key={p.code}>{p.name} · Rp {idr.format(p.priceIdr)}</option>)}</select></Field><Field label="Tanggal mulai"><input type="date" required value={form.startsOn} onChange={(e) => update("startsOn", e.target.value)} /></Field></div>
        {computedExpiry && <div className="lifecycle-note"><Tags size={15} /> Berlaku sampai {dateFormat.format(computedExpiry)} · durasi {selectedPlan?.durationDays} hari</div>}
        {error && <div className="form-error"><AlertTriangle size={16} />{error}</div>}
        <div className="dialog__actions"><button type="button" className="button button--ghost" onClick={onClose}>Batal</button><button className="button button--primary" disabled={submitting || !form.plan}>{submitting ? <LoaderCircle className="spin" size={18} /> : <Plus size={18} />} Simpan member</button></div>
      </form>
    </section>
  </div>;
}

function Field({ label, children }: { label: string; children: React.ReactNode }) { return <label className="field"><span>{label}</span>{children}</label>; }
function fingerprintLabel(state: Member["fingerprintState"]) { return { ENROLLED: "Terdaftar", NOT_ENROLLED: "Belum daftar", REVOKED: "Dicabut" }[state]; }
function initials(name: string) { return name.split(" ").slice(0, 2).map((part) => part[0]).join("").toUpperCase(); }
function roleLabel(role: SessionUser["role"]) { return { SUPERADMIN: "Superadmin", AREA_MANAGER: "Area manager", BRANCH_ADMIN: "Admin cabang", FRONT_DESK: "Front desk", TRAINER: "Trainer" }[role]; }
