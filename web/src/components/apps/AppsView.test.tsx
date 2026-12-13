import { cleanup, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { app, renderScreen, state, unit } from "@/test/render";
import { AppsView } from "./AppsView";

afterEach(() => {
  cleanup();
  localStorage.clear();
  vi.restoreAllMocks();
});

describe("AppsView", () => {
  it("shows an app whose only port its running server holds", () => {
    // A VitePress site that pins port 5310, while it runs: no free port left (v0.1.6 went blank here).
    const site = app("site", {
      recipe: "vitepress",
      label: "VitePress",
      ports: [5310, 5310],
      freePorts: [],
    });
    renderScreen(
      <AppsView
        state={state({ apps: [site], units: [unit(site, 5310)] })}
        query=""
      />,
    );
    expect(screen.getAllByText("site").length).toBeGreaterThan(0);
    expect(screen.getByText("No free port")).toBeTruthy();
    const start = screen.getByRole("button", { name: /Start/ });
    expect((start as HTMLButtonElement).disabled).toBe(true);
    expect(screen.getByRole("link", { name: "Open" })).toBeTruthy();
  });

  it("asks for a folder on a first run", () => {
    renderScreen(<AppsView state={state({ roots: [] })} query="" />);
    expect(screen.getByText("Point devberth at your code")).toBeTruthy();
  });

  it("keeps the other cards when one cannot render", () => {
    vi.spyOn(console, "error").mockImplementation(() => {});
    // Data from an older devberth sent null where the screen expects a list.
    const broken = app("broken", {
      freePorts: null as unknown as number[],
    });
    const good = app("good");
    renderScreen(<AppsView state={state({ apps: [broken, good] })} query="" />);
    expect(screen.getByText("broken could not be shown")).toBeTruthy();
    expect(screen.getAllByText("good").length).toBeGreaterThan(0);
    expect(screen.getByRole("button", { name: "Try again" })).toBeTruthy();
  });
});
