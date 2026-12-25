import {
  CSSProperties,
  KeyboardEvent,
  PointerEvent,
  ReactNode,
  WheelEvent,
  useCallback,
  useLayoutEffect,
  useRef,
  useState,
} from "react";
import {
  BarChart3,
  Building2,
  CalendarClock,
  CalendarDays,
  Download,
  Dumbbell,
  FileText,
  Fingerprint,
  Gavel,
  HeartPulse,
  LayoutDashboard,
  LogOut,
  Menu,
  ShieldCheck,
  Tags,
  UserCog,
  UsersRound,
  X,
  type LucideIcon,
} from "lucide-react";
import { NavLink } from "react-router-dom";
import { api } from "./api";
import type { SessionUser } from "./types";

const SHELL = "#0b1f1a";
const LIME = "#c8f15a";
const RAIL = 66; // collapsed width
const OPEN = 232; // hover-expanded width
const ICON = 20;

// Horizontal geometry so the icon stays put whether collapsed or expanded.
const ITEM_MX = 9; // item horizontal margin
const ICON_BOX = 22;
const ITEM_PL = (RAIL - ITEM_MX * 2 - ICON_BOX) / 2; // centers the icon in the rail

type NavDef = { to: string; end?: boolean; icon: LucideIcon; label: string; show: boolean; section: "OPERASIONAL" | "INSIGHT" | "ADMINISTRASI" };

type ScrollMetrics = {
  thumbHeight: number;
  thumbTop: number;
  scrollable: boolean;
};

