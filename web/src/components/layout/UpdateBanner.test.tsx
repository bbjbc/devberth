import { cleanup, fireEvent, screen, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { api } from "@/api";
import { renderScreen } from "@/test/render";
import { UpdateBanner } from "./UpdateBanner";

afterEach(() => {
  cleanup();
  localStorage.clear();
  vi.restoreAllMocks();
});

const newer = {
  current: "v0.1.7",
  latest: "v0.1.8",
  newer: true,
  url: "https://github.com/bbjbc/devberth/releases/tag/v0.1.8",
};

describe("UpdateBanner", () => {
  it("names the new release and the command, and links its notes", async () => {
    vi.spyOn(api, "update").mockResolvedValue(newer);
    renderScreen(<UpdateBanner />);
    expect(
      await screen.findByText(/devberth v0\.1\.8 is out \(this is v0\.1\.7\)/),
    ).toBeTruthy();
    expect(screen.getByText("devberth update")).toBeTruthy();
    const notes = screen.getByRole("link", { name: "Release notes" });
    expect(notes.getAttribute("href")).toBe(newer.url);
  });

  it("stays hidden for that release once closed", async () => {
    vi.spyOn(api, "update").mockResolvedValue(newer);
    renderScreen(<UpdateBanner />);
    fireEvent.click(await screen.findByRole("button", { name: "Close" }));
    await waitFor(() => expect(screen.queryByRole("status")).toBeNull());

    cleanup();
    renderScreen(<UpdateBanner />);
    await new Promise((r) => setTimeout(r, 20));
    expect(screen.queryByRole("status")).toBeNull();
  });

  it("says nothing when up to date or when the check fails", async () => {
    const spy = vi
      .spyOn(api, "update")
      .mockResolvedValue({ current: "v0.1.8", latest: "v0.1.8", newer: false });
    renderScreen(<UpdateBanner />);
    await waitFor(() => expect(spy).toHaveBeenCalled());
    expect(screen.queryByRole("status")).toBeNull();

    cleanup();
    spy.mockRejectedValue(new Error("offline"));
    renderScreen(<UpdateBanner />);
    await new Promise((r) => setTimeout(r, 20));
    expect(screen.queryByRole("status")).toBeNull();
  });
});
