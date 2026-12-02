import { StrictMode } from "react";
import { renderHook } from "@testing-library/react";
import { expect, it, vi } from "vitest";
import type { Project } from "@/shared/types/project";
import { useOpenFromLink } from "./use-open-from-link";

const shop = { id: "p1", name: "shop" } as Project;
const blog = { id: "p2", name: "blog" } as Project;

it("opens the linked project once, when the saved projects arrive", () => {
  const open = vi.fn();
  const { rerender } = renderHook(
    ({ projects }: { projects?: Project[] }) => useOpenFromLink("p1", projects, open),
    { initialProps: {}, wrapper: StrictMode },
  );
  expect(open).not.toHaveBeenCalled();

  rerender({ projects: [blog, shop] });
  rerender({ projects: [{ ...blog }, { ...shop }] }); // a refetch brings new objects
  expect(open).toHaveBeenCalledTimes(1);
  expect(open).toHaveBeenCalledWith({ projectId: "p1", name: "shop" });
});

it("does nothing without a link, or for a project that is not saved", () => {
  const open = vi.fn();
  renderHook(() => useOpenFromLink(null, [shop], open));
  renderHook(() => useOpenFromLink("gone", [shop], open));
  expect(open).not.toHaveBeenCalled();
});