function ThinScrollArea({ children, expanded }: { children: ReactNode; expanded: boolean }) {
  const viewportRef = useRef<HTMLDivElement>(null);
  const contentRef = useRef<HTMLDivElement>(null);
  const trackRef = useRef<HTMLDivElement>(null);
  const dragRef = useRef<{ pointerY: number; scrollTop: number } | null>(null);
  const [dragging, setDragging] = useState(false);
  const [metrics, setMetrics] = useState<ScrollMetrics>({ thumbHeight: 0, thumbTop: 0, scrollable: false });

  const updateMetrics = useCallback(() => {
    const viewport = viewportRef.current;
    if (!viewport) return;

    const { clientHeight, scrollHeight, scrollTop } = viewport;
    const trackHeight = trackRef.current?.clientHeight || clientHeight;
    const scrollable = scrollHeight > clientHeight + 1;
    const thumbHeight = scrollable ? Math.max(32, (clientHeight / scrollHeight) * trackHeight) : 0;
    const maxThumbTop = Math.max(0, trackHeight - thumbHeight);
    const maxScrollTop = Math.max(1, scrollHeight - clientHeight);
    const thumbTop = scrollable ? (scrollTop / maxScrollTop) * maxThumbTop : 0;

    setMetrics({ thumbHeight, thumbTop, scrollable });
  }, []);

  useLayoutEffect(() => {
    updateMetrics();
    if (typeof ResizeObserver === "undefined") {
      window.addEventListener("resize", updateMetrics);
      return () => window.removeEventListener("resize", updateMetrics);
    }
    const observer = new ResizeObserver(updateMetrics);
    if (viewportRef.current) observer.observe(viewportRef.current);
    if (contentRef.current) observer.observe(contentRef.current);
    return () => observer.disconnect();
  }, [updateMetrics]);

  useLayoutEffect(() => {
    if (expanded) {
      updateMetrics();
      return;
    }

    dragRef.current = null;
    setDragging(false);
    if (viewportRef.current) viewportRef.current.scrollTop = 0;
    updateMetrics();
  }, [expanded, updateMetrics]);

  function setScrollTop(next: number) {
    const viewport = viewportRef.current;
    if (!viewport) return;
    viewport.scrollTop = Math.max(0, Math.min(next, viewport.scrollHeight - viewport.clientHeight));
    updateMetrics();
  }

  function handleWheel(event: WheelEvent<HTMLDivElement>) {
    const viewport = viewportRef.current;
    if (!expanded || !viewport || !metrics.scrollable) return;
    const before = viewport.scrollTop;
    setScrollTop(before + event.deltaY);
    if (viewport.scrollTop !== before) event.preventDefault();
  }

  function handleKeyDown(event: KeyboardEvent<HTMLDivElement>) {
    const viewport = viewportRef.current;
    if (!expanded || !viewport || !metrics.scrollable) return;
    const page = Math.max(80, viewport.clientHeight * 0.82);
    const next = {
      ArrowDown: viewport.scrollTop + 44,
      ArrowUp: viewport.scrollTop - 44,
      PageDown: viewport.scrollTop + page,
      PageUp: viewport.scrollTop - page,
      Home: 0,
      End: viewport.scrollHeight,
    }[event.key];
    if (next === undefined) return;
    event.preventDefault();
    setScrollTop(next);
  }

  function handleTrackPointerDown(event: PointerEvent<HTMLDivElement>) {
    if (!expanded || !metrics.scrollable || event.target !== event.currentTarget) return;
    const viewport = viewportRef.current;
    const track = trackRef.current;
    if (!viewport || !track) return;
    const rect = track.getBoundingClientRect();
    const ratio = (event.clientY - rect.top) / rect.height;
    setScrollTop(ratio * viewport.scrollHeight - viewport.clientHeight / 2);
  }

  function handleThumbPointerDown(event: PointerEvent<HTMLDivElement>) {
    const viewport = viewportRef.current;
    if (!expanded || !viewport) return;
    event.preventDefault();
    event.currentTarget.setPointerCapture(event.pointerId);
    dragRef.current = { pointerY: event.clientY, scrollTop: viewport.scrollTop };
    setDragging(true);
  }

  function handleThumbPointerMove(event: PointerEvent<HTMLDivElement>) {
    const viewport = viewportRef.current;
    const drag = dragRef.current;
    if (!viewport || !drag) return;
    const maxThumbTop = (trackRef.current?.clientHeight || viewport.clientHeight) - metrics.thumbHeight;
    const maxScrollTop = viewport.scrollHeight - viewport.clientHeight;
    if (maxThumbTop <= 0) return;
    setScrollTop(drag.scrollTop + ((event.clientY - drag.pointerY) / maxThumbTop) * maxScrollTop);
  }

  function stopDragging(event: PointerEvent<HTMLDivElement>) {
    if (event.currentTarget.hasPointerCapture(event.pointerId)) event.currentTarget.releasePointerCapture(event.pointerId);
    dragRef.current = null;
    setDragging(false);
  }

  return (
    <div className="thin-scroll" data-expanded={expanded || undefined} data-scrollable={metrics.scrollable || undefined}>
      <div
        ref={viewportRef}
        className="thin-scroll__viewport"
        tabIndex={expanded ? 0 : -1}
        aria-label="Menu navigasi yang dapat digulir"
        onWheel={handleWheel}
        onKeyDown={handleKeyDown}
        onScroll={updateMetrics}
      >
        <div ref={contentRef} className="thin-scroll__content">{children}</div>
      </div>
      <div ref={trackRef} className="thin-scroll__track" aria-hidden="true" onPointerDown={handleTrackPointerDown}>
        <div
          className={`thin-scroll__thumb${dragging ? " thin-scroll__thumb--dragging" : ""}`}
          style={{ height: metrics.thumbHeight, transform: `translateY(${metrics.thumbTop}px)` }}
          onPointerDown={handleThumbPointerDown}
          onPointerMove={handleThumbPointerMove}
          onPointerUp={stopDragging}
          onPointerCancel={stopDragging}
        />
      </div>
    </div>
  );
}

function NavItem({ def, expanded, onNavigate }: { def: NavDef; expanded: boolean; onNavigate?: () => void }) {
  const [hover, setHover] = useState(false);
  const Icon = def.icon;
  return (
    <NavLink
      to={def.to}
      end={def.end}
      title={def.label}
      onClick={onNavigate}
      onMouseEnter={() => setHover(true)}
      onMouseLeave={() => setHover(false)}
      style={({ isActive }) => ({
        position: "relative",
        height: 44,
        margin: `2px ${ITEM_MX}px`,
        paddingLeft: ITEM_PL,
        paddingRight: 10,
        display: "flex",
        alignItems: "center",
        gap: 13,
        borderRadius: 11,
        textDecoration: "none",
        overflow: "hidden",
        whiteSpace: "nowrap",
        color: isActive ? SHELL : hover ? "#ffffff" : "#b9c6c0",
        background: isActive ? LIME : hover ? "rgba(255,255,255,.07)" : "transparent",
        boxShadow: isActive ? "0 7px 18px rgba(200,241,90,.18)" : "none",
        transition: "background .12s ease, color .12s ease",
      })}
    >
      <span style={{ width: ICON_BOX, flex: "0 0 auto", display: "grid", placeItems: "center" }}>
        <Icon size={ICON} />
      </span>
      <span style={{ fontSize: 14, fontWeight: 600, opacity: expanded ? 1 : 0, transition: "opacity .12s ease" }}>{def.label}</span>
    </NavLink>
  );
}

