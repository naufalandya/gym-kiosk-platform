import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { MemoryRouter } from "react-router-dom";
import { afterEach, describe, expect, it, vi } from "vitest";
import { App } from "./App";

const responses: Record<string, unknown> = {
  "/api/v1/auth/session": { user: { id: "admin-1", name: "Admin Test", role: "SUPERADMIN", branchScope: [] }, csrfToken: "csrf-test" },
  "/api/v1/branches": { items: [{ id: "branch-a", code: "BRA", name: "Cabang A", city: "Jakarta", timezone: "Asia/Jakarta", status: "ACTIVE", capacity: 100 }] },
  "/api/v1/dashboard": { activeMembers: 12, pendingCash: 1, visitsToday: 9, atRiskMembers: 0, cashConfirmedToday: 2, occupancy: 22, occupancyCapacity: 100, retentionRate: 92.5 },
  "/api/v1/members": { items: [] },
};

afterEach(() => vi.restoreAllMocks());

describe("GymOps dashboard", () => {
  it("renders operational metrics from the Go API", async () => {
    vi.stubGlobal("fetch", vi.fn(async (input: string | URL | Request) => {
      const path = typeof input === "string" ? input : input.toString();
      return new Response(JSON.stringify(responses[path] ?? { items: [] }), { status: 200, headers: { "Content-Type": "application/json" } });
    }));
    render(<MemoryRouter><App /></MemoryRouter>);
    await waitFor(() => expect(screen.getByText("12")).toBeInTheDocument());
    expect(screen.getByText("92.5%")).toBeInTheDocument();
    expect(screen.getByRole("link", { name: /member/i })).toBeInTheDocument();
  });

  it("paginates operational data and moves to the next page", async () => {
    const visits = Array.from({ length: 12 }, (_, index) => ({
      id: `visit-${index + 1}`,
      memberId: `member-${index + 1}`,
      memberName: `Member ${index + 1}`,
      memberNumber: `GO-${String(index + 1).padStart(6, "0")}`,
      branchId: "branch-a",
      deviceId: "kiosk-a",
      eventId: `event-${index + 1}`,
      checkInAt: new Date(2026, 8, 16, 8, index).toISOString(),
      source: "BIOMETRIC",
      status: "VALID",
    }));
    vi.stubGlobal("fetch", vi.fn(async (input: string | URL | Request) => {
      const path = typeof input === "string" ? input : input.toString();
      const payload = path === "/api/v1/visits?limit=100" ? { items: visits } : responses[path] ?? { items: [] };
      return new Response(JSON.stringify(payload), { status: 200, headers: { "Content-Type": "application/json" } });
    }));

    render(<MemoryRouter initialEntries={["/attendance"]}><App /></MemoryRouter>);
    expect(await screen.findByText("1–10 dari 12 kunjungan")).toBeInTheDocument();
    fireEvent.click(screen.getByRole("button", { name: "2" }));
    expect(screen.getByText("11–12 dari 12 kunjungan")).toBeInTheDocument();
    expect(screen.getByText("Member 12")).toBeInTheDocument();
  });

  it("keeps one-page pagination visible and restores focus after closing a dialog", async () => {
    const plans = [
      { code: "BASIC_1M", name: "Basic 1 Bulan", durationDays: 30, priceIdr: 350000, active: true },
      { code: "ALLCLUB_12M", name: "All Club 12 Bulan", durationDays: 365, priceIdr: 3200000, active: true },
      { code: "OFFPEAK_3M", name: "Off Peak 3 Bulan", durationDays: 90, priceIdr: 750000, active: false },
    ];
    vi.stubGlobal("fetch", vi.fn(async (input: string | URL | Request) => {
      const path = typeof input === "string" ? input : input.toString();
      const payload = path === "/api/v1/plans" ? { items: plans } : responses[path] ?? { items: [] };
      return new Response(JSON.stringify(payload), { status: 200, headers: { "Content-Type": "application/json" } });
    }));

    render(<MemoryRouter initialEntries={["/plans"]}><App /></MemoryRouter>);
    expect(await screen.findByText("1–3 dari 3 paket")).toBeInTheDocument();
    expect(screen.getByRole("searchbox", { name: "Cari paket" })).toBeInTheDocument();

    const addButton = screen.getByRole("button", { name: /tambah paket/i });
    addButton.focus();
    fireEvent.click(addButton);
    const codeInput = await screen.findByPlaceholderText("Contoh: BASIC_1M");
    await waitFor(() => expect(codeInput).toHaveFocus());
    fireEvent.keyDown(document, { key: "Escape" });
    await waitFor(() => expect(screen.queryByRole("dialog")).not.toBeInTheDocument());
    await waitFor(() => expect(addButton).toHaveFocus());
  });
});