function SectionLabel({ text, expanded }: { text: string; expanded: boolean }) {
  return (
    <div style={{ height: 26, display: "flex", alignItems: "center", margin: "8px 0 2px", paddingLeft: ITEM_MX + ITEM_PL, overflow: "hidden" }}>
      {expanded ? (
        <span style={{ color: "#6f857c", fontSize: 10, fontWeight: 700, letterSpacing: ".14em", whiteSpace: "nowrap" }}>{text}</span>
      ) : (
        <span style={{ width: ICON_BOX, height: 1, background: "rgba(255,255,255,.12)" }} />
      )}
    </div>
  );
}

function initials(name: string) {
  return name.split(" ").slice(0, 2).map((part) => part[0]).join("").toUpperCase();
}
function roleLabel(role: SessionUser["role"]) {
  return { SUPERADMIN: "Superadmin", AREA_MANAGER: "Area manager", BRANCH_ADMIN: "Admin cabang", FRONT_DESK: "Front desk", TRAINER: "Trainer" }[role];
}
function canApproveRole(role: SessionUser["role"]) {
  return role === "SUPERADMIN" || role === "AREA_MANAGER" || role === "BRANCH_ADMIN";
}

export function Sidebar({ user, onLogout }: { user: SessionUser; onLogout: () => void }) {
  const [expanded, setExpanded] = useState(false);
  const [mobileOpen, setMobileOpen] = useState(false);
  const approver = canApproveRole(user.role);
  const superadmin = user.role === "SUPERADMIN";
  const visible = expanded || mobileOpen;

  useLayoutEffect(() => {
    if (!mobileOpen) return;
    const previousOverflow = document.body.style.overflow;
    const closeOnEscape = (event: globalThis.KeyboardEvent) => { if (event.key === "Escape") setMobileOpen(false); };
    document.body.style.overflow = "hidden";
    window.addEventListener("keydown", closeOnEscape);
    return () => {
      document.body.style.overflow = previousOverflow;
      window.removeEventListener("keydown", closeOnEscape);
    };
  }, [mobileOpen]);

  const items: NavDef[] = [
    { to: "/", end: true, icon: LayoutDashboard, label: "Ikhtisar", show: true, section: "OPERASIONAL" },
    { to: "/members", icon: UsersRound, label: "Member", show: true, section: "OPERASIONAL" },
    { to: "/attendance", icon: Fingerprint, label: "Kehadiran", show: true, section: "OPERASIONAL" },
    { to: "/personal-trainer", icon: HeartPulse, label: "Personal Trainer", show: true, section: "OPERASIONAL" },
    { to: "/classes", icon: CalendarDays, label: "Kelas", show: approver || user.role === "FRONT_DESK", section: "OPERASIONAL" },
    { to: "/shifts", icon: CalendarClock, label: "Shift", show: approver, section: "OPERASIONAL" },
    { to: "/analytics", icon: BarChart3, label: "Analitik", show: approver, section: "INSIGHT" },
    { to: "/reports", icon: Download, label: "Laporan", show: approver, section: "INSIGHT" },
    { to: "/approvals", icon: Gavel, label: "Persetujuan", show: approver, section: "ADMINISTRASI" },
    { to: "/plans", icon: Tags, label: "Paket", show: superadmin, section: "ADMINISTRASI" },
    { to: "/documents", icon: FileText, label: "Dokumen", show: superadmin, section: "ADMINISTRASI" },
    { to: "/staff", icon: UserCog, label: "Staf", show: superadmin, section: "ADMINISTRASI" },
    { to: "/branches", icon: Building2, label: "Cabang", show: superadmin, section: "ADMINISTRASI" },
    { to: "/devices", icon: ShieldCheck, label: "Perangkat", show: superadmin, section: "ADMINISTRASI" },
  ];

  const aside: CSSProperties = {
    position: "fixed",
    top: 0,
    left: 0,
    bottom: 0,
    width: visible ? OPEN : RAIL,
    zIndex: 40,
    boxSizing: "border-box",
    display: "flex",
    flexDirection: "column",
    padding: "16px 0 12px",
    color: "#dce7e1",
    background: `radial-gradient(circle at 0 0, #193c30 0, transparent 55%), ${SHELL}`,
    borderRight: "1px solid rgba(255,255,255,.06)",
    overflow: "hidden",
    overscrollBehavior: "contain",
    fontFamily: "inherit",
    transition: "width .18s ease",
    boxShadow: visible ? "18px 0 50px rgba(0,0,0,.28)" : "none",
  };

  async function handleLogout() {
    try { await api.logout(); } finally { onLogout(); }
  }

  return <>
    <button type="button" className="sidebar-mobile-trigger" aria-label="Buka navigasi" aria-expanded={mobileOpen} onClick={() => setMobileOpen(true)}><Menu size={21} /></button>
    {mobileOpen && <button type="button" className="sidebar-mobile-scrim" aria-label="Tutup navigasi" onClick={() => setMobileOpen(false)} />}
    <aside className={`app-sidebar${mobileOpen ? " app-sidebar--mobile-open" : ""}`} style={aside} aria-label="Navigasi utama" onMouseEnter={() => setExpanded(true)} onMouseLeave={() => setExpanded(false)} onFocusCapture={() => setExpanded(true)} onBlurCapture={(event) => { if (!event.currentTarget.contains(event.relatedTarget as Node | null)) setExpanded(false); }}>
      <button type="button" className="sidebar-mobile-close" aria-label="Tutup navigasi" onClick={() => setMobileOpen(false)}><X size={19} /></button>
      <div style={{ height: 44, flex: "0 0 44px", display: "flex", alignItems: "center", gap: 12, margin: `0 ${ITEM_MX}px 16px`, paddingLeft: ITEM_PL - 2, overflow: "hidden" }}>
        <span style={{ width: 34, height: 34, display: "grid", placeItems: "center", color: SHELL, background: LIME, borderRadius: 10, transform: "rotate(-4deg)", flex: "0 0 auto" }}>
          <Dumbbell size={19} strokeWidth={2.5} />
        </span>
        <span style={{ fontSize: 18, fontWeight: 800, letterSpacing: ".03em", fontFamily: '"Manrope", system-ui, sans-serif', opacity: visible ? 1 : 0, transition: "opacity .12s ease", whiteSpace: "nowrap" }}>
          <span style={{ color: LIME }}>GYM</span>OPS
        </span>
      </div>

      <ThinScrollArea expanded={visible}>
        <nav style={{ display: "flex", flexDirection: "column" }}>
          {(["OPERASIONAL", "INSIGHT", "ADMINISTRASI"] as const).map((section) => {
            const sectionItems = items.filter((item) => item.show && item.section === section);
            if (sectionItems.length === 0) return null;
            return <div key={section}><SectionLabel text={section} expanded={visible} />{sectionItems.map((item) => <NavItem key={item.to} def={item} expanded={visible} onNavigate={() => setMobileOpen(false)} />)}</div>;
          })}
        </nav>
      </ThinScrollArea>

      <div className="sidebar-account" style={{ paddingLeft: ITEM_PL - 4 }}>
        <span style={{ width: 32, height: 32, display: "grid", placeItems: "center", flex: "0 0 auto", color: SHELL, background: "#e7f6bd", borderRadius: "50%", fontSize: 11, fontWeight: 800 }}>{initials(user.name)}</span>
        <div style={{ flex: 1, minWidth: 0, display: "grid", opacity: visible ? 1 : 0, transition: "opacity .12s ease" }}>
          <strong style={{ fontSize: 12.5, whiteSpace: "nowrap", overflow: "hidden", textOverflow: "ellipsis" }}>{user.name}</strong>
          <span style={{ color: "#81968d", fontSize: 11, whiteSpace: "nowrap" }}>{roleLabel(user.role)}</span>
        </div>
        {visible && (
          <button className="sidebar-account__logout" onClick={handleLogout} title="Keluar" aria-label="Keluar">
            <LogOut size={16} />
          </button>
        )}
      </div>
    </aside>
  </>;
}
